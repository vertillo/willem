const copy=value=>JSON.parse(JSON.stringify(value));
const content=({revision,...track})=>JSON.stringify(track);
export function createBatch(preview,{id,createdAt}) {
  const items=copy(preview.items.filter(i=>preview.applicableIds.includes(i.id)&&!i.errors.length));
  const batch={id,createdAt,status:items.length?'running':'complete',items,cursor:0,results:Object.fromEntries(items.map(i=>[i.id,'pending'])),errors:{},snapshotBytes:0};
  if (preview.operation) batch.operation = preview.operation;
  batch.snapshotBytes=new TextEncoder().encode(JSON.stringify(batch)).length;
  return batch;
}
export function reserveHistory(history,batch,{quota=5_000_000_000}={}) {
  const error='This operation exceeds the available undo quota. Reduce the selection.';
  if(!Number.isFinite(batch.snapshotBytes)||batch.snapshotBytes<0||batch.snapshotBytes>quota)return {ok:false,history,prunedIds:[],error};
  const kept=[...history],prunedIds=[];
  let used=kept.reduce((sum,b)=>sum+b.snapshotBytes,0)+batch.snapshotBytes;
  while(used>quota){
    const index=kept.findIndex(b=>!['running','paused'].includes(b.status));
    if(index<0)return {ok:false,history,prunedIds:[],error};
    const [old]=kept.splice(index,1);used-=old.snapshotBytes;prunedIds.push(old.id);
  }
  return {ok:true,history:kept,prunedIds};
}
export function stepBatch(tracks,batch,{failIds=[]}={}) {
  if(batch.status!=='running')return {tracks,batch};
  const next=copy(batch),item=next.items[next.cursor];
  if(!item){next.status='complete';return {tracks,batch:next};}
  if(next.results[item.id]!=='pending'){next.cursor++;return {tracks,batch:next};}
  const current=tracks.find(t=>t.id===item.id);
  let error='';
  if(!current||current.revision!==item.expectedRevision||content(current)!==content(item.before))
    error='This file changed after the preview. Review it again.';
  else if(tracks.some(t=>t.id!==item.id&&t.path===item.after.path))error='The destination became occupied after the preview.';
  else if(failIds.includes(item.id))error='Simulated file write failure. The file is unchanged.';
  let updated=tracks;
  if(error){next.results[item.id]='failed';next.errors[item.id]=error;}
  else {updated=tracks.map(t=>t.id===item.id?{...copy(item.after),revision:current.revision+1}:t);next.results[item.id]='applied';}
  next.cursor++;
  if(next.cursor>=next.items.length){
    const results=Object.values(next.results);
    next.status=results.every(r=>r==='applied')?'complete':results.some(r=>r==='applied')?'partial':'blocked';
  }
  return {tracks:updated,batch:next};
}
export function cancelBatch(batch) {
  if(!['running','paused'].includes(batch.status))return batch;
  const next=copy(batch);next.status='cancelled';
  for(const id of Object.keys(next.results))if(next.results[id]==='pending')next.results[id]='skipped';
  next.cursor=next.items.length;return next;
}
export function undoLatest(tracks,history) {
  const batch=[...history].reverse().find(b=>b.status!=='undone'&&Object.values(b.results).includes('applied'));
  function fail(error){return {ok:false,tracks,history,error};}
  if(!batch)return fail('No retained operation is available to undo.');
  if(['running','paused'].includes(batch.status))return fail('Finish or cancel the active operation before undoing it.');
  const items=batch.items.filter(i=>batch.results[i.id]==='applied');
  for(const item of items){
    const current=tracks.find(t=>t.id===item.id);
    if(!current||content(current)!==content(item.after))return fail('Undo blocked: a file was changed externally. Restore that file before retrying.');
    if(tracks.some(t=>t.id!==item.id&&t.path===item.before.path))return fail('Undo blocked: the original path is now occupied.');
  }
  const restored=tracks.map(t=>{
    const item=items.find(i=>i.id===t.id);return item?{...copy(item.before),revision:t.revision+1}:t;
  });
  const updated=history.map(b=>b.id===batch.id?{...b,status:'undone',results:Object.fromEntries(Object.entries(b.results).map(([id,status])=>[id,status==='applied'?'undone':status]))}:b);
  const restoredById = new Map(restored.map(track => [track.id, track]));
  const restoredDrafts = Object.fromEntries(items.filter(item => item.approvedDraft)
    .map(item => [item.id, { ...item.approvedDraft, approvedRevision: restoredById.get(item.id).revision }]));
  return {ok:true,tracks:restored,history:updated,restoredDrafts};
}

export function itemOperation(item) {
  return item.before.location === 'incoming' ? 'move' : 'library-edit';
}

export function retryScope(batch, tracks, requestedOperation = batch.operation) {
  const ready = batch.items.filter(item => batch.results[item.id] === 'failed' &&
    tracks.some(track => track.id === item.id && track.location === item.before.location));
  const operation = requestedOperation ?? (ready[0] && itemOperation(ready[0]));
  return { operation, ids: ready.filter(item => itemOperation(item) === operation).map(item => item.id) };
}
