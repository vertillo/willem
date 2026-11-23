import { createDemoState, createPageState, providers } from './demo.js';
import { editableFields as fields } from './editing.js';
import { audioFormats, createDemoLibrary, defaultFilters, normalizeFormatFilter, pageLocations, pageSorts } from './library.js';
const KEY='audio-tagger-demo:v3', PREVIOUS='audio-tagger-demo:v2', OLD='audio-tagger-demo:v1';
const retiredFormats = { OGG: 'FLAC', OPUS: 'M4A', AIFF: 'WAV' };
const options={location:['all','incoming','destination'],status:['all','review','missing','processed'],format:['all', ...audioFormats, ...Object.keys(retiredFormats)]};
const statuses=['running','paused','complete','partial','cancelled','undone','blocked'];
const object=value=>!!value&&typeof value==='object'&&!Array.isArray(value)&&!Object.keys(value).some(k=>['__proto__','constructor','prototype'].includes(k));
const text=(value,max=10000)=>typeof value==='string'&&value.length<=max;
const integer=(value,min,max)=>Number.isInteger(value)&&value>=min&&value<=max;
const unique=values=>Array.isArray(values)&&new Set(values).size===values.length;
const scope=(values,ids)=>unique(values)&&values.length<=64&&values.every(id=>ids.has(id));
function cover(value){
  return value===null||(object(value)&&text(value.dataUrl,262144)&&
    (/^data:image\/(jpeg|png|webp);base64,[a-zA-Z0-9+/=]+$/.test(value.dataUrl)||/^\/covers\/[0-2]\.svg$/.test(value.dataUrl))&&
    ['image/jpeg','image/png','image/webp','image/svg+xml'].includes(value.mime)&&
    integer(value.width,1,4096)&&integer(value.height,1,4096)&&integer(value.bytes,1,262144));
}
function tags(value){
  return object(value)&&Object.keys(value).length<=128&&Object.entries(value).every(([k,v])=>
    k==='sourceIds' ? object(v)&&Object.values(v).every(id=>text(id,2000)) :
    text(v)||typeof v==='boolean'||(typeof v==='number'&&Number.isFinite(v))||
    (Array.isArray(v)&&v.length<=100&&v.every(x=>text(x))));
}
const timestamp = value => typeof value === 'string' && /^\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}:\d{2}(\.\d{3})?Z)?$/.test(value) && Number.isFinite(Date.parse(value));
function track(value){
  return object(value)&&text(value.id,64)&&/^[a-z0-9-]+$/.test(value.id)&&text(value.path,4096)&&
    /^\/(incoming|music)\//.test(value.path)&&!value.path.split('/').includes('..')&&
    ['incoming','destination'].includes(value.location)&&options.format.includes(value.format)&&
    options.status.includes(value.status)&&Number.isFinite(value.duration)&&value.duration>0&&
    (value.arrivedAt === undefined || timestamp(value.arrivedAt)) &&
    (value.finalizedAt === undefined || timestamp(value.finalizedAt)) &&
    integer(value.revision,1,Number.MAX_SAFE_INTEGER)&&cover(value.cover)&&tags(value.tags);
}
function candidate(c){
  return object(c)&&text(c.id,128)&&providers.includes(c.provider)&&tags(c.tags)&&cover(c.cover)&&
    Number.isFinite(c.duration)&&c.duration>0&&Number.isFinite(c.score)&&c.score>=0&&c.score<=100&&text(c.version,2000)&&
    text(c.releaseId,2000)&&integer(c.position,1,10000)&&integer(c.total,1,10000);
}
function batch(b,ids){
  return object(b)&&text(b.id,100)&&text(b.createdAt,100)&&statuses.includes(b.status)&&
    (b.operation === undefined || ['move', 'library-edit'].includes(b.operation)) &&
    Array.isArray(b.items)&&b.items.length<=64&&unique(b.items.map(i=>i?.id))&&
    integer(b.cursor,0,b.items.length)&&object(b.results)&&object(b.errors)&&
    integer(b.snapshotBytes,0,Number.MAX_SAFE_INTEGER)&&
    b.items.every(i=>object(i)&&ids.has(i.id)&&track(i.before)&&track(i.after)&&i.before.id===i.id&&i.after.id===i.id&&
      integer(i.expectedRevision,1,Number.MAX_SAFE_INTEGER)&&i.expectedRevision===i.before.revision&&
      (b.operation === 'move' ? validDraft(i.approvedDraft, i.id) && i.approvedDraft.approvedRevision === i.expectedRevision &&
        i.before.location === 'incoming' && i.after.location === 'destination' && timestamp(i.after.finalizedAt) :
        i.approvedDraft === undefined && (b.operation !== 'library-edit' ||
          i.before.location === 'destination' && i.after.location === 'destination' && i.before.finalizedAt === i.after.finalizedAt))&&
      Array.isArray(i.errors)&&i.errors.length===0&&Array.isArray(i.warnings)&&
      ['pending','applied','failed','skipped','undone'].includes(b.results[i.id]))&&
    Object.keys(b.results).length===b.items.length&&Object.keys(b.errors).every(id=>ids.has(id)&&text(b.errors[id]))&&
    b.items.every((item,index)=>index<b.cursor?b.results[item.id]!=='pending':b.results[item.id]==='pending')&&
    (['running','paused'].includes(b.status)||b.cursor===b.items.length);
}
function filters(f){return object(f)&&text(f.query,500)&&Object.entries(options).every(([key,allowed])=>allowed.includes(f[key]));}
function pageFilters(value, page) {
  if (!object(value) || !Object.entries(defaultFilters(page)).every(([key, fallback]) =>
    typeof fallback === 'boolean' ? typeof value[key] === 'boolean' :
      ['minScore', 'maxScore'].includes(key) ? value[key] === '' || integer(Number(value[key]), 0, 100) && ['number', 'string'].includes(typeof value[key]) :
        text(value[key], key === 'query' ? 500 : 4096))) return false;
  return options.format.includes(value.format) && (page === 'inbox'
    ? ['all', 'review', 'ready', 'blocked'].includes(value.status) && (!value.provider || providers.includes(value.provider))
    : ['finalizedFrom', 'finalizedTo'].every(key => value[key] === '' || (value[key].length === 10 && timestamp(value[key]))));
}

function validSavedViews(views, page) {
  return views === undefined || Array.isArray(views) && views.length <= 64 &&
    unique(views.map(view => view?.id)) && views.every(view => object(view) && text(view.id, 64) &&
      text(view.name, 80) && !!view.name.trim() && pageFilters(view.filters, page) && pageSorts[page].includes(view.sort));
}

function pageContext(value, page, ids) {
  return object(value) && pageFilters(value.filters, page) && pageSorts[page].includes(value.sort) &&
    validSavedViews(value.savedViews, page) &&
    scope(value.selection?.ids, ids) && object(value.list) &&
    Number.isFinite(value.list.scrollTop) && value.list.scrollTop >= 0 &&
    integer(value.list.loadedCount, 1, 100000) && (value.list.anchorId === null || ids.has(value.list.anchorId)) &&
    (value.list.anchorOffset === undefined || integer(value.list.anchorOffset, 0, 100));
}

function migratePages(state) {
  const active = state.tracks.find(track => track.id === state.editor.activeId);
  const page = active ? (active.location === 'incoming' ? 'inbox' : 'library')
    : state.filters.location === 'destination' ? 'library' : 'inbox';
  const pages = Object.fromEntries(Object.keys(pageLocations).map(key => {
    const context = createPageState(key);
    const ids = new Set(state.tracks.filter(track => track.location === pageLocations[key]).map(track => track.id));
    context.selection.ids = state.selection.ids.filter(id => ids.has(id));
    context.filters.query = state.filters.query;
    context.filters.format = state.filters.format;
    if (key === 'inbox' && ['review', 'missing'].includes(state.filters.status)) {
      if (state.filters.status === 'review') context.filters.status = 'review';
      else context.filters.missingTags = true;
    }
    if (key === page) Object.assign(context.list, state.list);
    return [key, context];
  }));
  return { ...state, page, pages };
}

function validDraft(d, id) {
  return object(d) && d.trackId === id && object(d.overrides) &&
    Object.entries(d.overrides).every(([k, v]) => fields.includes(k) && (k === 'compilation' ? typeof v === 'boolean' : text(v, 2000))) &&
    unique(d.cleared) && d.cleared.every(k => fields.includes(k)) && (d.candidate === null || candidate(d.candidate)) &&
    (d.cover === undefined || cover(d.cover)) && (d.filenameOverride === undefined || text(d.filenameOverride, 220)) &&
    (d.approvedRevision === undefined || integer(d.approvedRevision, 1, Number.MAX_SAFE_INTEGER));
}

function valid(state, legacy = false){
  if(!object(state)||'password' in state||typeof state.authenticated!=='boolean'||!['light','dark'].includes(state.theme)||
    !Array.isArray(state.tracks)||state.tracks.length<1||state.tracks.length>64||!state.tracks.every(track)||!unique(state.tracks.map(t=>t.id)))return false;
  const ids=new Set(state.tracks.map(t=>t.id));
  if(!legacy && (!Object.hasOwn(pageLocations, state.page) || !object(state.pages) ||
    !Object.keys(pageLocations).every(page => pageContext(state.pages[page], page, ids)))) return false;
  if(!filters(state.filters)||!scope(state.selection?.ids,ids)||!object(state.list)||!Number.isFinite(state.list.scrollTop)||state.list.scrollTop<0||
    !integer(state.list.loadedCount,1,100000)||!object(state.drafts)||!object(state.editor)||!scope(state.editor.ids,ids)||
    !(state.editor.activeId===null||state.editor.ids.includes(state.editor.activeId))||!['single','album'].includes(state.editor.mode)||
    !['library','preview','history','settings'].includes(state.view)||!object(state.settings)||!text(state.settings.pattern,250)||
    !unique(state.settings.providers)||!state.settings.providers.every(p=>providers.includes(p))||
    !Array.isArray(state.history)||state.history.length>1000||!state.history.every(b=>batch(b,ids))||!unique(state.history.map(b=>b.id))||
    !['normal','no match','provider unavailable','load error','partial failure','name conflict','near undo quota','expired undo','external change'].includes(state.scenario))return false;
  if (!Object.entries(state.drafts).every(([id, draft]) => ids.has(id) && validDraft(draft, id))) return false;
  if (state.previewScope !== undefined && (!object(state.previewScope) ||
    !['move', 'library-edit'].includes(state.previewScope.operation) || !scope(state.previewScope.ids, ids))) return false;
  if(state.pendingBatch!==null&&!batch(state.pendingBatch,ids))return false;
  const search=state.pendingSearch;
  if(search!==null&&(!object(search)||!scope(search.ids,ids)||!integer(search.cursor,0,search.ids.length)||
    !['running','paused','complete','cancelled'].includes(search.status)||!text(search.query,500)||!unique(search.providers)||
    !search.providers.every(p=>providers.includes(p))||!object(search.candidatesById)||
    !Object.entries(search.candidatesById).every(([id,list])=>search.ids.includes(id)&&Array.isArray(list)&&list.length<=16&&list.every(candidate))))return false;
  return !(search?.status==='running'&&state.pendingBatch?.status==='running');
}
function migrateFormats(state) {
  const batches = [...state.history, state.pendingBatch].filter(Boolean);
  const tracks = [...state.tracks, ...batches.flatMap(batch => batch.items.flatMap(item => [item.before, item.after]))];
  const occupied = new Set(tracks.map(track => track.path));
  const replacements = new Map();
  for (const track of tracks) {
    if (!Object.hasOwn(retiredFormats, track.format)) continue;
    const extension = '.' + track.format.toLowerCase();
    const stem = track.path.toLowerCase().endsWith(extension) ? track.path.slice(0, -extension.length) : track.path;
    const format = retiredFormats[track.format];
    const suffix = '.' + format.toLowerCase();
    if (!replacements.has(track.path)) {
      let path = stem + suffix;
      // Use the same unique replacement in the live library and every snapshot.
      for (let copy = 1; occupied.has(path); copy++) path = `${stem} (${track.format} ${copy})${suffix}`;
      replacements.set(track.path, path);
      occupied.add(path);
    }
    track.path = replacements.get(track.path);
    track.format = format;
  }
  for (const filters of [state.filters, ...Object.values(state.pages).flatMap(page =>
    [page.filters, ...(page.savedViews ?? []).map(view => view.filters)])]) {
    filters.format = normalizeFormatFilter(filters.format);
  }
  return state;
}

export function loadDemo(storage,onWarning=()=>{}) {
  try {
    const raw=storage.getItem(KEY) ?? storage.getItem(PREVIOUS);
    if(raw!==null){
      const saved=JSON.parse(raw);
      if(![2, 3].includes(saved?.version)||!valid(saved.state, saved.version === 2)){onWarning('Saved demo data was invalid. A fresh demo has been loaded.');return null;}
      const state=saved.version === 2 ? migratePages(saved.state) : saved.state;
      for (const track of state.tracks) {
        const draft = state.drafts[track.id];
        if (draft?.cover === null && !draft.keepOriginalCover) {
          draft.cover = track.cover;
          if (track.cover === null) draft.keepOriginalCover = true;
          delete draft.approvedRevision;
        }
      }
      const library = state.pages.library;
      delete library.filters.artist;
      for (const view of library.savedViews ?? []) delete view.filters.artist;
      if(state.pendingBatch?.status==='running')state.pendingBatch.status='paused';
      if(state.pendingSearch?.status==='running')state.pendingSearch.status='paused';
      return migrateFormats(state);
    }
    const old=JSON.parse(storage.getItem(OLD));
    if(old===null)return null;
    const s=old?.state;
    if(old.version!==1||typeof s?.authenticated!=='boolean'||!integer(s.page,1,4)||!filters(s.filters)||!Array.isArray(s.selection?.ids))throw new Error('Invalid legacy state');
    const state=createDemoState(['light','dark'].includes(s.theme)?s.theme:'light');
    state.tracks=createDemoLibrary({legacy:true});state.authenticated=s.authenticated;state.filters=s.filters;
    const ids=new Set(state.tracks.map(t=>t.id));state.selection.ids=[...new Set(s.selection.ids.filter(id=>ids.has(id)))];
    state.list={scrollTop:(s.page-1)*12*64,loadedCount:s.page*12};return migrateFormats(migratePages(state));
  } catch {onWarning('Saved demo data could not be read. Using a fresh demo; browser storage may be unavailable.');return null;}
}
export function saveDemo(storage,state) {
  try {
    if(!valid(state))return {ok:false,error:'The demo state could not be saved. Reset the demo to start again.'};
    storage.setItem(KEY,JSON.stringify({version:3,state}));return {ok:true};
  } catch {return {ok:false,error:'Browser storage is unavailable or full. Changes will not survive refresh; applying is paused.'};}
}
export function resetDemo(storage) {
  try {storage.removeItem(KEY);storage.removeItem(PREVIOUS);storage.removeItem(OLD);}catch { /* The next save reports unavailable storage. */ }
}
