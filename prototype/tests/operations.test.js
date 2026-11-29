import test from 'node:test';
import assert from 'node:assert/strict';
import * as operations from '../src/lib/operations.js';
import {createDemoLibrary} from '../src/lib/library.js';
import {createDraft,updateDraft} from '../src/lib/editing.js';
import {buildPreview} from '../src/lib/preview.js';
const pattern='{artist} - {title}';
function batch(tracks,ids=['track-01'],drafts={},id='b1'){
 return operations.createBatch(buildPreview(tracks,drafts,{ids,pattern}),{id,createdAt:'2026-11-17T12:00:00Z'});
}
function finish(tracks,b){let result={tracks,batch:b};while(result.batch.status==='running')result=operations.stepBatch(result.tracks,result.batch);return result;}
const content=tracks=>tracks.map(({revision,...t})=>t);
test('frozen scope applies one file at a time and is idempotent after completion',()=>{
 assert.equal(typeof operations.createBatch,'function');
 const tracks=createDemoLibrary();
 tracks[6]={...tracks[6],format:'AIFF',path:'/incoming/Unsupported.aiff'};
 const original=JSON.stringify(tracks),b=batch(tracks,['track-01','track-07']);
 assert.deepEqual(b.items.map(i=>i.id),['track-01']);
 const result=operations.stepBatch(tracks,b);
 assert.equal(result.tracks[0].path,'/music/Nina Vale - After the Rain.flac');
 assert.equal(result.tracks[0].revision,2);
 assert.deepEqual(result.tracks[6],tracks[6]);
 assert.equal(JSON.stringify(tracks),original);
 assert.deepEqual(operations.stepBatch(result.tracks,result.batch),result);
});
test('partial failure keeps successful changes and cancellation skips remaining files',()=>{
 const tracks=createDemoLibrary(),b=batch(tracks,['track-01','track-02','track-03']);
 const first=operations.stepBatch(tracks,b);
 const second=operations.stepBatch(first.tracks,first.batch,{failIds:['track-02']});
 assert.equal(second.batch.results['track-01'],'applied');
 assert.equal(second.batch.results['track-02'],'failed');
 assert.deepEqual(second.tracks[1],tracks[1]);
 const cancelled=operations.cancelBatch(second.batch);
 assert.equal(cancelled.status,'cancelled');
 assert.equal(cancelled.results['track-03'],'skipped');
 assert.deepEqual(operations.stepBatch(second.tracks,cancelled).tracks,second.tracks);
});
test('late filename collision and stale revisions fail before changing a file',()=>{
 const tracks=createDemoLibrary(),b=batch(tracks);
 const stale=tracks.map(t=>t.id==='track-01'?{...t,revision:2}:t);
 assert.equal(operations.stepBatch(stale,b).batch.results['track-01'],'failed');
 const occupied=[...tracks,{...tracks[1],id:'occupier',path:'/music/Nina Vale - After the Rain.flac'}];
 assert.equal(operations.stepBatch(occupied,b).batch.results['track-01'],'failed');
 assert.equal(operations.stepBatch(occupied,b).tracks[0].location,'incoming');
});
test('quota reserves before writing and prunes concluded whole batches oldest first',()=>{
 const tracks=createDemoLibrary(),b=batch(tracks);
 const oversized={...b,snapshotBytes:5000000001};
 assert.equal(operations.reserveHistory([],oversized,{}).ok,false);
 const old={...b,id:'old',status:'complete',snapshotBytes:4000000000};
 const newer={...b,id:'newer',status:'complete',snapshotBytes:1000000000};
 const result=operations.reserveHistory([old,newer],{...b,snapshotBytes:1000},{});
 assert.equal(result.ok,true);
 assert.deepEqual(result.prunedIds,['old']);
 assert.deepEqual(result.history.map(b=>b.id),['newer']);
 const active={...old,status:'running'};
 assert.equal(operations.reserveHistory([active],{...b,snapshotBytes:2000000000},{}).ok,false);
});
test('two batches on the same track undo in reverse order despite monotone revisions',()=>{
 const original=createDemoLibrary();
 const first=finish(original,batch(original));
 const draft=updateDraft(createDraft(first.tracks[0]),{field:'title',value:'Changed twice'});
 const second=finish(first.tracks,batch(first.tracks,['track-01'],{'track-01':draft},'b2'));
 const undo1=operations.undoLatest(second.tracks,[first.batch,second.batch]);
 assert.equal(undo1.ok,true);
 assert.equal(undo1.tracks[0].tags.title,'After the Rain');
 const undo2=operations.undoLatest(undo1.tracks,undo1.history);
 assert.equal(undo2.ok,true);
 assert.deepEqual(content(undo2.tracks),content(original));
 assert.ok(undo2.tracks[0].revision>second.tracks[0].revision);
});
test('undo refuses external changes or an occupied previous path without changing any file',()=>{
 const original=createDemoLibrary(),done=finish(original,batch(original));
 const external=done.tracks.map(t=>t.id==='track-01'?{...t,tags:{...t.tags,title:'External edit'}}:t);
 assert.equal(operations.undoLatest(external,[done.batch]).ok,false);
 const occupied=[...done.tracks,{...done.tracks[1],id:'other',path:original[0].path}];
 const result=operations.undoLatest(occupied,[done.batch]);
 assert.equal(result.ok,false);
 assert.deepEqual(result.tracks,occupied);
});
test('reloaded checkpoint resumes only pending files, preserving applied revision',()=>{
 const tracks=createDemoLibrary(),b=batch(tracks,['track-01','track-02']);
 const first=operations.stepBatch(tracks,b);
 const saved=JSON.parse(JSON.stringify(first));
 const done=finish(saved.tracks,saved.batch);
 assert.equal(done.tracks[0].revision,2);
 assert.equal(done.tracks[1].revision,2);
 assert.equal(done.batch.status,'complete');
});
