import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUIHandler } from './ui-render-helper.mjs';

const fallback = 'Failed to save digest rule';
const cases = [
  ['positive window guidance', { response: { status: 400, data: { error: 'Window must be a positive duration, for example 5m.' } } }, 'Window must be a positive duration, for example 5m.'],
  ['permission guidance', { response: { status: 403, data: { error: 'You cannot edit this digest rule.' } } }, 'You cannot edit this digest rule.'],
  ['unexpected server failure', { response: { status: 500, data: { error: 'private database detail' } } }, fallback],
  ['network failure', new Error('private connection detail'), fallback],
  ['structured error', { response: { status: 400, data: { error: { trace: 'private detail' } } } }, fallback],
  ['empty error', { response: { status: 400, data: { error: '  ' } } }, fallback],
  ['oversized error', { response: { status: 400, data: { error: 'x'.repeat(401) } } }, fallback],
];

for (const operation of ['create', 'update']) {
  for (const [label, error, expected] of cases) {
    test(`${operation} keeps the draft and reports ${label} safely`, async () => {
      const messages = [], saving = [], calls = [];
      const fail = async (...args) => { calls.push(args); throw error; };
      const save = loadUIHandler('pages/digest/DigestRulesList.tsx', 'handleSave', {
        canWrite: true, apiKey: 'dashboard:owned-app', formName: 'Owned rule', formKey: 'orders',
        formTemplateId: 'owned-template', formWindow: '0s', formChannel: 'email', formMaxBatch: 2,
        editingRule: operation === 'update' ? { id: 'owned-rule' } : null,
        setSaving: value => saving.push(value),
        digestRulesAPI: { create: fail, update: fail },
        toast: { error: message => messages.push(message), success() { assert.fail('Rejected save must not report success'); } },
        setShowEditor() { assert.fail('Rejected save must retain the draft'); },
        refetch() { assert.fail('Rejected save must not report a refreshed success'); },
      });
      await save();
      assert.deepEqual(messages, [expected]);
      assert.deepEqual(saving, [true, false]);
      assert.equal(calls.length, 1);
      assert.equal(calls[0][0], 'dashboard:owned-app');
      if (operation === 'update') assert.equal(calls[0][1], 'owned-rule');
    });
  }
}

test('read-only membership exits before any digest save effects', async () => {
  const save = loadUIHandler('pages/digest/DigestRulesList.tsx', 'handleSave', { canWrite:false });
  assert.equal(await save(), undefined);
});

for (const [formName, formKey, expectedField] of [
  ['  ', '', 'name'],
  ['Workshop updates', '  ', 'key'],
  ['Workshop updates', 'workshop', 'template'],
]) {
  test('missing digest ' + expectedField + ' focuses the first invalid control without sending', async () => {
    const events = [];
    const save = loadUIHandler('pages/digest/DigestRulesList.tsx', 'handleSave', {
      canWrite: true, apiKey: 'dashboard:owned-app', formId: 'rule', formName, formKey, formTemplateId: '',
      setShowRequiredErrors: value => events.push(value),
      document: { getElementById: id => ({
        focus: () => events.push(id),
        scrollIntoView: options => events.push(options.block),
      }) },
      toast: { error: () => assert.fail('Keep field errors visible beside the control') },
    });
    await save();
    assert.deepEqual(events, [true, 'rule-' + expectedField, 'center']);
  });
}
