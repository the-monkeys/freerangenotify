import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const require = createRequire(new URL('../ui/package.json', import.meta.url));
const { JSDOM } = require('jsdom');
const purifier = require('dompurify')(new JSDOM('').window);
const templates = [
  { id: 'owned', app_id: 'target-app', name: 'owned_notice', body: '<p>Owned notice</p>', channel: 'email', version: 1 },
  { id: 'linked', app_id: 'source-app', name: 'linked_notice', body: '<p>Linked notice</p>', channel: 'email', version: 1 },
];

function render(previewId) {
  let state = 0;
  const current = templates.find(template => template.id === previewId);
  const AppTemplates = loadUI('components/AppTemplates.tsx', {
    react: {
      ...React,
      useState(initial) {
        const index = state++;
        if (index === 7) return React.useState({ owned: true, linked: true });
        if (index === 10 && current) return React.useState({
          [current.id]: { data: '{}', rendered: current.body, loading: false },
        });
        if (index === 12 && current) return React.useState({
          templateId: current.id, templateName: current.name, channel: current.channel,
        });
        return React.useState(initial);
      },
    },
    'react-router-dom': { useNavigate: () => () => {} },
    '../hooks/use-debounce': { useDebounce: value => value },
    '../hooks/use-api-query': { useApiQuery: () => ({ data: { templates, total: 2 }, loading: false }) },
    '../services/api': {},
    '../../services/api': {},
    dompurify: purifier,
  }).default;
  return new JSDOM(renderToStaticMarkup(React.createElement(AppTemplates, {
    appId: 'target-app', apiKey: 'dashboard:target-app',
  }))).window.document;
}

const namesOf = element => [...element.querySelectorAll('button')].map(button => button.textContent.trim());

test('linked templates retain preview and details while only the source app can manage them', () => {
  const doc = render();
  const linked = doc.querySelector('article[aria-label="linked_notice"]');
  const owned = doc.querySelector('article[aria-label="owned_notice"]');
  assert.match(linked.textContent, /Linked.*Read.only/i);
  assert.ok(namesOf(linked).includes('Preview'));
  assert.ok(namesOf(linked).includes('Hide details'));
  for (const action of ['Edit', 'v1 History', 'Compare', 'Test', 'Controls', 'Save Version', 'Delete']) {
    assert.ok(!namesOf(linked).includes(action), `Linked templates must not offer ${action}`);
    assert.ok(namesOf(owned).includes(action), `Owned templates must still offer ${action}`);
  }
});

test('only an owned template preview can save or reset persisted defaults', () => {
  const linked = namesOf(render('linked'));
  const owned = namesOf(render('owned'));
  assert.ok(linked.includes('Re-render'));
  for (const action of ['Save Defaults', 'Reset']) {
    assert.ok(!linked.includes(action), `Linked preview must not offer ${action}`);
    assert.ok(owned.includes(action), `Owned preview must still offer ${action}`);
  }
});

test('template filters stack on narrow phones and keep row controls accessible on tablets', () => {
  const doc = render();
  const filters = doc.querySelector('[aria-label="Find templates"]');
  assert.match(filters.className, /grid-cols-1/);
  for (const button of doc.querySelectorAll('article button')) {
    if (['Edit','Preview','Hide details','Copy ID','v1 History'].includes(button.textContent.trim())) {
      assert.match(button.className, /min-h-11/);
      assert.doesNotMatch(button.className, /sm:min-h-8/);
    }
  }
});
