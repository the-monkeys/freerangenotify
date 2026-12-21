import test from 'node:test';
import assert from 'node:assert/strict';
import { React, loadUI } from './ui-render-helper.mjs';

function viewport(initialWidth, rem = 16) {
  let width = initialWidth, mobile, cleanup, listener, media;
  const window = {
    get innerWidth() { return Math.round(width); },
    matchMedia(query) {
      const [, boundary, number, unit] = query.match(/(max|min)-width:\s*([\d.]+)(px|rem)/);
      const breakpoint = Number(number) * (unit === 'rem' ? rem : 1);
      media = {
        get matches() { return boundary === 'max' ? width <= breakpoint : width >= breakpoint; },
        addEventListener(type, fn) { listener = fn; },
        removeEventListener(type, fn) { if (listener === fn) listener = undefined; },
      };
      return media;
    },
  };
  const { useIsMobile } = loadUI('hooks/use-mobile.ts', {
    react: {
      ...React,
      useState: value => [value, next => { mobile = next; }],
      useEffect: effect => { cleanup = effect(); },
    },
  }, { window });
  useIsMobile();
  return {
    at(next) {
      const previous = media.matches;
      width = next;
      if (media.matches !== previous) listener?.(media);
      return mobile;
    },
    dispose() { cleanup(); assert.equal(listener, undefined); },
  };
}

test('a fractional resize never leaves the sidebar hidden when the bottom bar goes away', () => {
  const view = viewport(820);
  for (const width of [1023, 1023.25, 1025, 1440, 1024, 1023.75, 820, 1920]) {
    assert.equal(view.at(width), width < 1024, 'width ' + width);
  }
  view.dispose();
});

test('navigation follows the CSS large breakpoint at a non-default browser font size', () => {
  const view = viewport(1100, 20);
  assert.equal(view.at(1100), true);
  assert.equal(view.at(1280), false);
  view.dispose();
});
