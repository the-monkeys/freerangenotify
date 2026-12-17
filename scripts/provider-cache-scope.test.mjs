import assert from 'node:assert/strict';import test from 'node:test';import{loadUI,React}from'./ui-render-helper.mjs';
function hook(){
 let data=null,fetcher;const rows={a:[{provider_id:'a1',name:'A destination',channel:'webhook',webhook_url:'https://a.example.test',active:true}],b:[{provider_id:'b1',name:'B destination',channel:'webhook',webhook_url:'https://b.example.test',active:true}]},keys=[];
 const {useAppProviders}=loadUI('hooks/use-app-providers.ts',{react:{...React,useCallback:fn=>fn,useMemo:fn=>fn()},'../services/api':{providersAPI:{list:async id=>rows[id]||[]}},'./use-api-query':{useApiQuery:(fn,_deps,opts)=>{fetcher=fn;keys.push(opts.cacheKey);return{data,loading:false,error:null,refetch(){}}}}});
 return{rows,keys,render:useAppProviders,fetch:async()=>data=await fetcher(),set:v=>data=v};
}
test('provider destinations never leak from the previous application while the next query is loading',async()=>{
 const h=hook();h.render('a');await h.fetch();assert.equal(h.render('a').webhooks['A destination'],'https://a.example.test');
 const switching=h.render('b');assert.deepEqual(Object.keys(switching.webhooks),[]);assert.equal(switching.providers,undefined);await h.fetch();assert.equal(h.render('b').webhooks['B destination'],'https://b.example.test');assert.ok(h.keys.includes('app-providers-a'));assert.ok(h.keys.includes('app-providers-b'));
});
test('saved-provider refetch exposes active destinations without requiring page reload',async()=>{
 const h=hook();h.render('a');await h.fetch();assert.equal(Object.keys(h.render('a').webhooks).length,1);
 h.rows.a.push({provider_id:'a2',name:'New destination',channel:'webhook',webhook_url:'https://new.example.test',active:true},{provider_id:'off',name:'Inactive',channel:'webhook',webhook_url:'https://off.example.test',active:false});
 await h.fetch();const next=h.render('a');assert.equal(next.webhooks['New destination'],'https://new.example.test');assert.ok(!Object.hasOwn(next.webhooks,'Inactive'));
});
test('valid special provider names remain selectable without changing an object prototype',async()=>{
 const h=hook();h.rows.a.push({provider_id:'special',name:'__proto__',channel:'webhook',webhook_url:'https://special.example.test',active:true});h.render('a');await h.fetch();const map=h.render('a').webhooks;
 assert.ok(Object.hasOwn(map,'__proto__'));assert.equal(map.__proto__,'https://special.example.test');
});
test('disabling application scope hides any prior provider rows immediately',async()=>{
 const h=hook();h.render('a');await h.fetch();const next=h.render(undefined);assert.deepEqual(Object.keys(next.webhooks),[]);assert.equal(next.providers,undefined);
});
