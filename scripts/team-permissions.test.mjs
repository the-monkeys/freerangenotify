import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI, React, renderToStaticMarkup} from './ui-render-helper.mjs';

for (const canManage of [undefined, false, true]) {
 test('team access, canManage=' + canManage, () => {
   let queries = 0;
   const AppTeam = loadUI('components/apps/AppTeam.tsx', {
     '../../services/api': {},
     '../../hooks/use-api-query': {useApiQuery() {
       queries++;
       return {data:[{membership_id:'one',user_email:'elena@example.com',role:'viewer'}]};
     }},
   }).default;
   const html = renderToStaticMarkup(React.createElement(AppTeam, {appId:'app',canManage}));
   if (canManage) {
     assert.equal(queries,1);
     assert.match(html,/Change role for elena@example.com/);
     assert.match(html,/Remove elena@example.com from team/);
     assert.match(html,/Invite/);
   } else {
     assert.equal(queries,0);
     assert.match(html,/owner or admin/i);
     assert.doesNotMatch(html,/elena@example.com|>Invite<|>Retry</);
   }
 });
}

test('team invite and saved role menus both give options a touch-sized row',()=>{
 let menus=0;
 const Page=loadUI('components/apps/AppTeam.tsx',{
  '../../services/api':{},
  '../../hooks/use-api-query':{useApiQuery:()=>({data:[{membership_id:'one',user_email:'elena@example.com',role:'viewer'}]})},
  '../ui/select':{
    Select:({children})=>children,SelectTrigger:()=>null,SelectValue:()=>null,SelectItem:()=>null,
    SelectContent:({className})=>{assert.match(className||'',/min-h-11/);menus++;return null},
  },
 }).default;
 renderToStaticMarkup(React.createElement(Page,{appId:'app',canManage:true}));
 assert.equal(menus,2);
});
