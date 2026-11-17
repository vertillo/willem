import test from 'node:test';
import assert from 'node:assert/strict';
import { createDemoLibrary, queryPage, resolveSelection } from '../src/lib/library.js';

test('page_contains_12_of_48_tracks', () => {
  const tracks = createDemoLibrary();
  assert.equal(tracks.length, 48);
  assert.equal(new Set(tracks.map(t => t.id)).size, 48);
  const page = queryPage(tracks, { page: 1, pageSize: 12 });
  assert.equal(page.total, 48);
  assert.equal(page.items.length, 12);
  assert.deepEqual(page.items.slice(0, 2).map(t => t.id), ['track-01', 'track-02']);
});
test('selection_survives_pagination', () => {
  const tracks = createDemoLibrary();
  queryPage(tracks, { page: 2, pageSize: 12 });
  assert.deepEqual(resolveSelection(tracks, { ids: ['track-01', 'track-13'] }), ['track-01', 'track-13']);
});
test('select_all_freezes_current_filter_results', () => {
  const tracks = createDemoLibrary();
  const result = queryPage(tracks, { location: 'destination', pageSize: 48 });
  const selection = { ids: result.items.map(t => t.id) };
  queryPage(tracks, { location: 'incoming', pageSize: 12 });
  assert.deepEqual(resolveSelection(tracks, selection), ['track-37','track-38','track-39','track-40','track-41','track-42','track-43','track-44','track-45','track-46','track-47','track-48']);
});
test('clear_selection_affects_no_tracks', () => {
  assert.deepEqual(resolveSelection(createDemoLibrary(), { ids: [] }), []);
});
test('filters_combine_and_search_filenames_and_unicode', () => {
  const tracks = [
    { id: 'a', path: '/incoming/東京/夜.m4a', location: 'incoming', format: 'M4A', status: 'missing', tags: { title: '', artist: '', album: '' } },
    { id: 'b', path: '/music/night.flac', location: 'destination', format: 'FLAC', status: 'processed', tags: { title: 'Night', artist: 'Nina', album: 'Blue' } }
  ];
  assert.deepEqual(queryPage(tracks, { query: '東京', format: 'M4A', location: 'incoming', status: 'missing' }).items.map(t=>t.id), ['a']);
  assert.equal(queryPage(tracks, { query: 'NINA', format: 'M4A' }).total, 0);
  assert.deepEqual(queryPage(tracks, { query: 'nina' }).items.map(t=>t.id), ['b']);
});
test('stale_selection_ids_are_ignored_and_duplicates_removed', () => {
  assert.deepEqual(resolveSelection(createDemoLibrary(), { ids: ['track-01', 'gone', 'track-01'] }), ['track-01']);
});
test('out_of_range_pages_clamp_without_losing_results', () => {
  const tracks = createDemoLibrary();
  assert.equal(queryPage(tracks, { page: 99, pageSize: 12 }).items[0].id, 'track-37');
  assert.equal(queryPage(tracks, { page: -1, pageSize: 12 }).items[0].id, 'track-01');
});

test('incomplete_album_keeps_release_track_total_without_inventing_files', () => {
  const tracks = createDemoLibrary();
  const incomplete = tracks.filter(track => track.tags.album === 'Neon Routes');
  const complete = tracks.filter(track => track.tags.album === 'Blue Hours');
  assert.equal(tracks.length, 48);
  assert.equal(incomplete.length, 8);
  assert.ok(incomplete.every(track => track.tags.tracktotal === '10'));
  assert.deepEqual(incomplete.map(track => track.tags.track), ['1', '2', '3', '4', '5', '6', '7', '8']);
  assert.deepEqual(incomplete.map(track => track.id), ['track-09', 'track-10', 'track-11', 'track-12', 'track-13', 'track-14', 'track-15', 'track-16']);
  assert.equal(complete.length, 8);
  assert.ok(complete.every(track => track.tags.tracktotal === '8'));
});
