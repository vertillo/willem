import { createDemoState } from '../src/lib/demo.js';
import test from 'node:test';
import assert from 'node:assert/strict';
import { loadDemo, saveDemo, resetDemo } from '../src/lib/persistence.js';
import { createDraft, updateDraft } from '../src/lib/editing.js';
import { createBatch, stepBatch, undoLatest } from '../src/lib/operations.js';

function memoryStorage() {
  const entries = new Map();
  return { getItem: key => entries.get(key) ?? null, setItem: (key,value) => entries.set(key,value), removeItem: key=>entries.delete(key) };
}
const state = () => ({ ...createDemoState(), authenticated: true, selection: { ids: ['track-01', 'track-13'] }, filters: { query: 'Nina', location: 'all', format: 'all', status: 'all' } });
test('refresh_restores_session_filters_and_cross_page_selection', () => {
  const storage = memoryStorage();
  assert.deepEqual(saveDemo(storage, state()), { ok: true });
  assert.deepEqual(loadDemo(storage), state());
});
test('invalid_saved_state_falls_back_safely', () => {
  for (const value of ['{broken', 'null', '[]', '{"version":99,"state":{}}', '{"version":1,"state":{"authenticated":"yes"}}']) {
    const storage = memoryStorage(); storage.setItem('audio-tagger-demo:v1', value);
    assert.equal(loadDemo(storage), null);
  }
});
test('storage_failure_does_not_claim_persistence', () => {
  const storage = { setItem() { throw new Error('Quota exceeded'); }, getItem() { throw new Error('Blocked'); }, removeItem() { throw new Error('Blocked'); } };
  assert.equal(saveDemo(storage, state()).ok, false);
  assert.equal(typeof saveDemo(storage, state()).error, 'string');
  assert.equal(loadDemo(storage), null);
  assert.doesNotThrow(() => resetDemo(storage));
});
test('reset_removes_saved_demo_but_not_unrelated_storage', () => {
  const storage = memoryStorage(); storage.setItem('another-app', 'keep');
  saveDemo(storage, state()); resetDemo(storage);
  assert.equal(loadDemo(storage), null);
  assert.equal(storage.getItem('another-app'), 'keep');
});
test('logout_can_preserve_selection_without_authentication', () => {
  const storage = memoryStorage();
  saveDemo(storage, { ...state(), authenticated: false });
  assert.equal(loadDemo(storage).authenticated, false);
  assert.deepEqual(loadDemo(storage).selection.ids, ['track-01', 'track-13']);
});

test('theme_choice_survives_refresh_and_invalid_themes_are_rejected', () => {
  const storage = memoryStorage();
  for (const theme of ['light', 'dark']) {
    assert.equal(saveDemo(storage, { ...state(), theme }).ok, true);
    assert.equal(loadDemo(storage).theme, theme);
  }
  assert.equal(saveDemo(storage, { ...state(), theme: 'unknown' }).ok, false);
});

test('removing the Artist facet preserves other live and saved filters', () => {
  const storage = memoryStorage();
  const current = state();
  const library = current.pages.library;
  Object.assign(library.filters, { artist: 'Old facet', album: 'Blue Hours' });
  library.savedViews = [{ id: 'v1', name: 'FLAC', sort: 'artist', filters: { ...library.filters, format: 'FLAC' } }];
  assert.equal(saveDemo(storage, current).ok, true);
  const restored = loadDemo(storage).pages.library;
  assert.equal(restored.filters.album, 'Blue Hours');
  assert.equal(restored.savedViews[0].filters.format, 'FLAC');
  assert.equal(restored.savedViews[0].sort, 'artist');
  assert.equal(Object.hasOwn(restored.filters, 'artist'), false);
  assert.equal(Object.hasOwn(restored.savedViews[0].filters, 'artist'), false);
});

test('retired demo formats migrate without breaking saved drafts, resume or undo', () => {
  const storage = memoryStorage();
  const current = state();
  const [first, second, third] = current.tracks;
  for (const [track, format] of [[first, 'OGG'], [second, 'OPUS'], [third, 'AIFF']]) {
    track.path = track.path.replace(/\.[^.]+$/, '.' + format.toLowerCase());
    track.format = format;
  }
  current.drafts[first.id] = updateDraft(createDraft(first), { field: 'title', value: 'Draft title' });
  current.pages.inbox.selection.ids = [first.id, second.id];
  current.pages.inbox.filters.format = 'OGG';
  current.filters.format = 'AIFF';
  current.pages.inbox.savedViews = [{ id: 'v1', name: 'Old files', sort: 'arrival', filters: { ...current.pages.inbox.filters, format: 'OPUS', query: 'Blue Hours' } }];
  const batch = createBatch({
    applicableIds: [first.id, second.id],
    items: [first, second].map(before => ({
      id: before.id, before, after: { ...before, path: '/music/' + before.path.split('/').at(-1), location: 'destination' },
      expectedRevision: before.revision, errors: [], warnings: [],
    })),
  }, { id: 'b1', createdAt: '2026-11-18' });
  const partial = stepBatch(current.tracks, batch);
  current.tracks = partial.tracks;
  current.tracks[36].path = current.tracks[0].path.replace(/\.ogg$/, '.flac');
  current.pendingBatch = partial.batch;
  storage.setItem('audio-tagger-demo:v3', JSON.stringify({ version: 3, state: current }));

  const restored = loadDemo(storage);
  assert.deepEqual(restored.tracks.slice(0, 3).map(track => track.format), ['FLAC', 'M4A', 'WAV']);
  assert.deepEqual(restored.pages.inbox.selection.ids, [first.id, second.id]);
  assert.deepEqual(restored.drafts[first.id], current.drafts[first.id]);
  assert.equal(restored.filters.format, 'all');
  assert.equal(restored.pages.inbox.filters.format, 'all');
  assert.equal(restored.pages.inbox.savedViews[0].filters.format, 'all');
  assert.equal(restored.pages.inbox.savedViews[0].filters.query, 'Blue Hours');
  assert.equal(restored.pendingBatch.status, 'paused');
  assert.notEqual(restored.tracks[0].path, restored.tracks[36].path);
  assert.equal(restored.tracks[0].path, restored.pendingBatch.items[0].after.path);
  const resumed = stepBatch(restored.tracks, { ...restored.pendingBatch, status: 'running' });
  assert.equal(resumed.batch.status, 'complete');
  const undone = undoLatest(resumed.tracks, [resumed.batch]);
  assert.equal(undone.ok, true);
  assert.equal(undone.tracks[0].path, first.path.replace(/\.ogg$/, '.flac'));
  assert.equal(undone.tracks[1].path, second.path.replace(/\.opus$/, '.m4a'));
  assert.deepEqual(saveDemo(storage, restored), { ok: true });
});

test('new demo tracks use only MP3, FLAC, M4A and WAV', () => {
  assert.deepEqual(new Set(createDemoState().tracks.map(track => track.format)), new Set(['MP3', 'FLAC', 'M4A', 'WAV']));
});

test('keeps embedded artwork when a saved draft formerly removed it', () => {
  const storage = memoryStorage();
  const current = state();
  const track = current.tracks.find(item => item.cover);
  current.drafts[track.id] = { ...createDraft(track), cover: null, approvedRevision: track.revision };
  assert.equal(saveDemo(storage, current).ok, true);
  const restored = loadDemo(storage).drafts[track.id];
  assert.deepEqual(restored.cover, track.cover);
  assert.equal(restored.approvedRevision, undefined);
});

test('old coverless drafts retain new approvals after normalization', () => {
  const storage = memoryStorage();
  const current = createDemoState();
  const track = current.tracks.find(item => !item.cover);
  current.drafts[track.id] = { ...createDraft(track), cover: null };
  assert.equal(saveDemo(storage, current).ok, true);
  const normalized = loadDemo(storage);
  normalized.drafts[track.id].approvedRevision = track.revision;
  assert.equal(saveDemo(storage, normalized).ok, true);
  assert.equal(loadDemo(storage).drafts[track.id].approvedRevision, track.revision);
});
