import test from 'node:test';
import assert from 'node:assert/strict';
import {createDemoState,demoCandidates,providers} from '../src/lib/demo.js';
import {createDraft,updateDraft,chooseCandidate} from '../src/lib/editing.js';
import {buildPreview} from '../src/lib/preview.js';
import {createBatch,stepBatch,undoLatest} from '../src/lib/operations.js';
import {loadDemo,saveDemo,resetDemo} from '../src/lib/persistence.js';
function storage(){const data=new Map();return {data,getItem:k=>data.get(k)??null,setItem:(k,v)=>data.set(k,v),removeItem:k=>data.delete(k)};}
test('v1 migrates preferences and selection without retaining its numeric page',()=>{
 const s=storage();s.setItem('audio-tagger-demo:v1',JSON.stringify({version:1,state:{authenticated:true,theme:'dark',page:2,selection:{ids:['track-01','gone']},filters:{query:'Nina',location:'all',format:'all',status:'all'}}}));
 const state=loadDemo(s);
 assert.equal(state.page,'inbox');assert.equal(state.theme,'dark');
 assert.deepEqual(state.selection.ids,['track-01']);assert.equal(state.tracks.length,48);
 assert.equal(state.filters.query,'Nina');
 assert.equal(state.list.loadedCount,24);
});
test('corrupt relational state is rejected and reports recovery warning',()=>{
 const s=storage(),state=createDemoState();
 state.selection.ids=['gone'];s.setItem('audio-tagger-demo:v2',JSON.stringify({version:2,state}));
 const warnings=[];assert.equal(loadDemo(s,m=>warnings.push(m)),null);assert.equal(warnings.length,1);
});
test('malicious cover URL and inconsistent batch snapshots cannot be restored',()=>{
 for(const alter of [
 s=>s.tracks[0].cover={dataUrl:'https://example.com/track',mime:'image/png',bytes:1,width:1,height:1},
 s=>s.drafts['track-01']={...createDraft(s.tracks[0]),trackId:'track-02'},
 s=>s.pendingBatch={id:'bad',status:'running',items:[],cursor:-1,results:{},snapshotBytes:1}
 ]){
 const s=storage(),state=createDemoState();alter(state);
 s.setItem('audio-tagger-demo:v2',JSON.stringify({version:2,state}));
 assert.equal(loadDemo(s),null);
 }
});
for(const matched of [false,true])test('complete '+(matched?'matched':'manual')+' workflow survives checkpoint reload and undo',()=>{
 const state=createDemoState(),original=JSON.parse(JSON.stringify(state.tracks));
 const ids=['track-01','track-02'];state.editor={ids,activeId:ids[0],mode:'single'};
 for(const id of ids){
  const track=state.tracks.find(t=>t.id===id);
  let draft=createDraft(track);
  if(matched)draft=chooseCandidate(draft,demoCandidates(track,{providers})[0]);
  state.drafts[id]=updateDraft(draft,{field:'comment',value:'Custom metadata'});
 }
 const preview=buildPreview(state.tracks,state.drafts,{ids,pattern:state.settings.pattern});
 state.pendingBatch=createBatch(preview,{id:'batch-1',createdAt:'2026-11-17T12:00:00Z'});
 const first=stepBatch(state.tracks,state.pendingBatch);state.tracks=first.tracks;state.pendingBatch=first.batch;
 const s=storage();assert.equal(saveDemo(s,state).ok,true);
 const restored=loadDemo(s);
 assert.equal(restored.pendingBatch.status,'paused');
 assert.equal(restored.pendingBatch.cursor,1);
 assert.deepEqual(restored.drafts,state.drafts);
 const final=stepBatch(restored.tracks,{...restored.pendingBatch,status:'running'});
 assert.equal(final.batch.status,'complete');assert.equal(final.tracks[0].revision,2);
 const undone=undoLatest(final.tracks,[final.batch]);assert.equal(undone.ok,true);
 assert.deepEqual(undone.tracks.map(({revision,...t})=>t),original.map(({revision,...t})=>t));
});
test('search resume state is retained and concurrent apply is rejected',()=>{
 const s=storage(),state=createDemoState();
 state.pendingSearch={ids:['track-01','track-02'],cursor:1,status:'running',query:'',providers,candidatesById:{'track-01':demoCandidates(state.tracks[0],{providers})}};
 assert.equal(saveDemo(s,state).ok,true);
 const restored=loadDemo(s);assert.equal(restored.pendingSearch.status,'paused');assert.equal(restored.pendingSearch.cursor,1);
 const preview=buildPreview(state.tracks,{}, {ids:['track-01'],pattern:state.settings.pattern});
 state.pendingBatch=createBatch(preview,{id:'b',createdAt:'now'});
 assert.equal(saveDemo(s,state).ok,false);
});
test('reset removes all versions without touching other applications',()=>{
 const s=storage();s.setItem('other-app','keep');saveDemo(s,createDemoState());s.setItem('audio-tagger-demo:v1','old');s.setItem('audio-tagger-demo:v2','old');
 resetDemo(s);assert.equal(s.getItem('audio-tagger-demo:v1'),null);assert.equal(s.getItem('audio-tagger-demo:v2'),null);assert.equal(s.getItem('audio-tagger-demo:v3'),null);assert.equal(s.getItem('other-app'),'keep');
});
test('invalid checkpoint cursor cannot skip a still-pending file on resume',()=>{
 const state=createDemoState(),s=storage();
 const preview=buildPreview(state.tracks,{}, {ids:['track-01','track-02'],pattern:state.settings.pattern});
 state.pendingBatch=createBatch(preview,{id:'b',createdAt:'now'});
 state.pendingBatch.cursor=1;
 assert.equal(saveDemo(s,state).ok,false);
});
