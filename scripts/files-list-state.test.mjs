import assert from 'node:assert/strict';import test from 'node:test';import{createRequire}from'node:module';import{loadUI,loadUIHandler,React,renderToStaticMarkup}from'./ui-render-helper.mjs';const{JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
const file={file_id:'owned-file',name:'Retained file.txt',mime_type:'text/plain',size:12,created_at:'2026-12-02T03:00:00Z'};
function render({error=null,rows=[],loading=false,canWrite=true}={}){let index=0;const hooks={...React,useState:initial=>{const i=index++;return React.useState(i===0?rows:i===1?rows.length:i===2?loading:i===8?error:initial)}};const Page=loadUI('components/AppFiles.tsx',{react:hooks,'../services/api':{filesAPI:{}}}).default;return new JSDOM(renderToStaticMarkup(React.createElement(Page,{apiKey:'owned-local-key',canWrite}))).window.document;}
test('failed file loading gives an inline retry without claiming an empty store',()=>{const doc=render({error:'controlled unavailable'});assert.match(doc.querySelector('[role="alert"]')?.textContent||'',/could not load files/i);assert.ok([...doc.querySelectorAll('button')].some(b=>b.textContent==='Retry'));assert.doesNotMatch(doc.body.textContent,/No files uploaded yet/);});
test('failed page fetch does not display rows cached from another page',()=>{const doc=render({error:'controlled unavailable',rows:[file]});assert.ok(doc.querySelector('[role="alert"]'));assert.ok(!doc.querySelector('button[aria-label="Download Retained file.txt"]'));});
test('a successful empty list retains truthful upload guidance',()=>{const doc=render();assert.match(doc.body.textContent,/No files uploaded yet/);assert.equal(doc.querySelector('[role="alert"]'),null);});
test('a loading list uses an announced loading state rather than an empty store',()=>{const doc=render({loading:true});assert.match(doc.querySelector('[role="status"]')?.textContent||'',/Loading files/);assert.doesNotMatch(doc.body.textContent,/No files uploaded yet|\\u2026/);});
test('file list request failures populate recoverable state and stop loading',async()=>{const loading=[],errors=[];const load=loadUIHandler('components/AppFiles.tsx','load',{useCallback:fn=>fn,apiKey:'owned-local-key',page:1,PAGE_SIZE:20,setLoading:v=>loading.push(v),setLoadError:v=>errors.push(v),setFiles(){},setTotal(){},filesAPI:{list:async()=>{throw Error('controlled unavailable')}},toast:{error(){}},extractErrorMessage:e=>e.message});await load();assert.deepEqual(loading,[true,false]);assert.equal(errors[0],null);assert.equal(errors.at(-1),'controlled unavailable');});

test('a loading new page does not expose stale previous-page download actions',()=>{const doc=render({loading:true,rows:[file]});assert.ok(doc.querySelector('[role="status"]'));assert.ok(!doc.querySelector('button[aria-label="Download Retained file.txt"]'));});
test('a recovered list restores the actual owned file actions',()=>{const doc=render({rows:[file]});assert.ok(doc.querySelector('button[aria-label="Download Retained file.txt"]'));assert.equal(doc.querySelector('[role="alert"]'),null);});
test('a successful retry clears the error and applies the actual returned page',async()=>{const errors=[],rows=[],totals=[];const load=loadUIHandler('components/AppFiles.tsx','load',{useCallback:fn=>fn,apiKey:'owned-local-key',page:2,PAGE_SIZE:20,setLoading(){},setLoadError:v=>errors.push(v),setFiles:v=>rows.push(v),setTotal:v=>totals.push(v),filesAPI:{list:async(_key,p)=>{assert.deepEqual(JSON.parse(JSON.stringify(p)),{limit:20,offset:20});return{files:[file],total:21}}},toast:{error(){throw Error('No error expected')}},extractErrorMessage:e=>e.message});await load();assert.deepEqual(errors,[null]);assert.equal(rows[0][0].file_id,'owned-file');assert.deepEqual(totals,[21]);});

test('file details and permitted actions stay together on phones and tablets',()=>{
  const long={...file,name:'Cedar dispatch notices '.repeat(6)+'.pdf',
    mime_type:'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    file_id:'file_'+ 'a'.repeat(32)};
  for(const canWrite of [true,false]){
    const doc=render({rows:[long],canWrite});
    const row=doc.querySelector('tbody tr');
    assert.match(row.className,/max-xl:grid/);
    assert.equal(row.querySelectorAll('td').length,7);
    for(const value of [long.name,long.file_id,long.mime_type,'Pinned'])assert.ok(row.textContent.includes(value));
    assert.deepEqual(Array.from(row.querySelectorAll('button'),b=>b.title),canWrite?['Copy file ID','Download','Delete']:['Copy file ID','Download']);
    for(const button of row.querySelectorAll('button')){
      assert.match(button.className,/min-w-11/);
      assert.match(button.className,/min-h-11/);
    }
  }
});
