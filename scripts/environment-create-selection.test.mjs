import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,loadUIHandler,React} from './ui-render-helper.mjs';

test('adding another environment initially selects an available name instead of an existing development name',()=>{
 const environments=[{id:'dev-id',name:'development',created_at:'2026-12-01'}];
 const hooks={...React,useState:initial=>[initial,()=>{}],useEffect(){},useRef:value=>({current:value}),useMemo:fn=>fn(),useCallback:fn=>fn};
 const Component=loadUI('components/apps/AppEnvironments.tsx',{react:hooks,'../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>({data:environments,loading:false})}}).default;
 const tree=Component({appId:'owned-app',currentApiKey:'dashboard:owned-app:dev-id',currentEnvironmentId:'dev-id',onApiKeyChange(){}});
 const selectors=[];const visit=node=>{if(!node||typeof node!=='object')return;if(Array.isArray(node)){node.forEach(visit);return;}if(node.props?.onValueChange)selectors.push(node.props);visit(node.props?.children);};visit(tree);
 assert.equal(selectors[0].value,'staging');
});

test('create uses the available name displayed in the selector',async()=>{
 const calls=[];
 const handler=loadUIHandler('components/apps/AppEnvironments.tsx','handleCreate',{
  selectedNewEnvName:'staging',newEnvName:'development',appId:'owned-app',
  environmentsAPI:{create:async(app,payload)=>{calls.push({app,payload});return {}; }},
  setCreating(){},setCreateOpen(){},refetch(){},setApiKeyDialog(){},toast:{success(){},error(){}},extractErrorMessage:()=>'',
 });
 await handler();assert.deepEqual(calls.map(call=>JSON.parse(JSON.stringify(call))),[{app:'owned-app',payload:{name:'staging'}}]);
});
