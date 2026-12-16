import assert from 'node:assert/strict';
import test from 'node:test';
import { createRequire } from 'node:module';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const { JSDOM } = createRequire(new URL('../ui/package.json', import.meta.url))('jsdom');
const rule = {
  id: 'owned-rule', app_id: 'owned-app', name: 'Order updates',
  digest_key: 'orders', channel: 'email', status: 'inactive',
  window: '5m', max_batch: 50, template_id: 'owned-template',
  updated_at: '2026-12-02T00:00:00Z',
};

function page(status = 'inactive', extra = {}) {
  return loadUI('pages/digest/DigestRulesList.tsx', {
    '../../contexts/AuthContext': { useAuth: () => ({ user: { user_id: 'local-member' } }) },
    '../../services/api': {},
    '../../hooks/use-api-query': {
      useApiQuery: () => ({ data: { rules: [{ ...rule, status }], total: 1 }, loading: false, refetch() {} }),
    },
    ...extra,
  }, { localStorage: { getItem: () => null } }).default;
}

function render(status) {
  return new JSDOM(renderToStaticMarkup(React.createElement(page(status), {
    apiKey: 'dashboard:owned-app', embedded: true, canWrite: true,
  }))).window.document;
}

for (const status of ['active', 'inactive']) {
  test(`${status} digest status is a named native toggle button`, () => {
    const doc = render(status);
    const toggle = doc.querySelector('button[aria-label="Enable digest rule Order updates"]');
    assert.ok(toggle, 'Status must be keyboard operable through a native button');
    assert.equal(toggle.type, 'button');
    assert.equal(toggle.getAttribute('aria-pressed'), String(status === 'active'));
    assert.equal(toggle.textContent.trim(), status);
    assert.ok(toggle.classList.contains('min-h-11'));
    assert.ok(toggle.classList.contains('min-w-11'));
  });
}

test('digest action menu has a rule-specific accessible name and a touch target', () => {
  const menu = render('inactive').querySelector('button[aria-label="Actions for Order updates"]');
  assert.ok(menu, 'Icon-only row action needs a name');
  assert.equal(menu.type, 'button');
  assert.equal(menu.getAttribute('aria-haspopup'), 'menu');
  assert.ok(menu.classList.contains('h-11'));
  assert.ok(menu.classList.contains('w-11'));
});

for (const [status, expected] of [['inactive', 'active'], ['active', 'inactive']]) {
  test(`${status} toggle sends only the scoped status update and refreshes the list`, async () => {
    const updates = [];
    let refreshed = 0;
    const hooks = { ...React, useId: () => 'digest-actions', useEffect() {}, useMemo: fn => fn(), useState: initial => [initial, () => {}] };
    const Page = page(status, {
      react: hooks,
      '../../services/api': { digestRulesAPI: { update: async (...args) => updates.push(args) } },
      '../../hooks/use-api-query': { useApiQuery: () => ({ data: { rules: [{ ...rule, status }], total: 1 }, loading: false, refetch() { refreshed++; } }) },
      sonner: { toast: { success() {}, error(message) { throw Error(message); } } },
    });
    let button;
    function visit(node) {
      if (!node || typeof node !== 'object') return;
      if (Array.isArray(node)) return node.forEach(visit);
      if (node.props?.['aria-label'] === 'Enable digest rule Order updates') button = node;
      visit(node.props?.children);
    }
    visit(Page({ apiKey: 'dashboard:owned-app', embedded: true, canWrite: true }));
    assert.ok(button, 'Actual status button must bind the existing update handler');
    await button.props.onClick();
    assert.equal(updates.length, 1);
    assert.equal(updates[0][0], 'dashboard:owned-app');
    assert.equal(updates[0][1], rule.id);
    assert.equal(updates[0][2].status, expected);
    assert.deepEqual(Object.keys(updates[0][2]), ['status']);
    assert.equal(refreshed, 1);
  });
}

test('a viewer can see the digest status and history menu without a write action', () => {
  const doc = new JSDOM(renderToStaticMarkup(React.createElement(page('active'), {
    apiKey: 'dashboard:owned-app', embedded: true, canWrite: false,
  }))).window.document;
  assert.match(doc.body.textContent, /active/);
  assert.ok(doc.querySelector('button[aria-label="Actions for Order updates"]'));
  assert.equal(doc.querySelector('button[aria-label="Enable digest rule Order updates"]'), null);
  assert.doesNotMatch(doc.body.textContent, /New Rule/);
});
