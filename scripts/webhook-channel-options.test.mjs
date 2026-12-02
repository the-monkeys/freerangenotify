import assert from 'node:assert/strict';import test from 'node:test';import{createRequire}from'node:module';import{loadUI,React,renderToStaticMarkup,MemoryRouter}from'./ui-render-helper.mjs';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
function options(legacyChannels=[]){const {DeliveryChannelOptions}=loadUI('components/notifications/DeliveryChannelOptions.tsx',{'../ui/select':{SelectItem:({value,disabled,children})=>React.createElement('option',{value,disabled},children)}});return new JSDOM(renderToStaticMarkup(React.createElement('select',{},React.createElement(DeliveryChannelOptions,{legacyChannels})))).window.document;}
test('new delivery choices use Webhook rather than competing chat-platform channels',()=>{
 const doc=options(),values=[...doc.querySelectorAll('option')].map(o=>o.value);assert.ok(values.includes('webhook'));for(const channel of ['discord','slack','teams'])assert.ok(!values.includes(channel));for(const channel of ['email','sms','in_app','sse'])assert.ok(values.includes(channel));assert.equal(doc.querySelector('option[value="whatsapp"]').disabled,true);
});
test('historical platform and push templates retain their exact supported channel values',()=>{
 const doc=options(['discord','slack','teams','push','discord']);for(const channel of ['discord','slack','teams','push']){const rows=doc.querySelectorAll(`option[value="${channel}"]`);assert.equal(rows.length,1);assert.match(rows[0].textContent,/existing/i);}
});
test('unrecognized stored channel text does not become a new actionable option',()=>{const doc=options(['<script>','unknown']);assert.ok(![...doc.querySelectorAll('option')].some(o=>o.value.includes('script')||o.value==='unknown'));});
test('webhook guidance links to the current application Providers page without credentials',()=>{
 const {WebhookProviderGuidance}=loadUI('components/notifications/WebhookProviderGuidance.tsx',{}, {URLSearchParams});const doc=new JSDOM(renderToStaticMarkup(React.createElement(MemoryRouter,{},React.createElement(WebhookProviderGuidance,{appId:'owned-app',empty:true})))).window.document;
 assert.equal(doc.querySelector('a').getAttribute('href'),'/apps/owned-app?tab=providers');assert.match(doc.body.textContent,/No webhook providers/);assert.doesNotMatch(doc.querySelector('a').href,/dashboard:|api_key|token/);
});
test('loading and failed provider discovery do not claim an empty configuration',()=>{
 const {WebhookProviderGuidance}=loadUI('components/notifications/WebhookProviderGuidance.tsx',{}, {URLSearchParams});for(const props of [{loading:true},{error:'unavailable'}]){const doc=new JSDOM(renderToStaticMarkup(React.createElement(MemoryRouter,{},React.createElement(WebhookProviderGuidance,{...props,appId:'owned-app',empty:true})))).window.document;assert.doesNotMatch(doc.body.textContent,/No webhook providers/);assert.ok(doc.querySelector('[role="status"], [role="alert"]'));}
});

test('provider management preserves the selected app environment without forwarding unrelated query data',()=>{
 const {WebhookProviderGuidance}=loadUI('components/notifications/WebhookProviderGuidance.tsx',{}, {URLSearchParams});
 const doc=new JSDOM(renderToStaticMarkup(React.createElement(MemoryRouter,{initialEntries:['/apps/owned-app?tab=notifications&environment=development-id&nav=applications&token=local-test']},React.createElement(WebhookProviderGuidance,{appId:'owned-app'})))).window.document;
 assert.equal(doc.querySelector('a').getAttribute('href'),'/apps/owned-app?tab=providers&environment=development-id');
});
test('an environment from another application is not reused in provider guidance',()=>{
 const {WebhookProviderGuidance}=loadUI('components/notifications/WebhookProviderGuidance.tsx',{}, {URLSearchParams});
 const doc=new JSDOM(renderToStaticMarkup(React.createElement(MemoryRouter,{initialEntries:['/apps/other-app?tab=notifications&environment=other-environment']},React.createElement(WebhookProviderGuidance,{appId:'owned-app'})))).window.document;
 assert.equal(doc.querySelector('a').getAttribute('href'),'/apps/owned-app?tab=providers');
});
