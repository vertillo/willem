import test from 'node:test';
import assert from 'node:assert/strict';
import { createDemoState, demoCandidates } from '../src/lib/demo.js';
import * as editing from '../src/lib/editing.js';
import * as preview from '../src/lib/preview.js';
import { createBatch, stepBatch, undoLatest } from '../src/lib/operations.js';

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
