import { effectiveTrack } from './editing.js';
const tokens=['artist','title','albumartist','album','year','track','disc'];
const unsafe=/[/\\\u0000-\u001f]/;
export function validatePattern(pattern) {
  if(typeof pattern!=='string'||!pattern.trim()||pattern.length>250||unsafe.test(pattern)||pattern.includes('..'))
    return {ok:false,error:'Use a non-empty filename pattern without paths or traversal.'};
  const fields=[...pattern.matchAll(/\{([^{}]+)\}/g)].map(m=>m[1]);
  if(fields.some(f=>!tokens.includes(f))||/[{}]/.test(pattern.replace(/\{[^{}]+\}/g,'')))
    return {ok:false,error:'Unknown pattern field. Use artist, title, albumartist, album, year, track or disc.'};
  return {ok:true};
}
function clean(value){return String(value).replace(/[/\\]/g,'–').replace(/[\u0000-\u001f]/g,'').trim();}
export function buildPreview(tracks,drafts,{ids,pattern}) {
  const patternResult=validatePattern(pattern);
  const items=[...new Set(ids)].map(id=>{
    const track=tracks.find(t=>t.id===id);
    if(!track)return null;
    const draft=drafts[id],after=effectiveTrack(track,draft);
    const errors=[],warnings=[];
    if(id==='demo-conflict')errors.push({code:'READ_ONLY',message:'This demo fixture reserves a destination and cannot be edited.'});
    if(!patternResult.ok)errors.push({code:'INVALID_PATTERN',message:patternResult.error});
    let name=draft?.filenameOverride;
    if(name!==undefined){
      if(!name.trim()||unsafe.test(name)||name.includes('..')||name.length>220)
        errors.push({code:'INVALID_NAME',message:'Choose a filename without paths or traversal (up to 220 characters).'});
    }else name=pattern.replace(/\{([^{}]+)\}/g,(_,field)=>{
      const value=after.tags[field];
      if(value===undefined||value===null||String(value).trim()==='')errors.push({code:'MISSING_FIELD',message:'Missing '+field+' for the filename. Edit the tag or supply a custom filename.'});
      return clean(value??'');
    });
    name=String(name).trim();
    if(!name||name==='.'||name==='..'||name.length>220)errors.push({code:'INVALID_NAME',message:'The filename is empty or too long.'});
    if(!['MP3','FLAC','M4A'].includes(track.format))errors.push({code:'UNSUPPORTED_FORMAT',message:track.format+' writing is not verified in this demo. This file will be excluded.'});
    for(const field of ['track','tracktotal','disc','disctotal'])
      if(after.tags[field]!==''&&!/^[1-9]\d*$/.test(String(after.tags[field])))errors.push({code:'INVALID_NUMBER',message:field+' must be a positive whole number or explicitly cleared.'});
    if(draft?.candidate&&Math.abs(draft.candidate.duration-track.duration)>15)warnings.push({code:'VERSION_DIFFERENCE',message:'The selected version has a different duration. Review before applying.'});
    const extension=track.path.slice(track.path.lastIndexOf('.'));
    after.path='/music/'+name+extension;after.location='destination';after.status='processed';
    return {id,expectedRevision:track.revision,before:JSON.parse(JSON.stringify(track)),after,errors,warnings};
  }).filter(Boolean);
  for(const item of items){
    if(tracks.some(t=>t.id!==item.id&&t.path===item.after.path)||items.some(i=>i.id!==item.id&&i.after.path===item.after.path))
      item.errors.push({code:'NAME_CONFLICT',message:'This destination is already used by another file. Choose a different filename.'});
  }
  return {items,applicableIds:items.filter(i=>!i.errors.length).map(i=>i.id),excludedIds:items.filter(i=>i.errors.length).map(i=>i.id)};
}
