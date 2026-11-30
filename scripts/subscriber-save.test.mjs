import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUIHandler} from './ui-render-helper.mjs';

function exercise(editingUser,write) {
  const states=[];
  const save=loadUIHandler('components/AppUsers.tsx','handleUpdateUser',{
    editingUser,apiKey:'owned-reference',formData:{email:'local@example.test',full_name:'Local subscriber',preferences:{email_enabled:true}},
    usersAPI:{create:write,update:write},subscriberSaveInFlight:{current:false},setSavingUser:value=>states.push(value),
    setEditingUser(){},setShowAddForm(){},setFormData(){},fetchUsers(){},getBrowserTimezone:()=> 'UTC',toast:{success(){},error(){}},console:{error(){}},extractErrorMessage:()=> 'Local test error',
  });
  return {save:()=>save({preventDefault(){}}),states};
}
for(const editing of [null,'owned-subscriber'])test(`one pending subscriber ${editing?'update':'creation'} sends one request`,async()=>{
  let calls=0,release;const pending=new Promise(resolve=>release=resolve);
  const action=exercise(editing,async()=>{calls++;await pending;});
  const first=action.save(),duplicate=action.save();release();await Promise.all([first,duplicate]);
  assert.equal(calls,1);assert.deepEqual(action.states,[true,false]);
  await action.save();assert.equal(calls,2,'a later intentional save is allowed');
});
test('subscriber save failures release the form for retry',async()=>{
  let calls=0;const action=exercise(null,async()=>{if(++calls===1)throw new Error('local failure');});
  await action.save();await action.save();assert.equal(calls,2);assert.deepEqual(action.states,[true,false,true,false]);
});
