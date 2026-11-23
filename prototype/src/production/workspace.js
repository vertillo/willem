import { defaultFilters, defaultSortDirection } from '../lib/library.js';
import { createDraft } from '../lib/editing.js';


const resetKey = 'willem.reset-generation';

function syncResetStorage(generation, storage, keys) {
  const previous = storage.getItem(resetKey);
  const changed = Number(previous ?? 0) !== generation;
  if (changed) for (const key of keys) storage.removeItem(key);
  storage.setItem(resetKey, String(generation));
  return changed;
}

export function syncResetPreferences(generation, local, tab) {
  let changed = false;
  try {
    changed = syncResetStorage(generation, local ?? globalThis.localStorage,
      ['willem-theme', 'willem.table-widths', 'willem.table-order']);
  } catch {}
  try {
    return syncResetStorage(generation, tab ?? globalThis.sessionStorage, ['willem.collection-scopes']) || changed;
  } catch { return changed; }
}

const reviewPaths = { inbox: 'review-move', library: 'review-changes' };

export function workspaceRoute(path, collection = 'inbox') {
  if (path === '/settings' || path === '/history' || path === '/upload' || path === '/notifications') return { page: collection, view: path.slice(1) };
  const parts = path.split('/');
  const [, root, section, id, action] = parts;
  const page = root === 'library' ? 'library' : 'inbox';
  if (root === page && id && !path.endsWith('/')) {
    try {
      if (section === 'tracks' && action === 'edit' && parts.length === 5) return { page, view: 'list', track: decodeURIComponent(id) };
      if (section === reviewPaths[page] && parts.length === 4) return { page, view: 'preview', previewId: decodeURIComponent(id) };
    } catch {
      // A malformed identifier must not be sent to the API.
    }
  }
  if (root === page && section === reviewPaths[page] && !id) return { page, view: 'preview' };
  return { page, view: 'list' };
}

export function workspaceURL(page, view, { track, previewId } = {}) {
  if (view === 'settings' || view === 'history' || view === 'upload' || view === 'notifications') return '/' + view;
  if (previewId) return `/${page}/${reviewPaths[page]}/${encodeURIComponent(previewId)}`;
  if (track) return `/${page}/tracks/${encodeURIComponent(track)}/edit`;
  return '/' + page;
}

export function workspaceJob(items) {
  return items.find(job => job.kind === 'scan' && !job.scanRoot) ??
    items.find(job => job.kind === 'scan') ?? items.find(job => job.kind === 'changes') ?? null;
}

export function createPages(scopeIds = {}) {
  return Object.fromEntries(['inbox', 'library'].map(view => [view, {
    filters: defaultFilters(view),
    sort: view === 'inbox' ? 'arrival' : 'title',
    direction: view === 'inbox' ? 'desc' : 'asc',
    list: { scrollTop: 0, loadedCount: 12, anchorId: null, anchorOffset: 0 },
    selection: { id: typeof scopeIds?.[view] === 'string' ? scopeIds[view] : '', selected: 0, outsideFilter: 0, ids: [] },
    selectedOnly: false,
    total: 0,
  }]));
}

export function createWorkspace(api, pages = createPages()) {
  function query(view) {
    const { filters, sort, direction } = pages[view];
    const { query: search, minScore, maxScore, ...criteria } = filters;
    return {
      ...criteria, view, sort, direction, search,
      ...(minScore !== undefined && minScore !== '' ? { minScore: Number(minScore) } : {}),
      ...(maxScore !== undefined && maxScore !== '' ? { maxScore: Number(maxScore) } : {}),
    };
  }

  function setPosition(view, change) {
    Object.assign(pages[view].list, change);
  }

  let matchSequence = 0;
  const filterSequence = { inbox: 0, library: 0 };
  const readSequence = { inbox: 0, library: 0 };
  const selectionPending = { inbox: Promise.resolve(), library: Promise.resolve() };

  function changeSelection(view, change) {
    const selection = pages[view].selection;
    const next = selectionPending[view].then(() => {
      if (pages[view].selection === selection) return change(selection);
    });
    selectionPending[view] = next.catch(() => {});
    return next;
  }

  return {
    pages,
    query,
    setPosition,
    async readRange(view, { offset, limit }) {
      const token = ++readSequence[view];
      const page = pages[view];
      const filters = query(view);
      if (page.selectedOnly) {
        await selectionPending[view];
        if (token !== readSequence[view]) return null;
        if (!page.selection.id) {
          page.total = 0;
          return { items: [], total: 0 };
        }
        filters.selectedScope = page.selection.id;
      }
      const response = await api.tracks(filters, offset, limit);
      if (token !== readSequence[view]) return null;
      pages[view].total = response.total;
      return response;
    },
    async refreshRangeSelection(view, ids, accepts) {
      while (accepts()) {
        await selectionPending[view];
        if (!accepts()) return false;
        const selection = pages[view].selection;
        const { id, generation } = selection;
        if (!id || !ids.length) return true;
        const matches = await api.scopeMembership(id, ids);
        await selectionPending[view];
        if (!accepts()) return false;
        if (selection === pages[view].selection && id === selection.id && generation === selection.generation) {
          selection.ids = matches;
          return true;
        }
      }
      return false;
    },
    setFilter(view, field, value) {
      readSequence[view]++;
      filterSequence[view]++;
      if (field === 'reset') pages[view].filters = defaultFilters(view);
      else if (field === 'sort') {
        const page = pages[view];
        page.direction = page.sort === value ? (page.direction === 'asc' ? 'desc' : 'asc') : defaultSortDirection(value);
        page.sort = value;
      }
      else pages[view].filters[field] = value;
      setPosition(view, { scrollTop: 0, loadedCount: 12, anchorId: null, anchorOffset: 0 });
    },
    setSelectedOnly(view, enabled) {
      readSequence[view]++;
      pages[view].selectedOnly = enabled;
      setPosition(view, { scrollTop: 0, loadedCount: 12, anchorId: null, anchorOffset: 0 });
    },
    selectionReady: view => selectionPending[view],
    selectAll(view, selectMatching = true) {
      const filter = query(view);
      const token = filterSequence[view];
      return changeSelection(view, async selection => {
        if (!selection.id && !selectMatching) return;
        const result = selection.id
          ? await api.editScope(selection.id, { filter, selectMatching })
          : await api.createScope({ query: filter, all: true });
        selection.id = result.id;
        if (token === filterSequence[view]) Object.assign(selection, result);
        selection.ids = [];
      });
    },
    toggleSelection(view, id) {
      return changeSelection(view, async selection => {
        if (!selection.id) {
          const scope = await api.createScope({ query: query(view), ids: [id] });
          Object.assign(selection, scope, { ids: scope.selected ? [id] : [] });
          return;
        }
        const selected = selection.ids.includes(id);
        const result = await api.editScope(selection.id, selected ? { exclude: [id] } : { include: [id] });
        if (result.selected !== selection.selected) {
          selection.ids = selected ? selection.ids.filter(track => track !== id) : [...selection.ids, id];
        }
        Object.assign(selection, result);
      });
    },
    async matches(jobId, trackId) {
      const token = ++matchSequence;
      const { items, sources, total } = await api.candidates(jobId, trackId);
      for (let offset = 100; offset < total && token === matchSequence; offset += 100) {
        const page = await api.candidates(jobId, trackId, offset);
        items.push(...page.items);
      }
      return token === matchSequence ? { candidatesById: { [trackId]: items.map(item => presentCandidate(item, jobId, trackId)) }, sources } : null;
    },
    async refreshSelection(view) {
      const current = pages[view].selection;
      const id = current.id;
      if (!id) return;
      const filter = filterSequence[view];
      const result = await api.scope(id);
      if (pages[view].selection.id === id && filter === filterSequence[view] && result.generation >= (current.generation ?? 0)) Object.assign(current, result);
    },
    async nextApproval(id, offset, approvedId) {
      const { trackId, position } = await api.nextApproval(id, approvedId);
      const target = trackId ? Math.floor(position / 30) * 30 : offset;
      return { preview: await api.preview(id, target), offset: target, trackId: trackId || null };
    },
    updateScopeFilter(view) {
      const token = ++filterSequence[view];
      const filter = query(view);
      return changeSelection(view, async current => {
        if (!current.id || token !== filterSequence[view]) return;
        try {
          const result = await api.editScope(current.id, { filter });
          if (current.id === result.id && token === filterSequence[view]) Object.assign(current, result);
        } finally {
          if (token === filterSequence[view]) filterSequence[view]++;
        }
      });
    },
    restoreView(saved) {
      const { view, sort, direction, search, format, selectedScope, ...filters } = saved.query;
      readSequence[view]++;
      pages[view].filters = { ...defaultFilters(view), ...filters, query: search || '',
        ...('minScore' in filters ? { minScore: filters.minScore ?? '' } : {}),
        ...('maxScore' in filters ? { maxScore: filters.maxScore ?? '' } : {}),
      };
      if (sort) {
        pages[view].sort = sort;
        pages[view].direction = direction || defaultSortDirection(sort);
      }
      setPosition(view, { scrollTop: 0, loadedCount: 12, anchorId: null, anchorOffset: 0 });
    },
    async nextReview(scope, index) {
      let offset = index + 1;
      for (;;) {
        const { items, total } = await api.scopeTracks(scope, offset, 100);
        const index = items.findIndex(track => track.status === 'review' || (track.status === undefined && track.writable && !track.probeError));
        if (index !== -1) return { track: items[index], index: offset + index };
        offset += items.length;
        if (!items.length || offset >= total) return null;
      }
    },
  };
}

export function presentTrack(track, options) {
  return {
    ...track,
    path: track.relativePath,
    cover: track.coverId ? { dataUrl: options?.embedded !== false
      ? `/api/tracks/${encodeURIComponent(track.id)}/artwork?revision=${track.revision ?? 0}`
      : `/api/covers/${encodeURIComponent(track.coverId)}` } : null,
    location: track.root === 'inbox' ? 'incoming' : 'destination',
    duration: track.durationMs > 0 ? Math.max(1, Math.round(track.durationMs / 1000)) : 0,
    tags: Object.fromEntries(Object.entries(track.tags || {}).map(([key, values]) => [
      key, key === 'compilation' ? values?.[0] === 'true' : (values || []).join('; '),
    ])),
  };
}

export function presentPreviewItem(item) {
  const coverId = item.edit.coverId;
  const before = presentTrack(item.before);
  const after = presentTrack({ ...item.after, coverId: coverId ?? item.before.coverId }, { embedded: coverId == null });
  return {
    ...item, before, after,
    coverChange: coverId == null ? 'unchanged' : coverId ? 'replaced' : 'removed',
  };
}

export function presentDraft(draft) {
  const coverId = draft.coverId ?? draft.catalogCover?.id;
  return {
    catalogCover: draft.catalogCover,
    manualCover: draft.coverId != null || !!draft.keepOriginalCover,
    ...createDraft({ id: draft.trackId }),
    replaceManagedTags: true,
    overrides: Object.fromEntries(Object.entries(draft.set || {}).map(([field, value]) => [
      field, field === 'compilation' ? value[0] === 'true' : value.join('; '),
    ])),
    cleared: draft.clear || [],
    ...(coverId == null ? {} : { cover: coverId ? { dataUrl: `/api/covers/${encodeURIComponent(coverId)}` } : null }),
    approvedRevision: draft.approvedRevision,
    candidate: draft.candidateId ? {
      id: draft.candidateId,
      provider: draft.provider,
      version: draft.candidateTags?.disambiguation?.[0],
      score: Math.round(draft.score || 0),
      duration: Math.round((draft.candidateDurationMs || 0) / 1000),
      tags: presentTrack({ tags: draft.candidateTags }).tags,
    } : null,
  };
}

export function presentCandidate(row, jobId, trackId) {
  const item = row.candidate;
  const id = [item.source, item.recordingId || '', item.releaseId || ''].join('/') + (item.releaseTrackId ? '/' + item.releaseTrackId : '');
  const query = new URLSearchParams({ trackId, candidateId: id });
  const sourceUrl = /^https:\/\//i.test(item.sourceUrl || '') ? item.sourceUrl : undefined;
  const artworkUrl = `/api/searches/${encodeURIComponent(jobId)}/artwork?${query}`;
  return {
    id, provider: item.source, sourceUrl, jobId,
    score: Math.round(100 * (1 - row.distance)),
    position: item.trackPosition || item.releasePosition, disc: item.discPosition,
    duration: Math.round((item.durationMs || 0) / 1000),
    tags: presentTrack({ tags: item.tags }).tags,
    cover: item.hasArtwork ? { dataUrl: artworkUrl, thumbnailUrl: item.source === 'MusicBrainz' ? artworkUrl + '&size=thumbnail' : artworkUrl } : null,
    version: item.tags?.disambiguation?.[0] || item.tags?.album?.[0] || 'Recording',
  };
}
