import assert from 'node:assert/strict';
import test from 'node:test';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { runInNewContext } from 'node:vm';

const require = createRequire(new URL('../ui/package.json', import.meta.url));
const ts = require('typescript');
// Exercise the actual handler without replacing the form or reproducing its logic.
const file = ts.createSourceFile('AppDetail.tsx', readFileSync(new URL('../ui/src/pages/AppDetail.tsx', import.meta.url), 'utf8'), ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX);
let handler;
function visit(node) {
  if (ts.isVariableDeclaration(node) && node.name.getText(file) === 'handleUpdateOverview') handler = node.initializer.getText(file);
  ts.forEachChild(node, visit);
}
visit(file);
assert.ok(handler, 'Overview save handler exists');

function exercise(update) {
  const states = [], module = {exports:{}};
  const code = ts.transpileModule('module.exports = '+handler, {compilerOptions:{target:ts.ScriptTarget.ES2022}}).outputText;
  runInNewContext(code, {module, id:'owned-app', appName:'Saved name', description:'', webhookUrl:'https://example.com/hook', applicationsAPI:{update},
    overviewSaveInFlight:{current:false}, setOverviewSaving:value=>states.push(value), alive:{current:true},
    setApp(){},setSettings(){},setStaticHeadersText(){},setEventMappingText(){},setNavAppName(){},
    localStorage:{setItem(){}},window:{dispatchEvent(){}},CustomEvent:class{},toast:{success(){},error(){}},console:{error(){}},
  });
  return {save:()=>module.exports({preventDefault(){}}),states};
}
const result = {app_id:'owned-app',app_name:'Saved name',settings:{}};

test('Overview ignores concurrent saves and releases the form after completion', async()=>{
  let release; const pending=new Promise(resolve=>release=resolve); const requests=[];
  const action=exercise(async(id,payload)=>{requests.push({id,payload});await pending;return result;});
  const first=action.save(), duplicate=action.save();release();await Promise.all([first,duplicate]);
  assert.equal(requests.length,1,'one pending save must produce one API update');
  assert.equal(requests[0].payload.description,'');
  assert.deepEqual(action.states,[true,false]);
  await action.save();assert.equal(requests.length,2,'a deliberate later save is still allowed');
});

test('Overview releases a failed save so the user can retry',async()=>{
  let calls=0;
  const action=exercise(async()=>{if(++calls===1)throw new Error('local test failure');return result;});
  await action.save();await action.save();
  assert.equal(calls,2);assert.deepEqual(action.states,[true,false,true,false]);
});
