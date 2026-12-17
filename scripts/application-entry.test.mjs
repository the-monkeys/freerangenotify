import assert from 'node:assert/strict';
import { readFileSync, existsSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';

const require = createRequire(new URL('../ui/package.json', import.meta.url));
const ts = require('typescript');
const root = fileURLToPath(new URL('../ui/src/', import.meta.url));
const files = new Set(), packages = new Set();
function visit(file) {
  if (files.has(file)) return;
  files.add(file);
  const source = ts.createSourceFile(file, readFileSync(file, 'utf8'), ts.ScriptTarget.Latest, true);
  for (const statement of source.statements) {
    if (!ts.isImportDeclaration(statement) || statement.importClause?.isTypeOnly) continue;
    const specifier = statement.moduleSpecifier.text;
    if (!specifier.startsWith('.') && !specifier.startsWith('@/')) { packages.add(specifier); continue; }
    const target = specifier.startsWith('@/') ? resolve(root, specifier.slice(2)) : resolve(dirname(file), specifier);
    const dependency = ['.tsx', '.ts', '/index.tsx', '/index.ts'].map(extension => target + extension).find(existsSync);
    if (dependency) visit(dependency);
  }
}
visit(resolve(root, 'pages/AppDetail.tsx'));

test('opening an application does not eagerly load inactive feature panels', () => {
  for (const panel of ['components/AppTemplates.tsx', 'components/AppNotifications.tsx', 'components/AppBizBilling.tsx', 'pages/TemplateLibrary.tsx', 'pages/whatsapp/WhatsAppConversations.tsx']) {
    assert.ok(!files.has(resolve(root, panel)), `${panel} is blocking the application entry`);
  }
});

test('integration code highlighting is outside the application form startup path', () => {
  assert.ok(!files.has(resolve(root, 'components/apps/AppCodeSamples.tsx')), 'Integration examples block the application form');
  assert.ok(![...packages].some(name => name.startsWith('react-syntax-highlighter')), 'Syntax highlighting blocks the application form');
});

test('Overview only registers the seven languages offered by its code sample picker', () => {
  const source = readFileSync(resolve(root, 'components/apps/AppCodeSamples.tsx'), 'utf8');
  const literals = ts.createSourceFile('samples.tsx', source, ts.ScriptTarget.Latest, true);
  const imports = literals.statements.filter(ts.isImportDeclaration).map(s => s.moduleSpecifier.text);
  assert.ok(imports.includes('react-syntax-highlighter/dist/esm/prism-light'));
  assert.ok(!imports.includes('react-syntax-highlighter'));
  const prefix = 'react-syntax-highlighter/dist/esm/languages/prism/';
  assert.deepEqual(imports.filter(s => s.startsWith(prefix)).map(s => s.slice(prefix.length)).sort(),
    ['cpp', 'go', 'java', 'javascript', 'js-extras', 'python', 'ruby', 'rust']);
});
