import { createDemoLibrary, defaultFilters, pageSorts } from './library.js';
import { releasePosition } from './editing.js';

export const providers = ['MusicBrainz', 'Spotify', 'Deezer', 'Discogs'];
export function createPageState(page) {
  return {
    filters: defaultFilters(page), sort: pageSorts[page][0], selection: { ids: [] },
    list: { scrollTop: 0, loadedCount: 12, anchorId: null }, savedViews: []
  };
}

export function createDemoState(theme = 'light') {
  return {
    authenticated: false, theme, tracks: createDemoLibrary(),
    page: 'inbox', pages: { inbox: createPageState('inbox'), library: createPageState('library') },
    filters: { query: '', location: 'all', format: 'all', status: 'all' }, selection: { ids: [] },
    list: { scrollTop: 0, loadedCount: 12 }, drafts: {},
    editor: { ids: [], activeId: null, mode: 'single' }, view: 'library',
    settings: { pattern: '{artist} - {title}', providers: [...providers] },
    pendingSearch: null, pendingBatch: null, history: [], scenario: 'normal'
  };
}

const templates = createDemoLibrary();
export function demoCandidates(track,{query='',providers:enabled=providers,scenario='normal',fingerprint=false}={}) {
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
    version:(index===1?'Extended mix':'Studio recording')+(fingerprint?' · Fingerprint suggestion':''),score:Math.max(48,94-index*9),
    releaseId:(track.tags.album||'Signal Archive')+'-'+provider,position:releasePosition(track.tags.track,1),total:releasePosition(track.tags.tracktotal,1)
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

export function applyScenario(state,scenario) {
  const next=JSON.parse(JSON.stringify(state));next.scenario=scenario;
  next.tracks=next.tracks.filter(t=>t.id!=='demo-conflict');
  next.selection.ids=next.selection.ids.filter(id=>id!=='demo-conflict');
  for (const context of Object.values(next.pages || {})) {
    context.selection.ids = context.selection.ids.filter(id => id !== 'demo-conflict');
    if (context.list.anchorId === 'demo-conflict') context.list.anchorId = null;
  }
  if (next.previewScope) next.previewScope.ids = next.previewScope.ids.filter(id => id !== 'demo-conflict');
  if(next.pendingSearch?.ids.includes('demo-conflict'))next.pendingSearch=null;
  delete next.drafts['demo-conflict'];next.editor.ids=next.editor.ids.filter(id=>id!=='demo-conflict');
  if(next.editor.activeId==='demo-conflict')next.editor.activeId=null;
  next.history=next.history.filter(b=>b.id!=='demo-quota');
  let message='Demo scenario: '+scenario+'.';
  if(scenario==='name conflict'){
    const source=createDemoLibrary()[0];
    next.tracks.push({...source,id:'demo-conflict',path:'/music/Nina Vale - After the Rain.flac',location:'destination',status:'processed'});
    message='Conflict scenario: edit After the Rain to see an occupied destination in Preview.';
  }
  if(scenario==='near undo quota'){
    // shortcut: virtual bytes exercise the 5 GB quota without allocating audio; replace with measured snapshots in the real backend.
    next.history.unshift({id:'demo-quota',createdAt:'2026-01-01T00:00:00Z',status:'complete',items:[],cursor:0,results:{},errors:{},snapshotBytes:4_999_999_999});
    message='Virtual history fills almost 5 GB. Applying a batch will prune this old demo entry.';
  }
  if(scenario==='expired undo'){next.history=[];message='Demo history has expired: snapshots were pruned. Those changes can no longer be undone.';}
  if(scenario==='external change'){
    const batch=[...next.history].reverse().find(b=>Object.values(b.results).includes('applied'));
    const id=batch?.items.find(i=>batch.results[i.id]==='applied')?.id;
    const track=next.tracks.find(t=>t.id===id);
    if(track){track.tags.comment=(track.tags.comment||'')+' [External edit simulation]';track.revision++;message='A retained file was edited externally in this simulation. Undo will be blocked.';}
    else message='Apply a batch first. An external change will then be simulated for the undo test.';
  }
  return {state:next,message};
}
