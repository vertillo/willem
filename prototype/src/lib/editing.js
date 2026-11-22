export const editableFields=['title','artist','albumartist','album','genre','date','year','track','tracktotal','disc','disctotal','composer','comment','compilation'];
export function createDraft(track) {
  return { trackId: track.id, candidate: null, overrides: {}, cleared: [], mode: 'single', groupId: null };
}
export function chooseCandidate(draft, candidate, replaceManual = false) {
  const next = { ...draft, candidate };
  delete next.approvedRevision;
  if (replaceManual) {
    next.overrides = {};
    next.cleared = [];
    delete next.cover;
  }
  return next;
}
export function confirmCandidate(draft, confirm = message => window.confirm(message)) {
  const tags = !!(Object.keys(draft.overrides ?? {}).length || draft.cleared?.length);
  const cover = draft.manualCover ?? draft.cover !== undefined;
  if (!tags && !cover) return true;
  const changes = tags && cover ? 'tags and cover' : tags ? 'tags' : 'cover';
  return confirm('Replace your manual edits to the ' + changes + ' with this match?');
}
export function updateDraft(draft,{ field,value,clear=false }) {
  const next = { ...draft };
  delete next.approvedRevision;
  if (field === 'cover') return { ...next, cover: value };
  const overrides={...draft.overrides};
  const cleared=draft.cleared.filter(key=>key!==field);
  if(clear){ delete overrides[field];cleared.push(field); } else overrides[field]=value;
  return { ...next,overrides,cleared };
}
export function matchNeedsReview(track, candidate) {
  return !!candidate && Math.abs(candidate.duration - track.duration) > 15;
}

export function approveDraft(track, draft = createDraft(track)) {
  return { ...draft, approvedRevision: track.revision };
}

export function approvalSummary(tracks, drafts, ids, { individual = false } = {}) {
  const eligibleIds = [];
  const skipped = {};
  for (const id of new Set(ids)) {
    const track = tracks.find(item => item.id === id);
    const candidate = drafts[id]?.candidate;
    if (track?.location !== 'incoming') skipped[id] = 'File is outside Inbox.';
    else if (!individual && !candidate) skipped[id] = 'Review this file individually.';
    else if (!individual && matchNeedsReview(track, candidate)) skipped[id] = 'Review the proposed version individually.';
    else eligibleIds.push(id);
  }
  return { eligibleIds, skipped };
}

export function effectiveTrack(track,draft=createDraft(track)) {
  const next=JSON.parse(JSON.stringify(track));
  if (draft.replaceManagedTags && draft.candidate) {
    for (const field of [...editableFields, 'musicbrainz_recording_id', 'musicbrainz_album_id']) delete next.tags[field];
  }
  for(const [field,value] of Object.entries(draft.candidate?.tags||{}))
    if(value!==''&&value!==null&&value!==undefined) next.tags[field]=value;
  Object.assign(next.tags,draft.overrides);
  for(const field of draft.cleared) next.tags[field]=field==='compilation'?false:'';
  if(draft.candidate?.cover) next.cover=draft.candidate.cover;
  if(draft.cover!==undefined) next.cover=draft.cover;
  return next;
}
export function bulkValues(tracks) {
  const fields=new Set(tracks.flatMap(t=>Object.keys(t.tags)));
  return Object.fromEntries([...fields].map(field=>{
    const value=tracks[0]?.tags[field]??'';
    return [field,{value,mixed:tracks.some(t=>JSON.stringify(t.tags[field]??'')!==JSON.stringify(value))}];
  }));
}
export function releasePosition(value, fallback = 0) {
  const number = Number(value);
  return Number.isInteger(number) && number >= 1 && number <= 10000 ? number : fallback;
}
export function groupSelection(tracks,mode) {
  const groups=new Map();
  for(const track of tracks){
    const id=mode==='album'&&track.tags.album ? (track.tags.albumartist||track.tags.artist)+' / '+track.tags.album : track.id;
    if(!groups.has(id))groups.set(id,[]);
    groups.get(id).push(track);
  }
  return [...groups].map(([id,members])=>{
    const total=Math.max(0,...members.map(t=>releasePosition(t.tags.tracktotal)));
    const positions=new Set(members.map(t=>Number(t.tags.track)));
    return {id,trackIds:members.map(t=>t.id),missingPositions:mode==='album'?Array.from({length:total},(_,i)=>i+1).filter(i=>!positions.has(i)):[],extraIds:[]};
  });
}
export function mapAlbum(tracks,candidates) {
  const used=new Set(),assignments=[],extraIds=[];
  const release=candidates[0]?.releaseId;
  for(const track of tracks){
    const candidate=candidates.find(c=>c.releaseId===release&&Number(c.position)===Number(track.tags.track)&&!used.has(c.id));
    if(candidate){used.add(candidate.id);assignments.push({trackId:track.id,candidateId:candidate.id});}else extraIds.push(track.id);
  }
  const total=Math.max(0,...candidates.map(c=>releasePosition(c.total)));
  const present=new Set(assignments.map(a=>Number(candidates.find(c=>c.id===a.candidateId).position)));
  return { assignments,missingPositions:Array.from({length:total},(_,i)=>i+1).filter(i=>!present.has(i)),extraIds };
}
