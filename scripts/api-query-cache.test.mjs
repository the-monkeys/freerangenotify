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
