import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import test from 'node:test';
import {loadUI, loadUIHandler, React, renderToStaticMarkup} from './ui-render-helper.mjs';
const require=createRequire(new URL('../ui/package.json',import.meta.url));
const {JSDOM}=require('jsdom');
const purifier=require('dompurify')(new JSDOM('').window);
const overrides={dompurify:purifier};
const attack='<p>Hello <span contenteditable="true" data-frn-var="customer_name" class="frn-editable">Ada</span></p><img src="data:image/png;base64,broken" onerror="document.body.dataset.probe=\'executed\'"><script>document.body.dataset.probe="executed"</script><a href="javascript:alert(1)">unsafe link</a>';

function panel(channel,html=attack,audience){
 const Component=loadUI('components/templates/EditablePreviewPanel.tsx',overrides,{localStorage:{getItem:()=>null}}).default;
 return new JSDOM(renderToStaticMarkup(React.createElement(Component,{
  slidePreview:{templateId:'owned-template',templateName:'Local review',channel},audience,
  templates:[{id:'owned-template',name:'Local review',channel,variables:['customer_name'],body:'Hello {{.customer_name}}'}],
  activePreviews:{'owned-template':{data:'{"customer_name":"Ada"}',rendered:html,loading:false}},savingDefaults:{},
  onClose(){},onRenderPreview(){},onSaveDefaults(){},onResetDefaults(){},onVariableEdit(){},
 }))).window.document;
}
for(const channel of ['sms','whatsapp'])test(`${channel} preview removes executable markup while keeping formatting and editable variables`,()=>{
 const doc=panel(channel);
 assert.equal(doc.querySelector('[onerror]'),null);
 assert.equal(doc.querySelector('script'),null);
 assert.equal(doc.querySelector('a')?.getAttribute('href'),null);
 assert.equal(doc.querySelector('[data-frn-var="customer_name"]')?.textContent,'Ada');
 assert.equal(doc.querySelector('[data-frn-var="customer_name"]')?.getAttribute('contenteditable'),'true');
 assert.ok(doc.querySelector('p span'),'formatted paragraphs and spans remain');
});
test('email preview removes template scripts and event handlers before adding its own editing bridge',async()=>{
 const doc=panel('email'); const frame=doc.querySelector('iframe');
 assert.equal(frame.getAttribute('sandbox'),'allow-scripts');
 const preview=new JSDOM(frame.getAttribute('srcdoc'),{runScripts:'dangerously'});
 await new Promise(resolve=>preview.window.addEventListener('load',resolve,{once:true}));
 assert.equal(preview.window.document.body.dataset.probe,undefined);
 assert.equal(preview.window.document.querySelector('[onerror]'),null);
 const messages=[];preview.window.addEventListener('message',event=>messages.push(event.data));
 const variable=preview.window.document.querySelector('[data-frn-var]');
 variable.textContent='Grace';variable.dispatchEvent(new preview.window.Event('input',{bubbles:true}));
 await new Promise(resolve=>preview.window.setTimeout(resolve,0));
 assert.deepEqual(JSON.parse(JSON.stringify(messages)),[{type:'frn-var-edit',variable:'customer_name',value:'Grace'}]);
 preview.window.close();
});
test('email document retains layout tables, inline formatting, media rules and literal source values',()=>{
 const source='<!doctype html><html><head><style>@media(max-width:600px){.invoice{width:100%}}</style></head><body><table class="invoice" style="color: rgb(8, 42, 80)"><tr><td><strong>{{.customer_name}}</strong></td></tr></table></body></html>';
 const doc=panel('email',source);const frame=new JSDOM(doc.querySelector('iframe').getAttribute('srcdoc')).window.document;
 assert.equal(frame.querySelector('td strong').textContent,'{{.customer_name}}');
 assert.equal(frame.querySelector('table').style.color,'rgb(8, 42, 80)');
 assert.match(frame.querySelector('style').textContent,/@media\(max-width:600px\)/);
});
test('preview variable bridge rejects unrelated senders, undeclared variables and non-string values',()=>{
 const {readPreviewVariableEdit}=loadUI('lib/templatePreviewSecurity.ts',overrides);
 const source={},event={source,data:{type:'frn-var-edit',variable:'customer_name',value:'Ada'}};
 assert.deepEqual(JSON.parse(JSON.stringify(readPreviewVariableEdit(event,source,['customer_name']))),{variable:'customer_name',value:'Ada'});
 for(const changed of [{source:{}},{source:null},{data:{...event.data,variable:'unknown'}},{data:{...event.data,value:{html:'unsafe'}}},{data:{...event.data,type:'other'}}])assert.equal(readPreviewVariableEdit({...event,...changed},source,['customer_name']),null);
});

test('recipient summary renders as text only on send previews with touch sized toolbar actions',()=>{
 const doc=panel('in_app','Workshop confirmation','Maya Bennett <maya@example.com>');
 assert.equal(doc.querySelector('[aria-label="Preview audience"]')?.textContent,'Maya Bennett <maya@example.com>');
 assert.equal(panel('email').querySelector('[aria-label="Preview audience"]'),null);
 const toolbar=Array.from(doc.querySelectorAll('button')).filter(b=>/Re-render|Variables|Save Defaults|Reset/.test(b.textContent));
 assert.ok(toolbar.length>=3);
 for(const b of toolbar){
  assert.match(b.className,/min-h-11/);
  assert.doesNotMatch(b.className,/sm:(min-)?h-7/);
 }
});
test('preview audience follows the active mode without exposing endpoint URLs',()=>{
 const describe=(overrides)=>loadUIHandler('components/AppNotifications.tsx','describePreviewAudience',{
  previewSource:'quick',users:[{user_id:'maya',full_name:'Maya Bennett',email:'maya@example.com'}],quickTo:'maya',quickToManual:false,
  isQuickWebhookLike:false,unavailableOverride:false,quickWebhookTarget:'',quickSelectedTemplate:null,selectedUsers:['ravi','maya'],selectedTargets:[],
  formData:{channel:'in_app'},WEBHOOK_LIKE_CHANNELS:['webhook'],formSelectedTemplate:null,broadcastAudience:'subscribers of topic “workshop”',
  ...overrides,
 })();
 assert.equal(describe({}),'To: Maya Bennett\nmaya@example.com');
 assert.match(describe({quickTo:''}),/no recipient/i);
 assert.match(describe({quickToManual:true,quickTo:'ravi@example.com'}),/ravi@example.com/);
 assert.match(describe({previewSource:'advanced'}),/2 subscribers/);
 assert.match(describe({previewSource:'advanced',selectedUsers:['ravi']}),/ravi/);
 assert.match(describe({previewSource:'broadcast'}),/topic.*workshop/);
 const target='https://hooks.example.com/private';
 assert.equal(describe({isQuickWebhookLike:true,quickWebhookTarget:target,unavailableOverride:true}),'No webhook endpoint selected');
 for(const data of [{isQuickWebhookLike:true,quickWebhookTarget:target},{previewSource:'advanced',formData:{channel:'webhook'},selectedTargets:[target]}]){
  const text=describe(data);assert.match(text,/webhook/i);assert.doesNotMatch(text,/private|maya|ravi/i);
 }
});
