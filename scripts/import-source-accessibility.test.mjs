import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import test from 'node:test';
import { loadUI, loadUIHandler, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const { JSDOM } = createRequire(new URL('../ui/package.json', import.meta.url))('jsdom');
const source = { app_id: 'source-app', app_name: 'Northstar Market', admin_user_id: 'owner' };

function render({ options = [], loading = false, error = null, selected = false, linked = false, failedLinks = false } = {}) {
  let state = 0;
  const Page = loadUI('components/apps/AppImport.tsx', {
    react: {
      ...React,
      useState(initial) {
        const index = state++;
        if (selected && index === 0) return React.useState(source.app_id);
        if (selected && index === 1) return React.useState(['templates']);
        if (linked && index === 3) return React.useState([{
          link_id: 'test', resource_type: 'templates', resource_id: 'source-welcome',
          source_app_id: source.app_id, linked_at: '2026-12-17T00:00:00Z',
        }]);
        if ((failedLinks || linked) && index === 4) return React.useState(false);
        if (failedLinks && index === 7) return React.useState(true);
        return React.useState(initial);
      },
    },
    '../../services/api': {},
    '../../contexts/AuthContext': { useAuth: () => ({ user: { user_id: 'owner' } }) },
    '../../hooks/use-api-query': { useApiQuery: () => ({ data: options, loading, error, refetch() {} }) },
  }).default;
  return new JSDOM(renderToStaticMarkup(React.createElement(Page, {
    appId: 'target-app', appName: 'Northstar Partner Portal',
  }))).window.document;
}

test('source application loading and failure do not claim there are no other apps', () => {
  const inProgress = render({ loading: true });
  assert.match(inProgress.querySelector('[role="status"]')?.textContent ?? '', /Loading source applications/);
  assert.doesNotMatch(inProgress.body.textContent, /No other apps found/);
  const failed = render({ error: 'unavailable' });
  assert.match(failed.querySelector('[role="alert"]')?.textContent ?? '', /Could not load source applications/);
  assert.match(failed.body.textContent, /Retry source applications/);
  assert.doesNotMatch(failed.body.textContent, /No other apps found/);
  assert.match(render().body.textContent, /No other apps found/);
});

test('a populated source picker has a visible label and the button explains the link action', () => {
  const doc = render({ options: [source], selected: true });
  const label = [...doc.querySelectorAll('label')].find(node => node.textContent === 'Source Application');
  assert.equal(label?.control?.getAttribute('role'), 'combobox');
  const submit = [...doc.querySelectorAll('button')].find(node => node.textContent.startsWith('Link from '));
  assert.match(submit?.textContent ?? '', /Link from Northstar Market to Northstar Partner Portal/);
});

test('import selection, retry and link management retain touch-sized controls', () => {
  const doc = render({ options: [source], linked: true });
  const retry = render({ error: 'unavailable' });
  const find = (root, text) => [...root.querySelectorAll('button')].find(b => b.textContent.trim() === text);
  for (const control of [
    doc.querySelector('[role="combobox"]'), find(doc, 'Remove All'),
    doc.querySelector('summary'), find(retry, 'Retry source applications'),
  ]) {
    assert.ok(control);
    assert.ok(control.classList.contains('min-h-11'), control.textContent);
  }
});


test('failed link reads show a recovery action instead of a false empty list or stale removal controls', () => {
  for (const linked of [true, false]) {
    const doc = render({ options: [source], linked, failedLinks: true });
    assert.match(doc.querySelector('[role="alert"]')?.textContent ?? '', /Retry linked resources/);
    assert.doesNotMatch(doc.body.textContent, /No linked resources yet|Remove All|Show individual links/);
  }
});

test('an interrupted import refreshes persisted links and keeps the selection for a manual retry', async () => {
  const actions = [];
  const run = loadUIHandler('components/apps/AppImport.tsx', 'handleImport', {
    appId: 'target', sourceAppId: source.app_id, sourceApp: source, selectedTypes: ['templates'],
    applicationsAPI: { async importResources() { actions.push('write'); throw new Error('disconnected'); } },
    toast: { error: () => actions.push('warning'), success: () => actions.push('success') },
    setImporting: busy => actions.push(busy), setSelectedTypes: () => actions.push('cleared'),
    extractErrorMessage: () => 'failed', loadLinks: async () => actions.push('read'),
  });
  await run();
  assert.deepEqual(actions, [true, 'write', 'warning', 'read', false]);
});

test('read retry clears stale rows on failure and accepts legacy lists without a count', async () => {
  let rows = [{link_id:'old'}], failed, loading;
  const replies = [null, {links:[],total_count:1}, {links:null,total_count:0}, {links:[{link_id:'new'}]}];
  const run = loadUIHandler('components/apps/AppImport.tsx', 'loadLinks', {
    appId: 'target',
    applicationsAPI: { async listLinks(id) { assert.equal(id, 'target'); return replies.shift(); } },
    setLinks: value => { rows = value; }, setLinksError: value => { failed = value; },
    setLoadingLinks: value => { loading = value; },
  });
  for (const [error, count] of [[true,0],[true,0],[false,0],[false,1]]) {
    await run();
    assert.equal(loading, false);
    assert.equal(failed, error);
    assert.equal(rows.length, count);
  }
  assert.equal(rows[0].link_id, 'new');
});
