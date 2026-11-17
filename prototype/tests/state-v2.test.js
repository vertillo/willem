import test from 'node:test';
import assert from 'node:assert/strict';
import { createDemoState } from '../src/lib/demo.js';
import { saveDemo,loadDemo } from '../src/lib/persistence.js';
test('new library state saves without obsolete page and restores selection',()=>{
 const data=new Map();const storage={getItem:k=>data.get(k)??null,setItem:(k,v)=>data.set(k,v)};
 const state=createDemoState('dark');state.selection.ids=['track-01','track-25'];
 assert.equal(saveDemo(storage,state).ok,true);
 assert.deepEqual(loadDemo(storage),state);
 assert.ok(data.has('audio-tagger-demo:v2'));
});
