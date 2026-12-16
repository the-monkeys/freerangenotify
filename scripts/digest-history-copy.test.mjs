import assert from 'node:assert/strict';
import test from 'node:test';
import { createRequire } from 'node:module';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const { JSDOM } = createRequire(new URL('../ui/package.json', import.meta.url))('jsdom');
test('digest history explains the result without printing internal filters or an unbroken key', () => {
  const rule = { id: 'owned-rule', name: 'Order updates', digest_key: 'private-long-key-'.repeat(15), status: 'inactive' };
  let state = 0;
  const hooks = { ...React, useState: initial => React.useState(state++ === 15 ? rule : initial) };
  const Page = loadUI('pages/digest/DigestRulesList.tsx', {
    react: hooks,
    '../../contexts/AuthContext': { useAuth: () => ({ user: { user_id: 'local-member' } }) },
    '../../services/api': {},
    '../../hooks/use-api-query': { useApiQuery: () => ({ data: { rules: [], total: 0, notifications: [] }, loading: false, refetch() {} }) },
  }, { localStorage: { getItem: () => null } }).default;
  const doc = new JSDOM(renderToStaticMarkup(React.createElement(Page, { apiKey: 'dashboard:owned-app', embedded: true, canWrite: false }))).window.document;
  const description = [...doc.querySelectorAll('p')].find(p => p.textContent.includes('Notifications batched'));
  assert.ok(description, 'Open history has explanatory text');
  assert.ok(!description.textContent.includes(rule.digest_key), 'A long internal filter key must not overflow customer history');
  assert.ok(!description.textContent.includes('status='));
  assert.ok(!description.textContent.includes('metadata.'));
  assert.ok(description.textContent.includes('this digest rule'));
});
