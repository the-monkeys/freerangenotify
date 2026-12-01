import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';

function appPanel(tab){
 let stateIndex=0;
 const app={app_id:'owned-app',app_name:'Local migration review',api_key:'dashboard:owned-app',admin_user_id:'owner',owner_phone_verified:true,settings:{},role:'owner'};
 const hooks={...React,useState:initial=>{const index=stateIndex++;return [index===0?app:index===1?false:typeof initial==='function'?initial():initial,()=>{}]},useRef:value=>({current:value}),useEffect(){},useCallback:fn=>fn,useMemo:fn=>fn()};
 const Page=loadUI('pages/AppDetail.tsx',{react:hooks,'react-router-dom':{useParams:()=>({id:'owned-app'}),useNavigate:()=>()=>{},useSearchParams:()=>[new URLSearchParams({tab}),()=>{}]},'../services/api':{},'../contexts/AuthContext':{useAuth:()=>({user:{user_id:'owner'}})},'../contexts/AppNavContext':{useAppNav:()=>({setAppId(){},setAppName(){},setUnreadCount(){}})},'../hooks/use-api-query':{useApiQuery:()=>({data:null})}}).default;
 const page=Page(),tree=page.type(page.props),nodes=[];
 const visit=node=>{if(!node||typeof node!=='object')return;if(Array.isArray(node)){node.forEach(visit);return}nodes.push(node);visit(node.props?.children)};visit(tree);
 return nodes;
}

test('saved WhatsApp route shows Upcoming without mounting remote account or template controls',()=>{
 const nodes=appPanel('whatsapp');
 assert.equal(nodes.filter(node=>node.props?.apiKey||node.props?.onWhatsAppLoaded||node.props?.appId&&node.props?.onChanged).length,0);
 assert.ok(nodes.some(node=>typeof node.props?.children==='string'&&node.props.children.includes('Upcoming')));
});
test('application settings reach MSG91 setup without Twilio credential editors',()=>{
 const nodes=appPanel('settings');
 assert.ok(nodes.some(node=>node.props?.channel==='sms'&&node.props?.appId==='owned-app'));
 assert.equal(nodes.filter(node=>['waAccountSid','waAuthToken','waFromNumber','smsAccountSid','smsAuthToken','smsFromNumber'].includes(node.props?.id)).length,0);
});
test('opening Notifications does not read retired Twilio or unsupported WhatsApp template APIs',async()=>{
 const calls=[];
 const services=new Proxy({},{get:(_target,name)=>new Proxy({},{get:(_inner,method)=>async()=>{calls.push(`${String(name)}.${String(method)}`);return {}}})});
 const query={useApiQuery:(fn,_deps,options)=>{if(options?.enabled!==false)Promise.resolve(fn()).catch(()=>{});return {data:null,loading:false,error:null,refetch(){}}},mutateApiQueryCache(){}};
 const auth={useAuth:()=>({user:{user_id:'owner',phone_verified:true}})};
 const Component=loadUI('components/AppNotifications.tsx',{
  '../services/api':services,'../../services/api':services,'../hooks/use-api-query':query,'../../hooks/use-api-query':query,
  '../hooks/use-billing-state':{useBillingState:()=>({usage:null,billingEnabled:false,loading:false})},
  '../contexts/AuthContext':auth,'../../contexts/AuthContext':auth,
 },{AbortController,URL,URLSearchParams,Blob}).default;
 renderToStaticMarkup(React.createElement(Component,{apiKey:'dashboard:owned-app',ownerPhoneVerified:true,ownerUserId:'owner'}));
 await new Promise(resolve=>setImmediate(resolve));
 assert.ok(calls.includes('notificationsAPI.list'));
 assert.equal(calls.filter(name=>name.startsWith('twilio')||name.startsWith('whatsappTemplatesAPI')).length,0,calls.join(', '));
});

test('SMS onboarding guides registered setup and existing subscribers instead of sending a newly invented template',()=>{
 const hooks={...React,useState:initial=>React.useState(initial==='email'?'sms':initial)};
 const Wizard=loadUI('components/SetupWizard.tsx',{'../services/api':{},react:hooks,'react-router-dom':{Link:({to,children,...props})=>React.createElement('a',{...props,href:to},children)}}).SetupWizard;
 const html=renderToStaticMarkup(React.createElement(Wizard,{appId:'owned-app',apiKey:'dashboard:owned-app',onComplete(){}}));
 assert.match(html,/href="\/apps\/owned-app\?tab=settings"/);
 assert.match(html,/href="\/apps\/owned-app\?tab=notifications"/);
 assert.match(html,/verified phone/i);assert.match(html,/SMS.*OTP/s);assert.match(html,/subscriber.*phone/i);
 assert.doesNotMatch(html,/>Next →<\/button>/);
});
