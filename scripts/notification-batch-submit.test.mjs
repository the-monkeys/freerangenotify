import assert from 'node:assert/strict';import test from 'node:test';import {createRequire} from 'node:module';import {loadUIHandler} from './ui-render-helper.mjs';
const Papa = createRequire(new URL('../ui/package.json', import.meta.url))('papaparse');
const rows=[{user_id:'owned-a',channel:'email',template_id:'owned-template',customer_name:'A'},{user_id:'owned-b',channel:'email',template_id:'owned-template',customer_name:'B'}];
function exercise(send,sourceRows=rows){
 const state={requests:[],busy:[],errors:[],success:[],warnings:[],closed:[],csv:[],drag:[],outcomes:[],reconciled:[],optimistic:[],refreshes:0,expired:[],flight:{current:false}};
 const globals={batchRows:sourceRows,batchSending:false,batchSendInFlight:state.flight,apiKey:'owned-app',pageSize:20,
  setBatchSending:v=>state.busy.push(v),setShowBatchSend:v=>state.closed.push(v),setBatchCsv:v=>state.csv.push(v),setDragActive:v=>state.drag.push(v),
  setBatchOutcome:value=>state.outcomes.push(JSON.parse(JSON.stringify(value))),
  advancedHistoryScope:{stop:null},getApiQueryCacheRevision:()=>7,notificationsCacheKey:'owned-history',
  reconcileHistoryList:(revision,sendType)=>state.reconciled.push({revision,sendType}),
  notificationsAPI:{sendBatch:async(_key,payload)=>{state.requests.push(JSON.parse(JSON.stringify(payload)));return send(payload);}},
  toast:{success:m=>state.success.push(m),warning:m=>state.warnings.push(m),error:m=>state.errors.push(m)},extractErrorMessage:e=>e.message,
  prependOptimisticNotifications:v=>state.optimistic.push(v),buildOptimisticNotification:v=>({notification_id:'unpersisted-'+v.userId,...v}),refresh:()=>state.refreshes++,expireApiQueryCache:p=>state.expired.push(p),
 };
 globals.handleBatchOpenChange = loadUIHandler('components/AppNotifications.tsx', 'handleBatchOpenChange', globals);
 state.run=()=>loadUIHandler('components/AppNotifications.tsx','handleBatchSend',globals)();return state;
}
test('overlapping batch clicks create one request until the first settles',async()=>{
 let release;const pending=new Promise(r=>release=r);const s=exercise(async()=>{await pending;return{sent:2,total:2,items:[]};});const first=s.run();await new Promise(setImmediate);
 const second=s.run();try{assert.equal(s.requests.length,1);assert.equal(s.flight.current,true);assert.deepEqual(s.busy,[true]);}finally{release();await Promise.all([first,second]);}
 assert.equal(s.flight.current,false);assert.deepEqual(s.busy,[true,false]);
});
test('partial batch acceptance refreshes real history without inventing rows for rejected requests',async()=>{
 const s=exercise(async()=>({sent:1,total:2,items:[{notification_id:'stored-a',status:'pending'},{notification_id:'',status:'failed',error_message:'Unknown recipient'}]}));await s.run();
 assert.deepEqual(s.optimistic,[]);assert.equal(s.refreshes,0);assert.deepEqual(s.reconciled,[{revision:7,sendType:'Batch CSV'}]);assert.equal(s.success.length,0);assert.match(s.warnings[0],/1 of 2 accepted/i);
 assert.deepEqual(s.outcomes,[{sent:1,total:2,rejectedRows:[2]}]);
 assert.deepEqual(s.closed,[false]);
 assert.deepEqual(s.requests[0].notifications[0],{user_id:'owned-a',channel:'email',priority:'normal',template_id:'owned-template',data:{customer_name:'A'}});
});
test('an incomplete batch receipt preserves the aggregate without guessing rejected row positions',async()=>{
 const s=exercise(async()=>({sent:1,total:2,items:[{status:'failed'}]}));
 await s.run();
 assert.deepEqual(s.outcomes,[{sent:1,total:2,rejectedRows:[]}]);
 assert.equal(s.reconciled.length,1);
});
test('a fully rejected batch does not refresh history or replay a submission',async()=>{
 const s=exercise(async()=>({sent:0,total:2,items:[{status:'failed'},{status:'failed'}]}));
 await s.run();
 assert.equal(s.refreshes,0);
 assert.deepEqual(s.reconciled,[]);
 assert.equal(s.requests.length,1);
});
test('a successful enqueue is described as accepted rather than delivered',async()=>{
 const s=exercise(async()=>({sent:2,total:2,items:[]}));await s.run();assert.match(s.success[0],/accepted/i);assert.doesNotMatch(s.success[0],/sent successfully|delivered/i);assert.deepEqual(s.optimistic,[]);assert.equal(s.reconciled.length,1);assert.deepEqual(s.closed,[false]);assert.deepEqual(s.csv,[null]);assert.deepEqual(s.drag,[false]);
});
test('an empty CSV issues no request',async()=>{const s=exercise(async()=>{},[]);await s.run();assert.equal(s.requests.length,0);assert.equal(s.errors.length,1);assert.deepEqual(s.busy,[]);});
test('a batch CSV with mixed line endings submits valid control values and preserves message text', async () => {
 const csv = 'user_id,channel,title,body,priority\n'
  + 'owned-a,in_app,Order update,"  Your parcel is ready.  ",normal\n'
  + 'owned-b,in_app,Shipping update,"  Your shipping credit is ready.  ",normal\r\n';
 const parsed = Papa.parse(csv, { header: true, skipEmptyLines: true });
 assert.deepEqual(parsed.errors, []);
 const s = exercise(async () => ({ sent: 2, total: 2, items: [] }), parsed.data);
 await s.run();
 assert.deepEqual(s.requests[0].notifications, [
  { user_id: 'owned-a', channel: 'in_app', template_id: '', title: 'Order update', body: '  Your parcel is ready.  ', priority: 'normal' },
  { user_id: 'owned-b', channel: 'in_app', template_id: '', title: 'Shipping update', body: '  Your shipping credit is ready.  ', priority: 'normal' },
 ]);
});
test('a request failure preserves the draft and releases the guard without replay',async()=>{
 const s=exercise(async()=>{throw Error('controlled unavailable');});await s.run();assert.equal(s.requests.length,1);assert.equal(s.errors.length,1);assert.deepEqual(s.closed,[]);assert.deepEqual(s.csv,[]);assert.deepEqual(s.drag,[]);assert.equal(s.flight.current,false);assert.equal(s.refreshes,0);assert.deepEqual(s.busy,[true,false]);
});
