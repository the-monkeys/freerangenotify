import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup, MemoryRouter } from './ui-render-helper.mjs';

for (const signedIn of [false, true]) {
  test('pricing destinations for ' + (signedIn ? 'a signed-in customer' : 'a visitor'), () => {
    const Pricing = loadUI('pages/Pricing.tsx', {
      '../contexts/AuthContext': { useAuth: () => ({ isAuthenticated: signedIn }) },
      '../components/Header': () => null, '../components/Footer': () => null,
      '../services/api': { publicBillingAPI: {} },
    }).default;
    const html = renderToStaticMarkup(React.createElement(MemoryRouter, null, React.createElement(Pricing)));
    const links = [...html.matchAll(/<a [^>]*href="([^"]+)"[^>]*>([^<]+)<\/a>/g)].map(([, url, label]) => [label, url]);
    const dest = new Map(links);
    assert.equal(dest.get('Get started free'), signedIn ? '/apps' : '/register');
    for (const plan of ['Starter', 'Pro', 'Growth', 'Scale']) {
      assert.equal(dest.get('Buy ' + plan + ' pack'), signedIn ? '/billing' : '/register');
    }
    assert.equal(dest.get('Contact Us'), 'mailto:monkeys.admin@monkeys.com.co');
  });
}
