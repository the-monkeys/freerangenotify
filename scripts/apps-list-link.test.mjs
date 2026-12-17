import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup, MemoryRouter } from './ui-render-helper.mjs';

test('each application card is a keyboard-accessible link to its own overview', () => {
  const apps = [
    { app_name: 'Lark & Finch Stationery', app_id: 'local-finches' },
    { app_name: 'Cedar Street Books', app_id: 'local-books' },
  ];
  const AppsList = loadUI('pages/AppsList.tsx', {
    '../services/api': {},
    '../contexts/AuthContext': { useAuth: () => ({ user: { user_id: 'owner' } }) },
    '../contexts/AppsContext': { useApps: () => ({ apps, loading: false }) },
    '../lib/applicationCreation': { readApplicationCreation: () => null },
  }).default;
  const html = renderToStaticMarkup(React.createElement(MemoryRouter, null, React.createElement(AppsList)));
  const cards = [...html.matchAll(/<a [^>]*href="(\/apps\/[^"]+)"[^>]*>(.*?)<\/a>/gs)];
  assert.equal(cards.length, 2);
  for (const [i, card] of cards.entries()) {
    assert.equal(card[1], '/apps/' + apps[i].app_id);
    assert.ok(card[2].includes(apps[i].app_name.replace('&', '&amp;')));
    assert.doesNotMatch(card[2], /<button/);
  }
});
