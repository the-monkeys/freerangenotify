import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,loadUIHandler} from './ui-render-helper.mjs';
function exercise(response,extra={}){
 const s={requests:[],reconciled:[],fallbacks:0,refreshes:0,resets:0,warnings:[],outcomes:[],errors:[],attempt:{current:null},scope:{active:true,stop:null}};
 const globals={apiKey:'owned-app',formData:{channel:'sse',priority:'normal',template_id:'template-a'},broadcastScheduleEnabled:false,broadcastScheduledAt:undefined,setBroadcastScheduledAt(){},setBroadcastScheduleEnabled(){},checkVerificationAndBlock:()=>false,
  setConfirmingBroadcast(){},setIsSubmitting(){},dataInput:'{}',parseCustomData:JSON.parse,broadcastWorkflowTriggerId:'',broadcastTopicKey:'',broadcastDigestRuleId:'',digestRules:[],
  isMetaSelection:()=>false,advRichContent:{},isRichContentEmpty:()=>true,selectedTargets:[],formSelectedTemplate:{id:'template-a'},broadcastAttempt:s.attempt,
  advancedHistoryScope:s.scope,getApiQueryCacheRevision:()=>7,notificationsCacheKey:'notifs-owned-app-1-{}',
  reconcileAdvancedHistory:(receipts,revision)=>{s.reconciled.push({receipts:JSON.parse(JSON.stringify(receipts)),revision});return true;},
  reconcileHistoryList:()=>{s.fallbacks++;return true;},
  notificationsAPI:{broadcast:async(_k,payload,key)=>{s.requests.push({payload,key});if(response instanceof Error)throw response;return response;}},
  crypto:{randomUUID:()=> 'same-attempt-key'},refresh:()=>s.refreshes++,setBroadcastOutcome:v=>s.outcomes.push(v),
  resetAdvRichContent:()=>s.resets++,setFormData:()=>s.resets++,setDataInput:()=>s.resets++,setBroadcastWorkflowTriggerId(){},setBroadcastTopicKey(){},setBroadcastDigestRuleId(){},setFormMetaVars(){},setFormMetaPreviewOpen(){},createEmptyForm:()=>({}),clearFormMedia(){},
  toast:{success(){},warning:m=>s.warnings.push(m),error:m=>s.errors.push(m)},extractErrorMessage:e=>e.message,console:{error(){}},...extra,
 };s.run=()=>loadUIHandler('components/AppNotifications.tsx','executeBroadcast',globals)();return s;
}
const accepted={user_id:'owned-a',notification_id:'stored-a',outcome:'accepted'};
test('Broadcast with recipient outcomes uses the same safe bounded page refresh as the full-success contract',async()=>{
 const s=exercise({sent:1,total:1,outcomes:[accepted]});await s.run();assert.equal(s.fallbacks,1);assert.equal(s.reconciled.length,0);assert.equal(s.refreshes,0);assert.equal(s.attempt.current,null);assert.equal(s.errors.length,0);
});
test('partial Broadcast reconciles accepted recipients while retaining operation key and draft',async()=>{
 const s=exercise({sent:1,total:3,partial:true,unknown:1,not_attempted:1,operation_id:'operation-a',outcomes:[accepted,{notification_id:'unknown-b',user_id:'b',outcome:'publication_unknown'},{notification_id:'never-c',user_id:'c',outcome:'not_attempted'}]});await s.run();assert.equal(s.fallbacks,1);assert.equal(s.reconciled.length,0);assert.equal(s.resets,0);assert.equal(s.refreshes,0);assert.equal(s.attempt.current.key,'same-attempt-key');assert.match(s.warnings[0],/partially accepted/);
});
test('actual full-success Broadcast response without recipient outcomes uses bounded history reconciliation',async()=>{
 const s=exercise({sent:3,total:3,operation_id:'operation-a'});await s.run();assert.equal(s.fallbacks,1);assert.equal(s.refreshes,0);assert.equal(s.errors.length,0);
});
test('truncated accepted outcomes use bounded list reconciliation rather than treating a sample as complete',async()=>{
 const s=exercise({sent:2,total:2,outcomes:[accepted],outcomes_truncated:true});await s.run();assert.equal(s.fallbacks,1);assert.equal(s.reconciled.length,0);assert.equal(s.refreshes,0);
});
test('receipt counts below accepted count use list reconciliation even without a truncation flag',async()=>{
 const s=exercise({sent:2,total:2,outcomes:[accepted]});await s.run();assert.equal(s.fallbacks,1);assert.equal(s.reconciled.length,0);
});
test('Workflow Broadcast retains workflow refresh behavior without interpreting trigger counts as receipt IDs',async()=>{
 const s=exercise({sent:2,total:2},{broadcastWorkflowTriggerId:'workflow-a'});await s.run();assert.equal(s.refreshes,1);assert.equal(s.reconciled.length,0);assert.equal(s.requests[0].payload.workflow_trigger_id,'workflow-a');
});
test('uncertain Broadcast response retains the same operation key for a deliberate retry and never replays automatically',async()=>{
 const s=exercise(Error('controlled response unavailable'));await s.run();assert.equal(s.requests.length,1);assert.equal(s.resets,0);assert.equal(s.refreshes,0);assert.equal(s.attempt.current.key,'same-attempt-key');await s.run();assert.equal(s.requests.length,2);assert.equal(s.requests[0].key,s.requests[1].key);
});

function fallback(read){
 const old={notification_id:'old',status:'read',channel:'sse',created_at:'2026-12-01T00:00:00Z'},fresh={notification_id:'new',status:'sent',channel:'sse',created_at:'2026-12-02T00:00:00Z'};
 const s={data:{notifications:[old],total:1},scope:{active:true,stop:null},revision:0,timers:new Map(),reads:0,warnings:[]};
 const globals={advancedHistoryScope:s.scope,notificationsCacheKey:'cache',apiKey:'owned-app',page:2,pageSize:20,filters:{status:'all',channel:'all'},notifications:[old],
  getApiQueryCacheRevision:()=>s.revision,expireApiQueryCache:()=>s.revision++,mutateApiQueryCache:(_k,fn)=>{s.data=fn(s.data);s.revision++;},
  notificationsAPI:{list:async(key,page,size,filters)=>{assert.equal(key,'owned-app');assert.equal(page,2);assert.equal(size,20);assert.equal(filters.status,'all');s.reads++;return read?read():{notifications:[fresh,{...old,status:'sent'}],total:2};}},
  toast:{warning:m=>s.warnings.push(m)},setTimeout:(fn,delay)=>{const id=s.timers.size+1;s.timers.set(id,{fn,delay});return id;},clearTimeout:id=>s.timers.delete(id),
 };
 Object.assign(globals,loadUI('lib/history-revalidation.ts',{},globals));s.run=(sendType='Broadcast')=>loadUIHandler('components/AppNotifications.tsx','reconcileHistoryList',globals)(0,sendType);s.flush=async()=>{for(let i=0;i<20;i++)await Promise.resolve();};return s;
}
test('bounded Broadcast page reconciliation preserves earlier acknowledged Read data while adding server records',async()=>{
 const s=fallback();s.run();await s.flush();assert.equal(s.data.total,2);assert.equal(s.data.notifications.find(n=>n.notification_id==='old').status,'read');assert.equal(s.data.notifications[0].notification_id,'new');assert.ok(s.timers.size>0);s.scope.stop?.();
});
test('cache mutation during Broadcast list read prevents stale application and further reads',async()=>{
 let release;const pending=new Promise(r=>release=r);const s=fallback(()=>pending);s.run();s.revision++;release({notifications:[],total:0});await s.flush();assert.equal(s.data.total,1);assert.equal(s.reads,1);assert.equal(s.timers.size,0);
});
test('Broadcast page polling can be stopped without applying pending results',async()=>{
 let release;const pending=new Promise(r=>release=r);const s=fallback(()=>pending);s.run();s.scope.stop();release({notifications:[],total:0});await s.flush();assert.equal(s.data.total,1);assert.equal(s.timers.size,0);
});
test('actual Broadcast fallback survives two early index snapshots and stops after four serial reads',async()=>{
 let calls=0;const s=fallback(async()=>({notifications:++calls<3?[]:[{notification_id:'new',status:'sent',channel:'sse',created_at:'2026-12-02T00:00:00Z'}],total:calls<3?1:2}));
 s.run();await s.flush();while(s.timers.size){const [id,t]=[...s.timers][0];s.timers.delete(id);t.fn();await s.flush();}
 assert.equal(calls,4);assert.equal(s.data.total,2);assert.equal(s.data.notifications[0].notification_id,'new');s.scope.stop?.();
});

test('Batch CSV reconciliation uses one bounded page read per pass even when index visibility is delayed',async()=>{
 let calls=0;
 const s=fallback(async()=>({notifications:++calls<5?[]:[{notification_id:'accepted-batch-row',status:'sent',channel:'in_app'}],total:calls<5?0:1}));
 s.run('Batch CSV');await s.flush();
 const delays=[];
 while(s.timers.size){const [id,t]=[...s.timers][0];s.timers.delete(id);delays.push(t.delay);t.fn();await s.flush();}
 assert.deepEqual(delays,[500,1000,2000,4000]);
 assert.equal(calls,5);
 assert.equal(s.data.notifications[0].notification_id,'accepted-batch-row');
});
test('a preserved acknowledgement cannot re-enter a conflicting status filter from a stale server snapshot',()=>{
 const {mergeFetchedHistory}=loadUI('lib/history-revalidation.ts');
 const acknowledged={notification_id:'old',status:'read',channel:'sse',created_at:'2026-12-01T00:00:00Z',content:{title:'Confirmed'}};
 const current={notifications:[acknowledged],total:1},server={notifications:[{...acknowledged,status:'sent'}],total:1};
 const all=mergeFetchedHistory(current,server,new Map([['old',acknowledged]]),{status:'all'});assert.equal(all.notifications[0],acknowledged);assert.equal(all.total,1);
 const sent=mergeFetchedHistory(current,server,new Map([['old',acknowledged]]),{status:'sent'});assert.equal(sent.notifications.length,0);assert.equal(sent.total,0);
});
test('earlier queued and pending rows accept forward worker progress during Broadcast refresh',()=>{
 const {mergeFetchedHistory}=loadUI('lib/history-revalidation.ts');
 for(const status of ['pending','queued','processing']){
  const old={notification_id:'old',status,channel:'sse',created_at:'2026-12-01T00:00:00Z'},fresh={...old,status:'sent',sent_at:'2026-12-02T00:00:00Z'};
  const merged=mergeFetchedHistory({notifications:[old],total:1},{notifications:[fresh],total:1},new Map([['old',old]]),{});
  assert.equal(merged.notifications[0].status,'sent');assert.equal(merged.notifications[0].sent_at,fresh.sent_at);
 }
});
test('acknowledgement remains protected when its row leaves the page and later reappears from a stale snapshot',()=>{
 const {mergeFetchedHistory}=loadUI('lib/history-revalidation.ts');
 const old={notification_id:'old',status:'read',channel:'sse',created_at:'2026-12-01T00:00:00Z'},protectedRows=new Map([['old',old]]);
 const shifted=mergeFetchedHistory({notifications:[old],total:2},{notifications:[],total:2},protectedRows,{});
 const returned=mergeFetchedHistory(shifted,{notifications:[{...old,status:'sent'}],total:2},protectedRows,{});assert.equal(returned.notifications[0].status,'read');
});

test('a workflow broadcast with no recipients never claims success',async()=>{
 const s=exercise({sent:0,total:0},{broadcastWorkflowTriggerId:'workshop'});
 await s.run();
 assert.equal(s.requests.length,1);
 assert.match(s.warnings[0],/no recipients/i);
 assert.equal(s.resets,0);
 assert.equal(s.attempt.current,null);
});
test('workflow broadcast reports all outcomes and keeps the receipt for review',async()=>{
 const s=exercise({sent:1,total:4,rejected:1,unknown:2,partial:true,operation_id:'operation-a'},{broadcastWorkflowTriggerId:'workshop'});
 await s.run();
 assert.equal(s.requests.length,1);
 assert.equal(s.resets,0);
 assert.match(s.warnings[0],/1 of 4.*1 rejected.*2 unknown.*workflow.*history/i);
 assert.match(s.warnings[0],/operation-a/);
 assert.equal(s.attempt.current.key,'same-attempt-key');
});
test('topic test distinguishes a complete, empty or uncertain workflow run',async()=>{
 for(const [receipt,pattern] of [
   [{triggered:1,rejected:1,unknown:2},/1 of 4.*1 rejected.*2 unknown/i],
   [{triggered:0},/no subscribers/i],
   [{triggered:2},null],
 ]){
  const success=[],warnings=[],errors=[];
  const run=loadUIHandler('pages/workflows/WorkflowBuilder.tsx','handleTriggerByTopic',{
   testsBlocked:false,canWrite:true,apiKey:'local',testTopicId:'weekend',topicPayload:{},triggerId:'workshop',
   triggeringByTopic:false,setTriggeringByTopic(){},workflowsAPI:{triggerByTopic:async()=>receipt},
   toast:{success:m=>success.push(m),warning:m=>warnings.push(m),error:m=>errors.push(m)},extractErrorMessage:e=>e.message,
  });
  await run();
  assert.deepEqual(errors,[]);
  if(pattern){assert.equal(success.length,0);assert.match(warnings[0],pattern);}
  else {assert.equal(warnings.length,0);assert.match(success[0],/2/);}
 }
});

test('a Bulk Send webhook draft cannot send to endpoints from Broadcast',async()=>{
 for(const workflow of ['','letterpress']){
  const calls=[];
  const state=exercise(null,{broadcastWorkflowTriggerId:workflow,formData:{channel:'webhook',template_id:'saved-template',priority:'normal'},
    selectedTargets:['local-sink'],notificationsAPI:{send:async()=>calls.push('direct'),broadcast:async()=>calls.push('broadcast')}});
  await state.run();
  assert.deepEqual(calls,[]);
  assert.match(state.errors[0],/webhook/i);
  assert.equal(state.resets,0);
 }
});
