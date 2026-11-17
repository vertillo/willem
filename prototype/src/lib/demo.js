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
export function demoCandidates(track,{query='',providers:enabled=providers,scenario='normal'}={}) {
  if(scenario==='no match')return [];
  const title=track.tags.title?.replace(/\s*\([^)]*\)/g,'')||'Found in the Static';
  const artist=track.tags.artist||'Harbor Echo';
  if(query&&!((title+' '+artist+' '+track.tags.album).toLowerCase().includes(query.trim().toLowerCase())))return [];
  return enabled.filter(p=>scenario!=='provider unavailable'||p!=='Spotify').map((provider,index)=>({
    id:track.id+'-'+provider,provider,
    tags:{title,artist,album:track.tags.album||'Signal Archive',albumartist:track.tags.albumartist||artist,
      year:track.tags.year||'2024',genre:track.tags.genre||'Electronic',track:track.tags.track,tracktotal:track.tags.tracktotal,
      sourceIds:{[provider]:provider.toLowerCase()+'-'+track.id}},
    cover:{dataUrl:'/covers/'+(index%3)+'.svg',mime:'image/svg+xml',width:256,height:256,bytes:700},
    duration:index===1?track.duration:Math.max(1,track.duration-(track.id==='track-09'?75:2)),
    version:index===1?'Extended mix':'Studio recording',score:Math.max(48,94-index*9),
    releaseId:(track.tags.album||'Signal Archive')+'-'+provider,position:Number(track.tags.track)||1,total:Number(track.tags.tracktotal)||1
  }));
}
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
