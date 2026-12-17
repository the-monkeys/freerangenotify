import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI, React} from './ui-render-helper.mjs';

const receipt = id => ({notification_id:id, user_id:'maya', channel:'in_app', status:'sent',
  content:{title:'Workshop confirmation',body:'Message details'}});
function history() {
  let slot=0;
  const state=new Map(), cancelled=[];
  const result={data:null,loading:false,error:null,refetch(){}};
  const hooks={...React,useState(initial) {
    const i=slot++;
    if(!state.has(i))state.set(i,typeof initial==='function'?initial():initial);
    return [state.get(i),value=>state.set(i,typeof value==='function'?value(state.get(i)):value)];
  },useRef:value=>({current:value}),useEffect(){},useCallback:f=>f,useMemo:f=>f(),useId:()=> 'history'};
  const Page=loadUI('components/AppNotifications.tsx',{
    react:hooks,
    '../services/api':{notificationsAPI:{cancelBatch:async(_,body)=>cancelled.push([...body.notification_ids])}},
    '../hooks/use-api-query':{useApiQuery:(_,deps,opts)=>opts?.cacheKey?.startsWith('notifs-')?result:{data:null,loading:false}},
    '../hooks/use-billing-state':{useBillingState:()=>({usage:null,billingEnabled:false,loading:false})},
    '../contexts/AuthContext':{useAuth:()=>({user:{user_id:'owner',phone_verified:true}})},
    sonner:{toast:{success(){},error(){}}},
  },{AbortController,URL,URLSearchParams,Blob}).default;
  function render(...ids) {
    result.data={notifications:ids.map(receipt),total:ids.length};
    slot=0;
    const nodes=[];
    function walk(n){
      if(Array.isArray(n))return n.forEach(walk);
      if(!n?.props)return;
      nodes.push(n);
      walk(n.props.children);
    }
    walk(Page({apiKey:'dashboard:cedar',appId:'cedar',ownerPhoneVerified:true}));
    return {
      nodes,
      checks:nodes.filter(n=>n.props.onCheckedChange && n.props['aria-label']?.startsWith('Select ')),
      button:label=>nodes.find(n=>React.Children.toArray(n.props.children).includes(label)),
    };
  }
  return {render,result,cancelled};
}

test('a different receipt never looks selected because the result count matches',()=>{
  const {render}=history();
  render('old','next').checks[1].props.onCheckedChange(true);
  const page=render('next');
  assert.equal(page.checks[0].props.checked,false);
  assert.equal(page.checks[1].props.checked,false);
  for(const label of ['Bulk Archive','Cancel Batch','Mark Read'])assert.equal(page.button(label).props.disabled,true,label);
});

test('bulk cancellation sends only checked IDs that remain visible after a refresh',async()=>{
  const {render,cancelled}=history();
  render('old','next').checks[0].props.onCheckedChange(true);
  const page=render('next','other');
  assert.equal(page.checks[1].props.checked,true);
  assert.equal(page.checks[2].props.checked,false);
  await page.button('Cancel Batch').props.onClick();
  assert.deepEqual(cancelled,[['next']]);
});
