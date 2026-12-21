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

const receipt = { ...condition, order: 3, config: {condition: {operator:'not_read',field:'notice',value:''}} };
const notice = { id:'notice',type:'channel',name:'Dispatch notice',order:1,config:{channel:'email'} };

test('unread condition names its earlier notification instead of asking for a payload path', () => {
  const Editor = loadUI('components/workflows/WorkflowStepEditor.tsx',{'../../services/api':{}}).default;
  const render = (previous) => renderToStaticMarkup(React.createElement(Editor,{step:receipt,previous}));
  const html = render([notice,delay]);
  assert.match(html,/Earlier notification/);
  assert.match(html,/Dispatch notice/);
  assert.doesNotMatch(html,/payload.opened|Sort parcels|>Value</);
  assert.match(render([]),/existing reference/i);
});

test('unread conditions bind only earlier sends and preserve stored or unresolved IDs', () => {
  const {applyBranchTargets} = loadUI('lib/workflow-branches.ts');
  const steps = [{...notice,id:undefined},delay,receipt,{...notice,order:4}];
  const result = applyBranchTargets(steps,2,{readFrom:1},()=> 'assigned');
  assert.equal(result[0].id,'assigned');
  assert.equal(result[2].config.condition.field,'assigned');
  assert.equal(steps[0].id,undefined);
  assert.equal(receipt.config.condition.field,'notice');
  assert.equal(applyBranchTargets(result,2,{readFrom:1},()=>assert.fail())[0].id,'assigned');
  assert.equal(applyBranchTargets(steps,2,{})[2].config.condition.field,'notice');
  for (const readFrom of [2,3,4,7]) assert.throws(()=>applyBranchTargets(steps,2,{readFrom}),/earlier/);
});

test('the card describes an unread check by earlier send and preserves legacy fields', () => {
  const Card = loadUI('components/workflows/WorkflowStepCard.tsx').default;
  const render = (step, previous) => renderToStaticMarkup(React.createElement(Card, {
    step, index: previous.length, previous, onEdit() {}, onRemove() {},
  }));
  const html = render(receipt, [notice, delay]);
  assert.match(html, /flex-col.*sm:flex-row/, 'phone actions leave room for the step name');
  assert.match(html, /If the notification from step 1 .*Dispatch notice.* is unread/);
  assert.doesNotMatch(html, /not_read|&quot;/);
  assert.match(render(receipt, [delay]), /Check the earlier notification/);
  assert.match(render(receipt, [{...delay, id:'notice'}]), /Check the earlier notification/);
  assert.match(render(condition, []), /IF ready eq true/);
  assert.equal(receipt.config.condition.field, 'notice');
});
