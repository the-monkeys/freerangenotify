import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, resolve, extname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { runInNewContext } from 'node:vm';

const root = fileURLToPath(new URL('../ui/src/', import.meta.url));
const require = createRequire(new URL('../ui/package.json', import.meta.url));
const ts = require('typescript');
export const React = require('react');
export const { renderToStaticMarkup } = require('react-dom/server');
export const { MemoryRouter } = require('react-router-dom');

// Render real local components; callers may replace only unavailable context boundaries.
export function loadUI(relativeFile, overrides = {}, globals = {}) {
  const cache = new Map();
  // A nested component may import the same mocked module from a different depth.
  const relativeOverrides = new Map(Object.entries(overrides)
    .filter(([name]) => name.startsWith('.'))
    .map(([name, value]) => [resolve(dirname(resolve(root, relativeFile)), name), value]));
  function load(file) {
    if (cache.has(file)) return cache.get(file).exports;
    const module = { exports: {} };
    cache.set(file, module);
    const localRequire = name => {
      if (Object.hasOwn(overrides, name)) return overrides[name];
      if (!name.startsWith('.') && !name.startsWith('@/')) return require(name);
      let target = name.startsWith('@/') ? resolve(root, name.slice(2)) : resolve(dirname(file), name);
      if (relativeOverrides.has(target)) return relativeOverrides.get(target);
      if (!extname(target)) {
        try { readFileSync(target + '.tsx'); target += '.tsx'; }
        catch (error) { if (error.code !== 'ENOENT') throw error; target += '.ts'; }
      }
      return load(target);
    };
    const compiled = ts.transpileModule(readFileSync(file, 'utf8'), { compilerOptions: {
      module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX,
      target: ts.ScriptTarget.ES2022, esModuleInterop: true,
    } }).outputText;
    runInNewContext(compiled, { module, exports: module.exports, require: localRequire, setTimeout, clearTimeout, ...globals });
    return module.exports;
  }
  return load(resolve(root, relativeFile));
}

// Isolate actual event-handler code while keeping API/state boundaries explicit.
export function loadUIHandler(relativeFile, handlerName, globals) {
  const source = ts.createSourceFile(relativeFile, readFileSync(resolve(root, relativeFile), 'utf8'), ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX);
  let handler;
  function visit(node) {
    if (ts.isVariableDeclaration(node) && node.name.getText(source) === handlerName) handler = node.initializer;
    ts.forEachChild(node, visit);
  }
  visit(source);
  if (!handler) throw new Error(`Missing UI handler: ${handlerName}`);
  const module = {exports:{}};
  const code = ts.transpileModule('module.exports = '+handler.getText(source), {compilerOptions:{target:ts.ScriptTarget.ES2022}}).outputText;
  runInNewContext(code, {module, ...globals});
  return module.exports;
}
