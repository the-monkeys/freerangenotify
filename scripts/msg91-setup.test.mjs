import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,loadUIHandler,React,renderToStaticMarkup} from './ui-render-helper.mjs';
import {createRequire} from 'node:module';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');

const limits={messages_per_minute:2,units_per_minute:4,daily_units:100,daily_spend_minor:1000,cost_minor_per_unit:10,currency:'INR',max_segments:2,rate_reference:'https://example.test/local-rate',rate_verified_at:'2026-12-01T00:00:00Z'};
const binding={purpose:'sms',frn_template_id:'frn-a',template_id:'flow-a',body:'Hello ##NAME##',variables:[{name:'NAME',source:'name'}]};
const draft=()=>({templates:[structuredClone(binding),{purpose:'otp',frn_template_id:'',template_id:'otp-a',body:'Code ##OTP##',variables:[]}],limits:{...limits}});
const plain=value=>JSON.parse(JSON.stringify(value));

function setup(overrides={}) {
 const state={requests:[],errors:[],view:{provider:'msg91',credential_source:'byoc',account_id:'generated-account',sender_id:'FRNAPP',revision:7,writes_enabled:true,secret_configured:{authkey:true}}};
 const globals={customerFacingMessage:loadUI('lib/utils.ts').customerFacingMessage,appId:'owned-app',channel:'sms',environmentId:'default',view:state.view,form:{provider:'msg91',credential_source:'byoc',account_id:'generated-account',sender_id:'FRNAPP',token:'new-customer-key',signing:''},msg91Draft:draft(),domestic:{},busy:false,saveInFlight:{current:false},
  msg91ConfigFromDraft:value=>loadUI('lib/msg91Connection.ts').msg91ConfigFromDraft(value),
  msg91DraftFromConfig:value=>loadUI('lib/msg91Connection.ts').msg91DraftFromConfig(value),
  setBusy(){},setError:value=>{if(value)state.errors.push(value)},setForm(){},setMSG91Draft(){},setDomestic(){},setView:value=>state.view=value,
  channelConnectionsAPI:{update:async(app,channel,env,patch)=>{state.requests.push(plain(patch));return state.view}},
  onChanged:async()=>{},toast:{success(){},error(){}},...overrides};
 state.save=loadUIHandler('components/whatsapp/ChannelConnections.tsx','save',globals);
 return state;
}

test('MSG91 setup uses authkey and saves separate Flow and OTP bindings',async()=>{
 const state=setup();await state.save();assert.equal(state.requests.length,1);
 const patch=state.requests[0];assert.equal(patch.secrets.authkey,'new-customer-key');assert.equal(patch.secrets.auth_token,undefined);
 assert.deepEqual(patch.msg91.templates,[{purpose:'sms',frn_template_id:'frn-a',template_id:'flow-a',body:'Hello ##NAME##',variables:{NAME:'name'}},{purpose:'otp',frn_template_id:'',template_id:'otp-a',body:'Code ##OTP##',variables:{}}]);
 assert.deepEqual(patch.msg91.limits,limits);
});
test('platform MSG91 setup never posts customer secrets or platform overrides',async()=>{
 const state=setup({view:{provider:'',revision:0,writes_enabled:true,secret_configured:{}},form:{provider:'msg91',credential_source:'system',account_id:'old-account',sender_id:'old-sender',token:'stale-key',signing:'stale-secret'}});
 await state.save();assert.equal(state.requests.length,1);const patch=state.requests[0];
 for(const key of ['account_id','sender_id','msg91'])assert.equal(Object.hasOwn(patch,key),false,key);
 assert.equal(Object.keys(patch.secrets||{}).length,0);
});
test('saved MSG91 authkey can be retained without returning or reposting it',async()=>{
 const state=setup({form:{provider:'msg91',credential_source:'byoc',account_id:'generated-account',sender_id:'FRNAPP',token:'',signing:''}});
 await state.save();assert.equal(state.requests.length,1);assert.equal(Object.keys(state.requests[0].secrets||{}).length,0);
 assert.ok(state.requests[0].msg91);
});
test('a retired Twilio secret cannot count as a configured MSG91 authkey',async()=>{
 const state=setup({view:{provider:'twilio',revision:3,writes_enabled:true,secret_configured:{auth_token:true}},form:{provider:'msg91',credential_source:'byoc',account_id:'',sender_id:'FRNAPP',token:'',signing:''}});
 await state.save();assert.equal(state.requests.length,0);assert.match(state.errors.join(' '),/API key/i);
});
test('duplicate case-sensitive variable names reject before a setup request',async()=>{
 const config=draft();config.templates[0].variables.push({name:'NAME',source:'another'});
 const state=setup({msg91Draft:config});await state.save();assert.equal(state.requests.length,0);assert.match(state.errors.join(' '),/duplicate|already/i);
});
test('read-only connection cannot submit setup writes',async()=>{
 const state=setup({view:{provider:'msg91',revision:2,writes_enabled:false,secret_configured:{authkey:true}}});
 await state.save();assert.equal(state.requests.length,0);
});
test('MSG91 draft reload preserves exact variable case and does not share saved objects',()=>{
 const model=loadUI('lib/msg91Connection.ts');
 const saved={templates:[{purpose:'sms',frn_template_id:'a',template_id:'flow-a',body:'##NAME## ##Name##',variables:{NAME:'name',Name:'nickname'}}],limits:{...limits}};
 const editing=model.msg91DraftFromConfig(saved);assert.deepEqual(plain(model.msg91ConfigFromDraft(editing)),saved);
 editing.templates[0].variables[0].source='changed';editing.limits.daily_units=1;
 assert.equal(saved.templates[0].variables.NAME,'name');assert.equal(saved.limits.daily_units,100);
});
test('MSG91 setup fields have unique labels, separate purposes and no Twilio controls',()=>{
 const Fields=loadUI('components/whatsapp/MSG91Fields.tsx').default;
 const html=renderToStaticMarkup(React.createElement(Fields,{value:draft(),onChange(){},disabled:false}));
 const document=new JSDOM(html).window.document;
 const ids=[...document.querySelectorAll('[id]')].map(node=>node.id);assert.equal(new Set(ids).size,ids.length);
 for(const label of document.querySelectorAll('label'))assert.ok(label.control,`Missing control for ${label.textContent}`);
 assert.match(html,/Add SMS template/);assert.match(html,/Add OTP template/);assert.doesNotMatch(html,/Twilio/);
 assert.ok(document.querySelector('input[value="flow-a"]'));assert.ok(document.querySelector('input[value="otp-a"]'));
 assert.ok([...document.querySelectorAll('textarea')].some(node=>node.value==='Code ##OTP##'));
 for(const button of document.querySelectorAll('button'))assert.equal(button.type,'button','setup actions must not submit unrelated application settings');
});
test('SMS connection presents MSG91 without an actionable retired provider or unrelated submit',()=>{
 let supplied=false;
 const react={...React,useState(initial){if(initial===null&&!supplied){supplied=true;return [{provider:'twilio',retired:true,readiness:'retired',revision:3,writes_enabled:true,credential_source:'byoc',account_id:'old-account',sender_id:'old-sender',secret_configured:{auth_token:true}},()=>{}]}return React.useState(initial)}};
 const Connection=loadUI('components/whatsapp/ChannelConnections.tsx',{'react':react,'../../services/api':{channelConnectionsAPI:{},environmentsAPI:{}}}).Connection;
 const document=new JSDOM(renderToStaticMarkup(React.createElement(Connection,{appId:'owned-app',channel:'sms',environmentId:'default',onChanged:async()=>{}}))).window.document;
 const options=[...document.querySelectorAll('option')].map(option=>option.value);
 assert.ok(options.includes('msg91'));assert.ok(!options.includes('twilio'));assert.ok(!options.includes('whatsapp'));
 assert.ok(![...document.querySelectorAll('a')].some(link=>link.href.includes('twilio.com')));
 const authkey=[...document.querySelectorAll('label')].find(label=>label.textContent==='SMS API key');assert.ok(authkey?.control);assert.equal(authkey.control.type,'password');
 for(const button of document.querySelectorAll('button'))assert.equal(button.type,'button');
});

test('switching platform MSG91 to a business account requires a fresh customer authkey',async()=>{
 const state=setup({view:{provider:'msg91',credential_source:'system',revision:0,writes_enabled:true,secret_configured:{authkey:true}},form:{provider:'msg91',credential_source:'byoc',account_id:'',sender_id:'FRNAPP',token:'',signing:''}});
 await state.save();assert.equal(state.requests.length,0);assert.match(state.errors.join(' '),/API key/i);
});
