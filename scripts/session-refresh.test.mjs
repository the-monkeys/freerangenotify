import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';

const ts = createRequire(new URL('../ui/package.json', import.meta.url))('typescript');
const source = readFileSync(new URL('../ui/src/services/api.ts', import.meta.url), 'utf8');
const interceptors = source.slice(source.indexOf('// Add JWT token'), source.indexOf('// ============= Application APIs'));
const compiled = ts.transpileModule(interceptors, {compilerOptions:{target:ts.ScriptTarget.ES2022}}).outputText;

function client(storage = new Map([['access_token','old'],['refresh_token','once']]), locks) {
  let fail, apply;
  const requests = [], replays = [], events = [];
  const api = config => {
    replays.push(config.headers.Authorization);
    return Promise.resolve({ ok:true });
  };
  api.interceptors = {
    request:{ use(fn) { apply = fn; } },
    response:{ use(_,fn) { fail = fn; } },
  };
  api.post = (url, data) => new Promise((resolve,reject) => requests.push({url,data,resolve,reject}));
  runInNewContext(compiled, { api, axios:{isAxiosError:()=>true},
    localStorage: { getItem:k=>storage.get(k)??null, setItem:(k,v)=>storage.set(k,v), removeItem:k=>storage.delete(k) },
    window:{dispatchEvent:e=>events.push(e.type)}, Event, AbortSignal, navigator:{locks},
  });
  const prepare = (url='/admin/me', headers={}) => apply({url,headers});
  const unauthorized = (config=prepare()) => fail({config,response:{status:401}});
  return { storage,requests,replays,events,prepare,unauthorized };
}
const tick = () => new Promise(resolve => setImmediate(resolve));
const rotated = {data:{access_token:'new',refresh_token:'next'}};

test('one failed refresh rejects every waiting read and ends only that session', async () => {
  const c = client();
  const done = [];
  for (let i=0;i<3;i++) c.unauthorized().then(()=>done.push('retry'),()=>done.push('rejected'));
  await tick();
  assert.equal(c.requests.length,1);
  c.requests[0].reject({response:{status:401}});
  await tick();
  assert.deepEqual(done, ['rejected','rejected','rejected']);
  assert.equal(c.storage.size,0);
  assert.deepEqual(c.events,['auth:logout']);
});

test('one successful refresh resumes both requests just once', async () => {
  const c=client();
  const both=Promise.all([c.unauthorized(),c.unauthorized()]);
  await tick();
  assert.equal(c.requests.length,1);
  c.requests[0].resolve(rotated);
  await both;
  assert.deepEqual(c.replays,['Bearer new','Bearer new']);
  assert.equal(c.storage.get('refresh_token'),'next');
});

for (const success of [false,true]) test('late refresh cannot change the next login, success='+success, async () => {
  const c=client();
  const pending=c.unauthorized().then(()=>true,()=>false);
  await tick();
  c.storage.set('access_token','another');
  c.storage.set('refresh_token','another-refresh');
  if (success) c.requests[0].resolve(rotated);
  else c.requests[0].reject({response:{status:401}});
  assert.equal(await pending,false);
  assert.equal(c.storage.get('access_token'),'another');
  assert.equal(c.storage.get('refresh_token'),'another-refresh');
  assert.deepEqual(c.events,[]);
  assert.deepEqual(c.replays,[]);
});

test('a response to an old session does not start a refresh for a new login',async()=>{
  const c=client();
  const request=c.prepare('/apps/');
  c.storage.set('access_token','another');
  c.storage.set('refresh_token','another-refresh');
  c.unauthorized(request).catch(()=>{});
  await tick();
  assert.equal(c.requests.length,0);
});

test('a transient refresh failure leaves the current credentials available for a later attempt',async()=>{
  const c=client();
  const pending=c.unauthorized().catch(()=>{});
  await tick();
  c.requests[0].reject({response:{status:503}});
  await pending;
  assert.deepEqual(c.events,[]);
  assert.equal(c.storage.get('refresh_token'),'once');
});

test('two tabs coordinate rotation without replaying an older app request under a new session',async()=>{
  let queue=Promise.resolve();
  const locks={request:(_name,_opts,fn)=>{
    const task=queue.then(fn);
    queue=task.catch(()=>{});
    return task;
  }};
  const first=client(undefined,locks);
  const second=client(first.storage,locks);
  const answers=Promise.allSettled([first.unauthorized(),second.unauthorized(second.prepare('/apps/'))]);
  await tick();
  assert.equal(first.requests.length,1);
  assert.equal(second.requests.length,0);
  first.requests[0].resolve(rotated);
  assert.deepEqual((await answers).map(a=>a.status),['fulfilled','rejected']);
  assert.equal(second.requests.length,0);
  assert.deepEqual(second.replays,[]);
  assert.equal(second.storage.get('refresh_token'),'next');
});

test('an explicit client credential is not replaced by the dashboard session',async()=>{
  const c=client();
  const pending=c.unauthorized(c.prepare('/apps/',{Authorization:'Bearer explicit'})).catch(()=>{});
  await tick();
  assert.equal(c.requests.length,0);
  await pending;
});
