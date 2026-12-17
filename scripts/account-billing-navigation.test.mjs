import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { runInNewContext } from 'node:vm';
import test from 'node:test';

const require = createRequire(new URL('../ui/package.json', import.meta.url));
const ts = require('typescript');
const source = readFileSync(new URL('../ui/src/config/appDetailNav.tsx', import.meta.url), 'utf8');
const compiled = ts.transpileModule(source, { compilerOptions: {
  module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX, target: ts.ScriptTarget.ES2022,
} });
const navigation = {};
runInNewContext(compiled.outputText, { exports: navigation, require, URLSearchParams });

test('application tools do not expose a second notification billing destination', () => {
  assert.ok(!navigation.ALL_TABS.some(tab => tab.id === 'billing'), 'Application Billing duplicates the account billing destination');
});

test('customer business billing remains an application feature', () => {
  assert.equal(navigation.ALL_TABS.filter(tab => tab.id === 'biz-billing').length, 1);
});

test('old billing tab identifiers remain valid for saved links', () => {
  assert.ok(navigation.VALID_TABS.includes('billing'));
});

test('legacy application billing routes preserve and encode the usage scope', () => {
  assert.equal(typeof navigation.accountBillingHref, 'function');
  assert.equal(navigation.accountBillingHref(), '/billing');
  assert.equal(navigation.accountBillingHref('billing-a'), '/billing?app_id=billing-a');
  const route = new URL(navigation.accountBillingHref('old id&other=value'), 'http://localhost');
  assert.equal(route.pathname, '/billing');
  assert.equal(route.searchParams.get('app_id'), 'old id&other=value');
  assert.equal(route.searchParams.size, 1);
});

function loadApplicationReader() {
  const text = readFileSync(new URL('../ui/src/services/billingApplications.ts', import.meta.url), 'utf8');
  const result = ts.transpileModule(text, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 } });
  const exported = {};
  runInNewContext(result.outputText, { exports: exported });
  return exported.loadBillingApplications;
}

test('billing usage can select applications beyond the first page', async () => {
  const read = loadApplicationReader();
  const requested = [];
  const apps = await read(async page => {
    requested.push(page);
    return { applications: [{ app_id: `app-${page}`, app_name: `Application ${page}` }], total_count: 3, page_size: 1 };
  });
  assert.deepEqual(requested, [1, 2, 3]);
  assert.deepEqual(Array.from(apps, app => app.app_id), ['app-1', 'app-2', 'app-3']);
});

test('application loading exposes page failures instead of claiming a complete list', async () => {
  const read = loadApplicationReader();
  await assert.rejects(read(async page => {
    if (page === 2) throw new Error('page unavailable');
    return { applications: [{ app_id: 'first' }], total_count: 2, page_size: 1 };
  }), /page unavailable/);
});
