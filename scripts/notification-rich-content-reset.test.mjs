import assert from 'node:assert/strict';
import test from 'node:test';
import {readFileSync} from 'node:fs';
import {createRequire} from 'node:module';
import {loadUI,loadUIHandler} from './ui-render-helper.mjs';

const rich=loadUI('components/notifications/RichContentEditor.tsx',{'../../services/api':{}});
const plain=value=>JSON.parse(JSON.stringify(value));
const ts=createRequire(new URL('../ui/package.json',import.meta.url))('typescript');

// Follow the actual JSX callback binding, including the old direct setter,
// so delayed editor results cross the same parent boundary as the browser.
function quickEditorChange(state) {
 const path='components/AppNotifications.tsx';
 const source=ts.createSourceFile(path,readFileSync(new URL('../ui/src/'+path,import.meta.url),'utf8'),ts.ScriptTarget.Latest,true,ts.ScriptKind.TSX);
 let binding;
 function visit(node){
  if(ts.isJsxSelfClosingElement(node)&&node.tagName.getText(source)==='RichContentEditor'){
   const attr=name=>node.attributes.properties.find(p=>p.name?.getText(source)===name)?.initializer?.expression;
   if(attr('value')?.getText(source)==='quickRichContent')binding=attr('onChange')?.getText(source);
  }
  ts.forEachChild(node,visit);
 }
 visit(source);assert.ok(binding,'quick editor must expose its actual onChange binding');
 const setQuickRichContent=value=>state.rich=value;
 if(binding==='setQuickRichContent')return setQuickRichContent;
 return loadUIHandler(path,binding,{setQuickRichContent,quickRichContentEpoch:state.epoch,quickRichContentDraft:state.epoch.current});
}

function exercise(send=async()=>{}) {
 const original={...rich.emptyRichContent(),attachments:[{type:'file',file_id:'file_private_fixture',name:'recipient-a.txt'}]};
 const state={rich:original,requests:[],errors:[],sending:[],epoch:{current:0},inFlight:{current:false}};
 const setters=Object.fromEntries(['To','TemplateId','Data','Priority','ScheduledAt','ScheduleEnabled','DigestRuleId','WebhookTarget','FreeformBody','FreeformTitle','MetaPreviewOpen','Media'].map(name=>['setQuick'+name,()=>{}]));
 const template={id:'template-id',name:'local-template',channel:'email'};
 state.handler=(to='recipient-a',extra={})=>loadUIHandler('components/AppNotifications.tsx','handleQuickSend',{
  ...setters,quickSendInFlight:state.inFlight,apiKey:'dashboard:owned-app',isFreeformWhatsApp:false,isTwilioSelection:()=>false,isMetaSelection:()=>false,
  quickTemplateId:template.id,templates:[template],quickSelectedTemplate:template,quickSelectedTemplateIsLinked:false,quickTo:to,WEBHOOK_LIKE_CHANNELS:[],
  quickWebhookTarget:'',quickScheduleEnabled:false,quickScheduledAt:'',quickDigestRuleId:'',quickPriority:'normal',quickData:{customer_name:'Local'},quickMedia:null,
  checkVerificationAndBlock:()=>false,digestRules:[],quickRichContent:state.rich,quickRichContentEpoch:state.epoch,
  isRichContentEmpty:rich.isRichContentEmpty,richContentToPayload:rich.richContentToPayload,emptyRichContent:rich.emptyRichContent,
  setQuickSending:value=>state.sending.push(value),setQuickRichContent:value=>state.rich=value,
  quickSendAPI:{send:async(key,payload)=>{state.requests.push({key,payload:plain(payload)});return send();}},
  buildOptimisticNotification:value=>value,prependOptimisticNotifications(){},
  expireApiQueryCache(){},refresh(){},
  quickHistoryScope:{active:true,stop:null},startHistoryRevalidation:()=>()=>{},
  getApiQueryCacheRevision:()=>0,notificationsCacheKey:'notifs-owned-app-1-{}',
  toast:{success(){},error:message=>state.errors.push(message)},extractErrorMessage:error=>error.message,
  ...extra,
 });
 return state;
}

test('successful quick send retains the intended outgoing attachment and clears the next draft',async()=>{
 const state=exercise();await state.handler()();
 assert.equal(state.requests.length,1);assert.equal(state.requests[0].payload.attachments[0].file_id,'file_private_fixture');
 assert.deepEqual(state.errors,[]);assert.deepEqual(state.sending,[true,false]);
 assert.equal(rich.isRichContentEmpty(state.rich),true,'successful send must reset recipient-specific rich content with the other fields');
});

test('the next recipient does not inherit the previous successful sends attachment',async()=>{
 const state=exercise();await state.handler('recipient-a')();await state.handler('recipient-b')();
 assert.equal(state.requests.length,2);assert.equal(state.requests[1].payload.to,'recipient-b');
 assert.equal(state.requests[1].payload.attachments,undefined,'a deliberate new send starts without the preceding recipients file');
});

test('failed send retains the complete attachment draft for correction or retry',async()=>{
 const state=exercise(async()=>{throw new Error('controlled local failure');});const before=plain(state.rich);
 await state.handler()();assert.deepEqual(plain(state.rich),before);assert.deepEqual(state.errors,['controlled local failure']);assert.deepEqual(state.sending,[true,false]);
});

test('incomplete recipient or template validation preserves the rich content draft',async()=>{
 const state=exercise();const before=plain(state.rich);
 await state.handler('',{quickTemplateId:''})();assert.equal(state.requests.length,0);assert.deepEqual(plain(state.rich),before);
});

test('an upload completing after successful send cannot restore the previous drafts attachment',async()=>{
 const state=exercise();state.rich={...rich.emptyRichContent(),attachments:[{type:'file'}]};
 const tree=rich.default({value:state.rich,onChange:quickEditorChange(state),apiKey:'dashboard:owned-app'});let row;
 const visit=node=>{if(!node||typeof node!=='object')return;if(Array.isArray(node)){node.forEach(visit);return;}if(node.type?.name==='AttachmentRow')row=node;visit(node.props?.children);};visit(tree);assert.ok(row);
 let release;const pending=new Promise(resolve=>release=resolve);
 const upload=loadUIHandler('components/notifications/RichContentEditor.tsx','handleFilePicked',{
  apiKey:'dashboard:owned-app',setError(){},setUploading(){},setProgress(){},setSource(){},
  filesAPI:{upload:()=>pending},attachment:row.props.attachment,onChange:row.props.onChange,
 });
 const uploading=upload({name:'private-recipient-a.txt'});
 await state.handler()();assert.equal(rich.isRichContentEmpty(state.rich),true);
 release({file_id:'file_late_recipient_a',name:'private-recipient-a.txt',mime_type:'text/plain',size:10});await uploading;
 assert.equal(rich.isRichContentEmpty(state.rich),true,'the completed drafts asynchronous callback must not repopulate a new recipient draft');
});

test('freshly rendered rich editor accepts edits after a successful reset',async()=>{
 const state=exercise();await state.handler()();
 const next={...rich.emptyRichContent(),attachments:[{type:'file',file_id:'file_recipient_b'}]};
 quickEditorChange(state)(next);assert.deepEqual(plain(state.rich),plain(next));
});

test('Quick Send ignores overlapping submit events until the active request completes',async()=>{
 let release;const pending=new Promise(resolve=>release=resolve);
 const state=exercise(()=>pending);
 const first=state.handler()();const second=state.handler()();
 try{assert.equal(state.requests.length,1,'overlapping events must not enqueue duplicate delivery');assert.deepEqual(state.sending,[true]);}
 finally{release({});await Promise.all([first,second]);}
 assert.deepEqual(state.sending,[true,false]);
 await state.handler('recipient-b')();assert.equal(state.requests.length,2,'a deliberate subsequent send remains available');
});

test('Quick Send releases a failed request for a deliberate retry and keeps the draft',async()=>{
 let reject;const pending=new Promise((_resolve,rejectRequest)=>reject=rejectRequest);
 let calls=0;const state=exercise(()=>++calls===1?pending:Promise.resolve({}));
 const original=plain(state.rich);const first=state.handler()();const second=state.handler()();
 try{assert.equal(state.requests.length,1);}
 finally{reject(new Error('controlled failure'));await Promise.all([first,second]);}
 assert.deepEqual(plain(state.rich),original);assert.deepEqual(state.sending,[true,false]);
 await state.handler()();assert.equal(state.requests.length,2);assert.deepEqual(state.sending,[true,false,true,false]);
});

test('webhook request follows the shown target and never sends a vanished override', async () => {
 const template = {id:'template-id',name:'catalogue',channel:'webhook',webhook_target:'Juniper Dispatch'};
 const state = exercise();
 const submit = (quickWebhookTarget, unavailableOverride = false) => state.handler('', {
   templates:[template], quickSelectedTemplate:template, WEBHOOK_LIKE_CHANNELS:['webhook'],
   quickWebhookTarget, unavailableOverride,
 })();
 await submit('Juniper Dispatch');
 await submit('Cedar Events');
 await submit('Cedar Events', true);
 assert.deepEqual(state.requests.map(r=>r.payload.webhook_target), ['Juniper Dispatch','Cedar Events']);
 assert.deepEqual(state.errors, ['Select a webhook endpoint before sending.']);
});
