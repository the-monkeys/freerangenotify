import assert from 'node:assert/strict';import test from 'node:test';import{loadUIHandler}from'./ui-render-helper.mjs';
function exercise(fetcher){
 const scope={active:true},current={current:scope},s={data:[],errors:[],cache:[],loading:[],scope,current};
 const globals={useCallback:fn=>fn,fetcher,data:null,deps:['old-app'],cacheKey:'app-providers-old',queryScope:scope,currentQueryScope:current,setLoading:v=>s.loading.push(v),setError:v=>{if(v)s.errors.push(v)},setData:v=>s.data.push(v),updateCache:v=>s.cache.push(v)};
 s.run=loadUIHandler('hooks/use-api-query.ts','refetch',globals);return s;
}
test('an old application refetch cannot replace data, cache, error or loading for the new scope',async()=>{
 let release;const pending=new Promise(r=>release=r),s=exercise(()=>pending),run=s.run();s.current.current={active:true};release({appId:'old-app'});await run;
 assert.deepEqual(s.data,[]);assert.deepEqual(s.cache,[]);assert.deepEqual(s.errors,[]);assert.ok(!s.loading.includes(false));
});
test('late refetch errors from a previous application do not contaminate current provider state',async()=>{
 let reject;const pending=new Promise((_r,j)=>reject=j),s=exercise(()=>pending),run=s.run();s.current.current={active:true};reject(Error('old application failure'));await run;assert.deepEqual(s.errors,[]);assert.ok(!s.loading.includes(false));
});
test('a refetch resolving after unmount does not update the abandoned view',async()=>{
 let release;const pending=new Promise(r=>release=r),s=exercise(()=>pending),run=s.run();s.scope.active=false;release('late');await run;assert.deepEqual(s.data,[]);assert.deepEqual(s.cache,[]);
});
test('a current successful refetch still updates its data and shared cache',async()=>{
 const s=exercise(async()=>({appId:'current'}));await s.run();assert.equal(s.data.length,1);assert.equal(s.cache.length,1);assert.equal(s.loading.at(-1),false);
});
