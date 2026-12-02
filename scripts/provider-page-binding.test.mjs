import assert from 'node:assert/strict';import test from 'node:test';import{loadUI,React}from'./ui-render-helper.mjs';
const webhooks={'Saved destination':'https://local.example.test'};
for(const tab of ['notifications','templates'])test(`${tab} receives the current shared provider query instead of a one-time endpoint snapshot`,()=>{
 let state=0;const calls=[],app={app_id:'owned-app',app_name:'Local provider review',api_key:'dashboard:owned-app',admin_user_id:'owner',settings:{},role:'owner'};
 const hooks={...React,useState:initial=>{const i=state++;return[i===0?app:i===1?false:typeof initial==='function'?initial():initial,()=>{}]},useRef:v=>({current:v}),useEffect(){},useCallback:fn=>fn,useMemo:fn=>fn()};
 const Page=loadUI('pages/AppDetail.tsx',{react:hooks,'react-router-dom':{useParams:()=>({id:'owned-app'}),useNavigate:()=>()=>{},useSearchParams:()=>[new URLSearchParams({tab}),()=>{}]},'../services/api':{},'../contexts/AuthContext':{useAuth:()=>({user:{user_id:'owner'}})},'../contexts/AppNavContext':{useAppNav:()=>({setAppId(){},setAppName(){},setUnreadCount(){}})},'../hooks/use-api-query':{useApiQuery:()=>({data:null})},'../hooks/use-app-providers':{useAppProviders:id=>{calls.push(id);return{webhooks,loading:true,error:"controlled unavailable",refetch(){}}}}}).default;
 const page=Page(),tree=page.type(page.props),matches=[];function visit(n){if(!n||typeof n!=='object')return;if(Array.isArray(n)){n.forEach(visit);return;}if(n.props?.apiKey==='dashboard:owned-app'&&n.props?.webhooks)matches.push(n);visit(n.props?.children);}visit(tree);
 assert.deepEqual(calls,['owned-app']);assert.equal(matches.length,1);assert.equal(matches[0].props.webhooks,webhooks);if(tab==='notifications'){assert.equal(matches[0].props.appId,'owned-app');assert.equal(matches[0].props.providersLoading,true);assert.equal(matches[0].props.providersError,'controlled unavailable');}
});
test('Providers uses the same scoped query as Notifications',()=>{
 const calls=[],hooks={...React,useState:initial=>[initial,()=>{}],useMemo:fn=>fn(),useCallback:fn=>fn()};
 const Component=loadUI('components/apps/AppProviders.tsx',{react:hooks,'../../services/api':{},'../../hooks/use-api-query':{useApiQuery:()=>({data:[],loading:false,refetch(){}})},'../../hooks/use-app-providers':{useAppProviders:id=>{calls.push(id);return{providers:[],loading:false,error:null,refetch(){}}}}}).default;
 Component({appId:'owned-app'});assert.deepEqual(calls,['owned-app']);
});
