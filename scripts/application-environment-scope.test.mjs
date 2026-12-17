import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,React} from './ui-render-helper.mjs';

// Exercise the actual page's panel binding; replace only router/auth/query boundaries.
function panelKeys(tab,environment, inspect = () => {}, workflows = []){
 let stateIndex=0;
 const app={app_id:'owned-app',app_name:'Local scope review',api_key:'dashboard:owned-app',settings:{validation_url:'https://example.invalid/check'},role:'owner'};
 const hooks={...React,useState:initial=>{const index=stateIndex++;return [index===0?app:index===1?false:index===6?app.settings:typeof initial==='function'?initial():initial,()=>{}];},useRef:value=>({current:value}),useEffect(){},useCallback:fn=>fn,useMemo:fn=>fn()};
 const Page=loadUI('pages/AppDetail.tsx',{
  react:hooks,'react-router-dom':{useParams:()=>({id:'owned-app'}),useNavigate:()=>()=>{},useSearchParams:()=>[new URLSearchParams({tab,...environment?{environment}:{}}),()=>{}]},
  '../services/api':{},'../contexts/AuthContext':{useAuth:()=>({user:{user_id:'owner'}})},
  '../contexts/AppNavContext':{useAppNav:()=>({setAppId(){},setAppName(){},setUnreadCount(){}})},
  '../hooks/use-api-query':{useApiQuery:()=>({data:{workflows}})},
 }).default;
 const page=Page();const tree=page.type(page.props);const keys=[];
 const visit=node=>{if(!node||typeof node!=='object')return;if(Array.isArray(node)){node.forEach(visit);return;}if(node.props)inspect(node);if(node.props?.apiKey)keys.push(node.props.apiKey);visit(node.props?.children);};visit(tree);return keys;
}
for(const tab of ['templates','users','notifications','files','digest-rules','topics','workflows','schedules']){
 test(`${tab} receives the selected environment reference`,()=>assert.deepEqual(panelKeys(tab,'development-id'),['dashboard:owned-app:development-id']));
 test(`${tab} retains the default application reference on existing saved routes`,()=>assert.deepEqual(panelKeys(tab,''),['dashboard:owned-app']));
}

test('template collection caches are separate between default and selected environments',()=>{
 const keys=[];
 const hooks={...React,useState:initial=>[typeof initial==='function'?initial():initial,()=>{}],useRef:value=>({current:value}),useEffect(){},useMemo:fn=>fn(),useCallback:fn=>fn};
 const Component=loadUI('components/AppTemplates.tsx',{react:hooks,'react-router-dom':{useNavigate:()=>()=>{}},'../services/api':{},'../../services/api':{},'../contexts/AuthContext':{},'../../contexts/AuthContext':{},'../hooks/use-api-query':{useApiQuery:(_fn,_deps,options)=>{keys.push(options.cacheKey);return {data:null,loading:false};}}}).default;
 Component({appId:'owned-app',apiKey:'dashboard:owned-app'});
 Component({appId:'owned-app',apiKey:'dashboard:owned-app:development-id'});
 assert.notEqual(keys[0],keys[1],'an environment switch can display another environment from a fresh cache');
});

test('Library loading and return navigation retain the selected environment',async()=>{
 const effects=[],calls=[],navigation=[];
 const hooks={...React,useState:initial=>[typeof initial==='function'?initial():initial,()=>{}],useRef:value=>({current:value}),useEffect:fn=>effects.push(fn),useMemo:fn=>fn(),useCallback:fn=>fn};
 const Page=loadUI('pages/TemplateLibrary.tsx',{react:hooks,'react-router-dom':{useNavigate:()=>path=>navigation.push(path),useParams:()=>({id:'owned-app'}),useSearchParams:()=>[new URLSearchParams('environment=development-id')]},
 '../services/api':{applicationsAPI:{get:async()=>({app_id:'owned-app',app_name:'Local scope',api_key:'dashboard:owned-app'})},templatesAPI:{getLibrary:async key=>{calls.push(key);return {templates:[]};}}},
 '../contexts/AppNavContext':{useAppNav:()=>({setAppId(){},setAppName(){}})},
 },{localStorage:{setItem(){}},window:{dispatchEvent(){}},CustomEvent:class{},URLSearchParams}).default;
 const tree=Page();effects.forEach(fn=>fn());await new Promise(resolve=>setImmediate(resolve));
 assert.deepEqual(calls,['dashboard:owned-app:development-id']);
 const visit=node=>{if(!node||typeof node!=='object')return;if(Array.isArray(node)){node.forEach(visit);return;}const children=node.props?.children;if(Array.isArray(children)&&children.includes('Back to Templates'))node.props.onClick();visit(children);};visit(tree);
 assert.deepEqual(navigation,['/apps/owned-app?tab=templates&environment=development-id']);
});


test('Save Configuration remains a full height action at desktop widths', () => {
 const nodes = [];
 panelKeys('settings', '', node => nodes.push(node));
 const save = nodes.find(node => node.props.type === 'submit' && node.props.children === 'Save Configuration');
 assert.ok(save);
 assert.match(save.props.className || '', /(?:^| )min-h-11(?: |$)/);
});

test('settings save, fields and toggle labels provide large targets on small screens', () => {
 const nodes = [];
 panelKeys('settings', '', node => nodes.push(node));
 const form = nodes.find(n => n.type === 'form' && n.props.onSubmit);
 assert.ok(form);
 for (const target of ['input', 'select-trigger', 'button']) {
  assert.ok(form.props.className.includes('max-lg:[&_[data-slot='+target+']]:min-h-11'), target);
 }
 const labels = nodes.filter(n => /^(enableWebhooks|enableAnalytics|emailEnabled|pushEnabled|smsEnabled|whatsappEnabled)$/.test(n.props.htmlFor));
 assert.equal(labels.length, 6);
 for (const label of labels) assert.match(label.props.className, /max-lg:min-h-11/);
 for (const id of ['validationMethod', 'tokenPlacement']) {
  assert.ok(nodes.some(node => node.props.htmlFor === id), id);
  assert.ok(nodes.some(node => node.props.id === id), id);
 }
});


test('user creation can only select a workflow from this application', () => {
 const nodes = [];
 panelKeys('settings','',node => nodes.push(node),[
  {app_id:'source', id:'linked', name:'Linked reading', trigger_id:'other'},
  {app_id:'owned-app', id:'local', name:'Local reading', trigger_id:'mine'},
 ]);
 assert.ok(nodes.some(n => n.props.value === 'mine'));
 assert.ok(!nodes.some(n => n.props.value === 'other'));
});

test('workflow choices prefer the current app reference without mutating the read-only catalog', () => {
 const {localWorkflows} = loadUI('lib/dashboardScope.ts');
 const rows = [{app_id:'cedar',id:'one'},{app_id:'willow',id:'two'},{id:'legacy'}];
 for (const key of ['dashboard:cedar','dashboard:cedar:development']) {
  assert.deepEqual(localWorkflows(rows,key,'willow'), [rows[0],rows[2]]);
 }
 assert.deepEqual(localWorkflows(rows,null,'willow'), [rows[1],rows[2]]);
 assert.equal(rows.length,3);
});

test('settings scope long provider names and dropdown options to the field width',()=>{
 const nodes=[];
 panelKeys('settings','',n=>nodes.push(n),[{trigger_id:'new_order',name:'New order',app_id:'owned-app'}]);
 for(const id of ['validationMethod','tokenPlacement','emailProvider']){
  const trigger=nodes.find(n=>n.props.id===id);
  assert.match(trigger.props.className||'',/w-full/,id);
  assert.match(trigger.props.className,/whitespace-normal/,id);
 }
 const menus=nodes.filter(n=>n.props.position==='popper');
 assert.ok(menus.length>=3);
 for (const menu of menus) assert.match(menu.props.className,/min-h-11/);
});
