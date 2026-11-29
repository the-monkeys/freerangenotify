import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const css = readFileSync(new URL('../ui/src/index.css', import.meta.url), 'utf8');
function tokens(selector) {
  const body = css.match(selector)?.[1];
  assert.ok(body, 'Theme declarations must exist');
  return Object.fromEntries([...body.matchAll(/--([\w-]+):\s*([^;]+);/g)].map(([, key, value]) => [key, value.trim()]));
}
const light = tokens(/:root\s*\{([^}]+)\}/);
const dark = { ...light, ...tokens(/\.dark\s*\{([^}]+)\}/) };
const linear = value => value <= .04045 ? value / 12.92 : ((value + .055) / 1.055) ** 2.4;
function rgb(value, theme) {
  const alias = value.match(/^var\(--([\w-]+)\)$/);
  if (alias) return rgb(theme[alias[1]], theme);
  if (/^#[\da-f]{6}$/i.test(value)) return value.slice(1).match(/../g).map(channel => linear(parseInt(channel, 16) / 255));
  const oklch = value.match(/^oklch\(([\d.]+)(%?)\s+([\d.]+)\s+([\d.]+)\)$/);
  assert.ok(oklch, `Unsupported opaque theme color: ${value}`);
  const L = Number(oklch[1]) / (oklch[2] ? 100 : 1), C = Number(oklch[3]), h = Number(oklch[4]) * Math.PI / 180;
  const a = C * Math.cos(h), b = C * Math.sin(h);
  const l = (L + .3963377774 * a + .2158037573 * b) ** 3;
  const m = (L - .1055613458 * a - .0638541728 * b) ** 3;
  const s = (L - .0894841775 * a - 1.291485548 * b) ** 3;
  return [4.0767416621 * l - 3.3077115913 * m + .2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - .3413193965 * s,
    -.0041960863 * l - .7034186147 * m + 1.707614701 * s].map(channel => Math.max(0, Math.min(1, channel)));
}
function contrast(first, second, theme) {
  const luminance = value => rgb(value, theme).reduce((sum, channel, index) => sum + channel * [.2126, .7152, .0722][index], 0);
  const a = luminance(first), b = luminance(second);
  return (Math.max(a, b) + .05) / (Math.min(a, b) + .05);
}
test('theme contrast calculation preserves black/white reference values', () => {
  assert.equal(contrast('#000000', '#ffffff', {}), 21);
  assert.ok(Math.abs(contrast('oklch(0 0 0)', 'oklch(1 0 0)', {}) - 21) < .00001);
});
test('light input boundaries remain distinguishable from form surfaces', () => {
  for (const surface of ['background', 'card']) {
    const ratio = contrast(light.input, light[surface], light);
    assert.ok(ratio >= 3, `light input boundary on ${surface} is ${ratio.toFixed(2)}:1`);
  }
});
test('light card and sidebar separators remain visible without changing surfaces', () => {
  for (const [border, surface] of [['border', 'background'], ['border', 'card'], ['sidebar-border', 'sidebar']]) {
    const ratio = contrast(light[border], light[surface], light);
    assert.ok(ratio >= 1.6, `light ${border} on ${surface} is ${ratio.toFixed(2)}:1`);
  }
});
for (const [name, theme] of Object.entries({ light, dark })) {
  for (const role of ['primary', 'accent', 'sidebar-primary']) {
    test(`${name} ${role} text has at least 4.5:1 contrast`, () => {
      const ratio = contrast(theme[role], theme[`${role}-foreground`], theme);
      assert.ok(ratio >= 4.5, `${name} ${role} foreground contrast is ${ratio.toFixed(2)}:1`);
    });
  }
  for (const role of ['primary', 'accent']) {
    test(`${name} ${role} links remain readable on page and card surfaces`, () => {
      for (const surface of ['background', 'card']) {
        const ratio = contrast(theme[role], theme[surface], theme);
        assert.ok(ratio >= 4.5, `${name} ${role} text on ${surface} is ${ratio.toFixed(2)}:1`);
      }
    });
  }
  test(`${name} keyboard focus remains visible on page and card surfaces`, () => {
    for (const surface of ['background', 'card']) {
      const ratio = contrast(theme.ring, theme[surface], theme);
      assert.ok(ratio >= 3, `${name} focus ring on ${surface} is ${ratio.toFixed(2)}:1`);
    }
  });
  test(`${name} content remains readable on all shared surfaces`, () => {
    for (const [surface, foreground] of [
      ['background', 'foreground'], ['card', 'card-foreground'],
      ['popover', 'popover-foreground'], ['sidebar', 'sidebar-foreground'],
      ['muted', 'muted-foreground'],
    ]) {
      const ratio = contrast(theme[foreground], theme[surface], theme);
      assert.ok(ratio >= 4.5, `${name} ${foreground} on ${surface} is ${ratio.toFixed(2)}:1`);
    }
  });
}
