import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup, MemoryRouter } from './ui-render-helper.mjs';

const empty = () => null;
const render = Page => renderToStaticMarkup(React.createElement(MemoryRouter, null, React.createElement(Page)));

test('phone users can see pricing without scrolling a fraction of a tall section into view', () => {
  function reveal({ viewport, initial, children }) {
    if (initial?.opacity === 0 && viewport?.amount > 700 / 3191) return null;
    return children;
  }
  const Landing = loadUI('pages/LandingPage.tsx', {
    '../contexts/AuthContext': { useAuth: () => ({ isAuthenticated: true }) },
    '../components/Header': empty, '../components/Footer': empty, './HeroIllustration': empty,
    'motion/react': { motion: { div: reveal, section: reveal } },
    '../components/PricingSection': ({ id }) => React.createElement('section', { id }),
  }).default;
  assert.ok(render(Landing).includes('id="pricing"'));
});
