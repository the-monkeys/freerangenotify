import assert from 'node:assert/strict';
import test from 'node:test';
import {readFileSync} from 'node:fs';
import {createRequire} from 'node:module';
import {loadUI,loadUIHandler} from './ui-render-helper.mjs';

const path='components/AppNotifications.tsx';
const rich=loadUI('components/notifications/RichContentEditor.tsx',{'../../services/api':{}});
const ts=createRequire(new URL('../ui/package.json',import.meta.url))('typescript');
const plain=value=>JSON.parse(JSON.stringify(value));

function editorChange(state) {
 const source=ts.createSourceFile(path,readFileSync(new URL('../ui/src/'+path,import.meta.url),'utf8'),ts.ScriptTarget.Latest,true,ts.ScriptKind.TSX);
 const bindings=[];
 function visit(node){
  if(ts.isJsxSelfClosingElement(node)&&node.tagName.getText(source)==='RichContentEditor'){
   const attr=name=>node.attributes.properties.find(p=>p.name?.getText(source)===name)?.initializer?.expression;
   if(attr('value')?.getText(source)==='advRichContent')bindings.push(attr('onChange')?.getText(source));
  }
  ts.forEachChild(node,visit);
 }
 visit(source);assert.equal(bindings.length,2);assert.equal(bindings[0],bindings[1]);
 const setAdvRichContent=value=>state.rich=value;
 if(bindings[0]==='setAdvRichContent')return setAdvRichContent;
 return loadUIHandler(path,bindings[0],{setAdvRichContent,advRichContentEpoch:state.epoch,advRichContentDraft:state.epoch.current});
}

function exercise(mode,send=async()=>({})) {
 const state={rich:{...rich.emptyRichContent(),attachments:[{type:'file',file_id:'file_recipient_a',name:'private-a.txt'}]},epoch:{current:0},requests:[],errors:[]};
 const setters=Object.fromEntries(['FormData','DataInput','SelectedUsers','SelectedTargets','AdvDigestRuleId','FormTwilioVars','FormTwilioPreviewOpen','FormMetaVars','FormMetaPreviewOpen','BroadcastWorkflowTriggerId','BroadcastTopicKey','BroadcastDigestRuleId','ShowSendForm','ConfirmingBroadcast','IsSubmitting','BroadcastOutcome'].map(name=>['set'+name,()=>{}]));
 state.handler=(extra={})=>{
  const globals={...setters,apiKey:'owned-app',formData:{channel:'email',priority:'normal',template_id:'template-a'},selectedUsers:['recipient-a','recipient-b'],selectedTargets:[],formSelectedTemplate:{id:'template-a'},dataInput:'{}',parseCustomData:JSON.parse,checkVerificationAndBlock:()=>false,
   WEBHOOK_LIKE_CHANNELS:['webhook','discord','slack','teams'],advDigestRuleId:'',digestRules:[],isTwilioSelection:()=>false,isMetaSelection:()=>false,
   advRichContent:state.rich,advRichContentEpoch:state.epoch,emptyRichContent:rich.emptyRichContent,isRichContentEmpty:rich.isRichContentEmpty,richContentToPayload:rich.richContentToPayload,
   setAdvRichContent:value=>state.rich=value,broadcastWorkflowTriggerId:'',broadcastTopicKey:'',broadcastDigestRuleId:'',broadcastAttempt:{current:null},
   notificationsAPI:Object.fromEntries(['send','sendBulk','broadcast'].map(method=>[method,async(key,payload)=>{state.requests.push(plain(payload));return send();}])),
   buildOptimisticNotification:value=>value,prependOptimisticNotifications(){},createEmptyForm:()=>({channel:'email',priority:'normal'}),clearFormMedia(){},refresh(){},
   toast:{success(){},warning(){},error:message=>state.errors.push(message)},extractErrorMessage:error=>error.message,console:{error(){}},...extra};
  globals.resetAdvRichContent=()=>loadUIHandler(path,'resetAdvRichContent',globals)();
  return loadUIHandler(path,mode==='bulk'?'handleSendNotification':'executeBroadcast',globals);
 };
 state.send=()=>mode==='bulk'?state.handler()({preventDefault(){}}):state.handler()();
 return state;
}

for(const mode of ['bulk','broadcast']) {
 test(`${mode} success sends the intended file and starts the next draft without it`,async()=>{
  const state=exercise(mode);await state.send();assert.equal(state.requests.length,1);assert.equal(state.requests[0].attachments[0].file_id,'file_recipient_a');
  assert.equal(rich.isRichContentEmpty(state.rich),true,'the completed recipients file must leave the next draft');
  await state.send();assert.equal(state.requests.length,2);assert.equal(state.requests[1].attachments,undefined);
 });
 test(`${mode} failure preserves the attachment draft for correction`,async()=>{
  const state=exercise(mode,async()=>{throw new Error('controlled failure');});await state.send();
  assert.equal(state.requests.length,1);assert.equal(state.rich.attachments[0].file_id,'file_recipient_a');assert.deepEqual(state.errors,['controlled failure']);
 });
 test(`${mode} upload completion cannot restore a file after successful send`,async()=>{
  const state=exercise(mode),change=editorChange(state);await state.send();
  change({...rich.emptyRichContent(),attachments:[{type:'file',file_id:'file_late_a'}]});
  assert.equal(rich.isRichContentEmpty(state.rich),true,'an earlier draft callback must be invalidated');
  editorChange(state)({...rich.emptyRichContent(),attachments:[{type:'file',file_id:'file_new_b'}]});
  assert.equal(state.rich.attachments[0].file_id,'file_new_b','a current draft must still accept edits');
 });
}

test('partial broadcast retains the draft while its outcome needs review',async()=>{
 const state=exercise('broadcast',async()=>({partial:true,sent:1,rejected:1,unknown:0,not_attempted:0,operation_id:'operation-a'}));await state.send();
 assert.equal(state.rich.attachments[0].file_id,'file_recipient_a');
});

test('bulk send keeps the selected future schedule on the actual API request',async()=>{
 const state=exercise('bulk');
 await state.handler({formData:{channel:'email',priority:'normal',template_id:'template-a',scheduled_at:'2030-12-01T09:15:00.000Z'}})({preventDefault(){}});
 assert.equal(state.requests.length,1);
 assert.equal(state.requests[0].scheduled_at,'2030-12-01T09:15:00.000Z','bulk recipients must not be sent immediately when the sender selected a future date');
});
