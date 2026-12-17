import assert from 'node:assert/strict';
import test from 'node:test';
import { React, loadUI, renderToStaticMarkup } from './ui-render-helper.mjs';

const { SearchInput } = loadUI('components/SearchInput.tsx');
const render = (value, props = {}) => renderToStaticMarkup(
  React.createElement(SearchInput, { value, onChange() {}, ...props })
);

test('recipient search reserves space for a full touch target without resizing when populated', () => {
  const empty = render('');
  const populated = render('Maya');
  assert.match(empty, /<input [^>]*\bmin-h-11\b/);
  assert.doesNotMatch(empty, /<button/);
  assert.match(populated, /<input [^>]*\bpr-11\b/);
  assert.match(populated, /<button type="button" aria-label="Clear search" [^>]*\bsize-11\b/);
  assert.match(populated, /<button [^>]*\bright-0\b/);
});

test('clearing returns keyboard focus to the filter before its button disappears', () => {
  const calls = [];
  const input = { focus: () => calls.push('focus') };
  const { SearchInput: Search } = loadUI('components/SearchInput.tsx', {
    react: { ...React, useRef: () => ({ current: input }) },
  });
  const field = Search({ value: 'Maya', onChange: value => calls.push(value) });
  const children = React.Children.toArray(field.props.children);
  assert.ok(children.some(child => child.props.ref?.current === input));
  children.find(child => child.type === 'button').props.onClick();
  assert.deepEqual(calls, ['focus', '']);
});

test('subscriber search retains its accessible name and only one clear button', () => {
  const markup = render('Ravi', { type: 'search', ariaLabel: 'Find subscribers', showSearchIcon: true });
  assert.match(markup, /aria-label="Find subscribers"/);
  assert.match(markup, /webkit-search-cancel-button/);
  assert.match(markup, /\bpl-9\b/);
  assert.equal(markup.match(/<button/g)?.length, 1);
});
