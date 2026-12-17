import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,loadUIHandler,React} from './ui-render-helper.mjs';

test('adding another environment initially selects an available name instead of an existing development name',()=>{
 const environments=[{id:'dev-id',name:'development',created_at:'2026-12-01'}];
 const hooks={...React,useState:initial=>[initial,()=>{}],useEffect(){},useRef:value=>({current:value}),useMemo:fn=>fn(),useCallback:fn=>fn};
 const Component=loadUI('components/apps/AppEnvironments.tsx',{react:hooks,'../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>({data:environments,loading:false})}}).default;
 const tree=Component({isOwner:true,appId:'owned-app',currentApiKey:'dashboard:owned-app:dev-id',currentEnvironmentId:'dev-id',onApiKeyChange(){}});
 const nodes=[]; const selectors=[];const visit=node=>{if(!node||typeof node!=='object')return;if(Array.isArray(node)){node.forEach(visit);return;}if(node.props)nodes.push(node.props);if(node.props?.onValueChange)selectors.push(node.props);visit(node.props?.children);};visit(tree);
 assert.equal(selectors[0].value,'staging');
 const create=nodes.find(n=>Array.isArray(n.children)&&n.children.includes('Create Environment'));
 assert.match(create?.className||'',/min-h-11/);
 assert.equal(nodes.filter(n=>n.position==='popper'&&n.className?.includes('min-h-11')).length,3);
});

test('create uses the available name displayed in the selector',async()=>{
 const calls=[];
 const handler=loadUIHandler('components/apps/AppEnvironments.tsx','handleCreate',{
  isOwner:true,selectedNewEnvName:'staging',newEnvName:'development',appId:'owned-app',
  environmentsAPI:{create:async(app,payload)=>{calls.push({app,payload});return {}; }},
  setCreating(){},setCreateOpen(){},refetch(){},setApiKeyDialog(){},toast:{success(){},error(){}},extractErrorMessage:()=>'',
 });
 await handler();assert.deepEqual(calls.map(call=>JSON.parse(JSON.stringify(call))),[{app:'owned-app',payload:{name:'staging'}}]);
});

test('promotion clears a conflicting target, rejects same-environment submission and names resources', async () => {
 const rows = [{id:'dev',name:'development'},{id:'stage',name:'staging'}];
 const state = [];
 let i, requests = 0;
 const hooks = {...React, useState:initial=>{
   const index = i++;
   if (!(index in state)) state[index] = initial;
   return [state[index], next=>{state[index] = typeof next === 'function' ? next(state[index]) : next;}];
 },useEffect(){},useCallback:fn=>fn,useId:()=> 'env-control'};
 const Component = loadUI('components/apps/AppEnvironments.tsx', {
   react:hooks,'../../services/api':{environmentsAPI:{promote:async()=>{requests++}}},
   '../../hooks/use-api-query':{useApiQuery:()=>({data:rows,refetch(){}})},sonner:{toast:{success(){},error(){}}},
 }).default;
 function render(){
   i=0;
   const all=[];
   function walk(node){
     if(Array.isArray(node))return node.forEach(walk);
     if(!node?.props)return;
     all.push(node.props);
     walk(node.props.children);
   }
   walk(Component({isOwner:true,appId:'owned',currentEnvironmentId:'dev',currentApiKey:'',onApiKeyChange(){}}));
   const [,source,target]=all.filter(p=>p.onValueChange);
   return {source,target,submit:all.find(p=>p.onClick?.name==='handlePromote'),checks:all.filter(p=>p.onCheckedChange)};
 }
 render().source.onValueChange('dev');
 render().target.onValueChange('stage');
 assert.equal(render().submit.disabled,false);
 render().source.onValueChange('stage');
 const {target,submit,checks}=render();
 assert.equal(target.value,'');
 assert.equal(submit.disabled,true);
 await submit.onClick();
 assert.equal(requests,0);
 assert.deepEqual(checks.map(p=>p['aria-label']),['Templates','Workflows']);
});

function environmentControls({isOwner, rows = [{id:'dev',name:'development'},{id:'stage',name:'staging'}],
                              currentEnvironmentId='dev', onApiKeyChange=()=>{}}) {
 const hooks = {...React,useState:initial=>[initial,()=>{}],useCallback:fn=>fn,useEffect(){}};
 const Component = loadUI('components/apps/AppEnvironments.tsx', {
   react:hooks,'../../services/api':{},
   '../../hooks/use-api-query':{useApiQuery:()=>({data:rows,loading:false})},
 }).default;
 const controls = new Map();
 function walk(node){
   if(Array.isArray(node))return node.forEach(walk);
   if(!node?.props)return;
   const props = node.props;
   if(props.action) controls.set(props.action.label,props.action);
   if(props.onClick) controls.set(props['aria-label'] || [props.children].flat().filter(x=>typeof x==='string').join('').trim(),props);
   walk(props.children);
 }
 walk(Component({appId:'app',isOwner,currentApiKey:'',currentEnvironmentId,onApiKeyChange}));
 return controls;
}

test('members can switch environments but only owners see management and key actions', () => {
 for (const isOwner of [false,undefined,true]) {
   const controls = environmentControls({isOwner});
   for (const action of ['Promote','Add Environment','Delete environment staging','Reveal API key','Copy API key']) {
     assert.equal(controls.has(action),!!isOwner, action);
   }
   assert.ok(controls.has('Switch to staging'));
   assert.equal(environmentControls({isOwner,rows:[]}).has('Add Environment'),!!isOwner);
 }
});

test('a named environment always has a route back to Default, including with a stale selection', () => {
 for(const rows of [undefined,[]]) {
   const picks = [];
   const controls = environmentControls({rows,isOwner:false,onApiKeyChange:(...args)=>picks.push(args)});
   controls.get('Switch to Default').onClick();
   assert.deepEqual(picks,[['','Default','default']]);
 }
 assert.equal(environmentControls({currentEnvironmentId:'default'}).has('Switch to Default'),false);
});
