import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

for (const name of ['Subscriptions', 'Payments', 'Deliveries']) {
  test(name + ' pagination can wrap on small screens', () => {
    const file = new URL('../ui/src/components/biz-billing/BizBilling' + name + '.tsx', import.meta.url);
    const src = readFileSync(file, 'utf8');
    const index = src.indexOf('Previous ' + name.toLowerCase());
    assert.notEqual(index, -1);
    const group = src.slice(src.lastIndexOf('<div', index), index);
    assert.match(group, /className="[^"]*flex-wrap/);
  });
}
