import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { runInNewContext } from 'node:vm';
import test from 'node:test';
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const ts = require('typescript');
const code = ts.transpileModule(readFileSync(new URL('../ui/src/lib/templateCollection.ts', import.meta.url), 'utf8'), { compilerOptions: { module: ts.ModuleKind.CommonJS } }).outputText;
const collection = {};
runInNewContext(code, { exports: collection, URLSearchParams });

test('existing unfiltered template list requests retain their wire format', () => {
  assert.equal(collection.templateListPath(20, 80), '/templates/?limit=20&offset=80');
  assert.equal(collection.templateListPath(20, 0, { search: '  ', channel: '' }), '/templates/?limit=20&offset=0');
});
test('search and channel travel to the server together with pagination', () => {
  const url = new URL(collection.templateListPath(20, 40, { search: '  invoice  ', channel: 'email' }), 'http://localhost');
  assert.equal(url.searchParams.get('search'), 'invoice');
  assert.equal(url.searchParams.get('channel'), 'email');
  assert.equal(url.searchParams.get('offset'), '40');
});
test('literal template names cannot inject other query parameters', () => {
  const name = 'A&B? {{.name}} + café';
  const url = new URL(collection.templateListPath(20, 0, { search: name }), 'http://localhost');
  assert.equal(url.searchParams.get('search'), name);
  assert.equal(url.searchParams.size, 3);
});

test('new templates only enter the current filtered collection when they match', () => {
  const email = { name: 'new_invoice', channel: 'email' };
  assert.equal(collection.templateMatchesCollection(email, { channel: 'sms' }), false);
  assert.equal(collection.templateMatchesCollection(email, { search: 'other' }), false);
  assert.equal(collection.templateMatchesCollection(email, { search: 'INVOICE', channel: 'email' }), true);
  assert.equal(collection.templateMatchesCollection(email, {}), true);
});

test('a saved snapshot adopts its server ID instead of changing the archived record locally', () => {
  const original = { id: 'archived-v7', name: 'invoice', version: 7, body: '<p>{{.name}}</p>', variables: ['name'], metadata: { legacy: true } };
  const active = { ...original, id: 'active-v8', version: 8 };
  const other = { ...original, id: 'unrelated' };
  const result = collection.replaceTemplateSnapshot([original, other], original.id, active);
  assert.equal(result[0].id, 'active-v8');
  assert.equal(result[0].version, 8);
  assert.equal(result[1], other);
  assert.equal(original.id, 'archived-v7');
  assert.equal(original.version, 7);
  assert.equal(result[0].body, original.body);
  assert.equal(result[0].metadata, original.metadata);
});
