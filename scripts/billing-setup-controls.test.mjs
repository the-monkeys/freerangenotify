import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const { JSDOM } = require('jsdom');

for (const error of [true, false]) {
  test('billing setup keeps controls usable ' + (error ? 'after a read failure' : 'during a legacy review'), () => {
    const Setup = loadUI('components/biz-billing/BizBillingSetup.tsx', {
      '../../services/api': { bizBillingAPI: {} },
      './useBizBillingResource': { useBizBillingResource: () => ({
        error, loading: false, data: error ? undefined : { lifecycle_version: 1, status: 'legacy' }, retry() {},
      }) },
    }).default;
    const html = renderToStaticMarkup(React.createElement(Setup, {
      appId: 'fictional', canManage: true, mode: 'test', currency: 'INR', onMode() {}, onSettings() {}, onCatalog() {},
    }));
    const doc = new JSDOM(html).window.document;
    const controls = [...doc.querySelectorAll('button, select')];
    assert.ok(controls.length >= 5);
    assert.equal(doc.querySelector('select').value, 'test');
    for (const element of controls) {
      assert.match(element.className, /\b(?:min-)?h-11\b/, element.textContent);
    }
  });
}
