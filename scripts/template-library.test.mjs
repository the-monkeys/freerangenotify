import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { runInNewContext } from 'node:vm';
import test from 'node:test';
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const React = require('react');
const { renderToStaticMarkup } = require('react-dom/server');
const ts = require('typescript');
const presentation = tag => ({ children, variant, size, ...props }) => React.createElement(tag, props, children);
const load = () => {
  const source = readFileSync(new URL('../ui/src/pages/TemplateLibrary.tsx', import.meta.url), 'utf8') + '\nexport { TemplateLibraryCard };';
  const result = {};
  const componentRequire = name => {
    if (name.endsWith('/ui/button')) return { Button: presentation('button') };
    if (name.endsWith('/ui/input')) return { Input: presentation('input') };
    if (name.endsWith('/templates/EmailPreviewViewport')) return {};
    if (name.endsWith('/ui/card')) return { Card: presentation('section'), CardContent: presentation('div'), CardHeader: presentation('div'), CardTitle: presentation('h2') };
    if (name.endsWith('/ui/badge')) return { Badge: presentation('span') };
    if (name === '../services/api' || name === '../contexts/AppNavContext' || name === '../hooks/use-api-query' || name.endsWith('/ui/skeleton') || name.endsWith('/ui/slide-panel') || name.endsWith('/ui/tabs')) return {};
    return require(name);
  };
  runInNewContext(ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX } }).outputText, { exports: result, require: componentRequire });
  return result;
};

test('library collection rows never mount email bodies before a preview is requested', () => {
  const body = '<p>PRIVATE_PREVIEW_BODY {{.customer_name}}</p>';
  const html = renderToStaticMarkup(React.createElement(load().TemplateLibraryCard, {
    template: { id: 'built-in', name: 'invoice_email', channel: 'email', description: 'Invoice ready', body, variables: ['customer_name'] },
    category: 'transactional', defaultRenderData: {}, cloning: null, onOpenFullscreen() {}, onImport() {},
  }));
  assert.ok(!html.includes('<iframe'), 'Browsing the library must not instantiate every email iframe');
  assert.ok(!html.includes('PRIVATE_PREVIEW_BODY'), 'Source markup is only used by the selected preview');
  assert.match(html, />Preview<\/button>/);
  assert.match(html, />Import<\/button>/);
});

test('library rows keep variables metadata and disable imports while a copy is pending', () => {
  const html = renderToStaticMarkup(React.createElement(load().TemplateLibraryCard, {
    template: { id: 'built-in', name: 'invoice_email', channel: 'email', variables: ['customer_name', 'legacy_unused'] },
    category: 'transactional', defaultRenderData: {}, cloning: 'invoice_email', onOpenFullscreen() {}, onImport() {},
  }));
  assert.match(html, /2 fields/);
  assert.match(html, /disabled=""/);
  assert.match(html, /Invoice Email/);
});
