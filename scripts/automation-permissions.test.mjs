import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI, React, renderToStaticMarkup} from './ui-render-helper.mjs';

const storage = {getItem:key=>key==='last_app_id'?'cedar':'dashboard:cedar'};
for (const [file,label] of [['topics/TopicsList','Topic'],['schedules/SchedulesList','Schedule']]) {
  for (const role of ['viewer','editor','owner','admin','unknown']) {
    test(label+' list permissions for '+role,()=>{
      const canWrite = ['owner','admin','editor'].includes(role);
      const row = {id:'one',name:'Cedar dispatch',key:'dispatch',status:'inactive',workflow_trigger_id:'sort',cron:'0 9 * * *',target_type:'all'};
      const data = {role,app_id:'cedar',topics:[row],schedules:[row],workflows:[{id:'workflow',trigger_id:'sort',name:'Sort'}],total:1};
      const Page = loadUI('pages/'+file+'.tsx',{
        '../../contexts/AuthContext':{useAuth:()=>({user:{user_id:'member'}})},
        '../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>({data,loading:false})},
        'react-router-dom':{Link:({children})=>React.createElement('a',null,children)},
      },{localStorage:storage}).default;
      for (const props of [{embedded:true,apiKey:'dashboard:cedar',canWrite},{}]) {
        const html=renderToStaticMarkup(React.createElement(Page,props));
        assert.match(html,/Cedar dispatch/);
        assert.equal(html.includes('New '+label),canWrite);
        assert.match(html,/Actions for Cedar dispatch/);
      }
    });
  }
}
