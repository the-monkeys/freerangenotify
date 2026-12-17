import assert from 'node:assert/strict';
import test from 'node:test';
import {readFileSync} from 'node:fs';
import {createRequire} from 'node:module';
import {runInNewContext} from 'node:vm';
import {loadUI,loadUIHandler} from './ui-render-helper.mjs';

const source='components/SSEPlayground.tsx';
const flush=async()=>{for(let i=0;i<8;i++)await Promise.resolve();};
const ts=createRequire(new URL('../ui/package.json',import.meta.url))('typescript');
function actualLifecycleCallbacks(globals) {
 const ast=ts.createSourceFile(source,readFileSync(new URL('../ui/src/'+source,import.meta.url),'utf8'),ts.ScriptTarget.Latest,true,ts.ScriptKind.TSX);
 const result={};
 const compile=node=>{
  const module={exports:{}};
  runInNewContext(ts.transpileModule('module.exports = '+node.getText(ast),{compilerOptions:{target:ts.ScriptTarget.ES2022}}).outputText,{module,...globals});
  return module.exports;
 };
 function visit(node){
  if(ts.isJsxAttribute(node)&&node.initializer&&ts.isJsxExpression(node.initializer)){
   const expression=node.initializer.expression;
   if(expression&&ts.isArrowFunction(expression))for(const setter of ['setSelectedAppId','setSelectedUserId','setConnectMode']){
    if(expression.getText(ast).includes(setter+'(')){
     const label=setter==='setConnectMode'?expression.getText(ast).includes("'external_id'")?'externalMode':'internalMode':setter;
     result[label]=compile(expression);
    }
   }
  }
  if(ts.isCallExpression(node)&&node.expression.getText(ast)==='useEffect'&&node.arguments[0]?.getText(ast).includes('connectionRef.current'))result.unmount=compile(node.arguments[0])();
  ts.forEachChild(node,visit);
 }
 visit(ast);return result;
}
function fixture(issue=async()=>({sse_token:'local-scoped-token',expires_in:900})) {
 const state={streams:[],connected:false,connecting:false,events:[],url:'',tokens:0,timers:new Map(),now:0};
 let timerID=0;
 const setTimer=(fn,delay)=>{const id=++timerID;state.timers.set(id,{fn,due:state.now+delay});return id;};
 const clearTimer=id=>state.timers.delete(id);
 state.tick=async()=>{const [id,timer]=[...state.timers].sort((a,b)=>a[1].due-b[1].due)[0]||[];assert.ok(timer,'a renewal/retry must be scheduled');state.timers.delete(id);state.now=timer.due;timer.fn();await flush();};
 class FakeSource {
  constructor(url){if(state.failConstruction)throw new Error('local EventSource unavailable');this.url=url;this.listeners=new Map();this.closed=false;state.streams.push(this);}
  addEventListener(name,fn){this.listeners.set(name,fn);}
  close(){this.closed=true;}
  emit(name,data='{}'){this.listeners.get(name)?.({data});}
 }
 const update=name=>value=>{state[name]=typeof value==='function'?value(state[name]):value;};
 const globals={selectedUserId:'local-user',selectedUser:{user_id:'local-user',external_id:'local-alias'},selectedAppId:'local-app',apiKey:'local-test-key',connectMode:'external_id',
  eventSourceRef:{current:null},connectionRef:{current:null},EventSource:FakeSource,loadingUsers:false,
  sseAPI:{createToken:async(...args)=>{state.tokens++;return issue(...args);}},buildApiUrl:path=>'http://127.0.0.1'+path,
  setConnected:update('connected'),setConnecting:update('connecting'),setEvents:update('events'),setSSEURL:update('url'),
  toast:{error(){},success(){}},console:{error(){}},Date,JSON,encodeURIComponent,setTimeout:setTimer,clearTimeout:clearTimer};
 globals.startScopedSSE=loadUI('lib/scoped-sse-connection.ts',{},globals).startScopedSSE;
 state.globals=globals;
 state.connect=()=>loadUIHandler(source,'connectSSE',globals)();
 state.disconnect=()=>loadUIHandler(source,'disconnect',globals)();
 globals.disconnect=state.disconnect;
 globals.setSelectedAppId=value=>globals.selectedAppId=value;
 globals.setSelectedUserId=value=>globals.selectedUserId=value;
 globals.setConnectMode=value=>globals.connectMode=value;
 globals.setApiKey=value=>globals.apiKey=value;
 globals.setUsers=()=>{};
 return state;
}

test('SSE error closes the old source instead of retrying its expiring URL',async()=>{
 const s=fixture();await s.connect();await flush();
 assert.equal(s.streams.length,1);
 s.streams[0].onerror();
 assert.equal(s.streams[0].closed,true);
 s.disconnect();
});

test('Disconnect during token issuance prevents a late stream from opening',async()=>{
 let resolve;const pending=new Promise(r=>{resolve=r;});
 const s=fixture(()=>pending);const connecting=s.connect();
 s.disconnect();resolve({sse_token:'late-local-token',expires_in:900});
 await connecting;await flush();
 assert.equal(s.streams.length,0);
 assert.equal(s.connected,false);
 assert.equal(s.url,'');
});

test('Disconnected stream callbacks cannot restore connected state or transcript',async()=>{
 const s=fixture();await s.connect();await flush();
 const old=s.streams[0];s.disconnect();
 old.emit('connected');old.emit('notification','{"body":"stale"}');
 assert.equal(s.connected,false);
 assert.equal(s.events.length,0);
});

test('Renewal uses a fresh token and preserves previously received events',async()=>{
 let issued=0;
 const s=fixture(async()=>({sse_token:'local-token-'+(++issued),expires_in:10}));
 await s.connect();await flush();
 const first=s.streams[0];first.emit('notification','{"body":"keep me"}');
 await s.tick();
 assert.equal(s.now,9000);
 assert.equal(s.tokens,2);assert.equal(s.streams.length,2);
 assert.equal(first.closed,true);
 assert.match(s.streams[1].url,/local-token-2/);
 assert.equal(s.events.length,1);
 s.disconnect();assert.equal(s.timers.size,0);
});

test('Error replaces the renewal timer with one fresh-token retry',async()=>{
 const s=fixture();await s.connect();await flush();
 const first=s.streams[0];first.onerror();first.onerror();
 assert.equal(s.timers.size,1);
 await s.tick();
 assert.equal(s.tokens,2);assert.equal(s.streams.length,2);
 first.emit('notification','{"body":"stale"}');
 assert.equal(s.events.length,0);
 s.disconnect();
});

test('Failed token request retries without overlapping issuance and Disconnect stops retries',async()=>{
 let resolve;let attempts=0;
 const s=fixture(()=>{
  attempts++;
  if(attempts===1)return Promise.reject(new Error('local unavailable'));
  return new Promise(r=>{resolve=r;});
 });
 await s.connect();await flush();
 assert.equal(s.streams.length,0);assert.equal(s.timers.size,1);
 await s.tick();
 assert.equal(attempts,2);assert.equal(s.timers.size,0);
 s.disconnect();resolve({sse_token:'late-retry-token',expires_in:900});await flush();
 assert.equal(s.streams.length,0);assert.equal(s.timers.size,0);
});

for(const action of ['setSelectedAppId','setSelectedUserId','externalMode','internalMode','unmount']){
 test('Actual '+action+' callback cancels a pending connection',async()=>{
  let resolve;const s=fixture(()=>new Promise(r=>{resolve=r;}));
  await s.connect();
  const callback=actualLifecycleCallbacks(s.globals)[action];assert.equal(typeof callback,'function');callback('other-scope');
  resolve({sse_token:'stale-selection-token',expires_in:900});await flush();
  assert.equal(s.streams.length,0);assert.equal(s.timers.size,0);
 });
}

test('Two explicit connection attempts resolving out of order open only the latest stream',async()=>{
 const pending=[];const s=fixture(()=>new Promise(r=>pending.push(r)));
 await s.connect();await s.connect();
 pending[1]({sse_token:'latest-local-token',expires_in:900});await flush();
 pending[0]({sse_token:'older-local-token',expires_in:900});await flush();
 assert.equal(s.streams.length,1);assert.match(s.streams[0].url,/latest-local-token/);
 s.disconnect();
});

test('Invalid leases retry without opening a stream and remain stoppable',async()=>{
 const s=fixture(async()=>({sse_token:'invalid-local-token',expires_in:0}));
 await s.connect();await flush();assert.equal(s.streams.length,0);assert.equal(s.timers.size,1);
 await s.tick();assert.equal(s.tokens,2);assert.equal(s.streams.length,0);
 s.disconnect();assert.equal(s.timers.size,0);
});

test('EventSource construction failure clears the URL and retries a fresh lease',async()=>{
 const s=fixture();s.failConstruction=true;
 await s.connect();await flush();assert.equal(s.streams.length,0);assert.equal(s.url,'');assert.equal(s.timers.size,1);
 s.failConstruction=false;await s.tick();
 assert.equal(s.tokens,2);assert.equal(s.streams.length,1);
 s.disconnect();assert.equal(s.timers.size,0);
});

test('Switching application invalidates its pending user list and key responses',async()=>{
 const pending=new Map();const requests=[];
 const state={key:'old-key',users:['old-user'],selected:'old-user',loading:false};
 const globals={selectedAppId:'app-a',applicationsAPI:{get:id=>new Promise(resolve=>pending.set(id,resolve))},usersAPI:{list:key=>{requests.push(key);return new Promise(resolve=>pending.set(key,resolve));}},
  setApiKey:value=>state.key=value,setUsers:value=>state.users=value,setSelectedUserId:value=>state.selected=value,setLoadingUsers:value=>state.loading=value,Boolean};
 const load=()=>loadUIHandler(source,'loadApplicationScope',globals)();
 const stopA=load();assert.equal(state.key,'');assert.equal(state.users.length,0);
 pending.get('app-a')({api_key:'key-a'});await flush();
 stopA();globals.selectedAppId='app-b';const stopB=load();
 pending.get('app-b')({api_key:'key-b'});await flush();
 pending.get('key-b')({users:[{user_id:'owned-b'}]});await flush();
 pending.get('key-a')({users:[{user_id:'stale-a'}]});await flush();
 assert.equal(state.key,'key-b');assert.equal(state.users[0].user_id,'owned-b');assert.equal(state.loading,false);
 stopB();
 globals.selectedAppId='app-c';const stopC=load();stopC();
 pending.get('app-c')({api_key:'late-key-c'});await flush();
 assert.equal(state.key,'');assert.equal(requests.includes('late-key-c'),false);
});

test('TypeScript browser example renews fresh leases and cleanup invalidates late retries',async()=>{
 const streams=[],events=[],timers=new Map();let nextID=0,issued=0,resolve;
 class Source {
  constructor(url){this.url=String(url);this.listeners=new Map();this.closed=false;streams.push(this);}
  addEventListener(name,fn){this.listeners.set(name,fn);}close(){this.closed=true;}
 }
 const {listen}=loadUI('../../examples/docs/typescript/client.ts',{'@freerangenotify/sdk':{}},{URL,EventSource:Source,console:{log:value=>events.push(value)},
  setTimeout:(fn,delay)=>{const id=++nextID;timers.set(id,{fn,delay});return id;},clearTimeout:id=>timers.delete(id)});
 const stop=listen('http://127.0.0.1/v1',()=>{
  issued++;
  if(issued===3)return new Promise(r=>{resolve=r;});
  return Promise.resolve({sse_token:'example-local-'+issued,expires_in:10});
 });
 await flush();assert.equal(streams.length,1);
 const first=streams[0];first.listeners.get('notification')({data:'{"body":"owned"}'});
 const [renewID,renew]=[...timers][0];assert.equal(renew.delay,9000);timers.delete(renewID);renew.fn();await flush();
 assert.equal(first.closed,true);assert.match(streams[1].url,/example-local-2/);
 first.listeners.get('notification')({data:'{"body":"stale"}'});assert.equal(events.length,1);
 streams[1].onerror();streams[1].onerror();assert.equal(timers.size,1);
 const [retryID,retry]=[...timers][0];timers.delete(retryID);retry.fn();await flush();
 stop();resolve({sse_token:'late-example',expires_in:10});await flush();
 assert.equal(streams.length,2);assert.equal(timers.size,0);
});
