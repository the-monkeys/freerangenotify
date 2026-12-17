import assert from 'node:assert/strict';import test from 'node:test';import{loadUI,React}from'./ui-render-helper.mjs';
const webhooks={'Saved destination':'https://local.example.test'};
function renderAppTab(tab,role,userId){
 let state=0;const calls=[],app={app_id:'owned-app',app_name:'Local provider review',api_key:'dashboard:owned-app',admin_user_id:'owner',settings:{},role};
 const hooks={...React,useState:initial=>{const i=state++;return[i===0?app:i===1?false:typeof initial==='function'?initial():initial,()=>{}]},useRef:v=>({current:v}),useEffect(){},useCallback:fn=>fn,useMemo:fn=>fn()};
 const Page=loadUI('pages/AppDetail.tsx',{react:hooks,'react-router-dom':{useParams:()=>({id:'owned-app'}),useNavigate:()=>()=>{},useSearchParams:()=>[new URLSearchParams({tab}),()=>{}]},'../services/api':{},'../contexts/AuthContext':{useAuth:()=>({user:{user_id:userId}})},'../contexts/AppNavContext':{useAppNav:()=>({setAppId(){},setAppName(){},setUnreadCount(){}})},'../hooks/use-api-query':{useApiQuery:()=>({data:null})},'../hooks/use-app-providers':{useAppProviders:id=>{calls.push(id);return{webhooks,loading:true,error:"controlled unavailable",refetch(){}}}}}).default;
 const page=Page(),tree=page.type(page.props),props=[];function visit(n){if(!n||typeof n!=='object')return;if(Array.isArray(n)){n.forEach(visit);return;}if(n.props)props.push(n.props);visit(n.props?.children);}visit(tree);
 return {calls,props};
}
for(const tab of ['notifications','templates'])test(`${tab} receives the current shared provider query instead of a one-time endpoint snapshot`,()=>{
 const {calls,props}=renderAppTab(tab,'owner','owner');
 const matches=props.filter(p=>p.apiKey==='dashboard:owned-app'&&p.webhooks);
 assert.deepEqual(calls,['owned-app']);assert.equal(matches.length,1);assert.equal(matches[0].webhooks,webhooks);if(tab==='notifications'){assert.equal(matches[0].appId,'owned-app');assert.equal(matches[0].providersLoading,true);assert.equal(matches[0].providersError,'controlled unavailable');}
});
test('Provider management follows explicit app roles and supports legacy owner metadata',()=>{
 for(const [role,userId,canManage] of [['owner','owner',true],['admin','member',true],['editor','member',false],['viewer','member',false],[undefined,'owner',true],[undefined,'member',false]]){
  const {props}=renderAppTab('providers',role,userId);
  assert.equal(props.find(p=>p.appId==='owned-app'&&Object.hasOwn(p,'canManage'))?.canManage,canManage);
 }
});
test('messaging tabs receive the existing editor and viewer access rules',()=>{
 for(const tab of ['users','templates','notifications','files']){
  for(const [role,canWrite] of [['viewer',false],['editor',true]]){
   const {props}=renderAppTab(tab,role,'member');
   assert.equal(props.find(p=>p.apiKey==='dashboard:owned-app'&&Object.hasOwn(p,'canWrite'))?.canWrite,canWrite);
  }
 }
});
test('Providers uses the same scoped query as Notifications',()=>{
 const calls=[],hooks={...React,useState:initial=>[initial,()=>{}],useMemo:fn=>fn(),useCallback:fn=>fn()};
 const Component=loadUI('components/apps/AppProviders.tsx',{react:hooks,'../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>({data:[],loading:false,refetch(){}})},'../../hooks/use-app-providers':{useAppProviders:id=>{calls.push(id);return{providers:[],loading:false,error:null,refetch(){}}}}}).default;
 Component({appId:'owned-app',canManage:true});assert.deepEqual(calls,['owned-app']);
});

for (const [role,user,owner,manager] of [
 ['owner','owner',true,true], ['admin','member',false,true], ['editor','member',false,false],
 ['viewer','member',false,false], [undefined,'owner',true,true], [undefined,'member',false,false],
]) {
 test('privileged app panels for '+(role||'legacy '+user),()=>{
   const integration=renderAppTab('integration',role,user).props;
   assert.ok(integration.some(p=>p.href==='/docs/getting-started'));
   assert.equal(integration.some(p=>p['aria-label']==='Copy API key'),owner);
   assert.equal(integration.some(p=>p.id==='apiKey'),owner);
   for(const title of ['Regenerate API Key','Delete Application']){
     assert.equal(integration.some(p=>p.title===title),owner);
   }
   const settings=renderAppTab('settings',role,user).props;
   assert.equal(settings.some(p=>p.onSubmit!=null),manager);
   assert.equal(settings.some(p=>p.channel==='sms'),manager);
   const imports=renderAppTab('import',role,user).props;
   assert.equal(imports.some(p=>p.appId==='owned-app'&&p.appName),manager);
 });
}
