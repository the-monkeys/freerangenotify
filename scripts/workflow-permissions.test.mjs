import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const storage = {getItem: () => null};
const router = {useParams: () => ({}), useNavigate: () => () => {}, useSearchParams: () => [new URLSearchParams('scope=dashboard%3Acedar')]};
const workflow = {id:'draft',name:'Cedar Sort',app_id:'cedar',status:'draft',steps:[],trigger_id:'cedar_sort'};
const execution = {id:'run',workflow_id:'draft',app_id:'cedar',status:'running',user_id:'courier',step_results:{},payload:{},started_at:'2026-12-02T10:00:00Z'};

for (const role of ['viewer','owner','editor','admin','unknown']) {
  test('workflow controls for '+role, () => {
    const allowed = ['owner','admin','editor'].includes(role);
    const mock = {
      'react-router-dom':router, '../../services/api':{},
      '../../contexts/AuthContext':{useAuth:()=>({user:{user_id:'member'}})},
      '../../hooks/use-api-query':{useApiQuery:()=>({data:{role, app_id:'cedar',workflows:[workflow],executions:[execution],total:1},loading:false})},
    };
    const render = (file,props={}) => renderToStaticMarkup(React.createElement(
      loadUI('pages/workflows/'+file+'.tsx',mock,{localStorage:storage}).default,props));
    for(const embedded of [false,true]){
      const list = render('WorkflowsList',embedded?{embedded,apiKey:'dashboard:cedar',appId:'cedar',canWrite:allowed}:{});
      assert.match(list,/Cedar Sort/);
      assert.match(list,/Execution History/);
      assert.equal(list.includes('New Workflow'),allowed);
      assert.equal(list.includes('Toggle Cedar Sort'),allowed);
      assert.equal(list.includes('Actions for Cedar Sort'),allowed);
    }
    const history=render('WorkflowExecutions');
    assert.match(history,/Expand execution run/);
    assert.equal(history.includes('Cancel execution run'),allowed);
    assert.equal(render('WorkflowBuilder').includes('Save Draft'),allowed);
  });
}
