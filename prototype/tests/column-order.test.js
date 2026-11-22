import assert from 'node:assert/strict';
import { test } from 'node:test';
import { defaultColumnOrder, loadColumnOrder, moveColumn, saveColumnOrder } from '../src/lib/column-order.js';

test('normalizes and scopes persisted column order', () => {
  let saved = '{invalid';
  const storage = { getItem: () => saved, setItem: (_, value) => saved = value };
  assert.deepEqual(loadColumnOrder('inbox', storage), defaultColumnOrder.inbox);
  saveColumnOrder('inbox', ['artist', 'artist', 'obsolete', 'title'], storage);
  assert.deepEqual(loadColumnOrder('inbox', storage), ['artist', ...defaultColumnOrder.inbox.filter(key => key !== 'artist')]);
  saveColumnOrder('library', ['finalized'], storage);
  assert.equal(loadColumnOrder('inbox', storage)[0], 'artist');
  assert.equal(loadColumnOrder('library', storage)[0], 'finalized');
  assert.deepEqual(loadColumnOrder('library', { getItem() { throw new Error('denied'); } }), defaultColumnOrder.library);
});

test('moves only within data column boundaries', () => {
  const original = ['title', 'artist'];
  assert.deepEqual(moveColumn(original, 'artist', -1), ['artist', 'title']);
  assert.equal(moveColumn(original, 'title', -1), original);
  assert.equal(moveColumn(original, 'artist', 1), original);
});
