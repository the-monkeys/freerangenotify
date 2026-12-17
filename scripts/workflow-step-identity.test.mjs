import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,React} from './ui-render-helper.mjs';

const clone=value=>JSON.parse(JSON.stringify(value));
const step={id:'retained-step',name:'Send email',type:'channel',order:1,config:{channel:'email',template_id:'owned-template'},on_success:'next-step',on_failure:'retry-step',metadata:{origin:'imported'}};
function harness({existing=true,active=false}={}) {
 const win = new EventTarget();
 const allowed = (type='application:before-navigate') => {
   const event = new Event(type, {cancelable:true});
   // Node's Event has a read-only returnValue. BeforeUnloadEvent permits assignment.
   if (type==='beforeunload') Object.defineProperty(event,'returnValue',{value:'',writable:true});
   return win.dispatchEvent(event);
 };
 const navigation = [];
 const listeners = [];
 const state=[],effects=[],calls=[];let cursor=0;
 const hooks={...React,useId:()=> 'workflow-id-test',useState:initial=>{const i=cursor++;if(!(i in state))state[i]=typeof initial==='function'?initial():initial;return[state[i],value=>{state[i]=typeof value==='function'?value(state[i]):value}];},useRef:initial=>{const i=cursor++;return state[i]??={current:initial};},
 useEffect:(fn,deps)=>{
   const i=cursor++;
   const previous=listeners[i];
   if(previous && deps?.every((value,index)=>value===previous.deps[index])) return;
   effects.push(()=>{previous?.cleanup?.();listeners[i]={deps,cleanup:fn()};});
 }};
 const workflow={id:'saved-workflow',name:'Owned workflow',trigger_id:'owned-trigger',description:'Retained description',status:active?'active':'draft',version:1,steps:[step]};
 const Page=loadUI('pages/workflows/WorkflowBuilder.tsx',{'./useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true,loading:false})},react:hooks,'react-router-dom':{useParams:()=>existing?{id:workflow.id}:{},useNavigate:()=>()=>navigation.push(allowed()),useSearchParams:()=>[new URLSearchParams('scope=dashboard%3Aowned-app')]},'../../services/api':{workflowsAPI:{trigger:async(key,payload)=>calls.push(clone(payload)),triggerByTopic:async(key,payload)=>{calls.push(clone(payload));return {triggered:1}},get:async()=>clone(workflow),update:async(key,id,payload)=>{calls.push(clone(payload));return {...workflow,...clone(payload),steps:payload.steps.map((s,i)=>({...s,id:s.id||`server-step-${i}`}))};},create:async(key,payload)=>{calls.push(clone(payload));return{...workflow,...clone(payload)};}}}},{window:win,localStorage:{getItem:()=>null}}).default;
 const render=()=>{cursor=0;const tree=Page();for(const fn of effects.splice(0))fn();return tree;};
 const nodes=tree=>{const result=[];function walk(n){if(!n||typeof n!=='object')return;if(Array.isArray(n)){n.forEach(walk);return;}result.push(n);walk(n.props?.children);}walk(tree);return result;};
 const button=(tree,name)=>nodes(tree).find(n=>n.props?.onClick&&JSON.stringify(n.props.children)?.includes(name));
 const component=(tree,name)=>nodes(tree).find(n=>n.type?.name===name);
 return {render,nodes,button,component,calls,allowed,navigation,load:async()=>{render();await new Promise(r=>setImmediate(r));return render();}};
}
test('activating a reloaded workflow preserves persisted step IDs and references',async()=>{
 const h=harness(),tree=await h.load();await h.button(tree,'Activate').props.onClick();
 assert.deepEqual(h.calls[0].steps,[step]);assert.equal(h.calls[0].status,'active');
});
test('editing a step preserves its identity, branch references and metadata',async()=>{
 const h=harness();let tree=await h.load();h.component(tree,'WorkflowStepCard').props.onEdit();tree=h.render();
 h.component(tree,'WorkflowStepEditor').props.onSave({name:'Edited email',type:'channel',order:1,config:{channel:'email',template_id:'new-owned-template'}});tree=h.render();await h.button(tree,'Save Draft').props.onClick();
 assert.deepEqual(h.calls[0].steps,[{...step,name:'Edited email',config:{channel:'email',template_id:'new-owned-template'}}]);
});
test('new server-assigned step IDs are retained across subsequent saves',async()=>{
 const h=harness();let tree=await h.load();h.button(tree,'Add Step').props.onClick();tree=h.render();
 h.component(tree,'WorkflowStepEditor').props.onSave({name:'New delay',type:'delay',order:0,config:{duration:'2s'}});tree=h.render();await h.button(tree,'Save Draft').props.onClick();tree=h.render();await h.button(tree,'Save Draft').props.onClick();
 assert.equal(h.calls[0].steps[1].id,undefined);assert.equal(h.calls[1].steps[1].id,'server-step-1');assert.equal(h.calls[1].steps[0].id,step.id);
});
test('creating a workflow keeps new step IDs absent until assigned by the server',async()=>{
 const h=harness({existing:false});let tree=await h.load();for(const n of h.nodes(tree)){if(n.props?.placeholder==='e.g., Welcome Onboarding Flow')n.props.onChange({target:{value:'New workflow'}});if(n.props?.placeholder==='e.g., user_signup')n.props.onChange({target:{value:'new-trigger'}});}tree=h.render();h.button(tree,'Add First Step').props.onClick();tree=h.render();h.component(tree,'WorkflowStepEditor').props.onSave({name:'New delay',type:'delay',order:0,config:{duration:'2s'}});tree=h.render();await h.button(tree,'Save Draft').props.onClick();assert.deepEqual(h.navigation,[true]);assert.equal(h.calls[0].trigger_id,'new-trigger');assert.equal(h.calls[0].steps[0].id,undefined);assert.equal(h.calls[0].steps[0].order,1);
});

test('dirty descriptions guard navigation and unload until reverted or saved',async()=>{
 const h=harness();
 let tree=await h.load();
 const edit=value=>{
   h.nodes(tree).find(n=>n.props?.placeholder==='Describe what this workflow does...').props.onChange({target:{value}});
   tree=h.render();
 };
 assert.ok(h.allowed());
 edit('Counter B closes at six');
 assert.equal(h.allowed(),false);
 assert.equal(h.allowed('beforeunload'),false);
 edit('Retained description');
 assert.ok(h.allowed());
 edit('Counter B closes at seven');
 await h.button(tree,'Save Draft').props.onClick();
 h.render();
 assert.ok(h.allowed());
 assert.ok(h.allowed('beforeunload'));
});

test('an unsaved workflow cannot run subscriber or topic tests',async()=>{
 const h=harness({active:true});
 let tree=await h.load();
 h.nodes(tree).find(n=>n.props?.placeholder==='Describe what this workflow does...').props.onChange({target:{value:'Unsaved change'}});
 tree=h.render();
 assert.equal(h.allowed(),false);
 for(const action of ['Test Trigger','Test Trigger by Topic']){
   assert.equal(h.button(tree,action).props.disabled,true);
 }
 assert.equal(h.calls.length,0);
});

test('Back can keep the current edit or discard it without a second prompt',async()=>{
 const h=harness();
 let tree=await h.load();
 const field=tree=>h.nodes(tree).find(n=>n.props?.placeholder==='Describe what this workflow does...');
 field(tree).props.onChange({target:{value:'Parcel count'}});
 tree=h.render();
 h.button(tree,'Back').props.onClick();
 tree=h.render();
 assert.equal(h.component(tree,'Dialog').props.open,true);
 h.button(tree,'Keep editing').props.onClick();
 tree=h.render();
 assert.equal(field(tree).props.value,'Parcel count');
 assert.deepEqual(h.navigation,[]);
 h.button(tree,'Back').props.onClick();
 h.button(h.render(),'Discard changes').props.onClick();
 assert.deepEqual(h.navigation,[true]);
 assert.deepEqual(h.calls,[]);
});

test('existing trigger IDs can be copied but are only writable at creation',async()=>{
 for (const existing of [true,false]) {
   const h=harness({existing});
   const tree=await h.load();
   const field=h.nodes(tree).find(n=>n.props?.placeholder==='e.g., user_signup');
   assert.equal(field.props.readOnly,existing);
   assert.ok(!field.props.disabled);
   if(existing) {
     assert.equal(field.props.value,'owned-trigger');
     await h.button(tree,'Save Draft').props.onClick();
     assert.ok(!Object.hasOwn(h.calls[0],'trigger_id'));
   }
 }
});

for (const [panel, placeholder, submit, field] of [
  ['Test Trigger', 'Search users...', 'Trigger Workflow', 'user_id'],
  ['Test Trigger by Topic', 'Search topics...', 'Trigger for Topic Subscribers', 'topic_id'],
]) {
  test(panel + ' blocks invalid payloads and preserves blank and nested objects', async () => {
    const h = harness({active: true});
    h.button(await h.load(), panel).props.onClick();
    h.nodes(h.render()).find(n => n.props?.placeholder === placeholder).props.onChange('chosen');
    const change = value => h.nodes(h.render()).find(n => n.props?.label === 'Payload').props.onChange(value);
    for (const invalid of ['{"book":', 'null', '[]', '"hi"', '42', 'true']) {
      change(invalid);
      const tree = h.render();
      const button = h.button(tree, submit);
      assert.equal(button.props.disabled, true, invalid);
      assert.match(h.nodes(tree).find(n => n.props?.label === 'Payload').props.validationError, /JSON object/);
      await button.props.onClick();
      assert.equal(h.calls.length, 0);
    }
    for (const valid of ['  ', '{"edition":2,"tags":["reading"],"book":{"ready":true}}']) {
      change(valid);
      const tree = h.render();
      const button = h.button(tree, submit);
      if(field==='topic_id') {
        assert.match(button.props.className,/whitespace-normal/);
        assert.match(button.props.className,/w-full/);
      }
      assert.equal(button.props.disabled, false);
      assert.ok(!h.nodes(tree).find(n => n.props?.label === 'Payload').props.validationError);
      await button.props.onClick();
      assert.deepEqual(h.calls.at(-1), {trigger_id:'owned-trigger', [field]:'chosen', payload:JSON.parse(valid.trim() || '{}')});
    }
    assert.equal(h.calls.length, 2);
  });
}
