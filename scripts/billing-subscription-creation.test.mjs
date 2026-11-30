import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { runInNewContext } from 'node:vm';
import test from 'node:test';

const require=createRequire(new URL('../ui/package.json',import.meta.url));
const React=require('react'),{renderToStaticMarkup}=require('react-dom/server'),ts=require('typescript');
const source=readFileSync(new URL('../ui/src/components/biz-billing/BizBillingSubscriptions.tsx',import.meta.url),'utf8');
function render(status){
 const exported={};
 const load=name=>{
  if(name==='react'||name==='react/jsx-runtime')return require(name);
  if(name==='../../services/api')return {bizBillingAPI:{}};
  if(name==='../ui/button')return {Button:({children,disabled,type})=>React.createElement('button',{disabled,type},children)};
  if(name==='./BillingForm')return {BillingCard:({children})=>React.createElement('section',null,children),formatBillingAmount:()=> 'INR 100.00'};
  if(name==='./useBizBillingResource')return {useBizBillingResource:()=>({data:{data:[{id:'pending-sub',status,user_id:'synthetic-customer'}]},loading:false,retry(){}})};
  if(name==='./BillingActions')return {useBillingActions:()=>({pending:false}),BillingActionNotice:()=>null};
  if(name==='./shared')return {statusBadge:value=>React.createElement('span',null,value)};
  if(name==='../ui/dialog')return {Dialog:()=>null};
  return {};
 };
 runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,jsx:ts.JsxEmit.ReactJSX,target:ts.ScriptTarget.ES2022}}).outputText,{exports:exported,require:load});
 return renderToStaticMarkup(React.createElement(exported.default,{apiKey:'local-test',appId:'test-app',canManage:true}));
}
test('an uncertain subscription creation cannot be changed or canceled as a completed subscription',()=>{
 const html=render('creating');
 assert.match(html,/<button[^>]*disabled=""[^>]*>Change plan \/ quantity<\/button>/);
 assert.doesNotMatch(html,/>Cancel at period end<\/button>/);
 assert.match(html,/role="status"[^>]*>Creation is pending/);
});
test('existing active subscriptions retain their management controls',()=>{
 const html=render('active');
 assert.match(html,/<button>Change plan \/ quantity<\/button>/);
 assert.match(html,/<button>Pause<\/button>/);
 assert.match(html,/<button>Cancel at period end<\/button>/);
});
