import test from 'node:test';
import assert from 'node:assert/strict';
import * as edit from '../src/lib/editing.js';
import * as demo from '../src/lib/demo.js';
import { createDemoLibrary } from '../src/lib/library.js';
const tracks=createDemoLibrary(), bootleg=tracks[8];
test('changing candidate preserves manual title including an empty invalid override',()=>{
  assert.equal(typeof edit.createDraft,'function');
  const candidates=demo.demoCandidates(bootleg,{providers:demo.providers,scenario:'normal'});
  let draft=edit.updateDraft(edit.createDraft(bootleg),{field:'title',value:'My bootleg title'});
  draft=edit.chooseCandidate(draft,candidates[0]);draft=edit.chooseCandidate(draft,candidates[1]);
  assert.equal(edit.effectiveTrack(bootleg,draft).tags.title,'My bootleg title');
  const blank=edit.updateDraft(draft,{field:'title',value:''});
  assert.equal(edit.effectiveTrack(bootleg,blank).tags.title,'');
  assert.deepEqual(blank.cleared,[]);
  assert.equal(bootleg.tags.title,'City Lights (Warehouse Edit)');
});
test('missing candidate fields and untouched mixed values preserve each original',()=>{
  const a=structuredClone(tracks[0]),b=structuredClone(tracks[1]);
  a.tags.comment='A';b.tags.comment='B';a.tags.custom='unknown preserved';
  const candidate={tags:{title:'New title'},cover:null};
  const draft=edit.chooseCandidate(edit.createDraft(a),candidate);
  assert.equal(edit.effectiveTrack(a,draft).tags.comment,'A');
  assert.equal(edit.effectiveTrack(a,draft).tags.artist,'Nina Vale');
  assert.equal(edit.effectiveTrack(a,draft).tags.custom,'unknown preserved');
  assert.equal(edit.bulkValues([a,b]).comment.mixed,true);
  assert.equal(edit.effectiveTrack(b,edit.createDraft(b)).tags.comment,'B');
});
test('explicit clearing differs from untouched and overrides a candidate',()=>{
 const draft=edit.updateDraft(edit.createDraft(bootleg),{field:'comment',clear:true});
 const chosen=edit.chooseCandidate(draft,{tags:{comment:'Provider text'}});
 assert.equal(edit.effectiveTrack(bootleg,chosen).tags.comment,'');
 assert.ok(chosen.cleared.includes('comment'));
 const restored=edit.updateDraft(chosen,{field:'comment',value:'My comment'});
 assert.equal(edit.effectiveTrack(bootleg,restored).tags.comment,'My comment');
 assert.equal(restored.cleared.includes('comment'),false);
});
test('candidate is isolated per track and no result is an ordinary outcome',()=>{
 const a=edit.chooseCandidate(edit.createDraft(tracks[0]),demo.demoCandidates(tracks[0],{providers:demo.providers})[0]);
 assert.ok(a.candidate);
 assert.equal(edit.createDraft(tracks[1]).candidate,null);
 assert.deepEqual(demo.demoCandidates(tracks[0],{providers:[]}),[]);
 assert.deepEqual(demo.demoCandidates(tracks[0],{providers:demo.providers,scenario:'no match'}),[]);
 assert.deepEqual(demo.demoCandidates(tracks[0],{providers:demo.providers,query:'not found xyz'}),[]);
});
test('album mapping keeps eight of ten and identifies duplicate extra tracks',()=>{
 const album=tracks.slice(8,16);
 const group=edit.groupSelection(album,'album')[0];
 assert.deepEqual(group.missingPositions,[9,10]);
 const candidates=album.map(t=>demo.demoCandidates(t,{providers:['MusicBrainz']})[0]);
 const mapped=edit.mapAlbum(album,candidates);
 assert.equal(mapped.assignments.length,8);
 assert.deepEqual(mapped.missingPositions,[9,10]);
 const duplicate={...album[0],id:'duplicate'};
 assert.deepEqual(edit.mapAlbum([...album,duplicate],candidates).extraIds,['duplicate']);
 assert.equal(edit.groupSelection(album,'single').length,8);
});

test('album grouping tolerates an imported track total outside the supported range', () => {
  const track = { ...bootleg, tags: { ...bootleg.tags, tracktotal: '999999999999999999' } };
  assert.deepEqual(edit.groupSelection([track], 'album')[0].missingPositions, []);
});

test('explicit match choices restore manual tags and artwork for the same or a different match', () => {
  const first = { id: 'first', tags: { title: 'First title', comment: 'First comment' }, cover: { dataUrl: 'first-cover' } };
  const next = { id: 'next', tags: { title: 'Next title', comment: 'Next comment' }, cover: { dataUrl: 'next-cover' } };
  for (const candidate of [first, next]) {
    let draft = edit.chooseCandidate(edit.createDraft(bootleg), first);
    draft = edit.updateDraft(draft, { field: 'title', value: 'Manual title' });
    draft = edit.updateDraft(draft, { field: 'comment', clear: true });
    draft = edit.updateDraft(draft, { field: 'cover', value: null });
    assert.equal(edit.confirmCandidate(draft, message => {
      assert.match(message, /tags and cover/);
      return false;
    }), false);
    assert.equal(edit.effectiveTrack(bootleg, draft).cover, null);
    const applied = edit.chooseCandidate(draft, candidate, true);
    assert.equal(edit.effectiveTrack(bootleg, applied).tags.title, candidate.tags.title);
    assert.equal(edit.effectiveTrack(bootleg, applied).tags.comment, candidate.tags.comment);
    assert.deepEqual(edit.effectiveTrack(bootleg, applied).cover, candidate.cover);
  }
  assert.equal(edit.confirmCandidate({ manualCover: false, cover: { dataUrl: 'catalog-cover' } },
    () => assert.fail('A catalog cover is not a manual edit')), true);
});
