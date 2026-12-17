import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup } from './ui-render-helper.mjs';

const row = {notification_id:'receipt-1', template_id:'dock', content:{title:'', body:'private text'}};
const library = [{id:'dock', name:'dispatch_update'},{id:'other', name:'different'}];

test('untitled notifications show the exact template and a native details button without body text', () => {
  const {NotificationHistoryTitle, notificationLabel} = loadUI('components/notifications/NotificationHistoryTitle.tsx');
  const html = renderToStaticMarkup(React.createElement(NotificationHistoryTitle, {item:row,templates:library,onOpen:()=>{}}));
  assert.match(html, /<button type="button"/);
  assert.match(html, /aria-label="Open notification Template .*dispatch_update .*receipt-1/);
  assert.doesNotMatch(html, /private text|different/);
  assert.equal(notificationLabel(row, []),'No title');
  assert.equal(notificationLabel({...row, content:{title:'  ',body:'private text'}},[]),'No title');
  assert.equal(notificationLabel({...row,content:{title:'Dispatch confirmed'}},library),'Dispatch confirmed');
});

test('long notification identifiers can wrap at punctuation without changing the actual text',()=>{
  const {wrapIdentifier}=loadUI('components/notifications/NotificationHistoryTitle.tsx');
  for(const value of ['weekend_letterpress_confirmation','maya.bennett+letterpress@example.com']){
    const html=renderToStaticMarkup(React.createElement('span',null,wrapIdentifier(value)));
    assert.match(html,/<wbr/);
    assert.equal(html.replace(/<[^>]+>/g,''),value);
  }
});
