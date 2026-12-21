import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { createRequire } from 'node:module';

const { JSDOM } = createRequire(new URL('../ui/package.json', import.meta.url))('jsdom');
const source = path => readFileSync(new URL('../ui/' + path, import.meta.url), 'utf8');

test('dashboard entry avoids external font connections and blocking font stylesheets', () => {
  const { document } = new JSDOM(source('index.html')).window;
  const externalFonts = [...document.querySelectorAll('link[href]')].filter(link =>
    /fonts\.(googleapis|gstatic)\.com/.test(link.href));
  assert.equal(externalFonts.length, 0);
});

test('dashboard keeps its locally packaged default font', () => {
  const css = source('src/index.css');
  assert.match(css, /@import ["']@fontsource-variable\/public-sans["']/);
  assert.match(css, /--font-sans:\s*['"]Public Sans Variable['"]/);
});
