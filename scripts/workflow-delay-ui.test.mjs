import assert from 'node:assert/strict';
import test from 'node:test';
import {createRequire} from 'node:module';
import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
const docFor=element=>new JSDOM(renderToStaticMarkup(element)).window.document;

for (const [duration, valid] of [
  ['0s', true], ['-1s', true], ['7d', false], ['tomorrow', false], ['1.5', false], ['1h30m', true], ['168h', true],
]) test('Workflow delay field validates ' + duration, () => {
  const Step = loadUI('components/workflows/WorkflowStepEditor.tsx', {'../../services/api':{}}).default;
  const doc = docFor(React.createElement(Step, {
    step:{name:'Wait',type:'delay',config:{duration}}, apiKey:'dashboard:owned', onSave(){}, onCancel(){},
  }));
  const save = [...doc.querySelectorAll('button')].find(b => b.textContent.trim() === 'Update Step');
  assert.ok(save);
  assert.equal(save.disabled, !valid);
  assert.doesNotMatch(doc.body.textContent, /7d/);
  assert.equal(doc.querySelector('input[placeholder*="30m"]').getAttribute('aria-invalid'), String(!valid));
});

test('new waits must be positive while unchanged immediate waits stay editable', () => {
  const { isValidWorkflowDelay } = loadUI('lib/workflow-digest.ts');
  for (const old of ['0', '0s', '-1s']) {
    assert.equal(isValidWorkflowDelay(old), false);
    assert.equal(isValidWorkflowDelay(old,old), true);
  }
  for (const malformed of ['', '+', '-', '7d', 'tomorrow', '999999999999h']) {
    assert.equal(isValidWorkflowDelay(malformed,malformed), false);
  }
});
