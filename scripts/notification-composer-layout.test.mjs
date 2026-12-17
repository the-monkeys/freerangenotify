import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI, React} from './ui-render-helper.mjs';

function composer(enableSchedules = false, repeat = false, confirm = false, populated = false, webhookFixture) {
  const query = {useApiQuery: (_fn,_deps,options) => ({
    data: options?.cacheKey?.startsWith('templates-list-') && webhookFixture
      ? {templates:webhookFixture.templates}
      : options?.cacheKey?.startsWith('workflows-list-')
      ? {workflows:['active','inactive','draft'].map(status=>({app_id:'cedar',id:status,name:'Parcel updates',trigger_id:'parcel_'+status,status}))}
      : populated && options?.cacheKey?.startsWith('notifs-')
        ? {notifications:[{notification_id:'receipt-1',user_id:'maya',channel:'in_app',status:'sent',content:{title:'Workshop confirmation',body:'Message details'}}],total:1}
        : null,
    loading:false, error:null, refetch(){},
  })};
  const auth = {useAuth:()=>({user:{user_id:'owner',phone_verified:true}})};
  const hooks = {...React, useState:initial=>[typeof initial==='function'?initial():initial,()=>{}],
    useRef:value=>({current:value}),useEffect(){},useCallback:fn=>fn,useMemo:fn=>fn(),useId:()=> 'composer'};
  // Open only the composer. Inspect all three tab definitions before Radix hides inactive panels.
  const Page = loadUI('components/AppNotifications.tsx', {
    react:hooks, '../services/api':{}, '../hooks/use-api-query':query,
    '../hooks/use-billing-state':{useBillingState:()=>({usage:null,billingEnabled:false,loading:false})},
    '../contexts/AuthContext':auth,
  },{AbortController,URL,URLSearchParams,Blob}).default;
  let slot=0;
  const state=new Map();
  hooks.useState=initial=>{
    const i=slot++;
    if (!state.has(i)) state.set(i,typeof initial==='function'?initial():initial);
    return [state.get(i),value=>state.set(i,value)];
  };
  function render() {
    slot=0;
    const nodes=[];
    function walk(n){
      if(Array.isArray(n)) return n.forEach(walk);
      if (!n?.props) return;
      nodes.push(n);
      walk(n.props.children);
    }
    walk(Page({apiKey:'dashboard:cedar',appId:'cedar',ownerPhoneVerified:true,webhooks:webhookFixture?.providers}));
    return nodes;
  }
  render().find(n=>n.props.children==='Create Notification').props.onClick();
  if (webhookFixture) return render;
  if (enableSchedules) {
    const toggles = render().filter(n=>n.type==='button' && React.Children.toArray(n.props.children)
      .some(child=>React.Children.toArray(child.props?.children).some(text=>typeof text==='string' && text.includes('Schedule for later'))));
    assert.equal(toggles.length, 3);
    toggles.forEach(n=>n.props.onClick());
    if (repeat) render().find(n=>n.type==='button' && React.Children.toArray(n.props.children)
      .some(child=>React.Children.toArray(child.props?.children).includes('Repeat'))).props.onClick();
  }
  if (confirm) {
    const picker=render().find(n=>n.props.onValueChange && React.Children.toArray(n.props.children).some(child=>child.props?.id==='broadcastWorkflow'));
    picker.props.onValueChange('parcel_active');
    const form=render().find(n=>n.type==='form' && n.props.onSubmit?.name==='handleBroadcastSubmit');
    form.props.onSubmit({preventDefault(){}});
  }
  return render();
}

test('all three send modes constrain long choices, align fields and keep tabs touch sized', () => {
  const nodes=composer();
  for(const id of ['quickPriority','quickTemplate','advancedChannel','advancedPriority','sendWorkflow','broadcastWorkflow','broadcastChannel','broadcastTemplate','broadcastPriority']){
    const control=nodes.find(n=>n.props.id===id);
    assert.ok(control,id);
    for(const token of ['w-full','min-h-11','whitespace-normal','[overflow-wrap:anywhere]']) {
      assert.ok(control.props.className?.includes(token),id+' needs '+token);
    }
  }
  for(const name of ['Quick Send','Bulk Send','Broadcast']){
    assert.ok(nodes.some(n=>n.props.children===name && n.props.className?.includes('min-h-11')),name);
  }
});

test('history filters align with the available column and wrap long selected values', () => {
  const nodes = composer();
  const group = nodes.find(n => n.props['aria-label'] === 'Notification history filters');
  assert.ok(group);
  for (const name of ['Status','Channel','From','To']) {
    const control = nodes.find(n => n.props.id === 'notificationFilter'+name);
    assert.match(control.props.className, /w-full/);
    if (name === 'Status' || name === 'Channel') {
      assert.match(control.props.className, /whitespace-normal/);
    }
  }
});

test('scheduled time fields in all three send modes provide touch sized inputs',()=>{
  const controls=composer(true).filter(n=>n.props.type==='datetime-local');
  assert.equal(controls.length,3);
  for (const field of controls) assert.match(field.props.className||'', /min-h-11/);
});

test('repeat settings have touch sized controls and accurately describe twice-monthly delivery',()=>{
  const nodes=composer(true,true);
  const count=nodes.find(n=>n.props.id==='recurrenceCount');
  assert.match(count.props.className||'', /min-h-11/);
  assert.equal(count.props.min,1);
  assert.ok(nodes.some(n=>n.props.value==='biweekly' && n.props.children==='Twice monthly (1st and 15th)'));
});

test('broadcast confirmation buttons fit narrow phones and remain touch sized',()=>{
  const nodes=composer(false,false,true);
  const group=nodes.find(n=>React.Children.toArray(n.props.children).some(child=>child.props?.children==='Yes, Broadcast'));
  assert.ok(group);
  assert.match(group.props.className,/flex-col/);
  assert.match(group.props.className,/sm:flex-row/);
  for(const control of React.Children.toArray(group.props.children)){
    assert.match(control.props.className||'',/min-h-11/);
    assert.equal(control.props.type,'button');
  }
});

test('workflow menus identify unavailable choices and block inactive and draft workflows',()=>{
 const nodes=composer();
 for(const status of ['active','inactive','draft']){
  const choices=nodes.filter(n=>n.props.value==='parcel_'+status);
  assert.equal(choices.length,2);
  for(const option of choices){
   assert.equal(!!option.props.disabled,status!=='active');
   if(status!=='active')assert.ok(React.Children.toArray(option.props.children).join('').includes(status));
  }
 }
});

test('empty broadcast has no delivery action until a template or workflow is selected',()=>{
 const nodes=composer();
 assert.equal(nodes.find(n=>n.props.children==='Send Broadcast').props.disabled,true);
});

test('notification selection has a 44px target and phone details have room for the recipient',()=>{
 const nodes=composer(false,false,false,true);
 const targets=nodes.filter(n=>n.type==='label'&&React.Children.toArray(n.props.children).some(c=>c.props?.['aria-label']?.startsWith('Select ')&&c.props?.onCheckedChange));
 assert.equal(targets.length,2);
 for(const target of targets)assert.match(target.props.className,/size-11/);
 assert.ok(nodes.some(n=>n.props.className?.includes('max-lg:grid')&&n.props.onClick));
 assert.ok(nodes.some(n=>n.props.children==='maya'&&n.props.className?.includes('overflow-wrap:anywhere')));
});

test('Quick Send shows the pinned provider and never carries a previous template override', () => {
  const providers = { 'Juniper Dispatch': 'https://dispatch.example.test', 'Cedar Events': 'https://events.example.test' };
  const render = composer(false, false, false, false, {
    templates: ['Juniper Dispatch', 'Cedar Events', ''].map((webhook_target, i) => ({
      id: String(i), name: 'update_' + i, app_id: 'cedar', channel: 'webhook', webhook_target,
    })),
    providers,
  });
  const select = id => render().find(n => n.props.onValueChange &&
    React.Children.toArray(n.props.children).some(child => child.props?.id === id)).props;
  const setTemplate = id => select('quickTemplate').onValueChange(id);
  const provider = () => select('quickWebhookTarget');
  const send = () => render().find(n => n.props['aria-busy'] !== undefined &&
    React.Children.toArray(n.props.children).includes('Send Notification')).props;
  setTemplate('0');
  assert.equal(provider().value, 'Juniper Dispatch');
  provider().onValueChange('Cedar Events');
  assert.equal(provider().value, 'Cedar Events');
  delete providers['Cedar Events'];
  assert.equal(provider().value, '');
  assert.equal(send().disabled, true);
  providers['Cedar Events'] = 'https://events.example.test';
  setTemplate('2');
  assert.equal(provider().value, '');
  assert.equal(send().disabled, true);
  setTemplate('1');
  assert.equal(provider().value, 'Cedar Events');
  assert.equal(send().disabled, false);
  delete providers['Cedar Events'];
  assert.equal(send().disabled, false, 'legacy application webhooks are still supported');
  assert.ok(render().some(n => String(n.props.children).includes('outside the current provider list')));
});

test('batch upload reserves room for Close and keeps the whole drop area operable', () => {
  const nodes = composer();
  const dialog = nodes.find(n => n.props.onOpenAutoFocus?.name === 'handleBatchOpenAutoFocus');
  const sample = nodes.find(n => n.props.onClick?.name === 'downloadSampleCSV');
  const input = nodes.find(n => n.props.id === 'batch-file-input');
  assert.match(dialog.props.className, /dialog-close.*min-w-11/);
  assert.match(dialog.props.className, /dialog-close.*min-h-11/);
  assert.match(sample.props.className, /min-h-11/);
  for (const token of ['absolute', 'inset-0', 'h-full', 'w-full']) {
    assert.ok(input.props.className.split(' ').includes(token), token);
  }
  assert.equal(input.props['aria-label'], 'Choose CSV file');
  assert.equal(input.props.accept, '.csv');
  assert.ok(nodes.some(n => n.props.onDrop && n.props.className.includes('focus-within:ring-2')));
});
