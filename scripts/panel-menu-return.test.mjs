import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { loadUI, React } from './ui-render-helper.mjs';

const require = createRequire(new URL('../ui/package.json', import.meta.url));
const { JSDOM } = require('jsdom');
const { createRoot } = require('react-dom/client');

test('closing a panel opened from a transient menu restores its own row trigger', async t => {
  const dom = new JSDOM(`
    <button id="other" aria-haspopup="menu">Other row</button>
    <button id="actions" aria-haspopup="menu" aria-controls="choices">Actions</button>
    <div id="choices" role="menu" aria-labelledby="actions">
      <div tabindex="-1" role="menuitem">Subscribers</div>
    </div><main></main>`);
  const { document, HTMLElement } = dom.window;
  Object.assign(globalThis, { document, window: dom.window, IS_REACT_ACT_ENVIRONMENT: true });
  const { SlidePanel } = loadUI('components/ui/slide-panel.tsx', {}, { document, HTMLElement });
  const root = createRoot(document.querySelector('main'));
  t.after(async () => {
    await React.act(() => root.unmount());
    dom.window.close();
    delete globalThis.document;
    delete globalThis.window;
    delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  });
  const render = open => React.act(() => root.render(React.createElement(SlidePanel,
    { open, title: 'Subscribers', onClose() {} }, React.createElement('input'))));
  document.querySelector('[role=menuitem]').focus();
  await render(true);
  document.querySelector('[role=menu]').remove();
  const trigger = document.querySelector('#actions');
  trigger.removeAttribute('aria-controls');
  assert.equal(document.activeElement.getAttribute('aria-label'), 'Close panel');
  await render(false);
  assert.equal(document.activeElement.id, 'actions');
});
