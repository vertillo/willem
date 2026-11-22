import { groupSelection } from './editing.js';

const albums = [
  { artist: 'Nina Vale', album: 'Blue Hours', year: '2023', genre: 'Indie pop', titles: ['After the Rain', 'Slow Motion', 'Tidepool', 'Half Awake', 'Between Stations', 'Paper Satellites', 'Still Here', 'Blue Hours'] },
  { artist: 'Harbor Echo', album: 'Neon Routes', year: '2024', genre: 'Electronic', total: 10, titles: ['City Lights (Warehouse Edit)', 'Night Drive', 'Soft Signal', 'Parallel Lines', 'Last Train', 'Underpass', 'Passing Through', 'Dawn Sequence'] },
  { artist: 'Sora Aki', album: '夜の記憶', year: '2022', genre: 'Ambient', titles: ['遠い光', '雨のあと', '静かな街', '夜の記憶', '白い朝', '水面', '風の声', '帰り道'] },
  { artist: 'Various Artists', album: 'Late Night Radio', year: '2021', genre: 'Alternative', titles: ['Long Way Home', 'Silver Lining', 'Windows Open', 'Small Talk', 'Everything in Its Place', 'The Other Side', 'New Weather', 'Somewhere Familiar'] },
  { artist: '', album: '', year: '', genre: '', titles: ['', '', '', '', 'A Very Long Title for a Very Late Night (Unreleased Extended Warehouse Session)', 'Signal / Noise', 'Déjà Vu', 'First Light'] },
  { artist: 'The Small Hours', album: 'Sunday Sessions', year: '2020', genre: 'Acoustic', titles: ['A Familiar Place', 'Two Cups', 'Sunday Morning', 'Open Door', 'Quiet Company', 'Home Again', 'Take Your Time', 'Until Tomorrow'] }
];
export const audioFormats = ['MP3', 'FLAC', 'M4A', 'WAV'];
const demoFormats = ['FLAC', 'FLAC', 'M4A', 'MP3', 'FLAC', 'M4A', 'WAV', 'WAV'];
export const normalizeFormatFilter = format => audioFormats.includes(format) ? format : 'all';
const compilationArtists = ['Marin Wells', 'Kite Society', 'Owen Reed', 'Alma North', 'June Atlas', 'Pale Current', 'Lena Stone', 'Nico Gray'];

export function createDemoLibrary({ legacy = false } = {}) {
  return albums.flatMap((album, group) => album.titles.map((title, position) => {
    const index = group * 8 + position;
    const number = String(index + 1).padStart(2, '0');
    const format = demoFormats[index % demoFormats.length];
    const artist = !legacy && index === 35 ? 'The Small Hours' : group === 3 ? compilationArtists[position] : album.artist;
    const trackTitle = !legacy && index === 35 ? 'Sunday Morning' : title;
    const cover = !legacy && [0, 42].includes(index)
      ? { dataUrl: '/covers/' + (index === 0 ? 0 : 2) + '.svg', mime: 'image/svg+xml', width: 256, height: 256, bytes: 700 }
      : null;
    const location = index < 36 ? 'incoming' : 'destination';
    const filename = trackTitle ? artist ? artist + ' - ' + trackTitle.replaceAll('/', '–') : trackTitle.replaceAll('/', '–') : 'untitled_' + number;
    const path = location === 'destination' ? '/music/' + filename + '.' + format.toLowerCase()
      : (group === 4 ? '/incoming/' : '/incoming/' + album.artist + '/' + album.album + '/') + filename + '.' + format.toLowerCase();
    return {
      id: 'track-' + number, path, location, format, duration: 181 + (index * 17) % 156,
      status: location === 'destination' ? 'processed' : trackTitle && artist ? 'review' : 'missing',
      revision: 1, cover,
      ...(legacy ? {} : location === 'incoming' ? { arrivedAt: new Date(Date.UTC(2026, 0, index + 1)).toISOString() }
        : { finalizedAt: new Date(Date.UTC(2026, 2, index + 1)).toISOString() }),
      tags: { title: trackTitle, artist, album: album.album, albumartist: album.artist, year: album.year, date: '', sourceIds: {},
        genre: album.genre, track: String(position + 1), tracktotal: group === 4 ? '' : String(album.total ?? album.titles.length),
        disc: '1', disctotal: '1', composer: '', comment: index === 8 ? 'Unreleased bootleg edit' : '',
        compilation: group === 3 }
    };
  }));
}

export function resolveSelection(tracks, selection) {
  const validIds = new Set(tracks.map(track => track.id));
  return [...new Set(Array.isArray(selection?.ids) ? selection.ids : [])].filter(id => validIds.has(id));
}

function matches(track, { query = '', location = 'all', format = 'all', status = 'all' }) {
  const text = query.trim().normalize('NFKC').toLowerCase();
  return (location === 'all' || track.location === location) &&
    (format === 'all' || track.format === format) && (status === 'all' || track.status === status) &&
    (!text || [track.path, ...Object.values(track.tags)].join(' ').normalize('NFKC').toLowerCase().includes(text));
}
export const pageLocations = { inbox: 'incoming', library: 'destination' };
export const pageSorts = { inbox: ['arrival', 'review', 'title', 'artist', 'album', 'format', 'duration', 'status'], library: ['title', 'artist', 'album', 'year', 'genre', 'format', 'duration', 'finalized'] };
export const defaultSortDirection = key => key === 'arrival' || key === 'finalized' ? 'desc' : 'asc';
export const parentFolder = path => path.slice(0, path.lastIndexOf('/'));

export function reconcilePageSelections(pages, tracks) {
  const locations = new Map(tracks.map(track => [track.id, track.location]));
  for (const [page, location] of Object.entries(pageLocations))
    pages[page].selection.ids = pages[page].selection.ids.filter(id => locations.get(id) === location);
}

export function defaultFilters(page) {
  const common = { query: '', format: 'all', missingCover: false };
  return page === 'inbox'
    ? { ...common, status: 'all', folder: '', missingTags: false, provider: '', minScore: '', maxScore: '', moveIssues: false }
    : { ...common, album: '', year: '', genre: '', finalizedFrom: '', finalizedTo: '' };
}

function orderedTracks(tracks, { page, filters, sort, direction, reviewById = {}, selectedIds, ...legacy }) {
  if (!page) return tracks.filter(track => matches(track, legacy));
  const f = { ...defaultFilters(page), ...filters };
  const selected = selectedIds && new Set(selectedIds);
  const found = tracks.filter(track => {
    if (selected && !selected.has(track.id)) return false;
    const review = reviewById[track.id] || {};
    if (!matches(track, { query: f.query, location: pageLocations[page], format: f.format })) return false;
    if (f.missingCover && track.cover) return false;
    if (page === 'inbox') {
      return (f.status === 'all' || f.status === review.status) &&
        (!f.folder || parentFolder(track.path) === f.folder || parentFolder(track.path).startsWith(f.folder + '/')) &&
        (!f.missingTags || ['title', 'artist', 'album'].some(key => !String(track.tags[key] ?? '').trim())) &&
        (!f.provider || review.provider === f.provider) &&
        (f.minScore === '' || review.score >= Number(f.minScore)) &&
        (f.maxScore === '' || review.score <= Number(f.maxScore)) &&
        (!f.moveIssues || review.status === 'blocked');
    }
    const day = track.finalizedAt?.slice(0, 10);
    return ['album', 'year', 'genre'].every(key => !f[key] || String(track.tags[key] ?? '') === f[key]) &&
      (!f.finalizedFrom || day >= f.finalizedFrom) && (!f.finalizedTo || day <= f.finalizedTo);
  });
  const compareRecent = (a, b, field) => (b[field] || '').localeCompare(a[field] || '');
  const priority = { review: 0, blocked: 1, ready: 2 };
  const key = sort || pageSorts[page][0];
  const descending = (direction || defaultSortDirection(key)) === 'desc';
  const sortValue = track => {
    switch (key) {
      case 'arrival': return track.arrivedAt;
      case 'finalized': return track.finalizedAt;
      case 'duration': return track.duration || null;
      case 'format': return track.format;
      case 'status': return reviewById[track.id]?.status;
      case 'title': return track.tags.title || track.path.split('/').at(-1);
      default: return track.tags[key];
    }
  };
  return found.sort((a, b) => {
    let order = 0;
    if (key === 'review') order = (priority[reviewById[a.id]?.status] ?? 0) - (priority[reviewById[b.id]?.status] ?? 0) || compareRecent(a, b, 'arrivedAt');
    else {
      const left = sortValue(a), right = sortValue(b);
      order = Number(!left) - Number(!right);
      if (!order && left && right) order = String(left).localeCompare(String(right), undefined, { numeric: true, sensitivity: 'base' }) * (descending ? -1 : 1);
    }
    return order || a.id.localeCompare(b.id, undefined, { numeric: true });
  });
}

export function matchingIds(tracks, options = {}) {
  return orderedTracks(tracks, options).map(track => track.id);
}
export function queryRange(tracks, { offset = 0, limit = 12, ...options } = {}) {
  const found = orderedTracks(tracks, options);
  const start = Math.max(0, Number.isInteger(offset) ? offset : 0);
  const size = Math.max(1, Math.min(96, Number.isInteger(limit) ? limit : 12));
  return { items: found.slice(start, start + size), total: found.length,
    nextOffset: start + size < found.length ? start + size : null };
}

export function nearestTrackId(previous, current, anchor) {
  if (current.includes(anchor)) return anchor;
  const index = previous.indexOf(anchor);
  if (index < 0) return null;
  const visible = new Set(current);
  return previous.slice(index + 1).find(id => visible.has(id)) ??
    previous.slice(0, index).reverse().find(id => visible.has(id)) ?? null;
}

export function nextReviewId(selectedIds, currentId, reviewById, queue = selectedIds) {
  const selected = new Set(selectedIds);
  return queue.slice(queue.indexOf(currentId) + 1)
    .find(id => selected.has(id) && reviewById[id]?.status === 'review') ?? null;
}

export function captureView(page, id, name) {
  page.savedViews ??= [];
  page.savedViews.push({ id, name, filters: { ...page.filters }, sort: page.sort });
}

export function reviewGroup(tracks, track, kind) {
  const inbox = tracks.filter(item => item.location === 'incoming');
  if (kind === 'folder') return inbox.filter(item => parentFolder(item.path) === parentFolder(track.path));
  const group = groupSelection(inbox, 'album').find(item => item.trackIds.includes(track.id));
  return group ? inbox.filter(item => group.trackIds.includes(item.id)) : [];
}

export function duplicateCandidates(tracks, track) {
  const normalized = value => String(value ?? '').normalize('NFKC').trim().toLowerCase().replace(/\s+/g, ' ');
  const title = normalized(track.tags.title);
  const artist = normalized(track.tags.artist);
  if (!title || !artist) return [];
  return tracks.filter(item => item.id !== track.id &&
    normalized(item.tags.title) === title && normalized(item.tags.artist) === artist);
}
