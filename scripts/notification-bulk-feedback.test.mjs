import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,loadUIHandler} from './ui-render-helper.mjs';

const path='components/AppNotifications.tsx';
const receipt=id=>({notification_id:'stored-'+id,user_id:id,channel:'sse',status:'queued'});
const record=id=>({...receipt(id),status:'sent',created_at:'2026-12-02T00:00:00Z',content:{title:'Rendered '+id,body:'Hello'}});
function exercise(extra={}) {
 const s={requests:[],reads:[],errors:[],success:[],warnings:[],invented:[],resets:0,busy:[],flight:{current:false},revision:0,scope:{active:true,stop:null},timers:new Map(),expired:[]};
 s.data={notifications:[{notification_id:'older',status:'read'}],total:1};
 const setters=Object.fromEntries(['ShowSendForm','FormData','SelectedUsers','SelectedTargets','DataInput','AdvDigestRuleId'].map(n=>['set'+n,()=>s.resets++]));
 const globals={...setters,apiKey:'owned-app',formData:{channel:'sse',priority:'normal',template_id:'template-a'},advScheduleEnabled:false,advRecurrenceEnabled:false,
  advSendInFlight:s.flight,setAdvSending:v=>s.busy.push(v),selectedUsers:['a','b'],selectedTargets:[],formSelectedTemplate:{id:'template-a'},dataInput:'{}',parseCustomData:JSON.parse,
  checkVerificationAndBlock:()=>false,WEBHOOK_LIKE_CHANNELS:['webhook'],advDigestRuleId:'',digestRules:[],isMetaSelection:()=>false,advRichContent:{},isRichContentEmpty:()=>true,
  resetAdvRichContent:()=>s.resets++,createEmptyForm:()=>({}),clearFormMedia(){},buildOptimisticNotification:v=>({notification_id:'invented',...v}),prependOptimisticNotifications:r=>s.invented.push(...r),
  advancedHistoryScope:s.scope,getApiQueryCacheRevision:()=>s.revision,notificationsCacheKey:'notifs-owned-app-1-{}',page:1,pageSize:20,filters:{},
  expireApiQueryCache:p=>{s.expired.push(p);s.revision++;},mutateApiQueryCache:(_k,fn)=>{s.data=fn(s.data);s.revision++;},
  notificationsAPI:{sendBulk:async(_k,p)=>{s.requests.push(p);return{sent:2,total:2,items:[receipt('a'),receipt('b')]};},send:async(_k,p)=>{s.requests.push(p);return receipt(p.user_id||'webhook');},get:async(_k,id)=>{s.reads.push(id);return record(id.slice(7));}},
  toast:{success:m=>s.success.push(m),warning:m=>s.warnings.push(m),error:m=>s.errors.push(m)},extractErrorMessage:e=>e.message,console:{error(){}},
  setTimeout:(fn,delay)=>{const id=s.timers.size+1;s.timers.set(id,{fn,delay});return id;},clearTimeout:id=>s.timers.delete(id),...extra,
 };
 Object.assign(globals,loadUI('lib/history-revalidation.ts',{},globals));
 // Bind the actual reconciliation method if present; old code must fail on its fabricated rows, not a missing test stub.
 try{globals.reconcileAdvancedHistory=loadUIHandler(path,'reconcileAdvancedHistory',globals);}catch(e){if(!e.message.startsWith('Missing UI handler:'))throw e;}
 s.run=()=>loadUIHandler(path,'handleSendNotification',globals)({preventDefault(){}});
 s.flush=async()=>{for(let i=0;i<20;i++)await Promise.resolve();};return s;
}

test('Bulk uses real accepted receipt IDs and rendered stored records, never invented rows',async()=>{
 const s=exercise();await s.run();await s.flush();assert.deepEqual(s.invented,[]);assert.deepEqual(s.errors,[]);
 assert.deepEqual(s.reads.sort(),['stored-a','stored-b']);assert.equal(s.data.total,3);assert.equal(s.data.notifications.find(n=>n.notification_id==='older').status,'read');
 assert.ok(s.data.notifications.some(n=>n.notification_id==='stored-b'&&n.content.title==='Rendered b'));s.scope.stop?.();
});
test('Bulk feedback describes acceptance without claiming delivery',async()=>{const s=exercise();await s.run();assert.match(s.success[0],/accepted/i);assert.doesNotMatch(s.success[0],/sent|delivered/i);s.scope.stop?.();});
test('single recipient advanced send also uses the real receipt',async()=>{const s=exercise({selectedUsers:['a']});await s.run();await s.flush();assert.deepEqual(s.invented,[]);assert.deepEqual(s.reads,['stored-a']);s.scope.stop?.();});
test('legacy missing receipt never fabricates a row or queries an unknown ID',async()=>{
 const s=exercise({notificationsAPI:{sendBulk:async()=>({sent:2,total:2,items:[]}),get:async()=>{throw Error('unexpected read');}}});await s.run();await s.flush();assert.deepEqual(s.invented,[]);assert.deepEqual(s.errors,[]);assert.equal(s.data.total,1);s.scope.stop?.();
});
test('a scope left during acceptance cannot start background history work',async()=>{
 let release;const waiting=new Promise(r=>release=r);const s=exercise({notificationsAPI:{sendBulk:()=>waiting,get:async()=>{throw Error('unexpected read');}}});const run=s.run();s.scope.active=false;release({items:[receipt('a')]});await run;assert.equal(s.timers.size,0);assert.equal(s.errors.length,0);
});
test('acknowledged mutation during detail read fences stale results and timers',async()=>{
 let release;const waiting=new Promise(r=>release=r);const s=exercise({selectedUsers:['a'],notificationsAPI:{send:async()=>receipt('a'),get:()=>waiting}});await s.run();s.revision++;s.data={notifications:[{...record('a'),status:'read'}],total:1};release(record('a'));await s.flush();assert.equal(s.data.notifications[0].status,'read');assert.equal(s.timers.size,0);
});
test('one missing detail does not hide a valid sibling receipt or mark acceptance failed',async()=>{
 const s=exercise({notificationsAPI:{sendBulk:async()=>({items:[receipt('a'),receipt('b')]}),get:async(_k,id)=>{if(id==='stored-a')throw Error('not visible yet');return record('b');}}});await s.run();await s.flush();assert.ok(s.data.notifications.some(n=>n.notification_id==='stored-b'));assert.equal(s.errors.length,0);assert.equal(s.warnings.length,1);s.scope.stop?.();
});
test('partial webhook fanout reconciles accepted siblings and retains the correction draft',async()=>{
 const s=exercise({selectedUsers:[],selectedTargets:['one','two'],formData:{channel:'webhook',priority:'normal',template_id:'template-a'},notificationsAPI:{send:async(_k,p)=>{if(p.webhook_target==='two')throw Error('endpoint unavailable');return{...receipt('a'),channel:'webhook'};},get:async()=>({...record('a'),channel:'webhook'})}});
 await s.run();await s.flush();assert.deepEqual(s.invented,[]);assert.ok(s.data.notifications.some(n=>n.notification_id==='stored-a'));assert.equal(s.resets,0);assert.equal(s.errors.length,1);assert.equal(s.flight.current,false);s.scope.stop?.();
});
test('multiple polling passes do not recount receipts pushed off a small visible page',async()=>{
 const reads={a:0,b:0};
 const s=exercise({pageSize:1,notificationsAPI:{sendBulk:async()=>({sent:2,total:2,items:[receipt('a'),receipt('b')]}),get:async(_key,id)=>{
  const userId=id.slice(7);
  return {...record(userId),status:++reads[userId]===1?'processing':'sent'};
 }}});await s.run();await s.flush();assert.equal(s.data.total,3);
 const [key,timer]=[...s.timers][0];s.timers.delete(key);timer.fn();await s.flush();assert.equal(s.data.total,3);assert.equal(s.data.notifications.length,1);s.scope.stop?.();
});
test('small bulk sends keep checking unfinished receipts after the original refresh window',async()=>{
 const reads={a:0,b:0};
 const s=exercise({notificationsAPI:{sendBulk:async()=>({sent:2,total:2,items:[receipt('a'),receipt('b')]}),get:async(_key,id)=>{
  const userId=id.slice(7);
  reads[userId]++;
  return {...record(userId),status:userId==='b'&&reads.b<5?'processing':'sent'};
 }}});
 await s.run();await s.flush();
 const delays=[];
 while(s.timers.size){const [id,timer]=[...s.timers][0];s.timers.delete(id);delays.push(timer.delay);timer.fn();await s.flush();}
 assert.equal(s.data.notifications.find(row=>row.notification_id==='stored-b').status,'sent');
 assert.deepEqual(reads,{a:1,b:5});
 assert.deepEqual(delays,[500,1000,2000,4000]);
 assert.equal(s.data.total,3);
});
test('stopping a pending multi-receipt pass prevents later sibling reads',async()=>{
 let release;const waiting=new Promise(r=>release=r);const reads=[];
 const s=exercise({notificationsAPI:{sendBulk:async()=>({items:[receipt('a'),receipt('b')]}),get:async(_k,id)=>{reads.push(id);return waiting;}}});await s.run();s.scope.stop?.();release(record('a'));await s.flush();assert.deepEqual(reads,['stored-a']);assert.equal(s.data.total,1);assert.equal(s.timers.size,0);
});
test('mismatched recipient or channel cannot enter advanced history',async()=>{
 for(const wrong of [{user_id:'foreign'},{channel:'email'},{notification_id:'different'}]){
  const s=exercise({selectedUsers:['a'],notificationsAPI:{send:async()=>receipt('a'),get:async()=>({...record('a'),...wrong})}});await s.run();await s.flush();assert.equal(s.data.total,1);assert.equal(s.warnings.length,1);assert.equal(s.errors.length,0);s.scope.stop?.();
 }
});
for(const sent of [0,1])test(`Bulk ${sent} of 2 accepted keeps the draft and reports the bounded outcome`,async()=>{
 const s=exercise({notificationsAPI:{sendBulk:async()=>({sent,total:2,items:sent?[receipt('a')]:[]}),get:async()=>record('a')}});await s.run();await s.flush();assert.equal(s.resets,0);assert.equal(s.success.length,0);assert.match(s.warnings[0],new RegExp(`${sent} of 2 accepted`));assert.equal(s.errors.length,0);s.scope.stop?.();
});
