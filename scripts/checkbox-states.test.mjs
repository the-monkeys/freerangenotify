import assert from 'node:assert/strict';
import test from 'node:test';
import {React,loadUI,renderToStaticMarkup} from './ui-render-helper.mjs';
const {Checkbox}=loadUI('components/ui/checkbox.tsx');
const render=props=>renderToStaticMarkup(React.createElement(Checkbox,{'aria-label':'Email preference',...props}));

test('inherited preferences expose a mixed state and a dash glyph',()=>{
 const html=render({checked:'indeterminate'});
 assert.match(html,/aria-checked="mixed"/);
 assert.match(html,/lucide-minus/,'inheritance needs a dash, not only a check mark');
});

test('checked and unchecked preferences retain their existing states',()=>{
 assert.match(render({checked:true}),/aria-checked="true"/);
 assert.match(render({checked:true}),/lucide-check/);
 assert.match(render({checked:false}),/aria-checked="false"/);
});

test('uncontrolled inherited preferences also provide a dash',()=>{
 assert.match(render({defaultChecked:'indeterminate'}),/lucide-minus/);
});
