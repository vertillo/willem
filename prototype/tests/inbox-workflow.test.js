import test from 'node:test';
import assert from 'node:assert/strict';
import { createDemoState, demoCandidates } from '../src/lib/demo.js';
import * as editing from '../src/lib/editing.js';
import * as preview from '../src/lib/preview.js';
import { createBatch, stepBatch, undoLatest } from '../src/lib/operations.js';

test('move preview detects conflicts before approval and separates blocked and approval-only tracks', () => {
  const { tracks } = createDemoState();
  const [first, second, third, fourth] = tracks;
  const ids = [first.id, second.id, third.id, fourth.id];
  const drafts = {
    [first.id]: { ...editing.createDraft(first), filenameOverride: 'duplicate' },
    [second.id]: { ...editing.createDraft(second), filenameOverride: 'duplicate' },
    [fourth.id]: editing.approveDraft(fourth)
  };
  const options = { ids, pattern: '{artist} - {title}', operation: 'move' };
  const plan = preview.buildPreview(tracks, drafts, options);
  assert.deepEqual(plan.items.slice(0, 2).map(item => item.errors.map(error => error.code)), [
    ['APPROVAL_REQUIRED', 'NAME_CONFLICT'], ['APPROVAL_REQUIRED', 'NAME_CONFLICT']
  ]);
  assert.deepEqual(plan.approvalRequiredIds, [third.id]);
  assert.deepEqual(plan.applicableIds, [fourth.id]);
  drafts[second.id].filenameOverride = 'separate';
  assert.deepEqual(preview.buildPreview(tracks, drafts, options).approvalRequiredIds, ids.slice(0, 3));
});

test('only assigned proposals without warnings qualify in bulk, and edits invalidate approval', () => {
  const { tracks } = createDemoState();
  const [first, second, third] = tracks;
  const candidate = demoCandidates(first)[0];
  const warning = { ...demoCandidates(second)[0], duration: second.duration + 60 };
  const drafts = {
    [first.id]: editing.updateDraft(editing.chooseCandidate(editing.createDraft(first), candidate), { field: 'title', value: 'My edit' }),
    [second.id]: editing.chooseCandidate(editing.createDraft(second), warning)
  };
  const ids = [first.id, second.id, third.id];
  assert.deepEqual(editing.approvalSummary(tracks, drafts, ids).eligibleIds, [first.id]);
  assert.deepEqual(editing.approvalSummary(tracks, drafts, ids, { individual: true }).eligibleIds, ids);
  const draft = editing.approveDraft(first, drafts[first.id]);
  assert.equal(editing.effectiveTrack(first, draft).tags.title, 'My edit');
  assert.equal(draft.approvedRevision, first.revision);
  assert.notEqual(first.tags.title, 'My edit');
  assert.equal(editing.chooseCandidate(draft, { ...candidate, version: 'New' }).approvedRevision, undefined);
  assert.equal(editing.updateDraft(draft, { field: 'title', value: 'New' }).approvedRevision, undefined);
  assert.equal(editing.updateDraft(draft, { field: 'cover', value: null }).approvedRevision, undefined);
});

test('move excludes stale approvals and collision groups, then undo restores approved drafts', () => {
  const { tracks } = createDemoState();
  const chosen = tracks.slice(0, 3);
  const ids = chosen.map(t => t.id);
  const drafts = Object.fromEntries(chosen.map((track, i) => [track.id, { ...editing.approveDraft(track, editing.createDraft(track)), filenameOverride: i < 2 ? 'same' : 'unique' }]));
  const finalizedAt = '2026-01-02T00:00:00.000Z';
  const options = { ids, pattern: '{artist} - {title}', operation: 'move', finalizedAt };
  const plan = preview.buildPreview(tracks, drafts, options);
  assert.deepEqual(plan.applicableIds, [ids[2]]);
  assert.equal(preview.inboxReview(chosen[0], drafts[ids[0]], tracks, options).status, 'ready');
  assert.equal(preview.inboxReview({ ...chosen[0], revision: 2 }, drafts[ids[0]], tracks, options).status, 'review');
  const batch = createBatch(plan, { id: 'move', createdAt: finalizedAt });
  const result = stepBatch(tracks, batch);
  assert.equal(result.tracks[2].location, 'destination');
  assert.equal(result.tracks[2].finalizedAt, finalizedAt);
  const undo = undoLatest(result.tracks, [result.batch]);
  assert.equal(undo.tracks[2].path, tracks[2].path);
  assert.equal(undo.restoredDrafts[ids[2]].approvedRevision, undo.tracks[2].revision);
  assert.equal(undo.restoredDrafts[ids[2]].filenameOverride, 'unique');
  const occupied = { ...tracks.at(-1), path: plan.items[2].after.path };
  assert.equal(stepBatch([...tracks.slice(0, -1), occupied], batch).batch.results[ids[2]], 'failed');
});

test('library edits preserve path and date unless the filename is explicitly set', () => {
  const { tracks } = createDemoState();
  const track = tracks.find(t => t.location === 'destination' && t.format === 'FLAC');
  const options = { ids: [track.id], pattern: '../invalid', operation: 'library-edit' };
  const draft = editing.updateDraft(editing.createDraft(track), { field: 'title', value: 'New title' });
  const plan = preview.buildPreview(tracks, { [track.id]: draft }, options);
  assert.deepEqual(plan.applicableIds, [track.id]);
  assert.equal(plan.items[0].after.path, track.path);
  assert.equal(plan.items[0].after.finalizedAt, track.finalizedAt);
  const renamed = preview.buildPreview(tracks, { [track.id]: { ...draft, filenameOverride: 'new-file' } }, options);
  assert.equal(renamed.items[0].after.path, '/music/new-file.flac');
});

test('a move can resume partway and persists a failed file without reapplying successful ones', async () => {
  const { saveDemo, loadDemo } = await import('../src/lib/persistence.js');
  const state = createDemoState();
  const ids = ['track-01', 'track-02'];
  state.drafts = Object.fromEntries(state.tracks.slice(0, 2).map(track => [track.id, editing.approveDraft(track)]));
  const finalizedAt = '2026-01-02T00:00:00.000Z';
  const plan = preview.buildPreview(state.tracks, state.drafts, { ids, pattern: state.settings.pattern, operation: 'move', finalizedAt });
  const batch = createBatch(plan, { id: 'move', createdAt: finalizedAt });
  const first = stepBatch(state.tracks, batch);
  let raw;
  const storage = { setItem: (key, value) => { raw = value; }, getItem: () => raw };
  assert.equal(saveDemo(storage, { ...state, tracks: first.tracks, pendingBatch: first.batch }).ok, true);
  const restored = loadDemo(storage);
  assert.equal(restored.pendingBatch.status, 'paused');
  const next = stepBatch(restored.tracks, { ...restored.pendingBatch, status: 'running' }, { failIds: [ids[1]] });
  assert.equal(next.batch.status, 'partial');
  assert.deepEqual(next.batch.results, { [ids[0]]: 'applied', [ids[1]]: 'failed' });
  assert.equal(next.tracks[0].revision, 2);
  assert.equal(next.tracks[1].location, 'incoming');
});

test('retry scope includes failed files only and uses the current revision and draft', async () => {
  const { retryScope } = await import('../src/lib/operations.js');
  const { tracks, settings } = createDemoState();
  const ids = ['track-01','track-02','track-03'];
  const drafts = Object.fromEntries(tracks.slice(0, 3).map(track => [track.id, editing.approveDraft(track)]));
  const options = { ids, operation: 'move', pattern: settings.pattern, finalizedAt: '2026-01-02T00:00:00.000Z' };
  const batch = createBatch(preview.buildPreview(tracks,drafts,options), { id:'failed', createdAt: options.finalizedAt });
  const first = stepBatch(tracks,batch);
  const second = stepBatch(first.tracks,first.batch,{ failIds: [ids[1]] });
  second.batch.results[ids[2]] = 'skipped';
  assert.deepEqual(retryScope(second.batch,second.tracks), { operation:'move', ids:[ids[1]] });
  drafts[ids[1]] = editing.updateDraft(drafts[ids[1]], { field:'title', value:'Corrected' });
  const fresh = preview.buildPreview(second.tracks,drafts,{...options,...retryScope(second.batch,second.tracks)});
  assert.deepEqual(fresh.applicableIds,[]);
  assert.equal(fresh.items[0].after.tags.title,'Corrected');
  assert.ok(fresh.items[0].errors.some(error=>error.code==='APPROVAL_REQUIRED'));
  assert.ok(!fresh.items.some(item=>item.id===ids[0]));
});
