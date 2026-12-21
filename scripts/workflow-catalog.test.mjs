import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI, React} from './ui-render-helper.mjs';

const key = 'dashboard:cedar:development';
const rows = Array.from({length:201}, (_, i) => ({
  app_id:'cedar', id:'workflow-'+i, name:'Parcel update '+i, trigger_id:'parcel_'+i,
}));
function catalog(list) {
  let fetcher;
  const page = loadUI('pages/workflows/WorkflowsList.tsx', {
    react: {...React, useState: initial => [typeof initial === 'function' ? initial() : initial, () => {}],
      useEffect(){}, useId:()=> 'catalog', useMemo:fn=>fn()},
    './useWorkflowAccess': {useWorkflowAccess:()=>({canWrite:true})},
    'react-router-dom': {useSearchParams:()=>[new URLSearchParams()],useNavigate:()=>()=>{}},
    '../../services/api': {workflowsAPI:{list}},
    '../../hooks/use-api-query': {useApiQuery:fn=>{fetcher=fn;return {data:null,loading:true}}},
  }, {localStorage:{getItem:()=>null}}).default;
  page({apiKey:key,appId:'cedar',embedded:true});
  return fetcher();
}

test('dashboard reads every workflow page in the original environment, exactly once',async()=>{
  for (const count of [0, 100, 101, 200, 201]) {
    const calls=[];
    const all=await catalog(async (scope,limit,offset)=>{
      assert.equal(scope,key);
      assert.equal(limit,100);
      calls.push(offset);
      return {workflows:rows.slice(offset,Math.min(count,offset+limit)),total:count};
    });
    assert.equal(all.workflows.length,count);
    assert.deepEqual(Array.from(all.workflows, w=>w.id), rows.slice(0,count).map(w=>w.id));
    assert.deepEqual(calls,[0,100,200].filter(offset=>offset===0 || offset<count));
  }
});

test('legacy single-page lists and empty results remain readable',async()=>{
  assert.equal((await catalog(async()=>({workflows:rows.slice(0,3)}))).workflows.length,3);
  assert.equal((await catalog(async()=>({workflows:null,total:0}))).workflows.length,0);
});

test('repeated or missing pages and changing counts cannot masquerade as a complete list',async()=>{
  for(const next of [
    {workflows:rows.slice(0,1),total:101}, {workflows:[],total:101},
    {workflows:rows.slice(100,101),total:102},
  ]){
    let calls=0;
    await assert.rejects(catalog(async()=>{
      if (++calls>2) throw Error('unexpected extra request');
      return calls===1 ? {workflows:rows.slice(0,100),total:101} : next;
    }),/workflow list/i);
    assert.equal(calls,2);
  }
});

test('workflow names may wrap on small screens and both menus have touch sized options',()=>{
  const Page=loadUI('pages/workflows/WorkflowsList.tsx',{
    react:{...React,useState:initial=>[typeof initial==='function'?initial():initial,()=>{}],useEffect(){},useMemo:fn=>fn(),useId:()=> 'workflow'},
    './useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true})},
    'react-router-dom':{useSearchParams:()=>[new URLSearchParams()],useNavigate:()=>()=>{}},
    '../../services/api':{},
    '../../hooks/use-api-query':{useApiQuery:()=>({data:{workflows:rows.slice(0,1),total:1},loading:false})},
  },{localStorage:{getItem:()=>null}}).default;
  const nodes=[];
  function collect(n){
    if(Array.isArray(n)) return n.forEach(collect);
    if(!n?.props) return;
    nodes.push(n);
    collect(n.props.children);
  }
  collect(Page({apiKey:key,appId:'cedar',embedded:true,canWrite:true}));
  const menu=nodes.find(n=>n.type?.name==='DropdownMenu');
  assert.equal(menu?.props.modal,false,'do not lock scroll and move the active row under the pointer');
  const nameCell=nodes.find(n=>Array.isArray(n.props.children)&&n.props.children.includes(rows[0].name));
  assert.match(nameCell.props.className,/whitespace-normal/);
  for(const label of ['All Statuses','Draft','Active','Inactive','Edit','Duplicate','Delete']){
    const item=nodes.find(n=>n.props.children===label);
    assert.ok(item?.props.className?.includes('min-h-11'),label);
  }
});
