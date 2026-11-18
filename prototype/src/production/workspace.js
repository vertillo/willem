import { defaultFilters } from '../lib/library.js';
import { createDraft } from '../lib/editing.js';

export function createPages() {
  return Object.fromEntries(['inbox', 'library'].map(view => [view, {
    filters: defaultFilters(view),
    sort: view === 'inbox' ? 'arrival' : 'title',
    list: { scrollTop: 0, loadedCount: 12, anchorId: null, anchorOffset: 0 },
    selection: { id: '', selected: 0, outsideFilter: 0, ids: [] },
    total: 0,
  }]));
}

export function createWorkspace(api, pages = createPages()) {
  function query(view) {
    const { filters, sort } = pages[view];
    const { query: search, minScore, maxScore, ...criteria } = filters;
    return {
      ...criteria, view, sort, search,
      ...(minScore !== undefined && minScore !== '' ? { minScore: Number(minScore) } : {}),
      ...(maxScore !== undefined && maxScore !== '' ? { maxScore: Number(maxScore) } : {}),
    };
  }

  function setPosition(view, change) {
    Object.assign(pages[view].list, change);
  }

  const readSequence = { inbox: 0, library: 0 };

  return {
    pages,
    query,
    setPosition,
    async readRange(view, { offset, limit }) {
      const token = ++readSequence[view];
      const response = await api.tracks(query(view), offset, limit);
      if (token === readSequence[view]) pages[view].total = response.total;
      return response;
    },
    setFilter(view, field, value) {
      if (field === 'reset') pages[view].filters = defaultFilters(view);
      else if (field === 'sort') pages[view].sort = value;
      else pages[view].filters[field] = value;
      setPosition(view, { scrollTop: 0, loadedCount: 12, anchorId: null, anchorOffset: 0 });
    },
    async selectAll(view) {
      const result = await api.createScope({ query: query(view), all: true });
      Object.assign(pages[view].selection, result, { ids: [] });
    },
    async updateScopeFilter(view) {
      const current = pages[view].selection;
      if (current.id) {
        const result = await api.editScope(current.id, { filter: query(view) });
        if (current.id === result.id) Object.assign(current, result);
      }
    },
    restoreView(saved) {
      const { view, sort, search, ...filters } = saved.query;
      pages[view].filters = { ...defaultFilters(view), ...filters, query: search || '',
        ...('minScore' in filters ? { minScore: filters.minScore ?? '' } : {}),
        ...('maxScore' in filters ? { maxScore: filters.maxScore ?? '' } : {}),
      };
      if (sort) pages[view].sort = sort;
      setPosition(view, { scrollTop: 0, loadedCount: 12, anchorId: null, anchorOffset: 0 });
    },
    async nextReview(scope, index) {
      let offset = index + 1;
      for (;;) {
        const { items, total } = await api.scopeTracks(scope, offset, 100);
        const index = items.findIndex(track => track.writable && track.status !== 'ready' && !track.probeError);
        if (index !== -1) return { track: items[index], index: offset + index };
        offset += items.length;
        if (!items.length || offset >= total) return null;
      }
    },
  };
}

export function presentTrack(track) {
  return {
    ...track,
    path: track.relativePath,
    cover: track.coverId ? { dataUrl: `/api/covers/${encodeURIComponent(track.coverId)}`, width: 1, height: 1 } : null,
    location: track.root === 'inbox' ? 'incoming' : 'destination',
    duration: Math.round((track.durationMs || 0) / 1000),
    tags: Object.fromEntries(Object.entries(track.tags || {}).map(([key, values]) => [
      key, key === 'compilation' ? values?.[0] === 'true' : (values || []).join('; '),
    ])),
  };
}

export function presentDraft(draft) {
  return {
    ...createDraft({ id: draft.trackId }),
    overrides: Object.fromEntries(Object.entries(draft.set || {}).map(([field, value]) => [
      field, field === 'compilation' ? value[0] === 'true' : value.join('; '),
    ])),
    cleared: draft.clear || [],
    ...(draft.coverId == null ? {} : { cover: draft.coverId ? { dataUrl: `/api/covers/${encodeURIComponent(draft.coverId)}`, width: 1, height: 1 } : null }),
    approvedRevision: draft.approvedRevision,
    candidate: draft.candidateId ? {
      id: draft.candidateId,
      provider: draft.provider,
      score: Math.round(draft.score || 0),
      duration: Math.round((draft.candidateDurationMs || 0) / 1000),
      tags: presentTrack({ tags: draft.candidateTags }).tags,
    } : null,
  };
}

export function presentCandidate(row, jobId, trackId) {
  const item = row.candidate;
  const id = [item.source, item.recordingId || '', item.releaseId || ''].join('/');
  const query = new URLSearchParams({ trackId, candidateId: id });
  const sourceUrl = /^https:\/\//i.test(item.sourceUrl || '') ? item.sourceUrl : undefined;
  return {
    id, provider: item.source, sourceUrl, jobId,
    score: Math.round(100 * (1 - row.distance)),
    duration: Math.round((item.durationMs || 0) / 1000),
    tags: presentTrack({ tags: item.tags }).tags,
    cover: item.hasArtwork ? { dataUrl: `/api/searches/${encodeURIComponent(jobId)}/artwork?${query}`, width: 1, height: 1 } : null,
    version: item.tags?.disambiguation?.[0] || item.tags?.album?.[0] || 'Recording',
  };
}
