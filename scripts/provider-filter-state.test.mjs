import assert from 'node:assert/strict';import test from 'node:test';import{createRequire}from'node:module';
import{loadUI,React,renderToStaticMarkup}from'./ui-render-helper.mjs';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
const provider={provider_id:'owned-provider',name:'Owned local destination',kind:'generic',channel:'webhook',webhook_url:'http://127.0.0.1:18080',active:true};
function render(rows,filter,error=null,canManage=true){
 const hooks={...React,useState:initial=>React.useState(initial==='all'?filter:initial)};
 const Component=loadUI('components/apps/AppProviders.tsx',{react:hooks,'../../hooks/use-app-providers':{useAppProviders:()=>({providers:rows,loading:false,error,refetch(){}})},'../../services/api':{providersAPI:{}}}).default;
 return new JSDOM(renderToStaticMarkup(React.createElement(Component,{appId:'owned-app',canManage}))).window.document;
}
test('a filtered empty list distinguishes no matches from no saved providers',()=>{
 const document=render([provider],'discord');assert.ok([...document.querySelectorAll('h3')].some(h=>h.textContent==='No matching providers'));
 assert.ok([...document.querySelectorAll('button')].some(b=>b.textContent==='Clear filter'));assert.doesNotMatch(document.body.textContent,/No providers yet/);
});
test('a failed provider load gives a retry action without claiming an empty application',()=>{
 const document=render(null,'all','controlled unavailable');assert.match(document.querySelector('[role="alert"]')?.textContent||'',/could not load providers/i);
 assert.ok([...document.querySelectorAll('button')].some(b=>b.textContent==='Retry'));assert.doesNotMatch(document.body.textContent,/No providers yet/);
});
test('provider filters expose the selected filter to assistive technology',()=>{
 const document=render([provider],'discord');const selected=[...document.querySelectorAll('button')].filter(b=>b.getAttribute('aria-pressed')==='true');assert.equal(selected.length,1);assert.equal(selected[0].textContent,'Discord');
});
test('an application with zero providers retains registration guidance',()=>{
 const document=render([],'all');assert.match(document.body.textContent,/No providers yet/);assert.ok([...document.querySelectorAll('button')].some(b=>b.textContent==='Register Provider'));
});

test('read-only members can see providers without being offered registration or enabled mutation controls',()=>{
 const document=render([provider],'all',null,false);
 assert.match(document.body.textContent,/Owned local destination/);
 assert.ok(![...document.querySelectorAll('button')].some(button=>button.textContent==='Register Provider'));
 for (const label of ['Send provider test','Rotate signing key','Remove provider']) {
  const control=document.querySelector(`button[aria-label="${label}"]`);
  assert.ok(!control || control.disabled,`${label} must not be available to a read-only member`);
 }
});

test('a manager cannot remove a provider when the API disallows removal',()=>{
 const document=render([{...provider,allowed_actions:{remove:false}}],'all');
 assert.equal(document.querySelector('button[aria-label="Remove provider"]')?.disabled,true);
});
