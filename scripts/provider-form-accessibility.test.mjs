import assert from 'node:assert/strict';
import test from 'node:test';
import {createRequire} from 'node:module';
import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';
const require=createRequire(new URL('../ui/package.json',import.meta.url));
const {JSDOM}=require('jsdom');
const forms=loadUI('components/apps/providers/ProviderForms.tsx');
for(const [form,labels] of [
 ['Discord',['Provider Name','Discord Webhook URL','Signature Version']],
 ['Slack',['Provider Name','Slack Incoming Webhook URL','Signature Version']],
 ['Teams',['Provider Name','Microsoft Teams Webhook URL','Signature Version']],
 ['Generic',['Provider Name','Webhook URL','Custom Headers (JSON, optional)','Signature Version']],
 ['Custom',['Provider Name','Channel','Webhook URL','Custom Headers (JSON, optional)','Signature Version']],
])test(`${form} provider fields have programmatically associated visible labels`,()=>{
 const doc=new JSDOM(renderToStaticMarkup(React.createElement(forms['ProviderForm'+form],{kind:form.toLowerCase(),loading:false,onSubmit:async()=>{}}))).window.document;
 for(const text of labels){const label=[...doc.querySelectorAll('label')].find(el=>el.textContent===text);assert.ok(label,`visible label ${text}`);assert.ok(label.control,`${form}: ${text} has no associated control`);}
});
