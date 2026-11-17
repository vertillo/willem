const albums = [
  { artist: 'Nina Vale', album: 'Blue Hours', year: '2023', genre: 'Indie pop', titles: ['After the Rain', 'Slow Motion', 'Tidepool', 'Half Awake', 'Between Stations', 'Paper Satellites', 'Still Here', 'Blue Hours'] },
  { artist: 'Harbor Echo', album: 'Neon Routes', year: '2024', genre: 'Electronic', total: 10, titles: ['City Lights (Warehouse Edit)', 'Night Drive', 'Soft Signal', 'Parallel Lines', 'Last Train', 'Underpass', 'Passing Through', 'Dawn Sequence'] },
  { artist: 'Sora Aki', album: '夜の記憶', year: '2022', genre: 'Ambient', titles: ['遠い光', '雨のあと', '静かな街', '夜の記憶', '白い朝', '水面', '風の声', '帰り道'] },
  { artist: 'Various Artists', album: 'Late Night Radio', year: '2021', genre: 'Alternative', titles: ['Long Way Home', 'Silver Lining', 'Windows Open', 'Small Talk', 'Everything in Its Place', 'The Other Side', 'New Weather', 'Somewhere Familiar'] },
  { artist: '', album: '', year: '', genre: '', titles: ['', '', '', '', 'A Very Long Title for a Very Late Night (Unreleased Extended Warehouse Session)', 'Signal / Noise', 'Déjà Vu', 'First Light'] },
  { artist: 'The Small Hours', album: 'Sunday Sessions', year: '2020', genre: 'Acoustic', titles: ['A Familiar Place', 'Two Cups', 'Sunday Morning', 'Open Door', 'Quiet Company', 'Home Again', 'Take Your Time', 'Until Tomorrow'] }
];
const formats = ['FLAC', 'FLAC', 'M4A', 'MP3', 'OGG', 'OPUS', 'WAV', 'AIFF'];
const compilationArtists = ['Marin Wells', 'Kite Society', 'Owen Reed', 'Alma North', 'June Atlas', 'Pale Current', 'Lena Stone', 'Nico Gray'];

export function createDemoLibrary() {
  return albums.flatMap((album, group) => album.titles.map((title, position) => {
    const index = group * 8 + position;
    const number = String(index + 1).padStart(2, '0');
    const format = formats[index % formats.length];
    const artist = group === 3 ? compilationArtists[position] : album.artist;
    const location = index < 36 ? 'incoming' : 'destination';
    const filename = title ? artist ? artist + ' - ' + title.replaceAll('/', '–') : title.replaceAll('/', '–') : 'untitled_' + number;
    const path = location === 'destination' ? '/music/' + filename + '.' + format.toLowerCase()
      : (group === 4 ? '/incoming/' : '/incoming/' + album.artist + '/' + album.album + '/') + filename + '.' + format.toLowerCase();
    return {
      id: 'track-' + number, path, location, format, duration: 181 + (index * 17) % 156,
      status: location === 'destination' ? 'processed' : title && artist ? 'review' : 'missing',
      revision: 1, cover: null,
      tags: { title, artist, album: album.album, albumartist: album.artist, year: album.year, date: '', sourceIds: {},
        genre: album.genre, track: String(position + 1), tracktotal: group === 4 ? '' : String(album.total ?? album.titles.length),
        disc: '1', disctotal: '1', composer: '', comment: index === 8 ? 'Unreleased bootleg edit' : '',
        compilation: group === 3 }
    };
  }));
}

export function queryPage(tracks, { query = '', location = 'all', format = 'all', status = 'all', page = 1, pageSize = 12 } = {}) {
  const text = query.trim().normalize('NFKC').toLowerCase();
  const matches = tracks.filter(track =>
    (location === 'all' || track.location === location) &&
    (format === 'all' || track.format === format) &&
    (status === 'all' || track.status === status) &&
    (!text || [track.path, ...Object.values(track.tags)].join(' ').normalize('NFKC').toLowerCase().includes(text))
  );
  const size = Number.isInteger(pageSize) && pageSize > 0 ? Math.min(pageSize, 100) : 12;
  const lastPage = Math.max(1, Math.ceil(matches.length / size));
  const current = Math.min(lastPage, Math.max(1, Number.isInteger(page) ? page : 1));
  return { items: matches.slice((current - 1) * size, current * size), total: matches.length };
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
export function matchingIds(tracks, filters = {}) {
  return tracks.filter(track => matches(track, filters)).map(track => track.id);
}
export function queryRange(tracks, { offset = 0, limit = 12, ...filters } = {}) {
  const found = tracks.filter(track => matches(track, filters));
  const start = Math.max(0, Number.isInteger(offset) ? offset : 0);
  const size = Math.max(1, Math.min(96, Number.isInteger(limit) ? limit : 12));
  return { items: found.slice(start, start + size), total: found.length,
    nextOffset: start + size < found.length ? start + size : null };
}
