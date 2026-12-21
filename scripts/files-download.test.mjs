import assert from 'node:assert/strict';
import test from 'node:test';
import {createRequire} from 'node:module';
import {loadUIHandler} from './ui-render-helper.mjs';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');

function fixture(mint=async()=>({url:'/v1/files/download/file_fixture?exp=999&sig=local-only'}),clickFailure=false){
 const dom=new JSDOM('',{url:'http://127.0.0.1:3002/'}),downloads=[],errors=[],requests=[];let popupCalls=0;
 dom.window.open=()=>{popupCalls++;return null;};
 dom.window.HTMLAnchorElement.prototype.click=function(){downloads.push({href:this.getAttribute('href'),name:this.download,target:this.target});if(clickFailure)throw Error('controlled link failure');};
 const handler=loadUIHandler('components/AppFiles.tsx','handleDownload',{
  document:dom.window.document,window:dom.window,apiKey:'owned-fixture-app',
  filesAPI:{signedDownloadUrl:async(key,id)=>{requests.push({key,id});return mint(id);}},
  toast:{error:m=>errors.push(m)},extractErrorMessage:e=>e.message,
 });
 return {handler,downloads,errors,requests,document:dom.window.document,popupCalls:()=>popupCalls};
}

test('Files download streams through its signed link even when popups are blocked',async()=>{
 let release;const signed=new Promise(resolve=>release=resolve),f=fixture(()=>signed);
 const sending=f.handler({file_id:'file_fixture',name:'local fixture.txt'});assert.equal(f.downloads.length,0);
 release({url:'/v1/files/download/file_fixture?exp=999&sig=local-only'});await sending;
 assert.deepEqual(f.downloads,[{href:'/v1/files/download/file_fixture?exp=999&sig=local-only',name:'local fixture.txt',target:''}]);
 assert.deepEqual(f.requests,[{key:'owned-fixture-app',id:'file_fixture'}]);assert.equal(f.popupCalls(),0);assert.equal(f.document.querySelectorAll('a').length,0);assert.deepEqual(f.errors,[]);
});

test('failed URL mint reports the error without starting a download',async()=>{
 const f=fixture(async()=>{throw Error('signed URL unavailable');});await f.handler({file_id:'missing',name:'local.txt'});
 assert.deepEqual(f.downloads,[]);assert.equal(f.popupCalls(),0);assert.equal(f.errors.length,1);assert.match(f.errors[0],/signed URL unavailable/);
});

test('download launch failure removes its temporary link and reports the error',async()=>{
 const f=fixture(undefined,true);await f.handler({file_id:'file_fixture',name:'local.txt'});
 assert.equal(f.document.querySelectorAll('a').length,0);assert.equal(f.errors.length,1);assert.match(f.errors[0],/controlled link failure/);
});

test('a later deliberate download keeps its own ID, signed URL and filename',async()=>{
 const f=fixture(async id=>({url:'/v1/files/download/'+id+'?sig=local-only'}));
 await f.handler({file_id:'first',name:'one.txt'});await f.handler({file_id:'second',name:'two.txt'});
 assert.deepEqual(f.downloads.map(d=>[d.href,d.name]),[['/v1/files/download/first?sig=local-only','one.txt'],['/v1/files/download/second?sig=local-only','two.txt']]);
});
