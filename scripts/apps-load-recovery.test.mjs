import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { loadUI, React, MemoryRouter, renderToStaticMarkup } from './ui-render-helper.mjs';

const require = createRequire(new URL('../ui/package.json', import.meta.url));
const { JSDOM } = require('jsdom');
const { createRoot } = require('react-dom/client');
const { act, createElement: el } = React;

async function fixture(t) {
  const dom = new JSDOM('<main></main>');
  globalThis.window = dom.window;
  globalThis.document = dom.window.document;
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const root = createRoot(document.querySelector('main'));
  t.after(async () => {
    await act(async () => root.unmount());
    dom.window.close();
    delete globalThis.document;
    delete globalThis.window;
    delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  });
  let owner, latest;
  const log = [], requests = [];
  const auth = { useAuth: () => ({ isAuthenticated: !!owner, user: owner ? { user_id: owner } : null }) };
  const api = { applicationsAPI: { list: signal => new Promise((resolve, reject) => requests.push({ resolve, reject, signal })) } };
  const { AppsProvider, useApps } = loadUI('contexts/AppsContext.tsx', {
    './AuthContext': auth, '../services/api': api,
  }, { AbortController });
  function Probe() {
    latest = useApps();
    log.push([owner, latest.apps.map(a => a.app_name).join(','), latest.loading]);
    return null;
  }
  const change = async id => {
    owner = id;
    await act(async () => root.render(el(AppsProvider, null, el(Probe))));
  };
  await change('claire');
  return { requests, change, log, current: () => latest };
}

test('a slow previous account cannot replace the current application list', async t => {
  const f = await fixture(t);
  await f.change(null);
  assert.equal(f.requests[0].signal?.aborted, true);
  await f.change('oliver');
  await act(async () => f.requests[1].resolve([{ app_name: 'Fern Books' }]));
  await act(async () => f.requests[0].resolve([{ app_name: 'Harbour Cafe' }]));
  assert.equal(f.current().apps[0]?.app_name, 'Fern Books');
  assert.ok(!f.log.some(([id, names]) => id !== 'claire' && names.includes('Harbour Cafe')));
});

test('switching accounts clears the old list before paint and starts a new load', async t => {
  const f = await fixture(t);
  await act(async () => f.requests[0].resolve([{ app_name: 'Harbour Cafe' }]));
  await f.change('oliver');
  assert.equal(f.requests.length, 2);
  assert.ok(f.log.filter(([id]) => id === 'oliver').every(([, names, loading]) => !names && loading));
});

test('only the newest refresh may finish loading and populate the list', async t => {
  const f = await fixture(t);
  await act(async () => { void f.current().refreshApps(); });
  await act(async () => f.requests[0].resolve([{ app_name: 'Old name' }]));
  assert.equal(f.current().loading, true);
  await act(async () => f.requests[1].resolve([{ app_name: 'New name' }]));
  assert.equal(f.current().apps[0].app_name, 'New name');
});

test('failed list reads offer retry rather than a false empty state', async t => {
  const f = await fixture(t);
  await act(async () => f.requests[0].reject(new Error('upstream private detail')));
  const Apps = loadUI('pages/AppsList.tsx', {
    '../contexts/AppsContext': { useApps: f.current },
    '../contexts/AuthContext': { useAuth: () => ({ user: { user_id: 'claire' } }) },
    '../services/api': {}, '../lib/applicationCreation': { readApplicationCreation: () => null },
  }).default;
  const render = () => renderToStaticMarkup(el(MemoryRouter, null, el(Apps)));
  const failed = render();
  assert.equal(failed.includes('No applications yet'), false);
  assert.ok(failed.includes('Try again'));
  assert.equal(failed.includes('private detail'), false);
  await act(async () => { void f.current().refreshApps(); });
  await act(async () => f.requests[1].resolve([]));
  assert.ok(render().includes('No applications yet'));
  assert.equal(render().includes('Try again'), false);
});
