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

test('migrating then saving keeps legacy storage separate from v3', async () => {
  const { saveDemo } = await import('../src/lib/persistence.js');
  const state = createDemoState();
  delete state.page;
  delete state.pages;
  const legacy = JSON.stringify({ version: 2, state });
  const values = new Map([['audio-tagger-demo:v2', legacy]]);
  const storage = { getItem: key => values.get(key) ?? null, setItem: (key,value) => values.set(key,value) };
  const migrated = loadDemo(storage);
  migrated.pages.inbox.filters.query = 'Keep';
  assert.equal(saveDemo(storage,migrated).ok,true);
  assert.equal(values.get('audio-tagger-demo:v2'), legacy);
  assert.equal(JSON.parse(values.get('audio-tagger-demo:v3')).version,3);
  assert.equal(loadDemo(storage).pages.inbox.filters.query,'Keep');
});

test('v1 import leaves reconstructed file dates unknown', () => {
  const legacy = JSON.stringify({ version: 1, state: { authenticated: true, theme:'light', page:1, selection:{ids:[]},
    filters:{ query:'', format:'all', location:'all', status:'all' } } });
  const migrated = loadDemo({ getItem: key => key.endsWith(':v1') ? legacy : null });
  assert.equal(migrated.tracks.some(track=>track.arrivedAt || track.finalizedAt),false);
  assert.deepEqual(matchingIds(migrated.tracks, { page:'library', filters:{ finalizedFrom:'2020-01-01' } }),[]);
});

test('undo removes a restored Inbox file from the finalized page selection', async () => {
  const { reconcilePageSelections } = await import('../src/lib/library.js');
  const state = createDemoState();
  const plan = buildPreview(state.tracks,{}, { ids:['track-01'], pattern:state.settings.pattern });
  const batch = createBatch(plan,{id:'legacy-move',createdAt:'2026-01-01'});
  const moved = stepBatch(state.tracks,batch);
  state.pages.library.selection.ids = ['track-01', 'track-37'];
  const undone = undoLatest(moved.tracks,[moved.batch]);
  reconcilePageSelections(state.pages,undone.tracks);
  assert.deepEqual(state.pages.library.selection.ids,['track-37']);
});

test('a disappearing list anchor follows the nearest surviving successor, then predecessor', async () => {
  const { nearestTrackId } = await import('../src/lib/library.js');
  const prior = ['a','b','c','d','e'];
  assert.equal(nearestTrackId(prior,['a','d','e'],'c'),'d');
  assert.equal(nearestTrackId(prior,['a','b'],'c'),'b');
  assert.equal(nearestTrackId(prior,['a','c'],'c'),'c');
  assert.equal(nearestTrackId(prior,[],'c'),null);
});
