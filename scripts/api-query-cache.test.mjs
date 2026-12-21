import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { runInNewContext } from 'node:vm';
import test from 'node:test';
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const React = require('react');
const { renderToStaticMarkup } = require('react-dom/server');
const ts = require('typescript');
const code = ts.transpileModule(readFileSync(new URL('../ui/src/hooks/use-api-query.ts', import.meta.url), 'utf8'), { compilerOptions: { module: ts.ModuleKind.CommonJS } }).outputText;
const query = {};
runInNewContext(code, { exports: query, require });
function cached(key) {
  let value;
  function Reader() { value = query.useApiQuery(async () => null, [], { cacheKey: key, staleTime: 60000 }).data; return null; }
  renderToStaticMarkup(React.createElement(Reader));
  return value;
}
test('template mutations expire all owned filter pages without exposing archived IDs or clearing other applications', () => {
  query.mutateApiQueryCache('templates-owned-page1', () => 'archived-id');
  query.mutateApiQueryCache('templates-owned-email', () => 'archived-id');
  query.mutateApiQueryCache('templates-foreign-page1', () => 'foreign-id');
  assert.equal(cached('templates-owned-email'), 'archived-id');
  query.expireApiQueryCache('templates-owned-');
  assert.equal(cached('templates-owned-page1'), null);
  assert.equal(cached('templates-owned-email'), null);
  assert.equal(cached('templates-foreign-page1'), 'foreign-id');
  query.mutateApiQueryCache('templates-owned-page1', () => 'active-id');
  assert.equal(cached('templates-owned-page1'), 'active-id');
});

test('cache revisions advance on acknowledged mutations, expiry and deletion without affecting another scope',()=>{
 const key='revision-owned',other='revision-other';assert.equal(query.getApiQueryCacheRevision(key),0);
 query.mutateApiQueryCache(key,()=>({status:'sent'}));const first=query.getApiQueryCacheRevision(key);
 query.mutateApiQueryCache(key,()=>({status:'read'}));assert.ok(query.getApiQueryCacheRevision(key)>first);
 const acknowledged=query.getApiQueryCacheRevision(key);query.expireApiQueryCache(key);assert.ok(query.getApiQueryCacheRevision(key)>acknowledged);
 const expired=query.getApiQueryCacheRevision(key);query.mutateApiQueryCache(key,()=>null);assert.ok(query.getApiQueryCacheRevision(key)>expired);
 assert.equal(query.getApiQueryCacheRevision(other),0);
});

test('a server refetch advances the cache revision too',async()=>{
 const key='revision-refetch';let refetch;
 function Reader(){refetch=query.useApiQuery(async()=>({status:'server-sent'}),[],{cacheKey:key}).refetch;return null;}
 renderToStaticMarkup(React.createElement(Reader));const before=query.getApiQueryCacheRevision(key);await refetch();
 assert.ok(query.getApiQueryCacheRevision(key)>before);assert.equal(cached(key).status,'server-sent');
});
