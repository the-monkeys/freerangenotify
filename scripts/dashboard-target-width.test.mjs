import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

for (const [file,control,tag] of [
  ['pages/AppDetail.tsx','copy application ID',/<Button [^>]+aria-label="Copy application ID"/],
  ['components/AppNotifications.tsx','all history',/<TabsTrigger [^>]*value="all"[^>]+>All<\/TabsTrigger>/],
]) {
  test(control+' reserves both touch dimensions even on large tablets',()=>{
    const text=readFileSync(new URL('../ui/src/'+file,import.meta.url),'utf8');
    const classes=text.match(tag)?.[0].match(/className="([^"]+)"/)?.[1].split(' ')??[];
    assert.ok(classes.includes('min-w-11'));
    assert.ok(classes.includes('min-h-11'));
  });
}
