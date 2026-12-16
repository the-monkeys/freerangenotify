import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,React} from './ui-render-helper.mjs';

const clone=value=>JSON.parse(JSON.stringify(value));
const step={id:'retained-step',name:'Send email',type:'channel',order:1,config:{channel:'email',template_id:'owned-template'},on_success:'next-step',on_failure:'retry-step',metadata:{origin:'imported'}};
function harness({existing=true}={}) {
 const state=[],effects=[],calls=[];let cursor=0,first=true;
 const hooks={...React,useId:()=> 'workflow-id-test',useState:initial=>{const i=cursor++;if(!(i in state))state[i]=typeof initial==='function'?initial():initial;return[state[i],value=>{state[i]=typeof value==='function'?value(state[i]):value}];},useEffect:fn=>{if(first)effects.push(fn)}};
 const workflow={id:'saved-workflow',name:'Owned workflow',trigger_id:'owned-trigger',description:'Retained description',status:'draft',version:1,steps:[step]};
 const Page=loadUI('pages/workflows/WorkflowBuilder.tsx',{'./useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true,loading:false})},react:hooks,'react-router-dom':{useParams:()=>existing?{id:workflow.id}:{},useNavigate:()=>()=>{},useSearchParams:()=>[new URLSearchParams('scope=dashboard%3Aowned-app')]},'../../services/api':{workflowsAPI:{get:async()=>clone(workflow),update:async(key,id,payload)=>{calls.push(clone(payload));return {...workflow,...clone(payload),steps:payload.steps.map((s,i)=>({...s,id:s.id||`server-step-${i}`}))};},create:async(key,payload)=>{calls.push(clone(payload));return{...workflow,...clone(payload)};}}}},{localStorage:{getItem:()=>null}}).default;
 const render=()=>{cursor=0;const tree=Page();first=false;return tree;};
 const nodes=tree=>{const result=[];function walk(n){if(!n||typeof n!=='object')return;if(Array.isArray(n)){n.forEach(walk);return;}result.push(n);walk(n.props?.children);}walk(tree);return result;};
 const button=(tree,name)=>nodes(tree).find(n=>n.props?.onClick&&JSON.stringify(n.props.children)?.includes(name));
 const component=(tree,name)=>nodes(tree).find(n=>n.type?.name===name);
 return {render,nodes,button,component,calls,load:async()=>{render();for(const fn of effects)fn();await new Promise(r=>setImmediate(r));return render();}};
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
 const h=harness({existing:false});let tree=await h.load();for(const n of h.nodes(tree)){if(n.props?.placeholder==='e.g., Welcome Onboarding Flow')n.props.onChange({target:{value:'New workflow'}});if(n.props?.placeholder==='e.g., user_signup')n.props.onChange({target:{value:'new-trigger'}});}tree=h.render();h.button(tree,'Add First Step').props.onClick();tree=h.render();h.component(tree,'WorkflowStepEditor').props.onSave({name:'New delay',type:'delay',order:0,config:{duration:'2s'}});tree=h.render();await h.button(tree,'Save Draft').props.onClick();assert.equal(h.calls[0].steps[0].id,undefined);assert.equal(h.calls[0].steps[0].order,1);
});
