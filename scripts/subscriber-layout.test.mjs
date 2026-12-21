import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import test from 'node:test';
import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';

const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
const subscriber={app_id:'cedar',user_id:'tegan',email:'tegan.holt+deliveries@example.com',
  full_name:'Tegan Holt',phone:'+12025550111',language:'en',
  preferences:{quiet_hours:{enabled:true,start:'22:00',end:'06:00'}}};
function render(canWrite,form=false){
  let slot=0;
  const Page=loadUI('components/AppUsers.tsx',{
    react:{...React,useState(initial){return React.useState(slot++===0?form:initial)}},
    '../services/api':{},
    '../hooks/use-api-query':{useApiQuery:()=>({data:{users:[subscriber,
      {...subscriber,user_id:'sam',app_id:'willow',full_name:'Sam Rivera'}],total_count:2}})},
  }).default;
  return new JSDOM(renderToStaticMarkup(React.createElement(Page,{canWrite,appId:'cedar',apiKey:'dashboard:cedar'}))).window.document;
}

test('subscriber details and owned actions fit mobile rows without losing linked read-only restrictions',()=>{
  const doc=render(true);
  assert.equal(doc.querySelector('input[type=search]').getAttribute('aria-label'),'Search subscribers by email, name, ID or phone');
  const rows=doc.querySelectorAll('tbody tr');
  assert.equal(rows.length,2);
  assert.match(rows[0].textContent,/22:00.*06:00/);
  assert.match(rows[0].textContent,/Tegan Holt/);
  assert.match(rows[0].className,/max-md:grid/);
  const buttons=rows[0].querySelectorAll('button');
  assert.equal(buttons.length,2);
  for (const button of buttons) assert.match(button.className,/size-11/);
  assert.match(rows[1].textContent,/read-only/);
  assert.equal(rows[1].querySelectorAll('button').length,0);
  assert.equal(render(false).querySelectorAll('tbody button').length,0);
});

test('subscriber language, timezone and phone controls use the width available to them',()=>{
  const doc=render(true,true);
  for (const id of ['language','timezone']) {
    const control=doc.getElementById(id);
    assert.match(control.className,/w-full/);
    assert.match(control.className,/min-h-11/);
  }
  const phone=doc.getElementById('phone');
  assert.match(phone.parentElement.className,/flex-wrap/);
  assert.match(phone.className,/min-h-11/);
});
