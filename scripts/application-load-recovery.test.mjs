import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI, React} from './ui-render-helper.mjs';

function fixture(get, tab = 'overview') {
  const providerReads = [];
  const state=[],effects=[],memory=[];
  let slot=0;
  const hooks={...React,useState(initial) {
    const i=slot++;
    if(!(i in state))state[i]=typeof initial==='function'?initial():initial;
    return [state[i],value=>state[i]=typeof value==='function'?value(state[i]):value];
  },useRef:value=>({current:value}),useEffect(fn){effects.push(fn);},useMemo:f=>f(),useCallback:f=>f};
  const Page=loadUI('pages/AppDetail.tsx',{
    react:hooks,
    'react-router-dom':{useParams:()=>({id:'bindery'}),useNavigate:()=>()=>{},useSearchParams:()=>[new URLSearchParams({tab}),()=>{}]},
    '../hooks/use-app-providers':{useAppProviders:(id, view = 'providers') => {
      if (id && view !== null) providerReads.push([id, view]);
      return { webhooks: {}, refetch() { providerReads.push(['manual']); } };
    }},
    '../contexts/AppNavContext':{useAppNav:()=>({setAppId(){},setAppName(){},setUnreadCount(){}})},
    '../contexts/AuthContext':{useAuth:()=>({user:{user_id:'local'}})},
    '../services/api':{applicationsAPI:{get}},
    '../hooks/use-api-query':{useApiQuery:()=>({})},
  },{URLSearchParams,localStorage:{setItem:(k,v)=>memory.push([k,v])},CustomEvent:class{},window:{dispatchEvent(){}},console:{error(){}}}).default;

  function render(){
    slot=0;
    effects.length=0;
    const page=Page();
    const tree=page.type(page.props);
    const nodes=[];
    const walk=n=>{
      if(Array.isArray(n))return n.forEach(walk);
      if(!n?.props)return;
      nodes.push(n);
      walk(n.props.children);
    };
    walk(tree);
    return {tree,nodes,retry:nodes.find(n=>n.props.children==='Retry application')};
  }
  const request=async()=>{
    render();
    const cleanup=effects.map(run=>run());
    await new Promise(resolve=>setImmediate(resolve));
    return ()=>cleanup.forEach(fn=>fn?.());
  };
  return {render,request,memory,providerReads};
}

test('temporary failure offers a deliberate retry without fabricating a missing app',async()=>{
  let reads=0;
  const f=fixture(async id=>{
    if(!reads++)throw {response:{status:503}};
    return {app_id:id,app_name:'Juniper Paper',settings:{},api_key:'dashboard:bindery'};
  });
  await f.request();
  const failed=f.render();
  assert.ok(failed.retry);
  assert.ok(failed.nodes.some(n=>n.props.role==='alert'));
  assert.equal(reads,1);
  assert.deepEqual(f.memory,[]);
  failed.retry.props.onClick();
  await f.request();
  assert.equal(reads,2);
  assert.ok(f.memory.some(([key,value])=>key==='last_app_id'&&value==='bindery'));
  assert.equal(f.render().retry,undefined);
});

test('network timeouts show retry and do not persist anything',async()=>{
  const f=fixture(async()=>{throw new Error('timeout');});
  await f.request();
  assert.ok(f.render().retry);
  assert.deepEqual(f.memory,[]);
});

for (const status of [401,403,404]) test('application read '+status+' preserves the same private missing state',async()=>{
  const f=fixture(async()=>{throw {response:{status}};});
  await f.request();
  const result=f.render();
  assert.equal(result.tree.props.children,'Application not found');
  assert.equal(result.retry,undefined);
  assert.deepEqual(f.memory,[]);
});

test('a late result for an unmounted app is discarded',async()=>{
  let finish;
  const f=fixture(()=>new Promise(resolve=>finish=resolve));
  const unmount=await f.request();
  unmount();
  finish({app_id:'bindery',app_name:'old',api_key:'old'});
  await new Promise(resolve=>setImmediate(resolve));
  assert.deepEqual(f.memory,[]);
});

test('a mismatched application cannot populate the dashboard or last app storage',async()=>{
  const f=fixture(async()=>({app_id:'different',app_name:'elsewhere',api_key:'other'}));
  await f.request();
  assert.deepEqual(f.memory,[]);
  assert.equal(f.render().tree.props.children,'Application not found');
});

test('unrelated routes and the provider management shell never initiate a provider lookup', async () => {
  for (const tab of ['overview', 'users', 'files', 'settings', 'providers', 'workflows']) {
    const page = fixture(async () => ({ app_id: 'bindery', settings: {} }), tab);
    await page.request();
    page.render();
    assert.deepEqual(page.providerReads, [], tab);
  }
});

test('direct messaging routes wait for the matching application then use one scoped lookup', async () => {
  for (const tab of ['templates', 'notifications']) {
    for (const id of ['other', 'bindery']) {
      const page = fixture(async () => ({ app_id: id, settings: {} }), tab);
      await page.request();
      assert.deepEqual(page.providerReads, []);
      page.render();
      assert.deepEqual(page.providerReads, id === 'bindery' ? [['bindery', tab]] : []);
    }
  }
});
