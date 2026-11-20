import test from 'node:test';
import assert from 'node:assert/strict';
import * as library from '../src/lib/library.js';
import * as windows from '../src/lib/window.js';
import * as demo from '../src/lib/demo.js';

test('ranges cover the library once and stop without clamping to the last page', () => {
  assert.equal(typeof library.queryRange, 'function');
  const tracks = library.createDemoLibrary();
  const ids = [];
  for (let offset=0; offset<48; offset+=12) {
    const page = library.queryRange(tracks, { offset });
    assert.equal(page.items.length, 12);
    ids.push(...page.items.map(t=>t.id));
  }
  assert.equal(new Set(ids).size,48);
  assert.equal(library.queryRange(tracks,{offset:36}).nextOffset,null);
  assert.deepEqual(library.queryRange(tracks,{offset:1000}).items,[]);
});
test('all filtered ids include unloaded tracks and survive filter changes', () => {
  const tracks=library.createDemoLibrary();
  const ids=library.matchingIds(tracks,{location:'incoming'});
  assert.equal(ids.length,36);
  library.queryRange(tracks,{location:'destination'});
  assert.deepEqual(library.resolveSelection(tracks,{ids}),ids);
  assert.deepEqual(library.queryRange(tracks,{query:'夜',format:'M4A'}).items.map(track => track.id), ['track-19', 'track-22']);
});
test('row window contains visible rows and has bounded size at deep offsets', () => {
  const win=windows.getWindow({scrollTop:64000,viewportHeight:900,rowHeight:64,count:100000});
  assert.ok(win.start<=1000 && win.end>=1015);
  assert.ok(win.end-win.start<=80);
  assert.equal(win.paddingTop,win.start*64);
  assert.equal(win.paddingBottom,(100000-win.end)*64);
  assert.deepEqual(windows.getWindow({scrollTop:100,viewportHeight:900,rowHeight:64,count:0}),{start:0,end:0,paddingTop:0,paddingBottom:0});
  const last=windows.getWindow({scrollTop:9999999,viewportHeight:900,rowHeight:64,count:48});
  assert.equal(last.end,48);
  assert.ok(last.start<48);
});
test('scale range generates only requested unique tracks with a bounded end', () => {
  const first=demo.readScaleRange({offset:0,limit:12});
  const last=demo.readScaleRange({offset:99996,limit:12});
  assert.equal(first.total,100000);
  assert.equal(last.items.length,4);
  assert.equal(last.nextOffset,null);
  assert.equal(new Set([...first.items,...last.items].map(t=>t.id)).size,16);
});
test('initial demo includes serializable full workflow state',()=>{
  const state=demo.createDemoState('dark');
  assert.equal(state.tracks.length,48);
  assert.equal(state.theme,'dark');
  assert.equal(state.pendingBatch,null);
  assert.equal(state.pendingSearch,null);
  assert.equal(state.settings.pattern,'{artist} - {title}');
  assert.equal('password' in state,false);
});

test('prefetch reuses room around the view and keeps row reads bounded', () => {
  assert.deepEqual(windows.planRowRange({ start: 0, end: 0 }, 0), { offset: 0, limit: 100 });
  assert.equal(windows.planRowRange({ start: 51, end: 71 }, 500, 0, 100), null);
  const next = windows.planRowRange({ start: 67, end: 87 }, 500, 0, 100);
  assert.deepEqual(next, { offset: 27, limit: 100 });
  assert.equal(windows.planRowRange({ start: 51, end: 71 }, 500, next.offset, 100), null);
  assert.deepEqual(windows.planRowRange({ start: 480, end: 500 }, 500, 0, 100), { offset: 400, limit: 100 });
  assert.equal(windows.planRowRange({ start: 480, end: 500 }, 500, 400, 100), null);
});
