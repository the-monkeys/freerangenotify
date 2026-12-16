import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUIHandler } from './ui-render-helper.mjs';

test('editing a topic sends an explicit empty workflow when None is selected', async () => {
  let payload;
  const save = loadUIHandler('pages/topics/TopicsList.tsx', 'handleSave', {
    canWrite: true, apiKey: 'local-dashboard',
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

test('repeated topic subscriptions report the existing membership', async () => {
  for (const added of [0, 1]) {
    let message;
    const add = loadUIHandler('pages/topics/TopicsList.tsx', 'handleAddSubscriber', {
      canWrite: true, apiKey: 'dashboard:cedar', subscriberTopic: {id:'desk'}, addUserId:'freya',
      setAddingSub() {}, setAddUserId() {}, loadSubscribers() {}, refetch() {},
      topicsAPI: { addSubscribers: async () => ({added}) },
      toast: { success(text) { message = text; }, error: assert.fail },
    });
    await add();
    assert.equal(message, added === 0 ? 'Already subscribed to this topic' : 'Subscriber added');
  }
});
