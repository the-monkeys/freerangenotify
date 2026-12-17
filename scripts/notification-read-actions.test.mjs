import assert from 'node:assert/strict';
import test from 'node:test';
import {readFileSync} from 'node:fs';
import {createRequire} from 'node:module';
import {runInNewContext} from 'node:vm';
import {loadUIHandler} from './ui-render-helper.mjs';
const path='components/AppNotifications.tsx',plain=v=>JSON.parse(JSON.stringify(v));
const ts=createRequire(new URL('../ui/package.json',import.meta.url))('typescript');
function detailHandler(globals){
 const source=ts.createSourceFile(path,readFileSync(new URL('../ui/src/'+path,import.meta.url),'utf8'),ts.ScriptTarget.Latest,true,ts.ScriptKind.TSX);let handler;
 function visit(n){
  if(ts.isJsxElement(n)&&n.openingElement.tagName.getText(source)==='Button'&&n.children.some(c=>ts.isJsxText(c)&&c.text.trim()==='Mark Read')){
   const expression=n.openingElement.attributes.properties.find(a=>a.name?.getText(source)==='onClick')?.initializer?.expression;
   if(expression&&(expression.getText(source).includes('detailNotif')||expression.getText(source)==='handleDetailMarkRead'))handler=expression;
  }
  ts.forEachChild(n,visit);
 }visit(source);assert.ok(handler,'find the actual detail read action');
 if(ts.isIdentifier(handler))return loadUIHandler(path,handler.getText(source),globals);
 const module={exports:{}};runInNewContext(ts.transpileModule('module.exports = '+handler.getText(source),{compilerOptions:{target:ts.ScriptTarget.ES2022}}).outputText,{module,...globals});return module.exports;
}
function exercise(rows,send=async()=>{},read){
 const state={requests:[],cache:{notifications:plain(rows),total:rows.length},detail:rows[0],selection:new Set(rows.map(r=>r.notification_id)),inFlight:{current:false},busy:[],success:[],errors:[],refreshes:0};
 const globals={notifications:rows,selectedIds:state.selection,detailNotif:rows[0],apiKey:'owned-app',bulkActing:false,pageReadInFlight:state.inFlight,filters:{},page:1,pageSize:20,notificationsCacheKey:'notifs-owned-app-1-{}',
  setBulkActing:v=>state.busy.push(v),setSelectedIds:u=>state.selection=typeof u==='function'?u(state.selection):u,setDetailNotif:u=>state.detail=typeof u==='function'?u(state.detail):u,setPage(){},
  mutateApiQueryCache:(_key,u)=>state.cache=u(state.cache),expireApiQueryCache(){},refresh:()=>state.refreshes++,
  toast:{success:m=>state.success.push(m),error:m=>state.errors.push(m)},extractErrorMessage:e=>e.message,
  notificationsAPI:{markRead:async(_key,payload)=>{state.requests.push(plain(payload));return send(payload);},get:async(_key,id)=>read?read(id):({...rows.find(r=>r.notification_id===id),status:'read'})},
 };
 globals.handleMarkRowsRead=(...args)=>loadUIHandler(path,'handleMarkRowsRead',globals)(...args);
 state.runBulk=()=>loadUIHandler(path,'handleBulkMarkRead',globals)();state.runDetail=()=>detailHandler(globals)();return state;
}
const row=(id,user_id='a',status='sent')=>({notification_id:id,user_id,status,content:{title:id}});
test('selected read excludes queued, cancelled, read and anonymous rows',async()=>{
 const untouched=[row('q','a','queued'),row('c','a','cancelled'),row('r','a','read'),row('anonymous','')];
 const s=exercise([...untouched,row('sent','a'),row('delivered','b','delivered')]);await s.runBulk();
 assert.deepEqual(s.requests,[{user_id:'a',notification_ids:['sent']},{user_id:'b',notification_ids:['delivered']}]);
 assert.deepEqual(s.cache.notifications.slice(0,4),untouched);assert.deepEqual([...s.selection],untouched.map(r=>r.notification_id));assert.equal(s.refreshes,0);
});
test('selected read with no eligible rows sends nothing and reports no success',async()=>{
 const s=exercise([row('q','a','queued'),row('anon','')]);await s.runBulk();assert.deepEqual(s.requests,[]);assert.deepEqual(s.success,[]);
});
test('selected read partial failure updates only confirmed recipients',async()=>{
 const s=exercise([row('a1','a'),row('b1','b')],async p=>{if(p.user_id==='b')throw Error('controlled failure');});await s.runBulk();
 assert.deepEqual(s.cache.notifications.map(r=>r.status),['read','sent']);assert.deepEqual([...s.selection],['b1']);assert.equal(s.success.length,0);assert.equal(s.errors.length,1);
});
test('selected read waits for every recipient before releasing overlap guard',async()=>{
 let release;const pending=new Promise(r=>release=r);const s=exercise([row('a1','a'),row('b1','b')],p=>p.user_id==='a'?Promise.reject(Error('controlled failure')):pending);
 const first=s.runBulk();await new Promise(setImmediate);
 try{await s.runBulk();assert.equal(s.requests.length,2);assert.equal(s.inFlight.current,true);assert.deepEqual(s.busy,[true]);}finally{release();await first;}
 assert.equal(s.inFlight.current,false);assert.deepEqual(s.busy,[true,false]);
});
for(const [name,item] of [['queued',row('q','a','queued')],['cancelled',row('c','a','cancelled')],['read',row('r','a','read')],['anonymous',row('anon','')]]){
 test('detail read refuses '+name+' without a request',async()=>{const s=exercise([item]);await s.runDetail();assert.deepEqual(s.requests,[]);assert.deepEqual(s.success,[]);assert.equal(s.detail.status,item.status);});
}
test('detail read updates only its confirmed owned record',async()=>{
 const s=exercise([row('detail','a'),row('other','b')]);await s.runDetail();await new Promise(setImmediate);
 assert.deepEqual(s.requests,[{user_id:'a',notification_ids:['detail']}]);assert.equal(s.detail.status,'read');assert.deepEqual(s.cache.notifications.map(r=>r.status),['read','sent']);assert.equal(s.refreshes,0);
});
for(const [name,read] of [
 ['server skipped a cancelled row',async()=>row('detail','a','cancelled')],
 ['readback failed',async()=>{throw Error('controlled read failure');}],
 ['readback has a different ID',async()=>row('other','a','read')],
 ['readback has a different owner',async()=>row('detail','b','read')],
]){
 test('HTTP success does not claim Read when '+name,async()=>{
  const s=exercise([row('detail','a')],undefined,read);await s.runDetail();await new Promise(setImmediate);
  assert.equal(s.detail.status,'sent');assert.equal(s.cache.notifications[0].status,'sent');assert.equal(s.success.length,0);assert.equal(s.errors.length,1);assert.deepEqual([...s.selection],['detail']);
 });
}
test('one owner request with partial readback confirms only actual Read IDs',async()=>{
 const s=exercise([row('yes','a'),row('skipped','a')],undefined,async id=>row(id,'a',id==='yes'?'read':'cancelled'));await s.runBulk();
 assert.deepEqual(s.cache.notifications.map(r=>r.status),['read','sent']);assert.deepEqual([...s.selection],['skipped']);assert.equal(s.success.length,0);assert.equal(s.errors.length,1);
});
test('overlap stays blocked until authoritative readback settles',async()=>{
 let release;const pending=new Promise(r=>release=r);const s=exercise([row('detail','a')],undefined,async()=>{await pending;return row('detail','a','read');});
 const first=s.runDetail();await new Promise(setImmediate);
 try{await s.runDetail();assert.equal(s.requests.length,1);assert.equal(s.inFlight.current,true);}finally{release();await first;}
 assert.equal(s.inFlight.current,false);assert.equal(s.detail.status,'read');
});
