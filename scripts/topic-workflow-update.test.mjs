import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUIHandler } from './ui-render-helper.mjs';

test('editing a topic sends an explicit empty workflow when None is selected', async () => {
  let payload;
  const save = loadUIHandler('pages/topics/TopicsList.tsx', 'handleSave', {
    canWrite: true, apiKey: 'local-dashboard',
    editingTopic: { id: 'test-topic', on_subscribe_trigger_id: 'previous-workflow' },
    formName: 'Test topic',
    formKey: 'test-topic',
    formDesc: '',
    formOnSubscribeTriggerId: '',
    setSaving() {},
    setShowEditor() {},
    refetch() {},
    topicsAPI: {
      async update(_apiKey, _id, update) {
        payload = JSON.parse(JSON.stringify(update));
      },
    },
    toast: {
      success() {},
      error(message) { throw new Error(message); },
    },
  });

  await save();

  assert.equal(payload.on_subscribe_trigger_id, '');
});

test('repeated topic subscriptions report the existing membership', async () => {
  for (const added of [0, 1]) {
    let message;
    const add = loadUIHandler('pages/topics/TopicsList.tsx', 'handleAddSubscriber', {
      canWrite: true, apiKey: 'dashboard:cedar', subscriberTopic: {id:'desk'}, addUserId:'freya',
      subscriberRequest:{current:0}, setAddingSub() {}, setAddUserId() {}, loadSubscribers() {}, refetch() {},
      topicsAPI: { addSubscribers: async () => ({added}) },
      toast: { success(text) { message = text; }, error: assert.fail },
    });
    await add();
    assert.equal(message, added === 0 ? 'Already subscribed to this topic' : 'Subscriber added');
  }
});

function panel() {
  const state = {selected:'anika', rows:['prior'], loading:false};
  const api = {};
  const bindings = {
    apiKey:'dashboard:cedar', PAGE_SIZE:15, topicsAPI:api, subscriberRequest:{current:0},
    useCallback:fn=>fn, setLoadingSubs:x=>state.loading=x, setAddUserId:x=>state.selected=x,
    setSubscriberTopic:x=>state.topic=x, setSubscribers:x=>state.rows=[...x],
    setMemberTotal:x=>state.total=x, setMemberPage:x=>state.page=x,
    setMemberError:x=>state.error=x, setAddingSub(){}, toast:{error(){}},
  };
  const load = loadUIHandler('pages/topics/TopicsList.tsx','loadSubscribers', bindings);
  return {state,api,load,bindings};
}

test('switching audiences drops the old choice, rows and late result', async()=>{
  const {state,api,load}=panel();
  let finish;
  api.getSubscribers=async(_key,id)=>id==='first' ? new Promise(done=>finish=done) : {subscribers:['new'],total:1};
  const first=load({id:'first'});
  const second=load({id:'second'});
  assert.equal(state.selected,null);
  assert.deepEqual(state.rows,[]);
  await second;
  finish({subscribers:['old'],total:1});
  await first;
  assert.equal(state.topic.id,'second');
  assert.deepEqual(state.rows,['new']);
});

test('failed read never displays the previous membership or a false empty result',async()=>{
  const {state,api,load}=panel();
  api.getSubscribers=async()=>{throw new Error('offline')};
  await load({id:'second'});
  assert.deepEqual(state.rows,[]);
  assert.ok(state.error);
  assert.equal(state.loading,false);
});

test('subscriber pagination reaches the last member beyond 100 and clamps a shrinking list',async()=>{
  const {state,api,load}=panel();
  let count=101;
  const offsets=[];
  api.getSubscribers=async(_key,_id,limit,offset)=>{
    offsets.push(offset);
    return {subscribers:Array.from({length:Math.max(0,Math.min(limit,count-offset))},(_,i)=>i+offset),total:count};
  };
  await load({id:'north'},7);
  assert.equal(state.total,101);
  assert.equal(state.rows.at(-1),100);
  count=90;
  await load({id:'north'},7);
  assert.equal(state.page,6);
  assert.equal(state.rows.at(-1),89);
  assert.deepEqual(offsets,[90,90,75]);
});

test('closing a panel prevents a late read from repopulating it',async()=>{
  const {state,api,load,bindings}=panel();
  const close=loadUIHandler('pages/topics/TopicsList.tsx','closeSubscribers',bindings);
  let finish;
  api.getSubscribers=()=>new Promise(done=>finish=done);
  const pending=load({id:'closed'});
  close();
  finish({subscribers:['previous'],total:1});
  await pending;
  assert.equal(state.topic,null);
  assert.deepEqual(state.rows,[]);
  assert.equal(state.selected,null);
});
