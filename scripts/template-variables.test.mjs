import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI } from './ui-render-helper.mjs';

const { mergeTemplateVariables } = loadUI('lib/template-variables.ts');

test('conditional actions are not inputs and legacy bare names still work', () => {
  const body = 'Hello {{name}} {{if .note}}{{ .note }}{{else}}ready{{end}}';
  assert.deepEqual([...mergeTemplateVariables([], body, 'Parcel {{.code}} for {{name}}')], ['name', 'note', 'code']);
});

test('preserves manual fields, order, and dotted names that resemble actions', () => {
  const manual = ['unused', 'end'];
  const body = '{{if .name}}{{.name}}{{else}}{{.end}}{{end}}{{.len}}';
  assert.deepEqual([...mergeTemplateVariables(manual, body)], ['unused', 'end', 'name', 'len']);
  assert.deepEqual(manual, ['unused', 'end']);
  assert.deepEqual([...mergeTemplateVariables([], '{{.end}} {{ end }} {{else}}')], ['end']);
});
