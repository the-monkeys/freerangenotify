import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

for (const [file, path] of [
  ['components/AppFiles.tsx', 'file-attachments'],
  ['components/AppNotifications.tsx', 'notifications'],
  ['pages/AppDetail.tsx', 'getting-started'],
  ['pages/WorkspaceBilling.tsx', 'pricing'],
]) {
  test(file + ' keeps the local guide link in its own touch target', () => {
    const source = readFileSync(new URL('../ui/src/' + file, import.meta.url), 'utf8');
    const tag = source.match(new RegExp('<(?:a|Link) [^>]*(?:href|to)="/docs/' + path + '"[^>]*>'))?.[0];
    assert.ok(tag);
    assert.match(tag, /\bmin-h-11\b/);
    assert.match(tag, /\bw-fit\b/);
  });
}
