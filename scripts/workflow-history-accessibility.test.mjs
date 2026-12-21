import assert from 'node:assert/strict';import test from 'node:test';import {createRequire} from 'node:module';import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
const storage={getItem:key=>key==='last_app_id'?'stored-app':'dashboard:stored-app'};
const wf={id:'owned-workflow',name:'Owned workflow',trigger_id:'owned-trigger',steps:[],status:'inactive'},execution={id:'owned-execution',workflow_id:wf.id,app_id:'owned-app',user_id:'owned-user',status:'completed',step_results:{},payload:{},started_at:'2026-12-02T07:00:00Z'};
const data=(status='completed')=>({data:{executions:[{...execution,status}],workflows:[wf],total:1},loading:false,refetch(){}});
for(const [query,expected] of [['scope=dashboard%3Aowned-app%3Adevelopment-id','dashboard:owned-app:development-id'],['','dashboard:stored-app'],['scope=frn_private_secret',null]])test(`execution queries use ${query||'standalone context'} without a stale app fallback`,()=>{
 const calls=[],enabled=[];const hooks={...React,useState:initial=>[typeof initial==='function'?initial():initial,()=>{}],useEffect(){}};
 const Page=loadUI('pages/workflows/WorkflowExecutions.tsx',{'./useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true,loading:false})},react:hooks,'react-router-dom':{useSearchParams:()=>[new URLSearchParams(query)],useNavigate:()=>()=>{}},'../../services/api':{workflowsAPI:{listExecutions:async key=>{calls.push(key);return{}},list:async key=>{calls.push(key);return{}}}},'../../hooks/use-api-query':{useApiQuery:(fn,deps,options)=>{enabled.push(options.enabled);if(options.enabled)fn();return data();}}},{localStorage:storage}).default;
 Page();assert.deepEqual(enabled,[!!expected,!!expected]);assert.deepEqual(calls,expected?[expected,expected]:[]);
});
for(const embedded of [true,false])test(`Workflow ${embedded?'embedded':'standalone'} list opens scoped execution history`,()=>{
 const navigation=[];const hooks={...React,useId:()=> 'history-test',useState:initial=>[typeof initial==='function'?initial():initial,()=>{}],useMemo:fn=>fn(),useEffect(){}};
 const Page=loadUI('pages/workflows/WorkflowsList.tsx',{'./useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true,loading:false})},react:hooks,'react-router-dom':{useSearchParams:()=>[new URLSearchParams()],useNavigate:()=>p=>navigation.push(p)},'../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>({data:{workflows:[]},loading:false})}},{localStorage:storage}).default;
 const nodes=[];const walk=n=>{if(!n||typeof n!=='object')return;if(Array.isArray(n)){n.forEach(walk);return;}nodes.push(n);walk(n.props?.children)};walk(Page({apiKey:'dashboard:owned-app:development-id',embedded}));const button=nodes.find(n=>n.props?.onClick&&JSON.stringify(n.props.children)?.includes('Execution History'));assert.ok(button,'Visible history entry');button.props.onClick();assert.deepEqual(navigation,['/workflows/executions?scope=dashboard%3Aowned-app%3Adevelopment-id']);
});
function documentFor(status='completed'){
 const Page=loadUI('pages/workflows/WorkflowExecutions.tsx',{'./useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true,loading:false})},'react-router-dom':{useSearchParams:()=>[new URLSearchParams('scope=dashboard%3Aowned-app')],useNavigate:()=>()=>{}},'../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>data(status)}},{localStorage:storage}).default;return new JSDOM(renderToStaticMarkup(React.createElement(Page))).window.document;
}
test('execution history filters have accessible names',()=>{const d=documentFor();for(const name of ['Workflow filter','Execution status'])assert.ok(d.querySelector(`[role="combobox"][aria-label="${name}"]`),name)});
test('execution timeline disclosure is a named native non-submit control',()=>{const d=documentFor(),b=d.querySelector('button[aria-label="Expand execution owned-execution"]');assert.ok(b);assert.equal(b.getAttribute('type'),'button');assert.equal(b.getAttribute('aria-expanded'),'false')});
test('running execution cancellation has an explicit target name',()=>{const d=documentFor('running'),b=d.querySelector('button[aria-label="Cancel execution owned-execution"]');assert.ok(b);assert.equal(b.getAttribute('type'),'button')});

test('execution summaries keep status and actions accessible without horizontal phone scrolling',()=>{
 const d=documentFor('running');
 const row=d.querySelector('button[aria-label="Expand execution owned-execution"]').closest('tr');
 assert.match(row.className,/max-lg:grid/);
 assert.match(row.closest('table').className,/max-lg:block/);
 assert.ok(row.querySelector('button[aria-label="Cancel execution owned-execution"]'));
 for(const label of ['Execution ID','Workflow','User','Started']){
  assert.ok([...row.querySelectorAll('span')].some(el=>el.textContent.trim()===label&&el.className.includes('lg:hidden')),label);
 }
});
