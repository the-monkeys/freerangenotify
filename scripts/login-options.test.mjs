import assert from 'node:assert/strict';
import test from 'node:test';
import { React, MemoryRouter, loadUI, renderToStaticMarkup } from './ui-render-helper.mjs';

test('login offers working credential and recovery paths without an unavailable identity option', () => {
  const Login = loadUI('pages/Login.tsx', {'../contexts/AuthContext': {useAuth:()=>({login:async()=>{}})}}).default;
  const html = renderToStaticMarkup(React.createElement(MemoryRouter, null, React.createElement(Login)));
  assert.doesNotMatch(html, /Monkeys Identity|Or continue with/);
  assert.match(html, /type="email"/);
  assert.match(html, /autoComplete="current-password"/i);
  assert.match(html, />Sign In<\/button>/);
  assert.match(html, /href="\/forgot-password"/);
  assert.match(html, /href="\/register"/);
});
