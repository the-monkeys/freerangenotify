import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const { JSDOM } = createRequire(new URL('../ui/package.json', import.meta.url))('jsdom');
const schedule = {
  id: 'owned-schedule', name: 'Annual service check', status: 'inactive',
  workflow_trigger_id: 'order_status', cron: '0 9 1 12 *', target_type: 'topic',
};

function render({ withWorkflow = true, editing = true } = {}) {
  let state = 0;
  const overrides = {
    react: {
      ...React,
      useState(initial) {
        const index = state++;
        if (index === 3) return React.useState(true);
        if (index === 4 && editing) return React.useState(schedule);
        if (index === 10) return React.useState('topic');
        return React.useState(initial);
      },
    },
    '../../services/api': {},
    '../workflows/useWorkflowAccess': {useWorkflowAccess:()=>({canWrite:false})},
    '../../hooks/use-api-query': {
      useApiQuery: () => ({
        loading: false,
        refetch() {},
        data: {
          schedules: [schedule], total: 1, topics: [],
          workflows: withWorkflow ? [{ id: 'owned-workflow', name: 'Order status', trigger_id: 'order_status' }] : [],
        },
      }),
    },
    'react-router-dom': { Link: ({ children }) => React.createElement('a', null, children) },
  };
  const Page = loadUI('pages/schedules/SchedulesList.tsx', overrides, {
    localStorage: { getItem: () => null },
  }).default;
  return new JSDOM(renderToStaticMarkup(React.createElement(Page, {
    apiKey: 'dashboard:owned-app', embedded: true, canWrite: true,
  }))).window.document;
}

function assertLabel(doc, text) {
  const label = [...doc.querySelectorAll('label')].find(node => node.textContent.replace('*', '').trim() === text);
  assert.ok(label?.control, `${text} must name its actual control`);
  if (label.textContent.includes('*')) assert.equal(label.control.getAttribute('aria-required'), 'true', text);
}

test('schedule editor associates the visible labels with the actual form controls', () => {
  const doc = render();
  for (const name of ['Name', 'Workflow', 'Timezone', 'Cron', 'Target', 'Topic', 'Payload (optional JSON)', 'Status']) {
    assertLabel(doc, name);
  }
});

test('the workflow trigger ID fallback has an associated required label', () => {
  assertLabel(render({ withWorkflow: false, editing: false }), 'Workflow Trigger ID');
});

test('a schedule row names its actions for keyboard and screen reader users', () => {
  const menu = render().querySelector('tbody button[aria-label="Actions for Annual service check"]');
  assert.ok(menu);
  assert.equal(menu.getAttribute('aria-haspopup'), 'menu');
});

test('schedule selectors allow long workflow, topic and timezone labels to wrap',()=>{
  const doc = render();
  const fields = [...doc.querySelectorAll('label')].map(l=>l.control).filter(c=>c?.getAttribute('role')==='combobox');
  assert.equal(fields.length,5);
  for(const field of fields) {
    assert.match(field.className,/h-auto/);
    assert.match(field.className,/whitespace-normal/);
    assert.doesNotMatch(field.querySelector('span')?.className || '',/truncate/);
  }
});
