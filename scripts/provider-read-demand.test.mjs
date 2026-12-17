import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { loadUI, React } from './ui-render-helper.mjs';

const require = createRequire(new URL('../ui/package.json', import.meta.url));
const { JSDOM } = require('jsdom');
const { createRoot } = require('react-dom/client');
const { act, createElement } = React;

test('idle application shell observes provider changes without fetching or crossing apps', async t => {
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
  const calls = [];
  const { useAppProviders } = loadUI('hooks/use-app-providers.ts', {
    '../services/api': { providersAPI: { list: async id => {
      calls.push(id);
      return [{ name: id + calls.length, channel: 'webhook', active: true, webhook_url: 'https://example.test' }];
    } } },
  });
  let shell, management;
  function Probe({ id, view }) {
    const result = useAppProviders(id, view);
    if (view === 'providers') management = result;
    else shell = result;
    return null;
  }
  const show = (view, id = 'fern') => act(async () => {
    root.render(createElement(React.Fragment, null,
      createElement(Probe, { id, view: view === 'providers' ? null : view }),
      view === 'providers' && createElement(Probe, { id, view }),
    ));
  });
  await show(null);
  assert.deepEqual(calls, []);
  await show('templates');
  await show('notifications');
  await show('notifications');
  assert.deepEqual(calls, ['fern', 'fern']);
  await show('providers');
  await act(async () => management.refetch());
  assert.deepEqual(Object.keys(shell.webhooks), ['fern4']);
  await show(null, 'pine');
  assert.deepEqual(Object.keys(shell.webhooks), []);
  await show('notifications', 'pine');
  assert.deepEqual(Object.keys(shell.webhooks), ['pine5']);
});
