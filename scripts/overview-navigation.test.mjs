import assert from 'node:assert/strict';
import test from 'node:test';
import {React,loadUI,renderToStaticMarkup} from './ui-render-helper.mjs';

function guard(applicationDirty,billingDirty,accept=false){
  let block;const prompts=[],events=[];
  const {BillingRouteGuard}=loadUI('components/navigation/BillingRouteGuard.tsx',{'react-router-dom':{useNavigate:()=>()=>{},useBlocker:fn=>block=fn}}, {
    Event,CustomEvent,URLSearchParams,
    window:{dispatchEvent:event=>{events.push(event);return event.type==='billing:before-navigate'?!billingDirty:event.type==='application:before-navigate'?!applicationDirty:true;},confirm:message=>{prompts.push(message);return accept;}},
  });
  renderToStaticMarkup(React.createElement(BillingRouteGuard,null,React.createElement('span',null,'Local form')));
  return {block,prompts,events};
}
const currentLocation={pathname:'/apps/owned-app',search:'?tab=overview'};
const nextLocation={pathname:'/apps',search:''};

test('leaving a dirty application can be declined through the existing router guard',()=>{
  const result=guard(true,false);assert.equal(result.block({currentLocation,nextLocation}),true);
  assert.deepEqual(result.prompts,['Discard unsaved application changes?']);
});
test('accepting discard allows application navigation',()=>{
  const result=guard(true,false,true);assert.equal(result.block({currentLocation,nextLocation}),false);
  assert.deepEqual(result.prompts,['Discard unsaved application changes?']);
});
test('existing billing protection retains its warning',()=>{
  const result=guard(false,true);assert.equal(result.block({currentLocation,nextLocation}),true);
  assert.deepEqual(result.prompts,['Discard unsaved billing changes?']);
});
test('opening navigation chrome does not discard a draft or add a prompt',()=>{
  const result=guard(true,true);assert.equal(result.block({currentLocation,nextLocation:{...currentLocation,search:'?tab=overview&menu=more'}}),false);
  assert.deepEqual(result.prompts,[]);
});
