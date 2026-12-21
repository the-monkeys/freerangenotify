import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { runInNewContext } from 'node:vm';
import test from 'node:test';
import { loadUI } from './ui-render-helper.mjs';
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const React = require('react');
const { renderToStaticMarkup } = require('react-dom/server');
const ts = require('typescript');
const presentation = tag => ({ children, variant, size, ...props }) => React.createElement(tag, props, children);
const load = () => {
  const source = readFileSync(new URL('../ui/src/pages/TemplateLibrary.tsx', import.meta.url), 'utf8') + '\nexport { TemplateLibraryCard, WhatsAppMobilePreview };';
  const result = {};
  const componentRequire = name => {
    if (name.endsWith('/ui/button')) return { Button: presentation('button') };
    if (name.endsWith('/ui/input')) return { Input: presentation('input') };
    if (name.endsWith('/templates/EmailPreviewViewport')) return {};
    if (name.endsWith('/lib/templatePreviewSecurity')) return loadUI('lib/templatePreviewSecurity.ts', { dompurify: require('dompurify')(new (require('jsdom').JSDOM)('').window) });
    if (name.endsWith('/ui/card')) return { Card: presentation('section'), CardContent: presentation('div'), CardHeader: presentation('div'), CardTitle: presentation('h2') };
    if (name.endsWith('/ui/badge')) return { Badge: presentation('span') };
    if (name === '../services/api' || name === '../contexts/AppNavContext' || name === '../hooks/use-api-query' || name.endsWith('/ui/skeleton') || name.endsWith('/ui/slide-panel') || name.endsWith('/ui/tabs')) return {};
    return require(name);
  };
  runInNewContext(ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX } }).outputText, { exports: result, require: componentRequire, localStorage: {getItem:()=>null} });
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

test('library WhatsApp preview keeps formatting without executable event handlers', () => {
  const {JSDOM}=require('jsdom');
  const html=renderToStaticMarkup(React.createElement(load().WhatsAppMobilePreview, {rendered:'<p><strong>Order ready</strong></p><img src="broken" onerror="alert(1)"><a href="javascript:alert(1)">Unsafe</a>'}));
  const doc=new JSDOM(html).window.document;
  assert.equal(doc.querySelector('[onerror]'),null);
  assert.equal(doc.querySelector('a').getAttribute('href'),null);
  assert.equal(doc.querySelector('p strong').textContent,'Order ready');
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

test('library channels and search fit compact viewports with touch-sized controls', () => {
  const { JSDOM } = require('jsdom');
  let slot = 0;
  const data = ['email', 'webhook', 'sse', 'sms', 'push'].map(channel => ({
    channel, name: channel + '_notice', variables: [], body: 'Local test',
  }));
  const sample = {...data[0],subject:'Welcome to Cedar Parcel Dispatch, Morgan. Your collection is ready at the harbour.'};
  const Page = loadUI('pages/TemplateLibrary.tsx', {
    react: {...React, useState(initial) {
      const index = slot++;
      return React.useState(index === 2 ? data : index === 3 ? false : index === 8 ? sample : initial);
    }},
    'react-router-dom': {useNavigate: () => () => {}, useParams: () => ({id:'cedar'}), useSearchParams: () => [new URLSearchParams()]},
    '../contexts/AppNavContext': {useAppNav: () => ({})},
    '../services/api': {},
    dompurify: require('dompurify')(new JSDOM('').window),
  }).default;
  const doc = new JSDOM(renderToStaticMarkup(React.createElement(Page))).window.document;
  const subject = [...doc.querySelectorAll('span,p')].find(el=>el.textContent === 'Subject: '+sample.subject);
  assert.ok(subject);
  assert.match(subject.className,/overflow-wrap:anywhere/);
  assert.doesNotMatch(subject.className,/whitespace-nowrap/);
  const tabs = doc.querySelector('[aria-label="Library channels"]');
  assert.equal(tabs.querySelectorAll('[role=tab]').length, 6);
  assert.match(tabs.className, /grid-cols-2/);
  for (const control of doc.querySelectorAll('[role=tab],input[type=search]')) {
    assert.match(control.className, /min-h-11/);
    assert.doesNotMatch(control.className, /sm:min-h-8/);
  }
});
