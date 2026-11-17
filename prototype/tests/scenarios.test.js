import test from 'node:test';
import assert from 'node:assert/strict';
import * as demo from '../src/lib/demo.js';
import {buildPreview} from '../src/lib/preview.js';
import {createBatch,stepBatch,undoLatest,reserveHistory} from '../src/lib/operations.js';
test('name conflict scenario adds a removable synthetic occupied path',()=>{
 assert.equal(typeof demo.applyScenario,'function');
 const start=demo.createDemoState();
 const conflict=demo.applyScenario(start,'name conflict').state;
 assert.equal(conflict.tracks.length,49);
 const preview=buildPreview(conflict.tracks,{}, {ids:['track-01'],pattern:conflict.settings.pattern});
 assert.ok(preview.items[0].errors.some(e=>e.code==='NAME_CONFLICT'));
 assert.equal(demo.applyScenario(conflict,'normal').state.tracks.length,48);
 assert.equal(start.tracks.length,48);
});
test('quota and expired undo scenarios exercise history without allocating huge snapshots',()=>{
 const state=demo.applyScenario(demo.createDemoState(),'near undo quota').state;
 assert.equal(state.history[0].snapshotBytes,4999999999);
 const preview=buildPreview(state.tracks,{}, {ids:['track-01'],pattern:state.settings.pattern});
 const batch=createBatch(preview,{id:'new',createdAt:'now'});
 assert.equal(reserveHistory(state.history,batch).prunedIds.length,1);
 assert.deepEqual(demo.applyScenario(state,'expired undo').state.history,[]);
});
test('external change scenario makes undo refuse to overwrite simulated external edits',()=>{
 const state=demo.createDemoState();
 const preview=buildPreview(state.tracks,{}, {ids:['track-01'],pattern:state.settings.pattern});
 const result=stepBatch(state.tracks,createBatch(preview,{id:'b',createdAt:'now'}));
 state.tracks=result.tracks;state.history=[result.batch];
 const changed=demo.applyScenario(state,'external change').state;
 assert.equal(undoLatest(changed.tracks,changed.history).ok,false);
});

test('collision fixture reserves a path without becoming a writable track',()=>{
 const state=demo.applyScenario(demo.createDemoState(),'name conflict').state;
 const preview=buildPreview(state.tracks,{}, {ids:['demo-conflict'],pattern:state.settings.pattern});
 assert.deepEqual(preview.excludedIds,['demo-conflict']);
});

test('leaving the collision scenario drops search state referring to the removed fixture',()=>{
 const state=demo.applyScenario(demo.createDemoState(),'name conflict').state;
 state.pendingSearch={ids:['demo-conflict'],status:'complete'};
 assert.equal(demo.applyScenario(state,'normal').state.pendingSearch,null);
});
