import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { loadUI, React, MemoryRouter } from './ui-render-helper.mjs';

const require = createRequire(new URL('../ui/package.json', import.meta.url));
const { JSDOM } = require('jsdom');
const { createRoot } = require('react-dom/client');
const { act, createElement: el } = React;

async function landing(t, reduce = false) {
  const dom = new JSDOM('<div id="root"></div>');
  globalThis.window = dom.window;
  globalThis.document = window.document;
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const root = createRoot(document.querySelector('#root'));
  let renders = 0;
  const query = new window.EventTarget();
  query.matches = reduce;
  window.matchMedia = () => query;
  const timers = new Set();
  const empty = () => null;
  const block = ({ children }) => el('div', null, children);
  const Landing = loadUI('pages/LandingPage.tsx', {
    '../contexts/AuthContext': { useAuth: () => ({ isAuthenticated: true }) },
    '../components/Header': () => { renders++; return null; },
    '../components/Footer': empty, './HeroIllustration': empty,
    'motion/react': { motion: { div: block, section: block } },
    '../components/PricingSection': empty,
  }, {
    window, fetch: async () => ({ ok: false }),
    setTimeout(fn) { timers.add(fn); return fn; },
    clearTimeout(fn) { timers.delete(fn); },
  }).default;
  const close = async () => {
    await act(async () => root.unmount());
    dom.window.close();
    delete globalThis.document;
    delete globalThis.window;
    delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  };
  t.after(close);
  await act(async () => root.render(el(MemoryRouter, null, el(Landing))));
  return {
    timers,
    heading: document.querySelector('h1'),
    renders: () => renders,
    async tick() {
      assert.equal(timers.size, 1);
      const [next] = timers;
      timers.delete(next);
      await act(async () => next());
    },
    async setReduced(value) {
      query.matches = value;
      await act(async () => query.dispatchEvent(new window.Event('change')));
    },
  };
}

test('typing a complete headline and pausing never redraws the navigation or leaves a second timer', async t => {
  const page = await landing(t);
  const first = page.renders();
  for (let i = 0; i < 'Delivery Headaches'.length + 2; i++) await page.tick();
  assert.equal(page.renders(), first);
  assert.equal(page.timers.size, 1);
  assert.equal(page.heading.querySelector('.sr-only').textContent, 'Delivery Headaches');
  assert.equal(page.heading.querySelectorAll('.invisible').length, 4);
});

test('reduced motion starts with a complete phrase and cancels typing when toggled', async t => {
  const page = await landing(t, true);
  assert.equal(page.timers.size, 0);
  assert.match(page.heading.textContent, /Without Delivery Headaches/);
  assert.equal(page.heading.querySelector('.animate-pulse'), null);
  await page.setReduced(false);
  await page.tick();
  await page.setReduced(true);
  assert.equal(page.timers.size, 0);
  assert.equal(page.heading.querySelector('.animate-pulse'), null);
});
