import {readFileSync} from 'node:fs';
import assert from 'node:assert/strict';import test from 'node:test';
import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';import {createRequire} from 'node:module';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
const doc=html=>new JSDOM(html).window.document;
const noVendor=document=>{assert.doesNotMatch(document.body.textContent,/msg\s*91/i);for(const a of document.querySelectorAll('a'))assert.doesNotMatch(a.href,/msg91/i);};
const binding={purpose:'sms',template_id:'registered-a',frn_template_id:'',body:'Hello ##NAME##',variables:[{name:'NAME',source:'name'}]};
test('SMS template settings describe SMS and OTP without vendor branding or vendor-console links',()=>{
 const Fields=loadUI('components/whatsapp/MSG91Fields.tsx').default;
 const document=doc(renderToStaticMarkup(React.createElement(Fields,{value:{templates:[binding],limits:{currency:'INR'}},disabled:false,onChange(){}})));
 noVendor(document);assert.match(document.body.textContent,/SMS/);assert.match(document.body.textContent,/OTP/);assert.ok(document.querySelector('input[value="registered-a"]'));
});
for(const retired of [false,true])test(`SMS connection uses neutral language and masks credentials (${retired?'retired':'current'})`,()=>{
 const view={provider:retired?'twilio':'msg91',retired,credential_source:'byoc',readiness:'not_checked',revision:1,writes_enabled:true,secret_configured:{authkey:true},facts:{provider:'msg91',endpoint:'https://control.msg91.com/app/',delivery_verified:'false'}};
 let supplied=false;const hooks={...React,useState(initial){if(initial===null&&!supplied){supplied=true;return[view,()=>{}];}return React.useState(initial);}};
 const Connection=loadUI('components/whatsapp/ChannelConnections.tsx',{react:hooks,'../../services/api':{channelConnectionsAPI:{},environmentsAPI:{}}}).Connection;
 const document=doc(renderToStaticMarkup(React.createElement(Connection,{appId:'owned-app',channel:'sms',environmentId:'default',onChanged:async()=>{}})));
 noVendor(document);assert.ok([...document.querySelectorAll('option')].some(o=>o.value==='msg91'),'internal API provider value remains compatible');
 const key=[...document.querySelectorAll('label')].find(l=>l.textContent==='SMS API key');assert.equal(key?.control?.type,'password');assert.equal(key.control.value,'');
});
test('SMS onboarding keeps setup and notification links without exposing its internal delivery vendor',()=>{
 const hooks={...React,useState:initial=>React.useState(initial==='email'?'sms':initial)};
 const Wizard=loadUI('components/SetupWizard.tsx',{'../services/api':{},react:hooks,'react-router-dom':{Link:({to,children,...props})=>React.createElement('a',{...props,href:to},children)}}).SetupWizard;
 const document=doc(renderToStaticMarkup(React.createElement(Wizard,{appId:'owned-app',apiKey:'dashboard:owned-app',onComplete(){}})));noVendor(document);
 assert.ok(document.querySelector('a[href="/apps/owned-app?tab=settings"]'));assert.ok(document.querySelector('a[href="/apps/owned-app?tab=notifications"]'));
});
test('customer-facing transport errors hide vendor names and console URLs without mutating the API error',()=>{
 const {extractErrorMessage}=loadUI('lib/utils.ts');const error={response:{data:{error:{code:'sms_auth_failed',message:'MSG91 authentication failed — check https://control.msg91.com/app/'}}}},before=JSON.stringify(error);
 const text=extractErrorMessage(error);assert.doesNotMatch(text,/msg\s*91|—/i);assert.match(text,/authentication failed/);assert.equal(JSON.stringify(error),before);
});
test('SMS configuration validation retains actionable neutral errors',()=>{
 const {msg91ConfigFromDraft}=loadUI('lib/msg91Connection.ts');assert.throws(()=>msg91ConfigFromDraft({templates:[],limits:{}}),error=>!/msg\s*91/i.test(error.message)&&/SMS.*OTP/i.test(error.message));
});
test('operator-managed SMS rate URLs do not appear in disabled customer configuration fields',()=>{
 const Fields=loadUI('components/whatsapp/MSG91Fields.tsx').default;
 const document=doc(renderToStaticMarkup(React.createElement(Fields,{value:{templates:[],limits:{currency:'INR',rate_reference:'https://control.msg91.com/app/'}},disabled:true,onChange(){}})));
 for(const input of document.querySelectorAll('input'))assert.doesNotMatch(input.value,/msg91/i);
 assert.equal(document.querySelector('input[type="url"]').placeholder,'Managed by FreeRange');
});

for(const file of ['channels.md','otp.md'])test('public '+file+' uses neutral SMS and OTP wording',()=>{const text=readFileSync(new URL('../ui/src/docs/'+file,import.meta.url),'utf8');assert.ok(!/msg\s*91|twilio|—/i.test(text),'Published copy must use neutral service wording');assert.match(text,/SMS/);assert.match(text,/OTP/);});
test('legacy template display text does not advertise the retired transport vendor',()=>{const ts=createRequire(new URL('../ui/package.json',import.meta.url))('typescript'),text=readFileSync(new URL('../ui/src/pages/whatsapp/WhatsAppRichTemplates.tsx',import.meta.url),'utf8'),source=ts.createSourceFile('legacy.tsx',text,ts.ScriptTarget.Latest,true,ts.ScriptKind.TSX),copy=[];function visit(node){if(ts.isJsxText(node))copy.push(node.text);ts.forEachChild(node,visit);}visit(source);assert.ok(!/msg\s*91|twilio/i.test(copy.join(' ')),'Visible legacy labels must be neutral');});
