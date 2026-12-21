import assert from'node:assert/strict';import test from'node:test';import{createRequire}from'node:module';import{loadUI,React,renderToStaticMarkup}from'./ui-render-helper.mjs';const{JSDOM}=createRequire(new URL('../ui/package.json',import.meta.url))('jsdom');const{SlidePanel}=loadUI('components/ui/slide-panel.tsx');
function render(open){return new JSDOM(renderToStaticMarkup(React.createElement(SlidePanel,{open,onClose(){},title:'Owned form'},React.createElement('input',{'aria-label':'Draft value',defaultValue:'retained draft'})))).window.document;}
test('closed side-panel controls are inert and hidden from assistive technology',()=>{const doc=render(false),panel=doc.querySelector('h3').parentElement.parentElement;assert.equal(panel.getAttribute('aria-hidden'),'true');assert.ok(panel.hasAttribute('inert'));assert.equal(panel.querySelector('input').value,'retained draft');});
test('open side-panel controls remain available without discarding the draft',()=>{const doc=render(true),panel=doc.querySelector('h3').parentElement.parentElement;assert.notEqual(panel.getAttribute('aria-hidden'),'true');assert.ok(!panel.hasAttribute('inert'));assert.equal(panel.querySelector('input').value,'retained draft');});
test('panel Close is explicitly a non-submit button inside consumer forms',()=>{const doc=render(true);assert.equal(doc.querySelector('button').type,'button');});

test('keyboard stays in the open dialog, nested Escape is respected and the opener regains focus', async t => {
  const dom = new JSDOM('<button id="trigger">Details</button><main></main>');
  const { document, KeyboardEvent } = dom.window;
  Object.assign(globalThis, { window: dom.window, document, IS_REACT_ACT_ENVIRONMENT: true });
  const { createRoot } = createRequire(new URL('../ui/package.json', import.meta.url))('react-dom/client');
  const { SlidePanel: Panel } = loadUI('components/ui/slide-panel.tsx', {}, {
    document, HTMLElement: dom.window.HTMLElement, getComputedStyle: dom.window.getComputedStyle,
  });
  const root = createRoot(document.querySelector('main'));
  t.after(async () => {
    await React.act(() => root.unmount());
    dom.window.close();
    delete globalThis.window;
    delete globalThis.document;
    delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  });
  let closed = 0;
  const show = open => React.act(() => root.render(React.createElement(Panel,
    {open, title: 'Details', onClose: () => closed++},
    React.createElement('input'), React.createElement('button', {disabled: true}, 'Save'),
    React.createElement('button', {hidden: true}, 'Hidden'))));
  const press = (key, shiftKey = false, consumed = false) => {
    const event = new KeyboardEvent('keydown', {key, shiftKey, bubbles: true, cancelable: true});
    if (consumed) event.preventDefault();
    document.activeElement.dispatchEvent(event);
    return event.defaultPrevented;
  };
  const trigger = document.getElementById('trigger');
  trigger.focus();
  document.body.style.overflow = 'auto';
  await show(false);
  await show(true);
  const close = document.querySelector('main button');
  const field = document.querySelector('input');
  assert.ok(document.activeElement === close, 'focus should be on close');
  assert.ok(close.closest('[role="dialog"][aria-label="Details"][aria-modal="true"]'));
  assert.equal(document.body.style.overflow, 'hidden');
  assert.ok(press('Tab', true));
  assert.ok(document.activeElement === field, 'focus should be on field');
  await show(true);
  assert.ok(document.activeElement === field, 'focus should be on field');
  assert.ok(press('Tab'));
  assert.ok(document.activeElement === close, 'focus should be on close');
  press('Escape', false, true);
  assert.equal(closed, 0);
  press('Escape');
  assert.equal(closed, 1);
  await show(false);
  assert.ok(document.activeElement === trigger, 'focus should be on trigger');
  assert.equal(document.body.style.overflow, 'auto');
  press('Escape');
  assert.equal(closed, 1);
});
