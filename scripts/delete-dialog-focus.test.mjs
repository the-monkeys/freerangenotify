import assert from 'node:assert/strict';
import test from 'node:test';
import {createRequire} from 'node:module';
import {loadUI,React} from './ui-render-helper.mjs';
const {JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');

function fixture(withFilter = false){
 const dom=new JSDOM('<button id="first">Delete first file</button><button id="second">Delete second file</button><button id="cancel">Cancel</button>');
 const {document,HTMLElement}=dom.window,focusRef={current:null};
 const Content=()=>null,Button=()=>null;
 const Component=loadUI('components/ConfirmDeleteDialog.tsx',{
  react:{...React,useRef:()=>focusRef},
  './ui/dialog':{Dialog:()=>null,DialogContent:Content,DialogDescription:()=>null,DialogFooter:()=>null,DialogHeader:()=>null,DialogTitle:()=>null},
  './ui/button':{Button},
 },{document,HTMLElement}).default;
 const changed=[];let confirmed=0;
 const filter = document.createElement('input');
 filter.setAttribute('aria-label', 'Filter files');
 document.body.appendChild(filter);
 const tree=Component({fallbackFocusRef: withFilter ? {current:filter} : undefined, open:true,onOpenChange:v=>changed.push(v),title:'Delete file?',description:'Local fixture only',onConfirm:()=>confirmed++});
 let content;const buttons=[];
 function visit(node){if(!node||typeof node!=='object')return;if(Array.isArray(node)){node.forEach(visit);return;}if(node.type===Content)content=node;if(node.type===Button)buttons.push(node);visit(node.props?.children);}
 visit(tree);assert.ok(content);assert.equal(buttons.length,2);
 return {document,content,buttons,changed,confirmCount:()=>confirmed,open(){content.props.onOpenAutoFocus?.({});},close(){const e={prevented:false,preventDefault(){this.prevented=true;}};content.props.onCloseAutoFocus?.(e);return e;}};
}

test('cancel restores the actual opener after dialog focus moves inside',()=>{
 const f=fixture(),opener=f.document.getElementById('first');opener.focus();f.open();f.document.getElementById('cancel').focus();
 f.buttons[0].props.onClick();assert.deepEqual(f.changed,[false]);assert.equal(f.confirmCount(),0);
 const event=f.close();assert.equal(f.document.activeElement,opener);assert.equal(event.prevented,true);
});

test('each opening captures its own file action for Escape or close restoration',()=>{
 const f=fixture();for(const id of ['first','second']){const opener=f.document.getElementById(id);opener.focus();f.open();f.document.getElementById('cancel').focus();f.close();assert.equal(f.document.activeElement,opener);}
});

test('removed or absent opener leaves default focus behavior available',()=>{
 const f=fixture(),opener=f.document.getElementById('first');opener.focus();f.open();opener.remove();assert.equal(f.close().prevented,false);
 f.document.body.focus();f.open();assert.equal(f.close().prevented,false);
});

test('both delete confirmation actions retain the requested touch target',()=>{
 const f=fixture();for(const button of f.buttons)assert.match(button.props.className,/\bmin-h-11\b/);
});

test('long IDs can wrap inside a constrained confirmation without widening its action row',()=>{
 const {content}=fixture();
 assert.match(content.props.className,/grid-cols-1/);
 assert.match(content.props.className,/overflow-wrap:anywhere/);
 assert.match(content.props.className,/overflow-y-auto/);
});

test('a removed file returns focus to the filter, while cancel still returns to its row', () => {
 const f = fixture(true);
 const row = f.document.getElementById('first');
 const cancel = f.document.getElementById('cancel');
 row.focus();
 f.open();
 cancel.focus();
 f.close();
 assert.equal(f.document.activeElement, row);
 f.open();
 cancel.focus();
 row.remove();
 assert.equal(f.close().prevented, true);
 assert.equal(f.document.activeElement, f.document.querySelector('input'));
});
