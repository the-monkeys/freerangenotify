import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { runInNewContext } from 'node:vm';
import test from 'node:test';
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const ts = require('typescript');
function reader() {
  const code = ts.transpileModule(readFileSync(new URL('../ui/src/lib/emailPreview.ts', import.meta.url), 'utf8'), { compilerOptions: { module: ts.ModuleKind.CommonJS } }).outputText;
  const result = {}; runInNewContext(code, { exports: result }); return result;
}
test('all three email modes retain their own iframe viewport widths', () => {
  const preview = reader();
  for (const [mode, expected] of [['desktop', 1024], ['tablet', 768], ['mobile', 390]]) {
    const layout = preview.emailPreviewLayout(mode, 600);
    assert.equal(layout.width, expected);
    assert.ok(layout.scaledWidth <= 600);
    assert.ok(layout.scale > 0 && layout.scale <= 1);
  }
});
test('small panels fit the visual frame without changing the emulated viewport', () => {
  const layout = reader().emailPreviewLayout('desktop', 320);
  assert.equal(layout.width, 1024);
  assert.equal(layout.scaledWidth, 320);
  assert.equal(layout.scale, 0.3125);
});
test('wide panels do not upscale mobile content and hidden panels stay finite', () => {
  const preview = reader();
  assert.equal(preview.emailPreviewLayout('mobile', 1600).scale, 1);
  for (const width of [0, -1, Number.NaN]) {
    const layout = preview.emailPreviewLayout('tablet', width);
    assert.ok(Number.isFinite(layout.scale) && layout.scale > 0);
  }
});

test('library device previews preserve their stricter read-only iframe sandbox', () => {
  const React = require('react');
  const { renderToStaticMarkup } = require('react-dom/server');
  const exported = {};
  const source = readFileSync(new URL('../ui/src/components/templates/EmailPreviewViewport.tsx', import.meta.url), 'utf8');
  runInNewContext(ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX } }).outputText, {
    exports: exported, require: name => name === '../../lib/emailPreview' ? reader() : name === '../ui/button' ? { Button: ({ children, variant, size, ...props }) => React.createElement('button', props, children) } : require(name),
  });
  const html = renderToStaticMarkup(React.createElement(exported.EmailPreviewViewport, { html: '<p>Original email</p>', sandbox: '', title: 'Library preview' }));
  assert.match(html, /sandbox=""/);
  assert.ok(!html.includes('allow-scripts'), 'Library content cannot gain scripting privileges from the shared device preview');
  assert.match(html, /title="Library preview"/);
});
