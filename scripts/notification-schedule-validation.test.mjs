import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,loadUIHandler} from './ui-render-helper.mjs';
const path='components/AppNotifications.tsx';
const timezone=loadUI('lib/timezone.ts');
function exercise(mode,enabled,time,bulkTime=time,workflow='',recipients=['recipient-a','recipient-b']){
 const state={requests:[],errors:[],busy:[],resets:0};
 const capture=async(_key,payload)=>{state.requests.push(JSON.parse(JSON.stringify(payload)));throw Error('captured request');};
 const template={id:'owned-template',name:'owned-template',channel:'email'};
 const globals={advancedHistoryScope:{active:true,stop:null},getApiQueryCacheRevision:()=>0,notificationsCacheKey:'notifs-owned-app-1-{}',reconcileAdvancedHistory(){},apiKey:'owned-app',formData:{channel:'email',priority:'normal',template_id:template.id,scheduled_at:bulkTime,workflow_trigger_id:mode==='bulk'?workflow:''},broadcastScheduledAt:time,
  advScheduleEnabled:enabled,advRecurrenceEnabled:false,broadcastScheduleEnabled:enabled,quickScheduleEnabled:enabled,
  advSendInFlight:{current:false},quickSendInFlight:{current:false},selectedUsers:recipients,selectedTargets:[],formSelectedTemplate:template,
  quickHistoryScope:{active:true,stop:null},
  quickTemplateId:template.id,quickSelectedTemplate:template,quickSelectedTemplateIsLinked:false,templates:[template],quickTo:'recipient-a',quickData:{},quickPriority:'normal',
  quickScheduledAt:time||'',scheduleTimezone:'Asia/Calcutta',isFreeformWhatsApp:false,isMetaSelection:()=>false,
  checkVerificationAndBlock:()=>false,WEBHOOK_LIKE_CHANNELS:['webhook'],quickWebhookTarget:'',
  nowInTimezone:timezone.nowInTimezone,scheduleToISO:timezone.localInTimezoneToISO,
  setQuickSending:v=>state.busy.push(v),setAdvSending:v=>state.busy.push(v),setIsSubmitting:v=>state.busy.push(v),setConfirmingBroadcast(){},
  parseCustomData:JSON.parse,dataInput:'{}',quickDigestRuleId:'',advDigestRuleId:'',broadcastDigestRuleId:'',digestRules:[],
  broadcastWorkflowTriggerId:workflow,broadcastTopicKey:'',broadcastAttempt:{current:{body:'',key:'owned-key'}},setBroadcastOutcome(){},
  advRichContent:{},quickRichContent:{},isRichContentEmpty:()=>true,quickMedia:null,
  notificationsAPI:{send:capture,sendBulk:capture,broadcast:capture},quickSendAPI:{send:capture},
  toast:{error:m=>state.errors.push(m)},extractErrorMessage:e=>e.message,console:{error(){}},
  setFormData:()=>state.resets++,setDataInput:()=>state.resets++};
 if(mode==='bulk'&&workflow)globals.workflowSendWarning=loadUIHandler(path,'workflowSendWarning',globals);
 const handler=loadUIHandler(path,{quick:'handleQuickSend',bulk:'handleSendNotification',broadcast:'executeBroadcast'}[mode],globals);
 state.run=()=>handler({preventDefault(){}});return state;
}
for(const mode of ['quick','bulk','broadcast']){
 for(const [name,time] of [['missing',undefined],['blank',''],['invalid','not-a-time'],['past',mode==='quick'?'2000-01-01T12:00':'2000-01-01T06:30:00Z']]){
  test(`${mode} scheduled ${name} time never reaches delivery`,async()=>{
   const state=exercise(mode,true,time);await state.run();
   assert.equal(state.requests.length,0,'enabled scheduling must not degrade to immediate delivery');
   assert.equal(state.errors.length,1);assert.match(state.errors[0],/time/i);assert.equal(state.resets,0);
   assert.deepEqual(state.busy,[],'invalid schedule must be rejected before submission begins');
  });
 }
 test(`${mode} retains a future schedule in the API request`,async()=>{
  const state=exercise(mode,true,mode==='quick'?'2030-12-15T12:00':'2030-12-15T06:30:00.000Z');await state.run();
  assert.equal(state.requests.length,1);assert.equal(state.requests[0].scheduled_at,'2030-12-15T06:30:00.000Z');
 });
 test(`${mode} still supports deliberately immediate delivery`,async()=>{
  const state=exercise(mode,false,undefined);await state.run();assert.equal(state.requests.length,1);assert.equal(state.requests[0].scheduled_at,undefined);
 });
}

test('immediate broadcast ignores a separate scheduled Bulk Send draft',async()=>{
 for(const bulk of ['2030-12-01T10:00:00.000Z','2000-01-01T10:00:00.000Z']) {
  const state=exercise('broadcast',false,undefined,bulk);
  await state.run();
  assert.equal(state.requests.length,1);
  assert.equal(state.requests[0].scheduled_at,undefined);
 }
});
test('only the time selected in the broadcast form may schedule a broadcast',async()=>{
 const expected='2030-12-15T06:30:00.000Z';
 const state=exercise('broadcast',true,expected,'2030-12-16T10:15:00.000Z');
 await state.run();
 assert.equal(state.requests[0].scheduled_at,expected);
 const missing=exercise('broadcast',true,undefined,expected);
 await missing.run();
 assert.equal(missing.requests.length,0);
 assert.match(missing.errors[0],/time/);
});

test('workflow broadcasts never silently run early',async()=>{
 const scheduled=exercise('broadcast',true,'2030-12-16T10:15:00Z',undefined,'letterpress');
 await scheduled.run();
 assert.equal(scheduled.requests.length,0);
 assert.deepEqual(scheduled.busy,[]);
 assert.match(scheduled.errors[0],/workflow.*immediate/i);
 const now=exercise('broadcast',false,undefined,undefined,'letterpress');
 await now.run();
 assert.equal(now.requests.length,1);
 assert.equal(now.requests[0].workflow_trigger_id,'letterpress');
 assert.equal(now.requests[0].scheduled_at,undefined);
});

test('after-send workflows require exactly one immediate recipient',async()=>{
 const time='2030-12-16T10:15:00Z';
 const later=exercise('bulk',true,time,time,'print',['maya']);
 const many=exercise('bulk',false,undefined,undefined,'print',['maya','ravi']);
 for(const state of [later,many]){
  await state.run();
  assert.equal(state.requests.length,0);
  assert.match(state.errors[0],/workflow/i);
 }
 const single=exercise('bulk',false,undefined,undefined,'print',['maya']);
 await single.run();
 assert.equal(single.requests.length,1);
 assert.equal(single.requests[0].workflow_trigger_id,'print');
});
