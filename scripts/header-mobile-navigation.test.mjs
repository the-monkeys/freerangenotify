import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup, MemoryRouter } from './ui-render-helper.mjs';

function menu(signedIn) {
  const Header = loadUI('components/Header.tsx', {
    react: { ...React, useState: () => [true, () => {}] },
    '../contexts/AuthContext': { useAuth: () => ({ isAuthenticated: signedIn, user: signedIn ? { user_id: 'owner' } : null }) },
    './NotificationBell': { NotificationBell: () => null },
    './UserAvatarMenu': () => null,
  }).default;
  const html = renderToStaticMarkup(React.createElement(MemoryRouter, null, React.createElement(Header)));
  return html.slice(html.indexOf('aria-label="Toggle menu"'));
}

for (const signedIn of [true, false]) {
  test('expanded mobile menu links to the pricing page for ' + (signedIn ? 'account holders' : 'visitors'), () => {
    const expanded = menu(signedIn);
    assert.match(expanded, /<a [^>]*href="\/pricing"[^>]*>Pricing<\/a>/);
    assert.equal(expanded.includes('href="/apps"'), signedIn);
    assert.match(expanded, /aria-expanded="true"/);
  });
}
