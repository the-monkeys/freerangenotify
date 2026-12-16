import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const { JSDOM } = createRequire(new URL('../ui/package.json', import.meta.url))('jsdom');
const source = { app_id: 'source-app', app_name: 'Northstar Market', admin_user_id: 'owner' };

function render({ options = [], loading = false, error = null, selected = false, linked = false } = {}) {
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
        if (linked && index === 4) return React.useState(false);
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
