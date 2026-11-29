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
