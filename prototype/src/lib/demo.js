import { createDemoLibrary } from './library.js';

export const providers = ['MusicBrainz', 'Spotify', 'Deezer', 'Discogs'];
export function createDemoState(theme = 'light') {
  return {
    authenticated: false, theme, tracks: createDemoLibrary(),
    filters: { query: '', location: 'all', format: 'all', status: 'all' }, selection: { ids: [] },
    list: { scrollTop: 0, loadedCount: 12 }, drafts: {},
    editor: { ids: [], activeId: null, mode: 'single' }, view: 'library',
    settings: { pattern: '{artist} - {title}', providers: [...providers] },
    pendingSearch: null, pendingBatch: null, history: [], scenario: 'normal'
  };
}

const templates = createDemoLibrary();
export function readScaleRange({ offset = 0, limit = 12, count = 100000 }) {
  const start = Math.min(count, Math.max(0, Math.floor(offset)));
  const size = Math.min(96, Math.max(1, Math.floor(limit)));
  const items = Array.from({ length: Math.min(size, count - start) }, (_, i) => {
    const n = start + i;
    const track = structuredClone(templates[n % templates.length]);
    track.id = 'scale-' + n;
    track.tags.title = (track.tags.title || 'Untitled') + ' · ' + (n + 1);
    track.path = '/synthetic/' + n + '.' + track.format.toLowerCase();
    return track;
  });
  return { items, total: count, nextOffset: start + size < count ? start + size : null };
}
