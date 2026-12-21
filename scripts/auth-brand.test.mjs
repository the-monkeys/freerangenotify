import assert from 'node:assert/strict';
import test from 'node:test';
import { React, MemoryRouter, loadUI, renderToStaticMarkup } from './ui-render-helper.mjs';

test('authentication pages display the established product logo and wordmark', () => {
  const AuthLayout = loadUI('layouts/AuthLayout.tsx').default;
  const html = renderToStaticMarkup(React.createElement(MemoryRouter, null, React.createElement(AuthLayout)));
  assert.match(html, /<img[^>]*src="\/logo\/logo.svg"[^>]*alt="FreeRangeNotify Logo"/);
  assert.match(html, /FreeRange/);
  assert.match(html, /Notify/);
  assert.match(html, /href="\/"/);
});
