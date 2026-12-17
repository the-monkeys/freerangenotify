import assert from 'node:assert/strict';
import test from 'node:test';
import {loadUI,loadUIHandler} from './ui-render-helper.mjs';

const flush=async()=>{for(let i=0;i<10;i++)await Promise.resolve();};
function clock(){
 const timers=new Map();let id=0;
 const globals={setTimeout:(fn,delay)=>{const value=++id;timers.set(value,{fn,delay});return value;},clearTimeout:value=>timers.delete(value)};
 return{timers,start:loadUI('lib/history-revalidation.ts',{},globals).startHistoryRevalidation,
  tick:async()=>{const [key,timer]=[...timers][0]||[];assert.ok(timer);timers.delete(key);timer.fn();await flush();return timer.delay;}};
}

test('late index visibility is reconciled with four serial authoritative reads and no invented records',async()=>{
 const c=clock(),updates=[];let reads=0,inFlight=0,maximum=0;
 const stop=c.start({read:async()=>{reads++;maximum=Math.max(maximum,++inFlight);await Promise.resolve();inFlight--;return{notifications:reads<3?[]:[{notification_id:'stored-real-id',status:'sent'}]};},apply:data=>updates.push(data)});
 await flush();const delays=[];while(c.timers.size)delays.push(await c.tick());
 assert.equal(reads,4);assert.equal(maximum,1);assert.deepEqual(delays,[500,1000,2000]);
 assert.equal(updates[0].notifications.length,0);assert.equal(updates.at(-1).notifications[0].notification_id,'stored-real-id');assert.equal(c.timers.size,0);stop();
});

test('stopping a pending read discards its late result and schedules no more reads',async()=>{
 const c=clock(),updates=[];let resolve,reads=0;
 const stop=c.start({read:()=>{reads++;return new Promise(r=>resolve=r);},apply:data=>updates.push(data)});
 stop();resolve({notifications:[{notification_id:'old-scope'}]});await flush();
 assert.equal(reads,1);assert.deepEqual(updates,[]);assert.equal(c.timers.size,0);
});

test('stopping during a delay removes the timer',async()=>{
 const c=clock();let reads=0;
 const stop=c.start({read:async()=>++reads,apply(){}});await flush();assert.equal(c.timers.size,1);stop();assert.equal(c.timers.size,0);assert.equal(reads,1);
});

test('read failures are bounded, reported once and can recover without replaying a write',async()=>{
 const c=clock(),updates=[];let reads=0,errors=0;
 const stop=c.start({read:async()=>{if(++reads<3)throw Error('controlled unavailable');return reads;},apply:value=>updates.push(value),onError:()=>errors++});
 await flush();while(c.timers.size)await c.tick();
 assert.equal(reads,4);assert.equal(errors,1);assert.deepEqual(updates,[3,4]);stop();
});

test('superseding a controller prevents an older pending response from replacing the new view',async()=>{
 const c=clock(),updates=[];let resolve;
 const first=c.start({read:()=>new Promise(r=>resolve=r),apply:value=>updates.push(value)});first();
 const second=c.start({read:async()=>({scope:'new'}),apply:value=>updates.push(value)});await flush();resolve({scope:'old'});await flush();
 assert.deepEqual(updates,[{scope:'new'}]);second();assert.equal(c.timers.size,0);
});

test('actual notification scope cleanup cancels a pending read and supports effect remount',async()=>{
 const c=clock(),updates=[];let resolve;
 const scope={active:true,stop:c.start({read:()=>new Promise(r=>resolve=r),apply:value=>updates.push(value)})};
 const setup=loadUIHandler('components/AppNotifications.tsx','setupQuickHistoryScope',{quickHistoryScope:scope});
 const cleanup=setup();cleanup();assert.equal(scope.active,false);assert.equal(scope.stop,null);
 resolve('late old scope');await flush();assert.deepEqual(updates,[]);assert.equal(c.timers.size,0);
 const secondCleanup=setup();assert.equal(scope.active,true);secondCleanup();assert.equal(scope.active,false);
});

test('cache generation change stops pending and later reads from overwriting a confirmed state',async()=>{
 const c=clock(),updates=[];let revision=0,resolve,reads=0;
 const stop=c.start({read:()=>{reads++;return new Promise(r=>resolve=r);},isCurrent:()=>revision===0,apply:value=>updates.push(value)});
 revision++;resolve('stale sent');await flush();assert.deepEqual(updates,[]);assert.equal(c.timers.size,0);assert.equal(reads,1);stop();
});

test('cache generation change between polls prevents even starting the next read',async()=>{
 const c=clock();let revision=0,reads=0;
 const stop=c.start({read:async()=>++reads,isCurrent:()=>revision===0,apply(){}});await flush();revision++;
 await c.tick();assert.equal(reads,1);assert.equal(c.timers.size,0);stop();
});

test('created-record merge respects filters, deduplicates and preserves the rest of the page',()=>{
 const {upsertCreatedHistory:merge}=loadUI('lib/history-revalidation.ts');
 const old={notification_id:'old',status:'read'},record={notification_id:'created',status:'pending',channel:'sse',created_at:'2026-12-02T23:59:59Z'};
 const before={notifications:[old],total:1,page:1};
 const added=merge(before,record,1,20,{});assert.equal(added.total,2);assert.equal(added.notifications[1],old);assert.equal(before.notifications.length,1);
 const updated=merge(added,{...record,status:'sent'},1,20,{});assert.equal(updated.total,2);assert.equal(updated.notifications[0].status,'sent');assert.equal(updated.notifications[1],old);
 assert.equal(merge(before,record,2,20,{}),before);assert.equal(merge(null,record,1,20,{}),null);
 for(const filters of [{status:'sent'},{channel:'email'},{from:'2026-12-03'},{to:'2026-12-01'}])assert.equal(merge(before,record,1,20,filters),before);
 assert.equal(merge(before,record,1,20,{from:'2026-12-02',to:'2026-12-02'}).total,2);
 const removed=merge(added,{...record,status:'sent'},1,20,{status:'pending'});assert.equal(removed.total,1);assert.equal(removed.notifications.length,1);assert.equal(removed.notifications[0],old);
});

test('explicit All filters retain new and already-present receipts as the API list does',()=>{
 const {upsertCreatedHistory:merge}=loadUI('lib/history-revalidation.ts');
 const old={notification_id:'old',status:'read'},record={notification_id:'created',status:'pending',channel:'sse',created_at:'2026-12-02T00:00:00Z'};
 const before={notifications:[old],total:1};
 for(const filters of [{status:'all'},{channel:'all'},{status:'all',channel:'all'}]){
  const added=merge(before,record,1,20,filters);assert.equal(added.total,2);assert.equal(added.notifications[0].notification_id,'created');
  const updated=merge(added,{...record,status:'sent'},1,20,filters);assert.equal(updated.total,2);assert.equal(updated.notifications.length,2);assert.equal(updated.notifications[0].status,'sent');
 }
});
