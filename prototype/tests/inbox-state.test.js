import test from 'node:test';
import assert from 'node:assert/strict';
import { createDemoState } from '../src/lib/demo.js';
import { matchingIds, queryRange } from '../src/lib/library.js';
import { loadDemo } from '../src/lib/persistence.js';
import { createBatch, stepBatch, undoLatest } from '../src/lib/operations.js';
import { buildPreview } from '../src/lib/preview.js';

test('v2 resumes and undoes the frozen legacy operation with page selections migrated', () => {
  const state = createDemoState();
  for (const track of state.tracks) {
    delete track.arrivedAt;
    delete track.finalizedAt;
  }
  delete state.page;
  delete state.pages;
  const ids = ['track-01', 'track-02'];
  const batch = createBatch(buildPreview(state.tracks, {}, { ids, pattern: state.settings.pattern }), { id: 'old', createdAt: '2026-01-01' });
  const partial = stepBatch(state.tracks, batch);
  state.tracks = partial.tracks;
  state.selection.ids = ids;
  state.pendingBatch = partial.batch;
  const restored = loadDemo({ getItem: () => JSON.stringify({ version: 2, state }) });
  assert.equal(restored.pendingBatch.status, 'paused');
  assert.equal(restored.pendingBatch.cursor, 1);
  assert.deepEqual(restored.pendingBatch.items, batch.items);
  assert.deepEqual(restored.pages.inbox.selection.ids, ['track-02']);
  assert.deepEqual(restored.pages.library.selection.ids, ['track-01']);
  assert.equal(restored.tracks[0].finalizedAt, undefined);
  const result = stepBatch(restored.tracks, { ...restored.pendingBatch, status: 'running' });
  const undo = undoLatest(result.tracks, [result.batch]);
  assert.deepEqual(undo.tracks.slice(0, 2).map(track => track.path), batch.items.map(item => item.before.path));
});

test('page queries compose filters and use one stable order for ranges and selection', () => {
  const template = createDemoState().tracks[0];
  const tracks = [
    { ...template, id: 'b', path: '/incoming/one/b.flac' },
    { ...template, id: 'a', path: '/incoming/one/a.flac' },
    { ...template, id: 'c', location: 'destination', path: '/music/c.flac', finalizedAt: '2026-01-02' },
    { ...template, id: 'd', location: 'destination', path: '/music/d.flac' }
  ];
  const options = { page: 'inbox', filters: { format: 'FLAC', folder: '/incoming/one', minScore: 0, maxScore: 100 },
    sort: 'arrival', reviewById: { a: { score: 0 }, b: { score: 100 } } };
  assert.deepEqual(matchingIds(tracks, options), ['a', 'b']);
  assert.deepEqual(matchingIds(tracks, { ...options, filters: { ...options.filters, minScore: 1 } }), ['b']);
  const ranged = [0, 1].flatMap(offset => queryRange(tracks, { ...options, offset, limit: 1 }).items.map(track => track.id));
  assert.deepEqual(ranged, matchingIds(tracks, options));
  assert.deepEqual(matchingIds(tracks, { page: 'library', sort: 'finalized' }), ['c', 'd']);
});
