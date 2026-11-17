import test from 'node:test';
import assert from 'node:assert/strict';
import * as covers from '../src/lib/covers.js';
test('cover upload validates type, bytes and decoded dimensions',()=>{
 assert.equal(typeof covers.validateCover,'function');
 assert.equal(covers.validateCover({mime:'image/png',bytes:1024,width:256,height:256}).ok,true);
 for(const bad of [
 {mime:'image/svg+xml',bytes:500,width:32,height:32},
 {mime:'image/png',bytes:5242881,width:32,height:32},
 {mime:'image/png',bytes:500,width:4097,height:32},
 {mime:'image/png',bytes:0,width:0,height:0}
 ])assert.equal(covers.validateCover(bad).ok,false);
});
