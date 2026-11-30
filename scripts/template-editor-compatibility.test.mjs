import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { runInNewContext } from 'node:vm';
import test from 'node:test';
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const React = require('react');
const { renderToStaticMarkup } = require('react-dom/server');
const ts = require('typescript');
let builderCalls = 0;
const presentation = tag => ({ children, variant, size, ...props }) => React.createElement(tag, props, children);
const componentRequire = name => {
  if (name === './ui/button') return { Button: presentation('button') };
  if (name === './ui/textarea') return { Textarea: presentation('textarea') };
  if (name === './ui/badge') return { Badge: presentation('span') };
  if (name === './templates/EmailBlockBuilder') return { EmailBlockBuilder: () => { builderCalls++; return React.createElement('div', null, 'Block builder'); } };
  return require(name);
};
const code = ts.transpileModule(readFileSync(new URL('../ui/src/components/TemplateEditor.tsx', import.meta.url), 'utf8'), {
  compilerOptions: { module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX, target: ts.ScriptTarget.ES2022 },
}).outputText;
const exported = {};
runInNewContext(code, { exports: exported, require: componentRequire });
const escape = text => text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;').replaceAll("'", '&#x27;');

test('existing arbitrary email HTML opens directly as unchanged source without parsing through blocks', () => {
  builderCalls = 0;
  const body = '<!DOCTYPE html>\n<!--[if mso]><table><![endif]--><p style="color:navy">{{.customer_name}} {{invoice_number}}</p>';
  const changes = [];
  const html = renderToStaticMarkup(React.createElement(exported.default, { content: body, channel: 'email', initialMode: 'html', variables: ['customer_name', 'invoice_number', 'legacy_unused'], onChange: value => changes.push(value) }));
  assert.equal(builderCalls, 0, 'Existing source must not pass through the block parser on open');
  assert.ok(html.includes('aria-label="Template HTML source"'));
  assert.ok(html.includes(escape(body)), 'HTML whitespace, conditionals and both placeholder forms are retained');
  assert.deepEqual(changes, []);
});
test('new email templates retain their existing builder default', () => {
  builderCalls = 0;
  renderToStaticMarkup(React.createElement(exported.default, { content: '', channel: 'email', onChange: () => {} }));
  assert.equal(builderCalls, 1);
});
test('non-email template source retains literal placeholders', () => {
  const body = 'Invoice {{invoice_number}} for {{.customer_name}}';
  const html = renderToStaticMarkup(React.createElement(exported.default, { content: body, channel: 'sms', onChange: () => {} }));
  assert.ok(html.includes('aria-label="Template text source"'));
  assert.ok(html.includes(body));
});
