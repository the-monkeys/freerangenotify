import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const {default: EmptyState}=loadUI('components/EmptyState.tsx');
const action={label:'New Schedule', onClick() {}};

test('empty-state actions keep a full touch target at desktop and tablet widths',()=>{
  const html=renderToStaticMarkup(React.createElement(EmptyState,{title:'No schedules',action}));
  assert.match(html,/<button [^>]*type="button"/);
  assert.match(html,/ min-h-11[ "]/);
  assert.match(html,/ min-w-11[ "]/);
  assert.match(html,/ whitespace-normal[ "]/);
  assert.match(html,/New Schedule/);
});

test('empty states without a permitted action remain read only',()=>{
  const html=renderToStaticMarkup(React.createElement(EmptyState,{title:'No schedules'}));
  assert.doesNotMatch(html,/<button/);
});
