import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const { JSDOM } = createRequire(new URL('../ui/package.json', import.meta.url))('jsdom');

test('demo inbox has three full sized filters with an announced selection', () => {
  const Hero = loadUI('pages/HeroIllustration.tsx').default;
  const dom = new JSDOM(renderToStaticMarkup(React.createElement(Hero)));
  const filters = Array.from(dom.window.document.querySelectorAll('button'));
  assert.deepEqual(filters.map(button => button.textContent), ['All5', 'System3', 'Social2']);
  assert.deepEqual(filters.map(button => button.getAttribute('aria-pressed')), ['true', 'false', 'false']);
  for (const button of filters) {
    assert.equal(button.type, 'button');
    assert.ok(button.classList.contains('min-h-11'));
    assert.ok(button.classList.contains('min-w-11'));
  }
  dom.window.close();
});
