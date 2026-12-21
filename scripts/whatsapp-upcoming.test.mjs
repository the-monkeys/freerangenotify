import assert from 'node:assert/strict';
import { readFileSync, existsSync } from 'node:fs';
import { createRequire } from 'node:module';
import { resolve, dirname } from 'node:path';
import { runInNewContext } from 'node:vm';
import test from 'node:test';
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const React = require('react');
const { renderToStaticMarkup } = require('react-dom/server');
const ts = require('typescript');
const root = resolve('ui/src');
const presentation = tag => ({ children, variant, size, ...props }) => React.createElement(tag, props, children);
const navigation = { appID: 'review', more: false, tabHref: tab => `/apps/review?tab=${tab}` };
const link = ({ to, children, ...props }) => React.createElement('a', { ...props, href: to }, children);
function load(file, cache = new Map()) {
  if (cache.has(file)) return cache.get(file);
  const exported = {}; cache.set(file, exported);
  const boundary = name => {
    if (name === 'react-router-dom') return { useLocation: () => ({ pathname: '/apps/review' }), useSearchParams: () => [new URLSearchParams('tab=overview')] };
    if (name.endsWith('/NavigationProvider')) return { GuardedLink: link, useNavigation: () => navigation };
    if (name.endsWith('/AppNavContext')) return { useAppNavOptional: () => ({ appId: 'review', appName: 'Review', unreadCount: 0 }) };
    if (name.endsWith('/ui/sidebar')) return { useSidebar: () => ({ isMobile: false, setOpenMobile() {} }), ...Object.fromEntries(['SidebarGroup', 'SidebarGroupContent', 'SidebarGroupLabel', 'SidebarMenu', 'SidebarMenuItem'].map(key => [key, presentation('div')])) };
    if (name.endsWith('/ui/badge')) return { Badge: presentation('span') };
    if (name.endsWith('/ui/input')) return { Input: presentation('input') };
    if (name.endsWith('/ui/button')) return { Button: presentation('button') };
    if (name.startsWith('.')) {
      const base = resolve(dirname(file), name);
      const target = ['.tsx', '.ts'].map(ext => base + ext).find(existsSync);
      if (target) return load(target, cache);
    }
    return require(name);
  };
  const source = readFileSync(file, 'utf8');
  runInNewContext(ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX } }).outputText, { exports: exported, require: boundary });
  return exported;
}

for (const [surface, file, component, props] of [
  ['desktop sidebar', 'components/sidebar/AppDetailSidebarNav.tsx', 'default', { appId: 'review' }],
  ['mobile and tablet tools', 'components/navigation/AppNavigation.tsx', 'AppMoreNavigation', {}],
]) test(`${surface} keeps WhatsApp visible without a navigable target`, () => {
  const html = renderToStaticMarkup(React.createElement(load(resolve(root, file))[component], props));
  const button = html.match(/<button\b[^>]*aria-label="WhatsApp[^\"]*Upcoming"[^>]*>/)?.[0];
  assert.ok(button, 'WhatsApp must remain visible as an Upcoming item');
  assert.match(button, /\bdisabled=""/);
  assert.match(button, /aria-disabled="true"/);
  assert.ok(!html.includes('href="/apps/review?tab=whatsapp"'), 'No link or modifier-click navigation may remain');
  assert.match(html, /href="\/apps\/review\?tab=team"/, 'Other tools remain directly accessible');
});

test('legacy WhatsApp routes stay valid and ordinary tools remain available', () => {
  const config = load(resolve(root, 'config/appDetailNav.tsx'));
  assert.ok(config.VALID_TABS.includes('whatsapp'));
  assert.ok(config.ALL_TABS.some(tab => tab.id === 'whatsapp'));
  assert.ok(config.ALL_TABS.filter(tab => tab.id !== 'whatsapp').every(tab => !tab.upcoming));
});
