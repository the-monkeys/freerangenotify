import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const { StreamOrigins } = loadUI('components/apps/StreamOrigins.tsx');
const { channelSettingsPatch } = loadUI('lib/channelSettingsPatch.ts');
const render = (origins, saved) => renderToStaticMarkup(React.createElement(StreamOrigins, {origins,saved,onChange(){}}));

test('existing apps retain the current browser policy until deliberately changed',()=>{
 const html = render();
 assert.match(html,/Choose websites/);
 assert.doesNotMatch(html,/<textarea/);
 assert.deepEqual(Object.keys(channelSettingsPatch({}, {stream_origins:undefined})),[]);
});

test('browser settings explain the empty list and safe token flow',()=>{
 const html=render([],['https://store.example.com']);
 assert.match(html,/No websites/);
 assert.match(html,/short-lived token/);
 assert.match(html,/for="streamOrigins"/);
 assert.match(html,/aria-describedby="streamOriginHelp"/);
 assert.match(html,/Undo changes/);
 assert.match(html,/min-h-11/);
 assert.doesNotMatch(html,/https:\/\/store.example.com/);
});

test('empty lines are ignored and clearing the last entry keeps browser restrictions',()=>{
 const before = {stream_origins:['https://store.example.com']};
 const update = values=>JSON.stringify(channelSettingsPatch(before,{stream_origins:values}));
 assert.equal(update(['  ','']), '{"stream_origins":[]}');
 assert.equal(update([' https://books.example.com  ','']), '{"stream_origins":["https://books.example.com"]}');
 assert.equal(update(before.stream_origins),'{}');
 assert.equal(update(undefined),'{}');
});
