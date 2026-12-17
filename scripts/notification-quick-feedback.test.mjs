import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,loadUIHandler} from './ui-render-helper.mjs';

const storedRecord={notification_id:'stored-notification',user_id:'owned-recipient',channel:'sse',status:'queued',created_at:'2026-12-02T00:00:00Z',content:{title:'Stored title',body:'Stored body'}};
function exercise(send=async()=>({notification_id:'stored-notification',status:'queued',user_id:'owned-recipient',channel:'sse'}),read=async()=>storedRecord,{linked=false,variables,data={name:'Local'}}={}) {
 const state={requests:[],errors:[],success:[],invented:[],expired:[],refreshes:0,resets:0,busy:[],flight:{current:false},timers:new Map(),cacheWrites:[],scope:{active:true,stop:null},revision:0};
 state.cacheData={notifications:[{notification_id:'older',status:'read'}],total:1};
 const template={variables,id:'owned-sse-template',name:'local-sse-template',channel:'sse'};
 const setters=Object.fromEntries(['To','TemplateId','Data','Priority','ScheduledAt','ScheduleEnabled','DigestRuleId','WebhookTarget','FreeformBody','FreeformTitle','MetaPreviewOpen','Media','RichContent'].map(name=>['setQuick'+name,()=>state.resets++]));
 const globals={...setters,quickSendInFlight:state.flight,apiKey:'owned-app',isFreeformWhatsApp:false,isMetaSelection:()=>false,
  quickTemplateId:template.id,templates:[template],quickSelectedTemplate:template,quickSelectedTemplateIsLinked:linked,quickTo:'owned-recipient',WEBHOOK_LIKE_CHANNELS:[],
  quickWebhookTarget:'',quickScheduleEnabled:false,quickScheduledAt:'',quickDigestRuleId:linked?'digest-1':'',quickPriority:'normal',quickData:data,setQuickBlankReview:keys=>{state.review=[...keys];},quickMedia:null,
  checkVerificationAndBlock:()=>false,digestRules:[{id:'digest-1',digest_key:'operations'}],quickRichContent:{},quickRichContentEpoch:{current:0},
  isRichContentEmpty:()=>true,emptyRichContent:()=>({}),setQuickSending:value=>state.busy.push(value),
  quickSendAPI:{send:async(key,payload)=>{state.requests.push({key,payload:JSON.parse(JSON.stringify(payload))});return send();}},
  buildOptimisticNotification:value=>({notification_id:'made-up-id',...value}),prependOptimisticNotifications:rows=>state.invented.push(...rows),
  expireApiQueryCache:prefix=>state.expired.push(prefix),refresh:()=>state.refreshes++,
  quickHistoryScope:state.scope,notificationsCacheKey:'notifs-owned-app-1-{}',page:1,pageSize:20,filters:{},
  notificationsAPI:{get:async(_key,id)=>{assert.equal(id,'stored-notification');state.refreshes++;return read();}},
  mutateApiQueryCache:(key,update)=>{state.revision++;state.cacheData=update(state.cacheData);state.cacheWrites.push({key,data:state.cacheData});},
  getApiQueryCacheRevision:()=>state.revision,
  toast:{success:message=>state.success.push(message),error:message=>state.errors.push(message),warning(){}},extractErrorMessage:error=>error.message,
  setTimeout:(fn,delay)=>{const id=state.timers.size+1;state.timers.set(id,{fn,delay});return id;},clearTimeout:id=>state.timers.delete(id),
 };
 Object.assign(globals,loadUI('lib/history-revalidation.ts',{},globals));
 state.confirmRead=()=>globals.mutateApiQueryCache(globals.notificationsCacheKey,()=>({notifications:[{...storedRecord,status:'read'}],total:1}));
 state.run=(confirmed=false)=>loadUIHandler('components/AppNotifications.tsx','handleQuickSend',globals)(confirmed);return state;
}

test('Quick Send refreshes authoritative history without fabricating notification IDs',async()=>{
 const s=exercise();await s.run();
 assert.deepEqual(s.invented,[]);assert.equal(s.refreshes,1);assert.deepEqual(s.expired,['notifs-owned-app-']);assert.deepEqual(s.errors,[]);
 assert.equal(s.requests[0].payload.to,'owned-recipient');assert.equal(s.requests[0].payload.template,'local-sse-template');assert.deepEqual(s.requests[0].payload.data,{name:'Local'});
});

test('Quick Send describes asynchronous acceptance without claiming delivery',async()=>{
 const s=exercise();await s.run();assert.equal(s.success.length,1);assert.match(s.success[0],/accepted/i);assert.doesNotMatch(s.success[0],/sent|delivered/i);assert.ok(s.resets>0);
});

test('linked Quick Send uses the selected template ID without a stale digest rule', async () => {
 const s = exercise(undefined, undefined, { linked: true });
 await s.run();
 assert.deepEqual(s.errors, []);
 assert.equal(s.requests.length, 1);
 assert.equal(s.requests[0].payload.template, 'owned-sse-template');
 assert.equal(s.requests[0].payload.digest_key, undefined);
});

test('Quick Send request failure retains the draft, releases the guard and does not replay',async()=>{
 const s=exercise(async()=>{throw Error('controlled unavailable');});await s.run();
 assert.equal(s.requests.length,1);assert.deepEqual(s.errors,['controlled unavailable']);assert.equal(s.resets,0);assert.equal(s.refreshes,0);assert.deepEqual(s.expired,[]);assert.equal(s.flight.current,false);assert.deepEqual(s.busy,[true,false]);
});

test('Quick Send feedback repair preserves its synchronous overlap guard',async()=>{
 let release;const pending=new Promise(r=>release=r);const s=exercise(async()=>{await pending;return{notification_id:'stored-notification'};});const first=s.run();const second=s.run();
 try{assert.equal(s.requests.length,1);assert.equal(s.flight.current,true);}finally{release();await Promise.all([first,second]);}
 assert.equal(s.flight.current,false);assert.deepEqual(s.busy,[true,false]);
});

test('Quick Send rechecks authoritative history when the first read precedes index visibility',async()=>{
 const s=exercise();await s.run();
 for(let i=0;i<8;i++)await Promise.resolve();
 assert.ok(s.timers.size>0,'a single early history refresh must not leave accepted records absent indefinitely');
});

test('Quick Send does not start history reads for a scope left while acceptance was pending',async()=>{
 let release;const pending=new Promise(r=>release=r);const s=exercise(()=>pending);const sending=s.run();
 s.scope.active=false;release({notification_id:'stored'});await sending;
 assert.equal(s.requests.length,1);assert.equal(s.refreshes,0);assert.equal(s.timers.size,0);
});

test('Quick Send resolves a worker update after the initial history window and then stops', async () => {
 let reads = 0;
 const s = exercise(undefined, async () => ({ ...storedRecord, status: ++reads < 5 ? 'queued' : 'sent' }));
 const settle = async () => { for (let i = 0; i < 12; i++) await Promise.resolve(); };

 await s.run();
 await settle();
 const delays = [];
 while (s.timers.size) {
  const [id, { fn, delay }] = [...s.timers][0];
  s.timers.delete(id);
  delays.push(delay);
  fn();
  await settle();
 }

 assert.deepEqual(delays, [500, 1000, 2000, 4000]);
 assert.equal(s.cacheData.notifications[0].status, 'sent');
 assert.equal(s.cacheData.total, 2);
 assert.equal(s.requests.length, 1);
});

test('a delayed history response cannot overwrite a newer confirmed Mark Read cache mutation',async()=>{
 let resolve;const pending=new Promise(r=>resolve=r);const s=exercise(undefined,()=>pending);await s.run();
 s.confirmRead();resolve({...storedRecord,status:'sent'});
 for(let i=0;i<12;i++)await Promise.resolve();
 assert.equal(s.cacheWrites.length,1,'the acknowledged Read state must not be overwritten by an older list snapshot');
 assert.equal(s.cacheWrites[0].data.notifications[0].status,'read');assert.equal(s.timers.size,0);
});

test('an acknowledged mutation during Quick Send prevents a new background read from rolling it back',async()=>{
 let resolve;const pending=new Promise(r=>resolve=r);const s=exercise(()=>pending);const sending=s.run();
 s.confirmRead();resolve({notification_id:'stored-notification'});await sending;
 assert.equal(s.refreshes,0);assert.equal(s.timers.size,0);assert.equal(s.cacheData.notifications[0].status,'read');
});

test('revalidation merges only its new receipt and preserves earlier acknowledged rows',async()=>{
 const s=exercise();await s.run();for(let i=0;i<12;i++)await Promise.resolve();
 assert.equal(s.cacheData.notifications.find(r=>r.notification_id==='older').status,'read');
 assert.equal(s.cacheData.notifications[0].notification_id,'stored-notification');assert.equal(s.cacheData.total,2);s.scope.stop?.();
});

test('an unexpected detail ID cannot enter history or turn an accepted write into a send failure',async()=>{
 const s=exercise(undefined,async()=>({...storedRecord,notification_id:'wrong-receipt'}));await s.run();for(let i=0;i<12;i++)await Promise.resolve();
 assert.equal(s.cacheWrites.length,0);assert.equal(s.errors.length,0);assert.match(s.success[0],/accepted/i);s.scope.stop?.();
});

test('a legacy response without an ID never creates an invented row or queries an unknown ID',async()=>{
 const s=exercise(async()=>({status:'queued'}));await s.run();
 assert.equal(s.refreshes,0);assert.deepEqual(s.invented,[]);assert.equal(s.errors.length,0);assert.match(s.success[0],/accepted/i);
});

test('Quick Send requests review for missing and whitespace variables before any write', async()=>{
 const s=exercise(undefined,undefined,{variables:['name','day','time'],data:{name:'Iris',day:' '}});
 await s.run();
 assert.deepEqual(s.requests,[]);
 assert.deepEqual(s.review,['day','time']);
 assert.equal(s.resets,0);
 assert.equal(s.flight.current,false);
 await s.run(true);
 assert.equal(s.requests.length,1);
 assert.deepEqual(s.requests[0].payload.data,{name:'Iris',day:' '});
});

test('Quick Send keeps zero and false values and complete linked templates send once', async()=>{
 const data={count:'0',enabled:'false',name:'Iris'};
 const s=exercise(undefined,undefined,{linked:true,variables:Object.keys(data),data});
 await s.run();
 assert.equal(s.review,undefined);
 assert.equal(s.requests.length,1);
 assert.deepEqual(s.requests[0].payload.data,data);
});
