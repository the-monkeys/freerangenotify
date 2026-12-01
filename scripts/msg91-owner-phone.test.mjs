import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUIHandler} from './ui-render-helper.mjs';

function gate(user,ownerPhoneVerified,ownerUserId='owner') {
 const state={dialogs:[],errors:[]};
 state.check=loadUIHandler('components/AppNotifications.tsx','checkVerificationAndBlock',{
  useCallback:fn=>fn,user,ownerPhoneVerified,ownerUserId,
  setIsVerifyDialogOpen:value=>state.dialogs.push(value),toast:{error:message=>state.errors.push(message)},
 });
 return state;
}

test('verified application owner permits SMS for an unverified team member',()=>{
 const state=gate({user_id:'editor',phone_verified:false},true);
 assert.equal(state.check('sms'),false);assert.deepEqual(state.dialogs,[]);
});
test('verified team member cannot bypass an unverified application owner',()=>{
 const state=gate({user_id:'editor',phone_verified:true},false);
 assert.equal(state.check('sms'),true);assert.deepEqual(state.dialogs,[]);
 assert.match(state.errors.join(' '),/owner/i);
});
test('unverified owner can open their own phone verification',()=>{
 const state=gate({user_id:'owner',phone_verified:false},false);
 assert.equal(state.check('sms'),true);assert.deepEqual(state.dialogs,[true]);
});
test('missing owner status fails closed without asking a member to verify themselves',()=>{
 const state=gate({user_id:'editor',phone_verified:true},undefined);
 assert.equal(state.check('sms'),true);assert.deepEqual(state.dialogs,[]);
 assert.match(state.errors.join(' '),/status|reload|unavailable/i);
});
test('email remains available independently of phone verification',()=>{
 const state=gate({user_id:'editor',phone_verified:false},false);
 assert.equal(state.check('email'),false);assert.deepEqual(state.dialogs,[]);
});
test('WhatsApp remains unavailable even with a verified account',()=>{
 const state=gate({user_id:'owner',phone_verified:true},true);
 assert.equal(state.check('whatsapp'),true);assert.deepEqual(state.dialogs,[]);
 assert.match(state.errors.join(' '),/upcoming|unavailable/i);
});
test('successful phone proof refreshes the application before closing verification',async()=>{
 const events=[];
 const verify=loadUIHandler('components/VerifyPhoneDialog.tsx','handleVerifyOTP',{
  otpCode:'123456',phone:'+919876543210',setLoading(){},setError(){},resetForm(){events.push('reset')},
  authExtendedAPI:{verifyPhoneOTP:async()=>events.push('proof')},fetchCurrentUser:async()=>events.push('profile'),
  onVerified:async()=>events.push('application'),onOpenChange:()=>events.push('close'),toast:{success(){},error(){}},
 });
 await verify({preventDefault(){}});
 assert.deepEqual(events,['proof','profile','application','reset','close']);
});
test('application refresh failure does not present a successful phone proof as invalid',async()=>{
 const events=[];
 const verify=loadUIHandler('components/VerifyPhoneDialog.tsx','handleVerifyOTP',{
  otpCode:'123456',phone:'+919876543210',setLoading(){},setError(value){if(value)events.push('error')},resetForm(){events.push('reset')},
  authExtendedAPI:{verifyPhoneOTP:async()=>events.push('proof')},fetchCurrentUser:async()=>events.push('profile'),
  onVerified:async()=>{events.push('application');throw new Error('offline')},onOpenChange:()=>events.push('close'),
  toast:{success(){},error(){events.push('invalid')},warning(){events.push('reload')}},
 });
 await verify({preventDefault(){}});
 assert.deepEqual(events,['proof','profile','application','reload','reset','close']);
});
