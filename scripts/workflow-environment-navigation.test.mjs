import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,React} from './ui-render-helper.mjs';
const scope='dashboard:owned-app:development-id';
const storage={getItem:key=>key==='last_app_id'?'owned-app':'dashboard:owned-app'};
const hooks=effects=>({...React,useId:()=> 'workflow-scope-test',useState:initial=>[typeof initial==='function'?initial():initial,()=>{}],useRef:value=>({current:value}),useEffect:fn=>effects.push(fn),useMemo:fn=>fn(),useCallback:fn=>fn});

test('workflow routes never expose raw credentials or accept malformed dashboard references',()=>{
 const {readDashboardScope,withDashboardScope}=loadUI('lib/dashboardScope.ts');
 assert.equal(withDashboardScope('/workflows/new','frn_dev_private-test-secret'),'/workflows/new');
 assert.equal(readDashboardScope('dashboard:owned-app:development-id:extra'),null);
 assert.equal(readDashboardScope('dashboard:'),null);
});

test('creating a workflow from an environment list carries a non-secret scope reference',()=>{
 const navigation=[];const effects=[];
 const Component=loadUI('pages/workflows/WorkflowsList.tsx',{'./useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true,loading:false})},react:hooks(effects),'react-router-dom':{useNavigate:()=>path=>navigation.push(path),useSearchParams:()=>[new URLSearchParams()]},'../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>({data:{workflows:[]},loading:false})}},{localStorage:storage}).default;
 const tree=Component({apiKey:scope,embedded:true,canWrite:true});
 const visit=node=>{if(!node||typeof node!=='object')return;if(Array.isArray(node)){node.forEach(visit);return;}const children=node.props?.children;if(Array.isArray(children)&&children.includes('New Workflow'))node.props.onClick();visit(children);};visit(tree);
 assert.deepEqual(navigation,['/workflows/new?scope=dashboard%3Aowned-app%3Adevelopment-id']);
});

for(const [query,expected] of [['scope=dashboard%3Aowned-app%3Adevelopment-id',scope],['','dashboard:owned-app']])test(`workflow editor uses ${query?'explicit environment':'existing standalone'} context for API reads`,async()=>{
 const calls=[],effects=[];
 const Component=loadUI('pages/workflows/WorkflowBuilder.tsx',{'./useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true,loading:false})},react:hooks(effects),'react-router-dom':{useParams:()=>({id:'saved-id'}),useNavigate:()=>()=>{},useSearchParams:()=>[new URLSearchParams(query)]},'../../services/api':{workflowsAPI:{get:async key=>{calls.push(key);return {name:'Review',steps:[]};}}}},{localStorage:storage}).default;
 Component();effects.forEach(fn=>fn());await new Promise(resolve=>setImmediate(resolve));assert.deepEqual(calls,[expected]);
});

test('a filtered history URL retains its workflow ID alongside a safe dashboard scope', () => {
 const {withDashboardScope}=loadUI('lib/dashboardScope.ts');
 const history='/workflows/executions?workflow_id=owned-workflow';
 assert.equal(withDashboardScope(history,scope),history+'&scope=dashboard%3Aowned-app%3Adevelopment-id');
 assert.equal(withDashboardScope(history,'frn_private_secret'),history);
});
