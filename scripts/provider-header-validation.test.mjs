import assert from 'node:assert/strict';
import test from 'node:test';
import {createRequire} from 'node:module';
import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';
const require=createRequire(new URL('../ui/package.json',import.meta.url));const {JSDOM}=require('jsdom');
for(const name of ['Generic','Custom'])for(const headers of ['{invalid','[]','null','{"X-Local":3}','{"X-Local":"review"}',''])test(`${name} provider headers ${headers||'(empty)'} give actionable validation`,()=>{
 let index=0;const hooks={...React,useState:initial=>{const current=index++;const headerIndex=name==='Generic'?2:3;return [current===headerIndex?headers:initial,()=>{}];}};
 const Component=loadUI('components/apps/providers/ProviderForms.tsx',{react:hooks})['ProviderForm'+name];
 const doc=new JSDOM(renderToStaticMarkup(React.createElement(Component,{loading:false,onSubmit:async()=>{}}))).window.document;
 const invalid=!['','{"X-Local":"review"}'].includes(headers);const textarea=doc.querySelector('textarea');const submit=doc.querySelector('button[type="submit"]');
 assert.equal(textarea.getAttribute('aria-invalid')==='true',invalid);
 assert.equal(submit.disabled,invalid);
 if(invalid){const error=doc.querySelector('[role="alert"]');assert.ok(error?.textContent.includes('JSON object'),'explain the required headers shape');assert.equal(textarea.getAttribute('aria-describedby'),error.id);}
});
