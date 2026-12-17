import assert from 'node:assert/strict';
import test from 'node:test';
import { React, loadUI } from './ui-render-helper.mjs';

const reader = {user_id:'reader-7', email:'ravi.sethi+letterpress@example.com'};

function picker(listAll = async () => ({users:[reader],total_count:1})) {
  const state = [], changes = [];
  let cursor;
  const hooks = {...React, useCallback: f => f, useEffect() {},
    useState(initial) {
      const index = cursor++;
      if (!(index in state)) state[index] = initial;
      return [state[index], next => {
        state[index] = typeof next === 'function' ? next(state[index]) : next;
      }];
    },
    useRef(initial) { return hooks.useState({ current:initial })[0]; },
  };
  const Picker = loadUI('components/UserMultiSelect.tsx', {
    react: hooks, '../services/api':{ usersAPI:{ listAll } },
    '../hooks/use-user-search':{ useUserSearch:()=>({users:[reader],totalCount:1}) },
  }).default;
  const selected = [reader.user_id];
  function render(value=selected) {
    cursor=0;
    const nodes=[];
    function visit(node) {
      if (Array.isArray(node)) return node.forEach(visit);
      if (!node?.props) return;
      nodes.push(node);
      visit(node.props.children);
    }
    visit(Picker({apiKey:'dashboard:local',value,onChange:ids=>changes.push([...ids])}));
    return nodes;
  }
  const initial=render();
  initial.find(x=>x.props.onOpenChange).props.onOpenChange(true);
  initial.find(x=>x.props.placeholder).props.onChange('Ravi');
  render().find(x=>x.props.onCheckedChange).props.onCheckedChange(true);
  changes.length=0;
  return {render,changes};
}

test('bulk results have a named checkbox and a full row label', () => {
  const nodes=picker().render();
  const box=nodes.find(x=>x.props.onCheckedChange);
  assert.ok(box.props['aria-label']?.includes(reader.email));
  assert.ok(nodes.some(x=>x.type==='label' && /min-h-11/.test(x.props.className)));
});

test('bulk controls and long selected addresses stay within the dialog', () => {
  const nodes=picker().render();
  const content=nodes.find(x=>x.props.className?.includes('max-w-4xl'));
  assert.match(content.props.className,/grid-cols-1/);
  assert.match(content.props.className,/dialog-close.*size-11/);
  const buttons=nodes.filter(x=>x.type==='button');
  assert.equal(buttons.length,3);
  for (const b of buttons) assert.match(b.props.className,/min-h-11/);
  assert.ok(buttons.some(b=>b.props['aria-label']?.includes(reader.email)));
  assert.ok(nodes.some(x=>x.props.children===reader.email && x.props.className?.includes('wrap-anywhere')));
});
