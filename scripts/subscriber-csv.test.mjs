import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI} from './ui-render-helper.mjs';

const {parseSubscriberCSV}=loadUI('lib/subscriber-csv.ts',{}, {TextEncoder});

test('CSV preserves quoted names, external identifiers and optional empty phones',()=>{
  const chunks=parseSubscriberCSV('\uFEFFemail,full_name,phone,external_id\r\nlocal@example.test,"Patel, Aarav",,customer-001\r\n','UTC');
  assert.equal(chunks[0][0].row,2);
  assert.equal(chunks[0][0].user.full_name,'Patel, Aarav');
  assert.equal(chunks[0][0].user.external_id,'customer-001');
  assert.equal(chunks[0][0].user.phone,undefined);
});

test('CSV rejects a bad later row before returning any writable batches',()=>{
  assert.throws(()=>parseSubscriberCSV('email,full_name\nvalid@example.test,Valid\ninvalid,Invalid','UTC'),/Row 3: a valid email is required/);
});

test('CSV rejects ambiguous headers and malformed column counts',()=>{
  assert.throws(()=>parseSubscriberCSV('email,email\na@example.test,b@example.test','UTC'),/unique column/);
  assert.throws(()=>parseSubscriberCSV('email,full_name\na@example.test,A,Unexpected','UTC'),/Row 2: column count/);
});

test('CSV batches large subscriber collections without losing row attribution',()=>{
  const text=['email,name,external_id',...Array.from({length:501},(_,i)=>`local-${i}@example.test,Customer ${i},customer-${i}`)].join('\n');
  const chunks=parseSubscriberCSV(text,'UTC');
  assert.equal(chunks.length,2);assert.equal(chunks[0].length,500);assert.equal(chunks[1].length,1);
  assert.equal(chunks[1][0].row,502);assert.equal(chunks[1][0].user.external_id,'customer-500');
});
