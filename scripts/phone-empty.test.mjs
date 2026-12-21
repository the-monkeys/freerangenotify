import assert from 'node:assert/strict';
import test from 'node:test';
import {React,loadUI,loadUIHandler,renderToStaticMarkup} from './ui-render-helper.mjs';

test('mounting an empty phone input does not invent a phone number',()=>{
  const effects=[],changes=[];
  const {PhoneInput}=loadUI('components/PhoneInput.tsx',{react:{...React,useEffect:effect=>effects.push(effect)}});
  renderToStaticMarkup(React.createElement(PhoneInput,{value:'',onChange:value=>changes.push(value)}));
  effects.forEach(effect=>effect());
  assert.deepEqual(changes,[]);
});

test('changing country without a local number keeps the phone empty',()=>{
  const changes=[];
  const change=loadUIHandler('components/PhoneInput.tsx','handleCountryChange',{useCallback:fn=>fn,localNumber:'',onChange:value=>changes.push(value),setSelectedCountry(){},setOpen(){},findCountryByCode:()=>({dialCode:'+1'})});
  change('US');assert.deepEqual(changes,['']);
});

test('clearing a number emits empty while entered numbers retain their country code',()=>{
  const changes=[];
  const change=loadUIHandler('components/PhoneInput.tsx','handleNumberChange',{useCallback:fn=>fn,country:{dialCode:'+91'},onChange:value=>changes.push(value),setLocalNumber(){}});
  for(const value of ['',' () - ','9876543210'])change({target:{value}});
  assert.deepEqual(changes,['','','+919876543210']);
});
