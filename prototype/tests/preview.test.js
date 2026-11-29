import test from 'node:test';
import assert from 'node:assert/strict';
import * as preview from '../src/lib/preview.js';
import {createDemoLibrary} from '../src/lib/library.js';
import {createDraft,updateDraft,chooseCandidate} from '../src/lib/editing.js';
const pattern='{artist} - {title}';
test('preview preserves original extension and unknown tags without changing originals',()=>{
 assert.equal(typeof preview.buildPreview,'function');
 const tracks=createDemoLibrary(),track=tracks[8];track.tags.custom='keep me';
 const result=preview.buildPreview(tracks,{}, {ids:[track.id],pattern});
 assert.equal(result.items[0].after.path,'/music/Harbor Echo - City Lights (Warehouse Edit).flac');
 assert.equal(result.items[0].after.tags.custom,'keep me');
 assert.equal(result.items[0].expectedRevision,1);
 assert.equal(track.location,'incoming');
 assert.deepEqual(result.applicableIds,['track-09']);
});
test('patterns reject traversal, unknown tokens and path separators',()=>{
 for(const bad of ['../{title}','{unknown}','{artist}/{title}','{title}\\bad',''])assert.equal(preview.validatePattern(bad).ok,false);
 assert.equal(preview.validatePattern(pattern).ok,true);
});
test('missing naming data and unsupported formats are excluded with reasons',()=>{
 const tracks=createDemoLibrary();
 tracks[6]={...tracks[6],format:'AIFF',path:'/incoming/Unsupported.aiff'};
 const result=preview.buildPreview(tracks,{}, {ids:['track-33','track-07'],pattern});
 assert.deepEqual(result.applicableIds,[]);
 assert.ok(result.items[0].errors.some(e=>e.code==='MISSING_FIELD'));
 assert.ok(result.items[1].errors.some(e=>e.code==='UNSUPPORTED_FORMAT'));
});
test('WAV is eligible for editing and retains its extension',()=>{
 const tracks=createDemoLibrary(),track=tracks[6];
 const draft=updateDraft(createDraft(track),{field:'title',value:'New WAVE title'});
 const result=preview.buildPreview(tracks,{[track.id]:draft}, {ids:[track.id],pattern});
 assert.deepEqual(result.applicableIds,[track.id]);
 assert.equal(result.items[0].after.tags.title,'New WAVE title');
 assert.ok(result.items[0].after.path.endsWith('.wav'));
});
test('existing destinations and duplicate proposed names block all involved items',()=>{
 const tracks=createDemoLibrary(),one=tracks[0],two=tracks[1];
 const occupied={...one,id:'occupied',path:'/music/Nina Vale - After the Rain.flac'};
 assert.ok(preview.buildPreview([...tracks,occupied],{}, {ids:[one.id],pattern}).items[0].errors.some(e=>e.code==='NAME_CONFLICT'));
 const drafts={[two.id]:updateDraft(createDraft(two),{field:'title',value:'After the Rain'})};
 const result=preview.buildPreview(tracks,drafts,{ids:[one.id,two.id],pattern});
 assert.deepEqual(result.applicableIds,[]);
 assert.ok(result.items.every(i=>i.errors.some(e=>e.code==='NAME_CONFLICT')));
});
test('filename overrides reject traversal and allow resolving missing tags explicitly',()=>{
 const tracks=createDemoLibrary();
 const invalid={...createDraft(tracks[32]),filenameOverride:'../escaped'};
 assert.ok(preview.buildPreview(tracks,{[tracks[32].id]:invalid},{ids:[tracks[32].id],pattern}).items[0].errors.length);
 const valid={...invalid,filenameOverride:'Custom untitled recording'};
 assert.equal(preview.buildPreview(tracks,{[tracks[32].id]:valid},{ids:[tracks[32].id],pattern}).items[0].after.path,'/music/Custom untitled recording.flac');
});
test('Unicode remains in tags and separator sanitization affects only filenames',()=>{
 const tracks=createDemoLibrary(),t=tracks[0];
 const draft=updateDraft(createDraft(t),{field:'title',value:'夜 / Déjà Vu'});
 const item=preview.buildPreview(tracks,{[t.id]:draft},{ids:[t.id],pattern}).items[0];
 assert.equal(item.after.tags.title,'夜 / Déjà Vu');
 assert.equal(item.after.path,'/music/Nina Vale - 夜 – Déjà Vu.flac');
});
test('blank overrides remain invalid; explicit clear preserves other tags and exposes version warning',()=>{
 const tracks=createDemoLibrary(),t=tracks[0];
 const blank=updateDraft(createDraft(t),{field:'title',value:''});
 assert.ok(preview.buildPreview(tracks,{[t.id]:blank},{ids:[t.id],pattern}).items[0].errors.some(e=>e.code==='MISSING_FIELD'));
 const candidate={tags:{title:'New'},duration:t.duration+90};
 const draft=chooseCandidate(updateDraft(createDraft(t),{field:'comment',clear:true}),candidate);
 const item=preview.buildPreview(tracks,{[t.id]:draft},{ids:[t.id],pattern}).items[0];
 assert.equal(item.after.tags.comment,'');
 assert.ok(item.warnings.length);
});
