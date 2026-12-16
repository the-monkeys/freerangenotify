import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const condition = {id:'sort',type:'condition',name:'Ready',order:1,config:{condition:{field:'ready',operator:'eq',value:true}},on_success:'wait'};
const delay = {id:'wait',type:'delay',name:'Sort parcels',order:2,config:{duration:'3s'}};

test('the condition editor names both destinations and the terminal path',()=>{
  const Editor=loadUI('components/workflows/WorkflowStepEditor.tsx',{'../../services/api':{}}).default;
  const html=renderToStaticMarkup(React.createElement(Editor,{step:condition,following:[delay]}));
  for(const label of ['If true','If false','End workflow','Sort parcels'])assert.ok(html.includes(label),label);
});

test('updating a branch keeps existing IDs and assigns only a newly referenced step',()=>{
  const {applyBranchTargets}=loadUI('lib/workflow-branches.ts');
  const fresh={...delay,order:3,id:undefined};
  const steps=[condition,delay,fresh];
  const edited=applyBranchTargets(steps,0,{on_success:2,on_failure:3},()=> 'fresh');
  assert.equal(edited[0].on_success,'wait');
  assert.equal(edited[0].on_failure,'fresh');
  assert.equal(edited[2].id,'fresh');
  assert.equal(edited[0].id,'sort');
  assert.equal(steps[2].id,undefined);
  const ended=applyBranchTargets(edited,0,{on_success:0},()=>assert.fail());
  assert.equal(ended[0].on_success,undefined);
  assert.equal(ended[0].on_failure,'fresh');
});

test('step references including not_read survive workflow duplication',()=>{
  const {duplicateWorkflowSteps}=loadUI('lib/workflow-branches.ts');
  let seq=0;
  const copied=duplicateWorkflowSteps([condition,{...delay,skip_if:{field:'sort',operator:'not_read'}}],()=>String(++seq));
  assert.equal(copied[0].on_success,copied[1].id);
  assert.equal(copied[1].skip_if.field,copied[0].id);
  assert.notEqual(copied[1].id,'wait');
  assert.equal(condition.on_success,'wait');
});
