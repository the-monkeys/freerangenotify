import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUIHandler } from './ui-render-helper.mjs';

test('editing a topic sends an explicit empty workflow when None is selected', async () => {
  let payload;
  const save = loadUIHandler('pages/topics/TopicsList.tsx', 'handleSave', {
    apiKey: 'local-dashboard',
    editingTopic: { id: 'test-topic', on_subscribe_trigger_id: 'previous-workflow' },
    formName: 'Test topic',
    formKey: 'test-topic',
    formDesc: '',
    formOnSubscribeTriggerId: '',
    setSaving() {},
    setShowEditor() {},
    refetch() {},
    topicsAPI: {
      async update(_apiKey, _id, update) {
        payload = JSON.parse(JSON.stringify(update));
      },
    },
    toast: {
      success() {},
      error(message) { throw new Error(message); },
    },
  });

  await save();

  assert.equal(payload.on_subscribe_trigger_id, '');
});
