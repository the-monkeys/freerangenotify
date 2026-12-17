import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI} from './ui-render-helper.mjs';
const {localInTimezoneToISO:convert,formatInTimezone:display}=loadUI('lib/timezone.ts');

for(const [zone,local,utc] of [
  ['America/New_York','2030-03-10T01:30','2030-03-10T06:30:00.000Z'],
  ['America/New_York','2030-03-10T03:30','2030-03-10T07:30:00.000Z'],
  ['America/New_York','2030-11-03T00:15','2030-11-03T04:15:00.000Z'],
  ['America/New_York','2030-11-03T02:15','2030-11-03T07:15:00.000Z'],
  ['Asia/Kolkata','2030-12-15T00:10','2030-12-14T18:40:00.000Z'],
  ['Asia/Calcutta','2030-12-15T00:10','2030-12-14T18:40:00.000Z'],
  ['UTC','2030-12-15T00:00','2030-12-15T00:00:00.000Z'],
  ['Asia/Kathmandu','2030-12-15T12:10','2030-12-15T06:25:00.000Z'],
]){
  test(zone+' preserves '+local+' through UTC conversion',()=>{
    assert.equal(convert(local,zone),utc);
    assert.equal(display(utc,zone),local);
  });
}
test('a non-existent time or invalid zone never becomes a different send time',()=>{
  assert.equal(convert('2030-03-10T02:30','America/New_York'),undefined);
  assert.equal(convert('2030-12-15T10:00','Missing/Zone'),undefined);
  assert.equal(convert('2030-02-30T13:00','UTC'),undefined);
});
test('a repeated hour preserves the previous valid choice of offset',()=>{
  assert.equal(convert('2030-11-03T01:30','America/New_York'),'2030-11-03T06:30:00.000Z');
});
