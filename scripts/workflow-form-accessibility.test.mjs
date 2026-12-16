import assert from 'node:assert/strict';
import test from 'node:test';
import { createRequire } from 'node:module';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const { JSDOM } = createRequire(new URL('../ui/package.json', import.meta.url))('jsdom');
const storage = { getItem: key => key === 'last_app_id' ? 'owned-app' : 'dashboard:owned-app' };
const router = { useParams: () => ({}), useNavigate: () => () => {}, useSearchParams: () => [new URLSearchParams('scope=dashboard%3Aowned-app')] };
const documentFor = element => new JSDOM(renderToStaticMarkup(element)).window.document;

function labelled(doc, text) {
  const label = [...doc.querySelectorAll('label')].find(el => el.textContent.replace('*', '').trim() === text);
  assert.ok(label, `Visible label ${text}`);
  assert.ok(label.control, `${text} must resolve to its actual control`);
  if (label.textContent.includes('*')) assert.equal(label.control.getAttribute('aria-required'), 'true', `${text} required state`);
}

for (const text of ['Name', 'Trigger ID', 'Description']) {
  test(`Workflow ${text} has a programmatically associated visible label`, () => {
    const Page = loadUI('pages/workflows/WorkflowBuilder.tsx', {'./useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true,loading:false})}, 'react-router-dom': router, '../../services/api': {} }, { localStorage: storage }).default;
    labelled(documentFor(React.createElement(Page)), text);
  });
}

const stepCases = [
  ['channel', { channel: 'email', template_id: 'owned-template' }, ['Step Type', 'Step Name', 'Channel', 'Template', 'Provider (optional)']],
  ['delay', { duration: '2s' }, ['Step Type', 'Step Name', 'Duration']],
  ['digest', { digest_key: 'orders', window: '5m', max_batch: 0 }, ['Step Type', 'Step Name', 'Digest Key', 'Window', 'Max Batch']],
  ['condition', { condition: { field: 'payload.opened', operator: 'eq', value: false } }, ['Step Type', 'Step Name', 'Field', 'Operator', 'Value']],
];
for (const [type, config, labels] of stepCases) {
  test(`${type} Workflow step fields have real label/control relationships`, () => {
    const Step = loadUI('components/workflows/WorkflowStepEditor.tsx', { '../../services/api': {} }).default;
    const doc = documentFor(React.createElement(Step, { step: { name: 'Owned step', type, config }, apiKey: 'dashboard:owned-app', onSave() {}, onCancel() {} }));
    for (const text of labels) labelled(doc, text);
    assert.ok(!doc.body.textContent.includes('\u2014'), 'Touched step guidance uses ordinary punctuation');
  });
}

test('Workflow list search and status have explicit accessible names', () => {
  const Page = loadUI('pages/workflows/WorkflowsList.tsx', {'./useWorkflowAccess':{useWorkflowAccess:()=>({canWrite:true,loading:false})},
    'react-router-dom': router, '../../services/api': {},
    '../../hooks/use-api-query': { useApiQuery: () => ({ data: { workflows: [], total: 0 }, loading: false, refetch() {} }) },
  }, { localStorage: storage }).default;
  const doc = documentFor(React.createElement(Page, { apiKey: 'dashboard:owned-app', embedded: true }));
  assert.ok(doc.querySelector('[role="combobox"][aria-label="Workflow status"]'));
  assert.ok(doc.querySelector('input[aria-label="Search workflows"]'));
});
