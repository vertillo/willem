import { createDemoState } from '../src/lib/demo.js';
import test from 'node:test';
import assert from 'node:assert/strict';
import { loadDemo, saveDemo, resetDemo } from '../src/lib/persistence.js';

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
