import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React } from './ui-render-helper.mjs';

function options(supported, search='') {
  const hooks = {...React, useState: v => [v === '' ? search : true, () => {}], useMemo: fn => fn(), useCallback: fn => fn};
  const { TimezonePicker } = loadUI('components/TimezonePicker.tsx', {react:hooks}, {
    Intl: { DateTimeFormat:Intl.DateTimeFormat, supportedValuesOf:supported },
  });
  const keys = [];
  function walk(node) {
    if (Array.isArray(node)) return node.forEach(walk);
    if (!node?.props) return;
    if (node.type === 'button') keys.push(node.key);
    walk(node.props.children);
  }
  walk(TimezonePicker({value:'Asia/Calcutta', onChange(){}}));
  return keys;
}

test('UTC and both India timezone names remain searchable across browser lists',()=>{
  for(const supported of [()=>['Asia/Calcutta'],()=>['UTC','Asia/Kolkata'],undefined]) {
    const all=options(supported);
    for(const id of ['UTC','Asia/Kolkata','Asia/Calcutta']) {
      assert.equal(all.filter(v=>v===id).length,1,id);
      assert.ok(options(supported,id.toLowerCase()).includes(id));
    }
  }
});

test('city names accept spaces while keeping exact timezone identifiers',()=>{
  const zones=()=>['America/New_York','America/Los_Angeles','America/Argentina/San_Juan'];
  for (const [query,expected] of [
    ['  new   YORK  ','America/New_York'],['New_York','America/New_York'],
    ['Los Angeles','America/Los_Angeles'],['San Juan','America/Argentina/San_Juan'],
    ['America/New York','America/New_York'],['Asia/Calcutta','Asia/Calcutta'],
    ['GMT+5:30','Asia/Kolkata'],
  ]) assert.ok(options(zones,query).includes(expected),query);
  assert.deepEqual(options(zones,'no such place'),[]);
});

test('closed pickers only format the current value and searches reuse labels while open',()=>{
  let formats=0,open=false,query='',i=0;
  const cache=[];
  const hooks={...React,useCallback:f=>f,useState:v=>[v===''?query:open,()=>{}],
    useMemo(fn,deps){
      const index=i++;
      if (!cache[index] || deps.some((x,j)=>cache[index].deps[j]!==x)) {
        cache[index]={deps,value:fn()};
      }
      return cache[index].value;
    },
  };
  function DateTimeFormat(...args) {
    formats++;
    return new Intl.DateTimeFormat(...args);
  }
  const {TimezonePicker}=loadUI('components/TimezonePicker.tsx',{react:hooks},{
    Intl:{DateTimeFormat,supportedValuesOf:()=>['America/New_York','America/Los_Angeles']},
  });
  function render() {
    i=0;
    TimezonePicker({value:'Asia/Kolkata',onChange(){}});
  }
  render();
  assert.equal(formats,1);
  open=true;
  render();
  const firstOpen=formats;
  assert.ok(firstOpen>=5);
  for (query of ['N','New','New York','GMT+5:30','']) render();
  assert.equal(formats,firstOpen);
  open=false;
  render();
  open=true;
  render();
  assert.ok(formats>firstOpen,'refresh offsets when reopened');
});
