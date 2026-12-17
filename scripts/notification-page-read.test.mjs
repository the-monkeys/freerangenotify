import assert from 'node:assert/strict';
import test from 'node:test';
import {readFileSync} from 'node:fs';
import {createRequire} from 'node:module';
import {loadUIHandler} from './ui-render-helper.mjs';
const path='components/AppNotifications.tsx';
const ts=createRequire(new URL('../ui/package.json',import.meta.url))('typescript');
const plain=v=>JSON.parse(JSON.stringify(v));
function binding(){
 const source=ts.createSourceFile(path,readFileSync(new URL('../ui/src/'+path,import.meta.url),'utf8'),ts.ScriptTarget.Latest,true,ts.ScriptKind.TSX);let found;
 function visit(node){
  if(ts.isJsxOpeningElement(node)&&node.tagName.getText(source)==='Button'){
   const attr=node.attributes.properties.find(p=>p.name?.getText(source)==='onClick');
   const handler=attr?.initializer?.expression?.getText(source);
   if(['handleMarkAllRead','handleMarkPageRead'].includes(handler))found={handler,label:node.parent.children.filter(ts.isJsxText).map(n=>n.text.trim()).join(' ').trim()};
  }
  ts.forEachChild(node,visit);
 }
 visit(source);assert.ok(found,'the visible page action must bind an actual handler');return found;
}
function exercise(rows,send=async()=>{},filters={},page=1,total=100){
 const state={rows,page,requests:[],cache:{notifications:plain(rows),total},errors:[],success:[],busy:[],inFlight:{current:false},selection:new Set(rows.map(n=>n.notification_id)),detail:rows[0],expired:[],refreshes:0};
 const globals={notifications:rows,apiKey:'owned-app',bulkActing:false,pageReadInFlight:state.inFlight,filters,page,pageSize:20,setPage:update=>state.page=typeof update==='function'?update(state.page):update,notificationsCacheKey:'notifs-owned-app-1-{}',
  setBulkActing:value=>state.busy.push(value),setSelectedIds:update=>state.selection=typeof update==='function'?update(state.selection):update,
  setDetailNotif:update=>state.detail=typeof update==='function'?update(state.detail):update,
  mutateApiQueryCache:(_key,update)=>state.cache=update(state.cache),expireApiQueryCache:prefix=>state.expired.push(prefix),
  toast:{success:m=>state.success.push(m),error:m=>state.errors.push(m)},extractErrorMessage:e=>e.message,refresh:()=>{state.refreshes++;},
  notificationsAPI:{get:async(_key,id)=>({...rows.find(r=>r.notification_id===id),status:'read'}),markRead:async(_key,payload)=>{state.requests.push({method:'markRead',...plain(payload)});return send(payload);},markAllRead:async(_key,payload)=>{state.requests.push({method:'markAllRead',...plain(payload)});return send(payload);}},
 };
 globals.handleMarkRowsRead=(...args)=>loadUIHandler(path,'handleMarkRowsRead',globals)(...args);
 state.handler=()=>loadUIHandler(path,binding().handler,globals);return state;
}
const row=(id,user,status='sent')=>({notification_id:id,user_id:user,status,content:{title:id}});

test('visible page read groups exact eligible IDs across recipients without an all-user operation',async()=>{
 const state=exercise([row('a1','user-a'),row('b1','user-b','delivered'),row('a2','user-a')]);await state.handler()();
 assert.deepEqual(state.requests,[{method:'markRead',user_id:'user-a',notification_ids:['a1','a2']},{method:'markRead',user_id:'user-b',notification_ids:['b1']}]);
 assert.ok(state.cache.notifications.every(n=>n.status==='read'));assert.equal(state.cache.total,100);
 assert.equal(state.detail.status,'read');assert.equal(state.selection.size,0);assert.equal(state.refreshes,0,'an immediate stale search must not overwrite confirmed feedback');
 assert.equal(state.errors.length,0);assert.equal(state.success.length,1);assert.deepEqual(state.busy,[true,false]);
});
test('page read leaves queued, scheduled, failed, cancelled, already-read and anonymous rows untouched',async()=>{
 const untouched=[row('queued','a','queued'),row('scheduled','a','scheduled'),row('failed','a','failed'),row('cancelled','a','cancelled'),row('read','a','read'),row('anonymous','')];
 const state=exercise([...untouched,row('eligible','b')]);await state.handler()();
 assert.deepEqual(state.requests,[{method:'markRead',user_id:'b',notification_ids:['eligible']}]);
 assert.deepEqual(state.cache.notifications.slice(0,untouched.length),untouched);assert.deepEqual([...state.selection],untouched.map(n=>n.notification_id));
});
test('page read with no eligible rows sends no request',async()=>{
 const state=exercise([row('q','a','queued'),row('already','b','read'),row('anonymous','')]);await state.handler()();assert.equal(state.requests.length,0);assert.equal(state.success.length,0);
});
test('sent filter removes only confirmed rows and adjusts the visible result count',async()=>{
 const state=exercise([row('a','user-a'),row('b','user-b')],async()=>{},{status:'sent'});await state.handler()();
 assert.deepEqual(state.cache.notifications,[]);assert.equal(state.cache.total,98);assert.deepEqual(state.expired,['notifs-owned-app-']);
});
test('a partial failure updates only confirmed rows and keeps unconfirmed selection',async()=>{
 const state=exercise([row('a','user-a'),row('b','user-b')],async p=>{if(p.user_id==='user-b')throw Error('controlled failure');});await state.handler()();
 assert.equal(state.cache.notifications[0].status,'read');assert.equal(state.cache.notifications[1].status,'sent');assert.deepEqual([...state.selection],['b']);
 assert.equal(state.success.length,0);assert.equal(state.errors.length,1);assert.deepEqual(state.busy,[true,false]);
});
test('overlapping page-read events stay blocked until every recipient request settles',async()=>{
 let release;const pending=new Promise(resolve=>release=resolve);const state=exercise([row('a','user-a'),row('b','user-b')],p=>p.user_id==='user-a'?Promise.reject(Error('controlled rejection')):pending);
 const first=state.handler()();await new Promise(setImmediate);let second;
 try {second=state.handler()();assert.equal(state.requests.length,2);assert.equal(state.inFlight.current,true);assert.deepEqual(state.busy,[true]);}
 finally{release();await Promise.all([first,second]);}
 assert.equal(state.inFlight.current,false);assert.deepEqual(state.busy,[true,false]);
});
test('the dashboard names the approved visible-page scope',()=>assert.equal(binding().label,'Mark page read'));

test('explicit All status retains unread, failed and queued rows after a partial page read',async()=>{
 const rows=[row('a','user-a'),row('b','user-b'),row('queued','user-a','queued'),row('failed','user-a','failed')];
 const state=exercise(rows,async p=>{if(p.user_id==='user-b')throw Error('controlled failure');},{status:'all'});await state.handler()();
 assert.equal(state.cache.total,100);assert.equal(state.cache.notifications.length,4);
 assert.deepEqual(state.cache.notifications.map(n=>n.status),['read','sent','queued','failed']);assert.deepEqual([...state.selection],['b','queued','failed']);
});

test('reading the final filtered page returns to a reachable preceding page',async()=>{
 const state=exercise([row('a','user-a'),row('b','user-b')],async()=>{},{status:'sent'},2,22);await state.handler()();
 assert.equal(state.cache.total,20);assert.deepEqual(state.cache.notifications,[]);assert.equal(state.page,1,'the user must not be trapped on an empty page after pagination disappears');
});
