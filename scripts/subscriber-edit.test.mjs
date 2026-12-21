import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUIHandler} from './ui-render-helper.mjs';

function edit(user) {
  let data, editing, open;
  const handler=loadUIHandler('components/AppUsers.tsx','handleEditClick',{
    setFormData:value=>data=value,setEditingUser:value=>editing=value,setShowAddForm:value=>open=value,getBrowserTimezone:()=> 'UTC',
  });
  handler(user);
  return {data:JSON.parse(JSON.stringify(data)),editing,open};
}

test('editing a subscriber preserves notification preferences outside the basic form',()=>{
  const preferences={email_enabled:false,push_enabled:true,sms_enabled:false,slack_enabled:true,discord_enabled:true,whatsapp_enabled:true,dnd:false,daily_limit:12,
    categories:{marketing:{enabled:false,enabled_channels:['email']}},throttle:{email:{max_per_hour:3,max_per_day:12}},quiet_hours:{enabled:false,start:'22:00',end:'07:00'}};
  const result=edit({user_id:'owned-user',email:'local@example.test',preferences});
  assert.deepEqual(result.data.preferences,preferences,'opening a basic edit must not discard saved channel/category/throttle settings');
  assert.equal(result.editing,'owned-user');assert.equal(result.open,true);
});

test('legacy subscribers retain form defaults and inferred quiet hours',()=>{
  const result=edit({user_id:'legacy-user',email:'local@example.test',preferences:{quiet_hours:{start:'21:00',end:'06:00'}}});
  assert.equal(result.data.preferences.quiet_hours.enabled,true);
  assert.equal(result.data.preferences.email_enabled,undefined);
  assert.equal(result.data.timezone,'UTC');assert.equal(result.data.language,'en');
});

test('basic edits preserve nullable and omitted channel overrides',()=>{
  const result=edit({user_id:'inherited-user',email:'local@example.test',preferences:{email_enabled:null,push_enabled:false}});
  assert.equal(result.data.preferences.email_enabled,null);
  assert.equal(result.data.preferences.push_enabled,false);
  assert.equal(Object.hasOwn(result.data.preferences,'sms_enabled'),false);
});
