import assert from 'node:assert/strict';
import test from 'node:test';
import {createRequire} from 'node:module';
import {loadUI,React,renderToStaticMarkup} from './ui-render-helper.mjs';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');
const docFor=element=>new JSDOM(renderToStaticMarkup(element)).window.document;
const Timeline = loadUI('components/workflows/ExecutionTimeline.tsx', {
    'react-router-dom': { Link: ({to, children}) => React.createElement('a', {href:to}, children) },
}).default;
function timeline(executionStatus, environmentId) {
    return docFor(React.createElement(Timeline, {
        appId:'cedar', executionStatus, environmentId,
        stepResults: {
            receipt:{step_id:'receipt', status:'completed', notification_id:'dispatch'},
            wait:{step_id:'wait',status:'running'},
        },
    }));
}
test('a cancelled wait no longer looks active and retains completed history', () => {
    const doc = timeline('cancelled');
    assert.match(doc.body.textContent, /Completed/);
    assert.match(doc.body.textContent, /Cancelled/);
    assert.doesNotMatch(doc.body.textContent, /Running/);
    assert.equal(doc.querySelector('.animate-spin'), null);
    assert.match(timeline('running').body.textContent, /Running/);
});
test('workflow receipt links preserve the selected environment and legacy defaults', () => {
    for (const env of [undefined, 'default', 'cedar-dev']) {
        const link = timeline('completed', env).querySelector('a').getAttribute('href');
        assert.equal(link, '/apps/cedar?tab=notifications' + (env==='cedar-dev' ? '&environment=cedar-dev' : ''));
    }
});
