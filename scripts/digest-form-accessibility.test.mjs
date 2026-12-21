import assert from'node:assert/strict';import test from'node:test';import{createRequire}from'node:module';import{loadUI,React,renderToStaticMarkup}from'./ui-render-helper.mjs';const{JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
function render(submitted=false){let state=0;const hooks={...React,useState:initial=>{const index=state++;return React.useState(index===3 || (submitted && index===16)?true:initial)}};const pass=({children})=>children,select={Select:pass,SelectContent:pass,SelectValue:()=>null,SelectTrigger:({children,...p})=>React.createElement('button',{role:'combobox',...p},children),SelectItem:({children,...p})=>React.createElement('option',p,children)};const Page=loadUI('pages/digest/DigestRulesList.tsx',{react:hooks,'../../contexts/AuthContext':{useAuth:()=>({user:{user_id:'owner'}})},'../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>({data:{data:[],total:0},loading:false,refetch(){}})},'../../components/ui/select':select},{localStorage:{getItem:()=>null}}).default;return new JSDOM(renderToStaticMarkup(React.createElement(Page,{apiKey:'dashboard:owned-local-app',embedded:true,canWrite:true}))).window.document;}
for(const text of ['Name','Digest Key','Window','Channel','Template','Max Batch Size'])test('digest '+text+' has a programmatically associated visible label',()=>{const doc=render(),label=[...doc.querySelectorAll('label')].find(l=>l.textContent.replace('*','').trim()===text);assert.ok(label);assert.ok(label.control,'Label must resolve to its actual form control');});
test('no-template guidance cannot be selected as a fabricated custom template ID',()=>{const doc=render(),option=[...doc.querySelectorAll('option')].find(o=>o.textContent==='No templates for this channel');assert.ok(option);assert.equal(option.disabled,true);assert.notEqual(option.value,'custom');});

function channelChange(value){let index=0;const updates=[];const hooks={...React,useId:()=> 'digest-form',useEffect(){},useMemo:fn=>fn(),useState:initial=>{const i=index++;return[i===10?'email-template':initial,v=>updates.push({index:i,value:v})]}};const Page=loadUI('pages/digest/DigestRulesList.tsx',{react:hooks,'../../contexts/AuthContext':{useAuth:()=>({user:{user_id:'owner'}})},'../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>({data:{data:[],total:0},loading:false,refetch(){}})}},{localStorage:{getItem:()=>null}}).default;let handler;function visit(n){if(!n||typeof n!=='object')return;if(Array.isArray(n)){n.forEach(visit);return;}if(n.props?.value==='email'&&typeof n.props?.onValueChange==='function')handler=n.props.onValueChange;visit(n.props?.children);}visit(Page({apiKey:'dashboard:owned-local-app',embedded:true,canWrite:true}));assert.ok(handler,'actual Channel selector handler');handler(value);return updates;}
test('changing digest channel clears the incompatible previous template selection',()=>{const updates=channelChange('push');assert.ok(updates.some(u=>u.index===9&&u.value==='push'));assert.ok(updates.some(u=>u.index===10&&u.value===''),'old template must be cleared');});
test('reselecting the same digest channel preserves the chosen template',()=>{const updates=channelChange('email');assert.ok(!updates.some(u=>u.index===10));});

test('digest channel and template selectors wrap long names',()=>{
 const controls=render().querySelectorAll('[role=combobox]');
 assert.equal(controls.length,2);
 for(const control of controls) {
  assert.match(control.className,/h-auto/);
  assert.match(control.className,/whitespace-normal/);
 }
});

test('digest required errors are linked to each missing field only after submission', () => {
  const clean = render();
  assert.equal(clean.querySelectorAll('[aria-invalid=true]').length, 0);
  const submitted = render(true);
  const fields = submitted.querySelectorAll('[aria-required=true]');
  assert.equal(fields.length, 3);
  for (const field of fields) {
    assert.equal(field.getAttribute('aria-invalid'), 'true');
    const reference = field.getAttribute('aria-describedby');
    assert.ok(reference && submitted.getElementById(reference)?.textContent.trim());
  }
});
