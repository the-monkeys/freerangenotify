import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import test from 'node:test';
import {loadUI, React, renderToStaticMarkup} from './ui-render-helper.mjs';

const require=createRequire(new URL('../ui/package.json',import.meta.url));
const jsx=require('react/jsx-runtime');
const {JSDOM}=require('jsdom');

test('starting another subscriber draft remounts the phone editor and keeps it stable on re-render',()=>{
  const users=['tegan','casey'].map(user_id=>({app_id:'cedar',user_id,email:user_id+'@example.com'}));
  let edited, slot, phoneKey;
  function PhoneInput(){return null}
  const Page=loadUI('components/AppUsers.tsx',{
    react:{...React,useState(initial){
      const index=slot++;
      return React.useState(index===0 ? true : index===1 ? edited : initial);
    }},
    'react/jsx-runtime':{...jsx,jsx(type,props,key){
      const element=jsx.jsx(type,props,key);
      if(type===PhoneInput) phoneKey=element.key;
      return element;
    }},
    './PhoneInput':{PhoneInput},
    '../services/api':{},
    '../hooks/use-api-query':{useApiQuery:()=>({data:{users,total_count:users.length}})},
  }).default;
  function draft(id){
    edited=id;
    slot=0;
    phoneKey=undefined;
    const html=renderToStaticMarkup(React.createElement(Page,{appId:'cedar',apiKey:'dashboard:cedar'}));
    const doc=new JSDOM(html).window.document;
    assert.notEqual(phoneKey,undefined);
    return {key:phoneKey,editDisabled:Array.from(doc.querySelectorAll('button[aria-label^="Edit subscriber"]'),b=>b.disabled)};
  }
  const add=draft(null),first=draft('tegan'),second=draft('casey');
  assert.notEqual(add.key,first.key);
  assert.notEqual(first.key,second.key);
  assert.equal(first.key,draft('tegan').key);
  assert.deepEqual(first.editDisabled,[true,false]);
  assert.deepEqual(add.editDisabled,[false,false]);
});
