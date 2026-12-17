import assert from 'node:assert/strict';
import test from 'node:test';
import {createRequire} from 'node:module';
import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');

function verification() {
 const View=loadUI('pages/VerifyOTP.tsx',{
  react:{...React,useEffect(){},useState:initial=>[initial===30?0:initial,()=>{}],useRef:current=>({current})},
  'react-router-dom':{useLocation:()=>({state:{email:'amara@example.com'}}),useNavigate:()=>()=>{},Link:'a'},
  '../contexts/AuthContext':{useAuth:()=>({})},
 }).default;
 return new JSDOM(renderToStaticMarkup(React.createElement(View))).window.document;
}

test('email verification labels every digit in order and keeps numeric keyboard support',()=>{
 const doc=verification();
 const fields=Array.from(doc.querySelectorAll('input'));
 assert.equal(fields.length,6);
 for(const [index,el] of fields.entries()){
  assert.equal(el.getAttribute('aria-label'), 'Digit '+(index+1)+' of 6');
  assert.equal(el.inputMode,'numeric');
  assert.equal(el.maxLength,1);
  assert.match(el.className,/min-w-11/);
 }
 assert.equal(doc.querySelector('[role="group"]').getAttribute('aria-label'),'Email verification code');
});

test('verify, resend and change email are reachable touch actions',()=>{
 const doc=verification();
 const actions=Array.from(doc.querySelectorAll('button,a'));
 assert.equal(actions.length,3);
 for(const a of actions)assert.match(a.className,/min-h-11/,a.textContent);
 assert.ok(doc.querySelector('button').disabled);
});
