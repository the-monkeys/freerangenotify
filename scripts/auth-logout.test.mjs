import assert from 'node:assert/strict';
import test from 'node:test';
import { React, loadUI, renderToStaticMarkup } from './ui-render-helper.mjs';

async function exerciseLogout(fail) {
  const calls = [], removed = [];
  const api = { post: async path => { calls.push(path); if (fail) throw new Error('local connection unavailable'); } };
  const auth = loadUI('contexts/AuthContext.tsx', {'../services/api': api}, {
    localStorage: {removeItem:key=>removed.push(key)}, console:{error(){}},
  });
  let session;
  function Probe() { session=auth.useAuth(); return null; }
  renderToStaticMarkup(React.createElement(auth.AuthProvider,null,React.createElement(Probe)));
  await session.logout();
  return {calls,removed};
}

test('sign-out calls the existing authenticated server logout route before clearing credentials', async () => {
  const result=await exerciseLogout(false);
  assert.deepEqual(result.calls,['/admin/logout']);
  assert.deepEqual(result.removed,['access_token','refresh_token']);
});
test('sign-out still removes local credentials if the server cannot be reached', async () => {
  const result=await exerciseLogout(true);
  assert.deepEqual(result.removed,['access_token','refresh_token']);
});
