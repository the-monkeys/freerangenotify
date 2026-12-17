import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React } from './ui-render-helper.mjs';

function options(supported, search='') {
  const hooks = {...React, useState: v => [v === '' ? search : v, () => {}], useMemo: fn => fn(), useCallback: fn => fn};
  const { TimezonePicker } = loadUI('components/TimezonePicker.tsx', {react:hooks}, {
    Intl: { DateTimeFormat:Intl.DateTimeFormat, supportedValuesOf:supported },
  });
  const keys = [];
  function walk(node) {
    if (Array.isArray(node)) return node.forEach(walk);
    if (!node?.props) return;
    if (node.type === 'button') keys.push(node.key);
    walk(node.props.children);
  }
  walk(TimezonePicker({value:'Asia/Calcutta', onChange(){}}));
  return keys;
}

test('UTC and both India timezone names remain searchable across browser lists',()=>{
  for(const supported of [()=>['Asia/Calcutta'],()=>['UTC','Asia/Kolkata'],undefined]) {
    const all=options(supported);
    for(const id of ['UTC','Asia/Kolkata','Asia/Calcutta']) {
      assert.equal(all.filter(v=>v===id).length,1,id);
      assert.ok(options(supported,id.toLowerCase()).includes(id));
    }
  }
});
