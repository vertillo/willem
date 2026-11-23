import test from 'node:test';
import assert from 'node:assert/strict';
import { createAPI } from '../src/production/api.js';
import { effectiveTrack } from '../src/lib/editing.js';
import { createWorkspace, workspaceJob, syncResetPreferences, presentDraft, presentPreviewItem, workspaceRoute, workspaceURL } from '../src/production/workspace.js';

test('reads only the requested window and restores the scroll anchor', async () => {
  const calls = [];
  const workspace = createWorkspace({ tracks: async (_, offset, limit) => {
    calls.push([offset, limit]);
    return { items: [], total: 100000 };
  }});
  await workspace.readRange('inbox', { offset: 90000, limit: 20 });
  workspace.setPosition('inbox', { scrollTop: 5760000, anchorId: 'album-90000' });
  assert.deepEqual(calls, [[90000, 20]]);
  assert.equal(workspace.pages.inbox.list.anchorId, 'album-90000');
  assert.equal(workspace.pages.library.list.scrollTop, 0);
});

test('selects all via a server scope and reports tracks outside the filter', async () => {
  const workspace = createWorkspace({
    createScope: async selection => ({ id: 'scope', selected: selection.all ? 3000 : 0, outsideFilter: 0 }),
    editScope: async (_, { filter }) => ({ id: 'scope', selected: 3000, outsideFilter: filter.search ? 2000 : 0 }),
  });
  await workspace.selectAll('inbox');
  workspace.setFilter('inbox', 'query', 'Beach');
  await workspace.updateScopeFilter('inbox');
  assert.equal(workspace.pages.inbox.selection.selected, 3000);
  assert.equal(workspace.pages.inbox.selection.outsideFilter, 2000);
});

test('skips selected tracks not needing review and reaches the end of a queue', async () => {
  const tracks = [{ id: 'a', writable: true }, { id: 'b', writable: false }, { id: 'approved', writable: true, status: 'ready' }, { id: 'c', writable: true }];
  const workspace = createWorkspace({ scopeTracks: async (_, offset) => ({ items: tracks.slice(offset), total: tracks.length }) });
  assert.equal((await workspace.nextReview('selected', 0)).track.id, 'c');
  assert.equal(await workspace.nextReview('selected', 3), null);
});

test('restores a saved filter and order in a new workspace', () => {
  const workspace = createWorkspace({});
  const saved = { query: { view: 'library', sort: 'artist', search: 'Björk' } };
  workspace.restoreView(saved);
  assert.equal(workspace.pages.library.filters.query, 'Björk');
  assert.equal(workspace.pages.library.sort, 'artist');
});


test('a server draft can be opened in the shared editor and explicitly clear a tag', () => {
  const track = { id: 'a', tags: { title: 'Old', comment: 'Previous' } };
  const parsed = presentDraft({ trackId: 'a', set: { title: ['New'] }, clear: ['comment'] });
  assert.deepEqual(effectiveTrack(track, parsed).tags, { title: 'New', comment: '' });
  assert.deepEqual(effectiveTrack(track, presentDraft({ trackId: 'a', set: {}, clear: null })).tags, track.tags);
});

test('a searched candidate retains its source and the scoped artwork reference', async () => {
  const { presentCandidate } = await import('../src/production/workspace.js');
  const result = presentCandidate({
    distance: 0.2,
    candidate: { source: 'MusicBrainz', recordingId: 'recording', releaseId: 'release', hasArtwork: true, tags: { title: ['Catalog title'] } },
  }, 'job', 'track');
  assert.equal(result.score, 80);
  assert.equal(result.tags.title, 'Catalog title');
  assert.match(result.cover.dataUrl, /^\/api\/searches\/job\/artwork\?trackId=track&candidateId=/);
});

test('refreshes a selection after a partial move', async () => {
  const workspace = createWorkspace({
    scope: async id => ({ id, selected: 2, outsideFilter: 1, generation: 2 }),
  });
  Object.assign(workspace.pages.inbox.selection, { id: 'scope', selected: 3 });
  await workspace.refreshSelection('inbox');
  assert.equal(workspace.pages.inbox.selection.selected, 2);
  assert.equal(workspace.pages.inbox.selection.outsideFilter, 1);
});

test('opens the next preview awaiting approval across pages', async () => {
  const approved = { id: 'approved', errors: [] };
  const pending = { id: 'later', errors: [{ code: 'APPROVAL_REQUIRED' }] };
  const workspace = createWorkspace({
    nextApproval: async () => ({ trackId: pending.id, position: 30 }),
    preview: async (id, offset) => ({
      id, total: 31, needsApproval: 1,
      items: offset === 0 ? Array.from({ length: 30 }, (_, i) => i === 29 ? approved : { id: String(i), errors: [] }) : [pending],
    }),
  });
  const next = await workspace.nextApproval('preview', 0, 'approved');
  assert.equal(next.offset, 30);
  assert.equal(next.trackId, 'later');
});


test('restores the navigation section from each direct URL', () => {
  for (const path of ['/inbox', '/library', '/upload', '/settings', '/history']) {
    const { page, view } = workspaceRoute(path);
    assert.equal(workspaceURL(page, view), path);
    assert.equal(new URL(workspaceURL(page, view), 'https://willem.example/').origin, 'https://willem.example');
  }
  assert.deepEqual(workspaceRoute('/'), { page: 'inbox', view: 'list' });
  assert.deepEqual(workspaceRoute('/notifications', 'library'), { page: 'library', view: 'notifications' });
  assert.equal(workspaceURL('library', 'notifications'), '/notifications');
});

test('round-trips editor and saved review URLs', () => {
  for (const [path, route] of [
    ['/inbox/tracks/t1/edit', { page: 'inbox', view: 'list', track: 't1' }],
    ['/library/tracks/t1/edit', { page: 'library', view: 'list', track: 't1' }],
    ['/inbox/review-move/p1', { page: 'inbox', view: 'preview', previewId: 'p1' }],
    ['/library/review-changes/p2', { page: 'library', view: 'preview', previewId: 'p2' }],
  ]) {
    assert.deepEqual(workspaceRoute(path), route);
    assert.equal(workspaceURL(route.page, route.view, route), path);
  }
});

test('recognizes review routes that are missing an identifier', () => {
  assert.deepEqual(workspaceRoute('/inbox/review-move'), { page: 'inbox', view: 'preview' });
  assert.deepEqual(workspaceRoute('/library/review-changes/'), { page: 'library', view: 'preview' });
});

test('loads only the current track results when older responses arrive late', async () => {
  let finishOld;
  const workspace = createWorkspace({ candidates: (job, track) => track === 'old'
    ? new Promise(resolve => finishOld = resolve) : Promise.resolve({ items: [], sources: { Deezer: 'available' } }) });
  const old = workspace.matches('job', 'old');
  const current = workspace.matches('job', 'current');
  finishOld({ items: [], sources: {} });
  assert.equal(await old, null);
  assert.deepEqual((await current).candidatesById, { current: [] });
});

test('ignores an older selection count when the filter was changed', async () => {
  let finishRead;
  const workspace = createWorkspace({
    scope: id => new Promise(resolve => finishRead = () => resolve({ id, selected: 2, outsideFilter: 0, generation: 2 })),
    editScope: async id => ({ id, selected: 2, outsideFilter: 1, generation: 2 }),
  });
  Object.assign(workspace.pages.inbox.selection, { id: 'scope', selected: 2 });
  const stale = workspace.refreshSelection('inbox');
  await workspace.updateScopeFilter('inbox');
  finishRead();
  await stale;
  assert.equal(workspace.pages.inbox.selection.outsideFilter, 1);
});

test('rapid selections share the same server scope', async () => {
  const requests = [];
  const workspace = createWorkspace({
    createScope: async input => {
      requests.push(input.ids);
      return { id: 'scope', selected: 1, generation: 1 };
    },
    editScope: async (id, input) => {
      requests.push([id, ...input.include]);
      return { id, selected: 2, generation: 2 };
    },
  });
  await Promise.all([workspace.toggleSelection('inbox', 'a'), workspace.toggleSelection('inbox', 'b')]);
  assert.deepEqual(requests, [['a'], ['scope', 'b']]);
  assert.deepEqual(workspace.pages.inbox.selection.ids, ['a', 'b']);
});


test('presents the exact cover that will be written', () => {
  const before = { id: 'track', coverId: 'track', revision: 4 };
  const present = coverId => presentPreviewItem({ before, after: { ...before, coverId: coverId ?? before.coverId }, edit: { coverId } });
  assert.equal(present(undefined).before.cover.dataUrl, '/api/tracks/track/artwork?revision=4');
  assert.deepEqual(present(undefined).after.cover, present(undefined).before.cover);
  assert.equal(present('stored').after.cover.dataUrl, '/api/covers/stored');
  assert.equal(present('stored').coverChange, 'replaced');
  assert.equal(present('').after.cover, null);
  assert.equal(present('').coverChange, 'removed');
  assert.equal(presentPreviewItem({ before: {}, after: {}, edit: {} }).after.cover, null);
});

test('discards rows from a previous filter before the next read starts', async () => {
  let finish;
  const workspace = createWorkspace({ tracks: () => new Promise(resolve => { finish = resolve; }) });
  const old = workspace.readRange('inbox', { offset: 0, limit: 100 });
  workspace.setFilter('inbox', 'query', 'new');
  finish({ items: [{ id: 'old' }], total: 1 });
  assert.equal(await old, null);
  assert.equal(workspace.pages.inbox.total, 0);
});

test('resolves visible row membership again after a concurrent toggle', async () => {
  let finishFirst;
  let calls = 0;
  const workspace = createWorkspace({
    scopeMembership: () => ++calls === 1
      ? new Promise(resolve => { finishFirst = resolve; })
      : Promise.resolve(['new-row']),
    editScope: async () => ({ id: 'scope', selected: 20, generation: 2 }),
  });
  Object.assign(workspace.pages.inbox.selection, { id: 'scope', selected: 21, generation: 1, ids: ['old-row'] });
  const reading = workspace.refreshRangeSelection('inbox', ['new-row'], () => true);
  await Promise.resolve();
  await workspace.toggleSelection('inbox', 'old-row');
  finishFirst([]);
  assert.equal(await reading, true);
  assert.equal(calls, 2);
  assert.deepEqual(workspace.pages.inbox.selection.ids, ['new-row']);
});

test('ends the review queue without reopening the first row', async () => {
  const preview = { id: 'preview', needsApproval: 0, ready: 1 };
  const workspace = createWorkspace({
    nextApproval: async () => ({ trackId: '', position: 0 }),
    preview: async (id, offset) => {
      assert.equal(id, 'preview');
      assert.equal(offset, 30);
      return preview;
    },
  });
  assert.deepEqual(await workspace.nextApproval('preview', 30, 'approved'), { preview, offset: 30, trackId: null });
});

test('selects and deselects filtered results without replacing the existing scope', async () => {
  const requests = [];
  const workspace = createWorkspace({
    createScope: async () => { throw new Error('existing scope must be reused'); },
    editScope: async (id, edit) => {
      requests.push([id, edit.selectMatching, edit.filter.search]);
      return { id, selected: edit.selectMatching ? 4 : 2, outsideFilter: 2 };
    },
  });
  Object.assign(workspace.pages.inbox.selection, { id: 'scope', selected: 2, outsideFilter: 2 });
  workspace.setFilter('inbox', 'query', 'Björk');
  await workspace.selectAll('inbox', true);
  assert.equal(workspace.pages.inbox.selection.selected, 4);
  await workspace.selectAll('inbox', false);
  assert.equal(workspace.pages.inbox.selection.selected, 2);
  assert.deepEqual(requests, [['scope', true, 'Björk'], ['scope', false, 'Björk']]);
});

test('ignores stale selection counts when selecting all results', async () => {
  let finish;
  let started;
  const pending = new Promise(resolve => started = resolve);
  const workspace = createWorkspace({
    createScope: ({ query }) => new Promise(resolve => {
      assert.equal(query.search, 'old');
      finish = () => resolve({ id: 'scope', selected: 3, outsideFilter: 0 });
      started();
    }),
    editScope: async (id, { filter }) => {
      assert.equal(filter.search, 'new');
      return { id, selected: 3, outsideFilter: 2 };
    },
  });
  workspace.setFilter('inbox', 'query', 'old');
  const selecting = workspace.selectAll('inbox');
  await pending;
  workspace.setFilter('inbox', 'query', 'new');
  const updating = workspace.updateScopeFilter('inbox');
  finish();
  await Promise.all([selecting, updating]);
  assert.equal(workspace.pages.inbox.selection.outsideFilter, 2);
});

test('requests notification pages and acknowledges only the observed sequence', async t => {
  const calls = [];
  t.mock.method(globalThis, 'fetch', async (...args) => {
    calls.push(args);
    return Response.json({ unread: 1 });
  });
  const api = createAPI(() => 'csrf');
  await api.notifications(43, 30);
  assert.deepEqual(await api.readNotifications(47), { unread: 1 });
  assert.equal(calls[0][0], '/api/notifications?before=43&limit=30');
  assert.equal(calls[1][0], '/api/notifications/read');
  assert.equal(calls[1][1].method, 'POST');
  assert.equal(calls[1][1].headers['X-CSRF-Token'], 'csrf');
  assert.deepEqual(JSON.parse(calls[1][1].body), { through: 47 });
});

test('Selected only reads the scope across pages without changing group membership filters', async () => {
  const reads = [], edits = [];
  const workspace = createWorkspace({
    tracks: async (query, offset) => { reads.push([query, offset]); return { items: [], total: 0 }; },
    editScope: async (id, change) => {
      edits.push(change);
      return { id, selected: 1, outsideFilter: 1 };
    },
  });
  workspace.restoreView({ query: { view: 'inbox', search: 'Beach', status: 'review', format: 'FLAC' } });
  Object.assign(workspace.pages.inbox.selection, { id: 'scope', selected: 101, outsideFilter: 1 });
  workspace.setSelectedOnly('inbox', true);
  await workspace.readRange('inbox', { offset: 100, limit: 20 });
  assert.equal(reads[0][0].selectedScope, 'scope');
  assert.equal(reads[0][0].search, 'Beach');
  assert.equal(reads[0][0].status, 'review');
  assert.equal(reads[0][0].format, 'all');
  assert.equal(reads[0][1], 100);
  await workspace.selectAll('inbox', false);
  assert.equal(edits[0].selectMatching, false);
  assert.equal(edits[0].filter.selectedScope, undefined);
  assert.equal(edits[0].filter.search, 'Beach');
  assert.equal(workspace.pages.inbox.selection.selected, 1);
  workspace.setSelectedOnly('inbox', false);
  await workspace.readRange('inbox', { offset: 0, limit: 20 });
  assert.equal(reads[1][0].selectedScope, undefined);
});

test('a selected proposal presents a recording version only when available', () => {
  const base = { trackId: 'a', candidateId: 'picked', candidateTags: { album: ['Album'] } };
  assert.equal(presentDraft(base).candidate.version, undefined);
  const versioned = { ...base, candidateTags: { ...base.candidateTags, disambiguation: ['Live at the BBC'] } };
  assert.equal(presentDraft(versioned).candidate.version, 'Live at the BBC');
});

test('reset invalidates preferences and stale scopes independently in each tab', () => {
  const storage = entries => {
    const values = new Map(entries);
    return { getItem: key => values.get(key) ?? null, setItem: (key, value) => values.set(key, value), removeItem: key => values.delete(key) };
  };
  const preferences = storage([['willem-theme', 'dark'], ['willem.table-order', 'custom'], ['other-app', 'keep']]);
  const first = storage([['willem.collection-scopes', 'old-scope']]);
  const second = storage([['willem.collection-scopes', 'other-tab-scope']]);
  assert.equal(syncResetPreferences(0, preferences, first), false);
  assert.equal(preferences.getItem('willem-theme'), 'dark');
  assert.equal(syncResetPreferences(1, preferences, first), true);
  assert.equal(preferences.getItem('willem.table-order'), null);
  assert.equal(first.getItem('willem.collection-scopes'), null);
  assert.equal(syncResetPreferences(1, preferences, second), true);
  assert.equal(second.getItem('willem.collection-scopes'), null);
  assert.equal(preferences.getItem('other-app'), 'keep');
  assert.equal(syncResetPreferences(1, preferences, second), false);
});

test('reset API uses an explicit confirmation, generation and current CSRF token', async t => {
  const calls = [];
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    calls.push([path, options]);
    return new Response(JSON.stringify({ generation: 1, phase: 'cleaning' }), { status: 200 });
  });
  const api = createAPI(() => 'fresh-token');
  await api.resetWorkspace('RESET', 0);
  await api.resetState();
  assert.equal(calls[0][0], '/api/reset');
  assert.equal(calls[0][1].method, 'POST');
  assert.equal(calls[0][1].headers['X-CSRF-Token'], 'fresh-token');
  assert.deepEqual(JSON.parse(calls[0][1].body), { confirmation: 'RESET', generation: 0 });
  assert.equal(calls[1][0], '/api/reset');
  assert.equal(calls[1][1].method, 'GET');
});

test('tracks a queued full startup scan before a preceding scoped scan', () => {
  const scoped = { id: 'scoped', kind: 'scan', scanRoot: 'inbox', status: 'running' };
  const full = { id: 'full', kind: 'scan', status: 'queued' };
  const write = { id: 'write', kind: 'changes', status: 'paused' };
  assert.equal(workspaceJob([scoped, write, full]), full);
  assert.equal(workspaceJob([scoped, write]), scoped);
  assert.equal(workspaceJob([write]), write);
  assert.equal(workspaceJob([{kind: 'search'}]), null);
});
