import assert from 'node:assert/strict';
import test from 'node:test';
import {createRequire} from 'node:module';
import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
const docFor=element=>new JSDOM(renderToStaticMarkup(element)).window.document;
for(const [name,config,valid] of [
 ['zero window',{window:'0s'},false],['negative window',{window:'-1s'},false],['unsupported days',{window:'1d'},false],['malformed window',{window:'soon'},false],['negative cap',{max_batch:-1},false],['fractional cap',{max_batch:1.5},false],['whitespace key',{digest_key:'  '},false],['subnanosecond truncates to zero',{window:'0.1ns'},false],['overflow window',{window:'999999999999999999999h'},false],['valid fractional window',{window:'1.5s'},true],['combined window',{window:'1h30m'},true],['microseconds',{window:'2µs'},true],['unlimited',{max_batch:0},true],['capped',{max_batch:2},true],
])test(`Workflow Digest ${name} ${valid?'can save':'cannot save'}`,()=>{
 const Step=loadUI('components/workflows/WorkflowStepEditor.tsx',{'../../services/api':{}}).default;
 const doc=docFor(React.createElement(Step,{step:{name:'Digest',type:'digest',config:{digest_key:'project',window:'10s',max_batch:0,...config}},apiKey:'dashboard:owned',onSave(){},onCancel(){}}));
 const save=[...doc.querySelectorAll('button')].find(x=>x.textContent==='Update Step');assert.ok(save);assert.equal(save.disabled,!valid);
});
test('Workflow Digest explains grouping, delivery and cancellation cutoff',()=>{
 const Step=loadUI('components/workflows/WorkflowStepEditor.tsx',{'../../services/api':{}}).default;
 const doc=docFor(React.createElement(Step,{step:{name:'Digest',type:'digest',config:{digest_key:'project',window:'10s'}},apiKey:'dashboard:owned',onSave(){},onCancel(){}}));
 assert.match(doc.body.textContent,/subscriber/i);assert.match(doc.body.textContent,/payload field/i);assert.match(doc.body.textContent,/following channel/i);assert.match(doc.body.textContent,/collected batch/i);assert.ok(!doc.body.textContent.includes('—'));
});
test('Workflow Digest history identifies shared continuation without claiming individual delivery',()=>{
 const Timeline=loadUI('components/workflows/ExecutionTimeline.tsx',{'react-router-dom':{Link:({to,children,...props})=>React.createElement('a',{href:to,...props},children)}}).default;
 const doc=docFor(React.createElement(Timeline,{appId:'owned',stepResults:{digest:{step_id:'digest',status:'completed',digest_count:2,digest_batch_id:'group:0',digest_execution_id:'leader-execution'}}}));assert.match(doc.body.textContent,/2 events aggregated/);assert.match(doc.body.textContent,/leader-execution/);assert.match(doc.body.textContent,/Delivery execution/);assert.doesNotMatch(doc.body.textContent,/Sent/);
});
