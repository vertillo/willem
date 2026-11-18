import test from 'node:test';
import assert from 'node:assert/strict';
import * as library from '../src/lib/library.js';
import { createDemoState } from '../src/lib/demo.js';
import { saveDemo, loadDemo } from '../src/lib/persistence.js';

test('next review follows the current order and skips ready files', () => {
  const reviews = { a: { status: 'review' }, b: { status: 'ready' }, c: { status: 'review' } };
  assert.equal(library.nextReviewId(['a','b','c'], 'a', reviews), 'c');
  assert.equal(library.nextReviewId(['a','b','c'], 'c', reviews), null);
});

test('saved view owns its filters and restores them independently of selection', () => {
  const state = createDemoState();
  const page = state.pages.inbox;
  page.selection.ids = ['track-01'];
  page.filters.query = 'Nina';
  page.sort = 'review';
  library.captureView(page, 'v1', 'Nina first');
  page.filters.query = 'Changed';
  const data = new Map();
  const storage = { setItem: (key, value) => data.set(key,value), getItem: key => data.get(key) ?? null };
  assert.equal(saveDemo(storage,state).ok,true);
  const saved = loadDemo(storage).pages.inbox;
  assert.equal(saved.savedViews[0].name,'Nina first');
  assert.equal(saved.savedViews[0].filters.query,'Nina');
  assert.equal(saved.savedViews[0].sort,'review');
  assert.deepEqual(saved.selection.ids,['track-01']);
});

test('source grouping uses the full directory and duplicates cross the finalization boundary', () => {
  const track = { id:'a', path:'/incoming/A/Shared/a.flac', location:'incoming', tags:{title:'Café  Nocturne', artist:'Nina Vale', album:'Blue'} };
  const group = { ...track, id:'b', path:'/incoming/A/Shared/b.flac', tags:{title:'Other', artist:'Nina Vale', album:'Blue'} };
  const other = { ...group, id:'c', path:'/incoming/B/Shared/c.flac', tags:{...group.tags, album:'Green'} };
  const match = { ...track, id:'d', location:'destination', path:'/music/d.flac', tags:{title:'cafe\u0301 nocturne',artist:' NINA VALE '} };
  const missing = { ...match, id:'e', tags:{ title:'', artist:'Nina Vale' } };
  const tracks = [track, group, other, match, missing];
  assert.deepEqual(library.reviewGroup(tracks, track, 'folder').map(t=>t.id), ['a','b']);
  assert.deepEqual(library.reviewGroup(tracks, track, 'album').map(t=>t.id), ['a','b']);
  assert.deepEqual(library.duplicateCandidates(tracks,track).map(t=>t.id), ['d']);
  assert.deepEqual(library.duplicateCandidates(tracks,missing), []);
});

test('save and next continues past a track that just left the active review filter', () => {
  const reviews = { a: { status: 'review' }, b: { status: 'blocked' }, c: { status: 'review' } };
  assert.equal(library.nextReviewId(['a','c'], 'b', reviews, ['a','b','c']), 'c');
  assert.equal(library.nextReviewId(['a'], 'b', reviews, ['a','b']), null);
});

test('save and next keeps the original queue order and skips deselected and newly selected tracks', () => {
  const reviews = Object.fromEntries(['a', 'b', 'c', 'outside', 'new'].map(id => [id, { status: 'review' }]));
  const queue = ['a', 'b', 'c', 'outside'];
  assert.equal(library.nextReviewId(['new', 'outside', 'c', 'a'], 'b', reviews, queue), 'c');
  assert.equal(library.nextReviewId(['new', 'outside', 'c', 'a'], 'c', reviews, queue), 'outside');
  assert.equal(library.nextReviewId(['new', 'outside', 'c', 'a'], 'outside', reviews, queue), null);
  assert.equal(library.nextReviewId(['c', 'a'], 'opened-alone', reviews, queue), 'a');
});
