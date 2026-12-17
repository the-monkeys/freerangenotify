import assert from 'node:assert/strict';
import test from 'node:test';
import { React, loadUI, renderToStaticMarkup } from './ui-render-helper.mjs';

async function exerciseLogout(fail) {
  const calls = [], removed = [];
  const api = { post: async path => { calls.push(path); if (fail) throw new Error('local connection unavailable'); } };
  const auth = loadUI('contexts/AuthContext.tsx', {'../services/api': api}, {
    localStorage: {removeItem:key=>removed.push(key)}, console:{error(){}},
  });
  let session;
  function Probe() { session=auth.useAuth(); return null; }
  renderToStaticMarkup(React.createElement(auth.AuthProvider,null,React.createElement(Probe)));
  await session.logout();
  return {calls,removed};
}

test('sign-out calls the existing authenticated server logout route before clearing credentials', async () => {
  const result=await exerciseLogout(false);
  assert.deepEqual(result.calls,['/admin/logout']);
  assert.deepEqual(result.removed,['access_token','refresh_token']);
});
test('sign-out still removes local credentials if the server cannot be reached', async () => {
  const result=await exerciseLogout(true);
  assert.deepEqual(result.removed,['access_token','refresh_token']);
});

async function readIdentity(get) {
  const saved = new Map([['access_token','initial'],['refresh_token','renewal']]);
  const updates = [];
  const hooks = { ...React, useState:initial=>[initial,value=>updates.push(value)], useEffect(){}, useCallback:fn=>fn };
  const auth = loadUI('contexts/AuthContext.tsx',{
    react:hooks, '../services/api':{get:path=>get(path,saved)},
  },{localStorage:{getItem:key=>saved.get(key),removeItem:key=>saved.delete(key)}});
  const provider = auth.AuthProvider({ children:null });
  await provider.props.value.fetchCurrentUser();
  return {saved,updates};
}

test('temporary identity lookup errors do not erase credentials',async()=>{
  const {saved,updates}=await readIdentity(async()=>{throw new Error('offline');});
  assert.equal(saved.get('access_token'),'initial');
  assert.equal(saved.get('refresh_token'),'renewal');
  assert.deepEqual(updates,[false]);
});

for(const outcome of ['success','failure']) test('a newer login supersedes the old identity lookup on '+outcome,async()=>{
  const routes=[];
  const {saved,updates}=await readIdentity(async(path,store)=>{
    routes.push(path);
    if(routes.length===1){
      store.set('access_token','current');
      if(outcome==='failure') throw new Error('old response');
      return {data:'old user',config:{headers:{Authorization:'Bearer initial'}}};
    }
    return {data:'current user',config:{headers:{Authorization:'Bearer current'}}};
  });
  assert.equal(saved.get('access_token'),'current');
  assert.deepEqual(routes,['/admin/me','/admin/me']);
  assert.deepEqual(updates,['current user',false]);
});

test('an old successful response after sign out cannot restore a user',async()=>{
  const {updates}=await readIdentity(async(_path,store)=>{
    store.clear();
    return {data:'old user',config:{headers:{Authorization:'Bearer initial'}}};
  });
  assert.deepEqual(updates,[false]);
});
