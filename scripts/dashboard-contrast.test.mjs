import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { loadUI, loadUIHandler } from './ui-render-helper.mjs';

// Pin the color pairs checked in the inbuilt browser. Class checks supplement,
// but cannot replace, measuring the composited text and background together.
const source = path => readFileSync(new URL('../ui/src/' + path, import.meta.url), 'utf8');

test('inactive tabs use an opaque muted label and retain explicit active contrast', () => {
  const { TabsTrigger } = loadUI('components/ui/tabs.tsx');
  const { className } = TabsTrigger({value:'sender'}).props;
  assert.match(className, /(?:^| )text-muted-foreground(?: |$)/);
  assert.match(className, /data-active:text-foreground/);
});

test('notification statuses pair pale backgrounds with darker text, including archived', () => {
  const badge = loadUIHandler('components/AppNotifications.tsx','getStatusBadgeClass',{});
  for (const status of ['sent','pending','digested','delivered','read','archived','queued','failed','snoozed']) {
    assert.match(badge(status), /bg-(\w+)-100 text-\1-800\b/, status);
  }
});

test('integration deletion warnings have contrasting foregrounds on both themes', () => {
  const page = source('pages/AppDetail.tsx');
  assert.match(page, /<CardTitle className="[^"]*text-red-800 dark:text-red-200[^"]*">Danger Zone/);
  assert.match(page, /<Button className="[^"]*text-red-800 dark:text-red-200[^"]*"[^<]*>\s*Delete Application/);
});

test('billing status and usage guidance avoid midtone text on tinted panels', () => {
  const page = source('pages/WorkspaceBilling.tsx');
  assert.equal(page.match(/text-amber-800 dark:text-amber-200/g)?.length, 2);
  assert.match(page,/text-green-800 dark:text-green-200/);
  assert.doesNotMatch(page, /text-amber-600/);
});
