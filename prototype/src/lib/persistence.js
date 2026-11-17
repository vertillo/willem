import { createDemoState,providers } from './demo.js';
const KEY='audio-tagger-demo:v2', OLD='audio-tagger-demo:v1';
const options={location:['all','incoming','destination'],status:['all','review','missing','processed'],format:['all','MP3','FLAC','M4A','OGG','OPUS','WAV','AIFF']};
const statuses=['running','paused','complete','partial','cancelled','undone','blocked'];
const fields=['title','artist','albumartist','album','genre','date','year','track','tracktotal','disc','disctotal','composer','comment','compilation'];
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
function track(value){
  return object(value)&&text(value.id,64)&&/^[a-z0-9-]+$/.test(value.id)&&text(value.path,4096)&&
    /^\/(incoming|music)\//.test(value.path)&&!value.path.split('/').includes('..')&&
    ['incoming','destination'].includes(value.location)&&options.format.includes(value.format)&&
    options.status.includes(value.status)&&Number.isFinite(value.duration)&&value.duration>0&&
    integer(value.revision,1,Number.MAX_SAFE_INTEGER)&&cover(value.cover)&&tags(value.tags);
}
function candidate(c){
  return object(c)&&text(c.id,128)&&providers.includes(c.provider)&&tags(c.tags)&&cover(c.cover)&&
    Number.isFinite(c.duration)&&c.duration>0&&Number.isFinite(c.score)&&c.score>=0&&c.score<=100&&text(c.version,2000)&&
    text(c.releaseId,2000)&&integer(c.position,1,10000)&&integer(c.total,1,10000);
}
function batch(b,ids){
  return object(b)&&text(b.id,100)&&text(b.createdAt,100)&&statuses.includes(b.status)&&
    Array.isArray(b.items)&&b.items.length<=64&&unique(b.items.map(i=>i?.id))&&
    integer(b.cursor,0,b.items.length)&&object(b.results)&&object(b.errors)&&
    integer(b.snapshotBytes,0,Number.MAX_SAFE_INTEGER)&&
    b.items.every(i=>object(i)&&ids.has(i.id)&&track(i.before)&&track(i.after)&&i.before.id===i.id&&i.after.id===i.id&&
      integer(i.expectedRevision,1,Number.MAX_SAFE_INTEGER)&&i.expectedRevision===i.before.revision&&
      Array.isArray(i.errors)&&i.errors.length===0&&Array.isArray(i.warnings)&&
      ['pending','applied','failed','skipped','undone'].includes(b.results[i.id]))&&
    Object.keys(b.results).length===b.items.length&&Object.keys(b.errors).every(id=>ids.has(id)&&text(b.errors[id]))&&
    b.items.every((item,index)=>index<b.cursor?b.results[item.id]!=='pending':b.results[item.id]==='pending')&&
    (['running','paused'].includes(b.status)||b.cursor===b.items.length);
}
function filters(f){return object(f)&&text(f.query,500)&&Object.entries(options).every(([key,allowed])=>allowed.includes(f[key]));}
function valid(state){
  if(!object(state)||'password' in state||typeof state.authenticated!=='boolean'||!['light','dark'].includes(state.theme)||
    !Array.isArray(state.tracks)||state.tracks.length<1||state.tracks.length>64||!state.tracks.every(track)||!unique(state.tracks.map(t=>t.id)))return false;
  const ids=new Set(state.tracks.map(t=>t.id));
  if(!filters(state.filters)||!scope(state.selection?.ids,ids)||!object(state.list)||!Number.isFinite(state.list.scrollTop)||state.list.scrollTop<0||
    !integer(state.list.loadedCount,1,100000)||!object(state.drafts)||!object(state.editor)||!scope(state.editor.ids,ids)||
    !(state.editor.activeId===null||state.editor.ids.includes(state.editor.activeId))||!['single','album'].includes(state.editor.mode)||
    !['library','preview','history','settings'].includes(state.view)||!object(state.settings)||!text(state.settings.pattern,250)||
    !unique(state.settings.providers)||!state.settings.providers.every(p=>providers.includes(p))||
    !Array.isArray(state.history)||state.history.length>1000||!state.history.every(b=>batch(b,ids))||!unique(state.history.map(b=>b.id))||
    !['normal','no match','provider unavailable','load error','partial failure','name conflict','near undo quota','expired undo','external change'].includes(state.scenario))return false;
  if(!Object.entries(state.drafts).every(([id,d])=>ids.has(id)&&object(d)&&d.trackId===id&&object(d.overrides)&&
    Object.entries(d.overrides).every(([k,v])=>fields.includes(k)&&(k==='compilation'?typeof v==='boolean':text(v,2000)))&&
    unique(d.cleared)&&d.cleared.every(k=>fields.includes(k))&&(d.candidate===null||candidate(d.candidate))&&
    (d.cover===undefined||cover(d.cover))&&(d.filenameOverride===undefined||text(d.filenameOverride,220))))return false;
  if(state.pendingBatch!==null&&!batch(state.pendingBatch,ids))return false;
  const search=state.pendingSearch;
  if(search!==null&&(!object(search)||!scope(search.ids,ids)||!integer(search.cursor,0,search.ids.length)||
    !['running','paused','complete','cancelled'].includes(search.status)||!text(search.query,500)||!unique(search.providers)||
    !search.providers.every(p=>providers.includes(p))||!object(search.candidatesById)||
    !Object.entries(search.candidatesById).every(([id,list])=>search.ids.includes(id)&&Array.isArray(list)&&list.length<=16&&list.every(candidate))))return false;
  return !(search?.status==='running'&&state.pendingBatch?.status==='running');
}
export function loadDemo(storage,onWarning=()=>{}) {
  try {
    const raw=storage.getItem(KEY);
    if(raw!==null){
      const saved=JSON.parse(raw);
      if(saved?.version!==2||!valid(saved.state)){onWarning('Saved demo data was invalid. A fresh demo has been loaded.');return null;}
      const state=saved.state;
      if(state.pendingBatch?.status==='running')state.pendingBatch.status='paused';
      if(state.pendingSearch?.status==='running')state.pendingSearch.status='paused';
      return state;
    }
    const old=JSON.parse(storage.getItem(OLD));
    if(old===null)return null;
    const s=old?.state;
    if(old.version!==1||typeof s?.authenticated!=='boolean'||!integer(s.page,1,4)||!filters(s.filters)||!Array.isArray(s.selection?.ids))throw new Error('Invalid legacy state');
    const state=createDemoState(['light','dark'].includes(s.theme)?s.theme:'light');
    state.authenticated=s.authenticated;state.filters=s.filters;
    const ids=new Set(state.tracks.map(t=>t.id));state.selection.ids=[...new Set(s.selection.ids.filter(id=>ids.has(id)))];
    state.list={scrollTop:(s.page-1)*12*64,loadedCount:s.page*12};return state;
  } catch {onWarning('Saved demo data could not be read. Using a fresh demo; browser storage may be unavailable.');return null;}
}
export function saveDemo(storage,state) {
  try {
    if(!valid(state))return {ok:false,error:'The demo state could not be saved. Reset the demo to start again.'};
    storage.setItem(KEY,JSON.stringify({version:2,state}));return {ok:true};
  } catch {return {ok:false,error:'Browser storage is unavailable or full. Changes will not survive refresh; applying is paused.'};}
}
export function resetDemo(storage) {
  try {storage.removeItem(KEY);storage.removeItem(OLD);}catch { /* The next save reports unavailable storage. */ }
}
