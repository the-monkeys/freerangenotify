import assert from 'node:assert/strict';
import test from 'node:test';
import { createRequire } from 'node:module';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const require = createRequire(new URL('../ui/package.json', import.meta.url));
const { JSDOM } = require('jsdom');
const grammar = { default: () => null, __esModule: true };
const highlight = () => React.createElement('pre');
highlight.registerLanguage = () => {};

function renderSample() {
  const demo = { auth: { code: 'Auth' }, sender: { code: 'Send' }, receiver: { code: 'Listen' } };
  const states = [{ go: { sse: demo } }, false, null, 'sse'];
  const Samples = loadUI('components/apps/AppCodeSamples.tsx', {
    react: { ...React, useState: () => [states.shift(), () => {}] },
    '../../services/api': {},
    'react-syntax-highlighter/dist/esm/prism-light': highlight,
    'react-syntax-highlighter/dist/esm/styles/prism/vsc-dark-plus': {},
    ...Object.fromEntries(['go','python','javascript','js-extras','java','cpp','rust','ruby']
      .map(l => ['react-syntax-highlighter/dist/esm/languages/prism/' + l, grammar])),
  }).default;
  return new JSDOM(renderToStaticMarkup(React.createElement(Samples, {appId: 'demo'}))).window.document;
}

test('sample channel, steps and copy controls provide 44px targets with room to wrap', () => {
  const doc = renderSample();
  const steps = [...doc.querySelectorAll('[role=tab]')].filter(e => /^\d\./.test(e.textContent));
  assert.equal(steps.length, 3);
  for (const node of [doc.querySelector('select'), ...steps, doc.querySelector('button:not([role=tab])')]) {
    assert.ok(node && /\b(?:min-)?h-11\b/.test(node.className), node?.textContent);
  }
  assert.ok(steps[0].closest('[role=tablist]').classList.contains('flex-wrap'));
});
