import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUIHandler } from './ui-render-helper.mjs';

function exercise(update, canManageApp = true) {
  const states = [];
  const save = loadUIHandler('pages/AppDetail.tsx','handleUpdateOverview', {id:'owned-app', canManageApp, appName:'Saved name', description:'', webhookUrl:'https://example.com/hook', applicationsAPI:{update},
    overviewSaveInFlight:{current:false}, setOverviewSaving:value=>states.push(value), alive:{current:true},
    setApp(){},setSettings(){},setStaticHeadersText(){},setEventMappingText(){},setNavAppName(){},
    localStorage:{setItem(){}},window:{dispatchEvent(){}},CustomEvent:class{},toast:{success(){},error(){}},console:{error(){}},
  });
  return {save:()=>save({preventDefault(){}}),states};
}
const result = {app_id:'owned-app',app_name:'Saved name',settings:{}};

test('read-only Overview does not submit a save',async()=>{
  let requests=0;
  const action=exercise(async()=>{requests++;return result;},false);
  await action.save();
  assert.equal(requests,0);
  assert.deepEqual(action.states,[]);
});

test('Overview ignores concurrent saves and releases the form after completion', async()=>{
  let release; const pending=new Promise(resolve=>release=resolve); const requests=[];
  const action=exercise(async(id,payload)=>{requests.push({id,payload});await pending;return result;});
  const first=action.save(), duplicate=action.save();release();await Promise.all([first,duplicate]);
  assert.equal(requests.length,1,'one pending save must produce one API update');
  assert.equal(requests[0].payload.description,'');
  assert.deepEqual(action.states,[true,false]);
  await action.save();assert.equal(requests.length,2,'a deliberate later save is still allowed');
});

test('Overview releases a failed save so the user can retry',async()=>{
  let calls=0;
  const action=exercise(async()=>{if(++calls===1)throw new Error('local test failure');return result;});
  await action.save();await action.save();
  assert.equal(calls,2);assert.deepEqual(action.states,[true,false,true,false]);
});

test('a dependent settings refresh preserves an unsaved Overview draft',async()=>{
  const edits=[];let refreshed;
  const fetch=loadUIHandler('pages/AppDetail.tsx','fetchAppDetails',{
    alive:{current:true},id:'owned-app',overviewDirty:true,overviewDirtyRef:{current:true},
    applicationsAPI:{get:async()=>({app_id:'owned-app',app_name:'Server name',description:'Server description',settings:{},api_key:'dashboard:owned-app'})},
    setApp:value=>refreshed=value,setAppName:value=>edits.push(value),setDescription:value=>edits.push(value),
    setLoading(){},setNavAppName(){},setWebhookUrl(){},setSettings(){},refreshProviders(){},setStaticHeadersText(){},setEventMappingText(){},
    localStorage:{setItem(){}},window:{dispatchEvent(){}},CustomEvent:class{},console:{error(){}},
  });
  await fetch();assert.equal(refreshed.app_id,'owned-app');assert.deepEqual(edits,[]);
});

test('a draft started while a settings refresh is pending is preserved',async()=>{
  const edits=[],dirty={current:false};let release;
  const response=new Promise(resolve=>release=resolve);
  const fetch=loadUIHandler('pages/AppDetail.tsx','fetchAppDetails',{
    alive:{current:true},id:'owned-app',overviewDirty:false,overviewDirtyRef:dirty,
    applicationsAPI:{get:()=>response},setApp(){},setAppName:value=>edits.push(value),setDescription:value=>edits.push(value),
    setLoading(){},setNavAppName(){},setWebhookUrl(){},setSettings(){},refreshProviders(){},setStaticHeadersText(){},setEventMappingText(){},
    localStorage:{setItem(){}},window:{dispatchEvent(){}},CustomEvent:class{},console:{error(){}},
  });
  const pending=fetch();dirty.current=true;
  release({app_id:'owned-app',app_name:'Server name',description:'Server description',settings:{},api_key:'owned'});
  await pending;assert.deepEqual(edits,[]);
});
