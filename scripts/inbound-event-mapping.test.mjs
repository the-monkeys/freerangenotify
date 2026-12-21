import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI } from './ui-render-helper.mjs';

const {channelSettingsPatch} = loadUI('lib/channelSettingsPatch.ts');
const config = events => ({inbound_webhook_config: {event_mapping: events}});
const before = config({'reading.reserved':'remind','reading.updated':'confirm'});

test('send only changed trigger IDs and explicitly remove a missing mapping', () => {
  const next = config({'reading.reserved':'remind','reading.created':'onboard'});
  const patch = JSON.parse(JSON.stringify(channelSettingsPatch(before, next)));
  assert.deepEqual(patch, config({'reading.updated':null,'reading.created':'onboard'}));
});

test('clearing all event mappings does not clear a secret or resend unrelated settings', () => {
  const original = {...before,secret_configured:{'inbound_webhook_config.secret':true},enable_analytics:true};
  const patch = JSON.parse(JSON.stringify(channelSettingsPatch(original, {...original, ...config({})})));
  assert.deepEqual(patch, config({'reading.updated':null,'reading.reserved':null}));
  assert.equal(Object.keys(channelSettingsPatch(original, {enable_analytics:true})).length, 0);
});

test('legacy edits still produce a minimal nested patch', () => {
  const old = {email_config:{smtp:{host:'local',port:25}}, ...before};
  const next = {...old,email_config:{smtp:{host:'local',port:26}}};
  assert.deepEqual(JSON.parse(JSON.stringify(channelSettingsPatch(old, next))), {email_config:{smtp:{port:26}}});
});
