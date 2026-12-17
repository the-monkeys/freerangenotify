import assert from 'node:assert/strict';
import test from 'node:test';
import { createRequire } from 'node:module';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const { JSDOM } = createRequire(new URL('../ui/package.json', import.meta.url))('jsdom');
const props = { label: 'Template', value: 'owned-template', onChange() {}, fetcher: async () => [], labelKey: 'name', valueKey: 'id', required: true, hint: 'Choose an owned template.' };
const Picker = loadUI('components/ResourcePicker.tsx').default;
const documentFor = element => new JSDOM(renderToStaticMarkup(element)).window.document;

test('resource picker visible label names its actual combobox and links required guidance', () => {
  const doc = documentFor(React.createElement(Picker, props));
  const label = doc.querySelector('label'), combo = doc.querySelector('[role="combobox"]');
  assert.equal(label.control, combo, 'Visible field label must resolve to the combobox');
  assert.equal(combo.getAttribute('aria-required'), 'true');
  assert.equal(doc.getElementById(combo.getAttribute('aria-describedby'))?.textContent, props.hint);
  assert.equal(combo.type, 'button');
});

test('multiple resource pickers have distinct label targets', () => {
  const doc = documentFor(React.createElement(React.Fragment, null,
    React.createElement(Picker, props), React.createElement(Picker, { ...props, label: 'Recipient' })));
  const labels = [...doc.querySelectorAll('label')];
  assert.ok(labels.every(label => label.control));
  assert.notEqual(labels[0].htmlFor, labels[1].htmlFor);
});

test('clear is a named native sibling button rather than an interactive child of the trigger', () => {
  const doc = documentFor(React.createElement(Picker, props));
  const combo = doc.querySelector('[role="combobox"]');
  assert.equal(combo.querySelectorAll('button,[role="button"]').length, 0);
  const clear = doc.querySelector('button[aria-label="Clear Template"]');
  assert.ok(clear, 'Clear must be keyboard accessible');
  assert.equal(clear.type, 'button');
});

test('clear invokes only the existing null-selection callback', () => {
  const changes = [], stateChanges = [];
  const hooks = { ...React, useId: () => 'picker', useEffect() {}, useRef: initial => ({ current: initial }), useState: initial => [initial, value => stateChanges.push(value)] };
  const C = loadUI('components/ResourcePicker.tsx', { react: hooks }).default;
  let clear;
  function visit(node) {
    if (!node || typeof node !== 'object') return;
    if (Array.isArray(node)) return node.forEach(visit);
    if (node.props?.['aria-label'] === 'Clear Template') clear = node;
    visit(node.props?.children);
  }
  visit(C({ ...props, onChange: value => changes.push(value) }));
  assert.ok(clear);
  clear.props.onClick();
  assert.deepEqual(changes, [null]);
  assert.deepEqual(stateChanges, [], 'Clearing must not open the picker or submit a form');
});

test('open picker names search and exposes selection without submit buttons', () => {
  let state = 0;
  const hooks = { ...React, useState: initial => React.useState(state++ === 0 ? true : state === 2 ? [{ id: 'owned-template', name: 'Weekend Letterpress Workshop Reminders' }] : initial) };
  // Render only the SSR portal boundary inline; real trigger/controls stay intact.
  const Content = ({ children }) => React.createElement('div', { role: 'dialog' }, children);
  const popover = loadUI('components/ui/popover.tsx');
  const C = loadUI('components/ResourcePicker.tsx', { react: hooks, './ui/popover': { ...popover, PopoverContent: Content } }).default;
  const doc = documentFor(React.createElement(C, props));
  assert.ok(doc.querySelector('input[aria-label="Search Template"]'));
  const choice = [...doc.querySelectorAll('[role="dialog"] button')].find(button => button.textContent === 'Weekend Letterpress Workshop Reminders');
  assert.ok(choice);
  const trigger = doc.querySelector('[role="combobox"]');
  assert.match(trigger.className, /h-auto/);
  assert.match(trigger.querySelector('span').className, /whitespace-normal/);
  assert.match(choice.querySelector('span').className, /overflow-wrap:anywhere/);
  assert.equal(choice.type, 'button');
  assert.equal(choice.getAttribute('aria-pressed'), 'true');
});
