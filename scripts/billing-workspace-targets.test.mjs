import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const { JSDOM } = require('jsdom');

test('billing workspace sizes actions and form controls without resizing checkboxes or unrelated buttons', () => {
  const Workspace = loadUI('components/AppBizBilling.tsx', {
    '../services/api': {},
    '../contexts/AuthContext': { useAuth: () => ({ user: { user_id: 'owner' } }) },
    './navigation/NavigationProvider': { useNavigation: () => ({ compact: false }) },
    './biz-billing/BillingActions': { BillingActions: () => null },
    './biz-billing/useBizBillingResource': { useBizBillingResource: () => ({ error: true }) },
    './biz-billing/BizBillingSettings': () => null,
    './biz-billing/BizBillingCatalog': () => null,
    'react-router-dom': { useSearchParams: () => [new URLSearchParams()] },
  }).default;
  const html = renderToStaticMarkup(React.createElement(Workspace, { appId:'shop', ownerId:'owner' }));
  const css = readFileSync(new URL('../ui/src/index.css', import.meta.url), 'utf8');
  const rules = css.match(/\.billing-workspace[^{}]+\{[^{}]*\}/g) || [];
  const dom = new JSDOM('<style>' + rules.join('\n') + '</style><button id="outside">Other</button>' + html);
  const doc = dom.window.document;
  const minHeight = el => dom.window.getComputedStyle(el).minHeight;
  const controls = doc.querySelectorAll('section button, section select');
  assert.ok(controls.length >= 15);
  for (const button of controls) assert.equal(minHeight(button), '2.75rem', button.textContent);
  const input = doc.createElement('input');
  doc.querySelector('section').append(input);
  assert.equal(minHeight(input), '2.75rem');
  input.type = 'checkbox';
  assert.notEqual(minHeight(input), '2.75rem');
  assert.notEqual(minHeight(doc.querySelector('#outside')), '2.75rem');
  dom.window.close();
});

test('billing section header reserves space for keyboard focus in short landscape views', () => {
  const source = readFileSync(new URL('../ui/src/components/AppBizBilling.tsx', import.meta.url), 'utf8');
  const header = source.match(/<CardHeader className="([^"]+)"/)?.[1] ?? '';
  assert.ok(!header.split(' ').includes('sticky'));
  assert.ok(header.includes('[@media(min-height:36rem)]:sticky'));
});
