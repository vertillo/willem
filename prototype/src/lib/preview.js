import { effectiveTrack, matchNeedsReview } from './editing.js';
import { audioFormats } from './library.js';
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
function planItem(track, draft, { pattern, operation, finalizedAt }) {
  const { id } = track;
  const after = effectiveTrack(track, draft);
  const errors = [], warnings = [];
  const error = (code, message) => errors.push({ code, message });
  if (id === 'demo-conflict') error('READ_ONLY', 'This demo fixture reserves a destination and cannot be edited.');
  if (operation === 'move') {
    if (track.location !== 'incoming') error('LOCATION_CHANGED', 'File is outside Inbox.');
    if (draft?.approvedRevision !== track.revision) error('APPROVAL_REQUIRED', 'Approve the current metadata before moving.');
  }
  if (operation === 'library-edit' && track.location !== 'destination')
    error('LOCATION_CHANGED', 'File is outside Music library.');

  if (operation !== 'library-edit' || draft?.filenameOverride !== undefined) {
    let name = draft?.filenameOverride;
    if (name !== undefined) {
      if (!name.trim() || unsafe.test(name) || name.includes('..') || name.length > 220)
        error('INVALID_NAME', 'Choose a filename without paths or traversal (up to 220 characters).');
    } else {
      const validation = validatePattern(pattern);
      if (!validation.ok) error('INVALID_PATTERN', validation.error);
      name = String(pattern ?? '').replace(/\{([^{}]+)\}/g, (_, field) => {
        const value = after.tags[field];
        if (value === undefined || value === null || String(value).trim() === '')
          error('MISSING_FIELD', 'Missing ' + field + ' for the filename. Edit the tag or supply a custom filename.');
        return clean(value ?? '');
      });
    }
    name = name.trim();
    if (!name || name === '.' || name === '..' || name.length > 220)
      error('INVALID_NAME', 'The filename is empty or too long.');
    const extension = track.path.slice(track.path.lastIndexOf('.'));
    after.path = '/music/' + name + extension;
  }
  if (operation !== 'library-edit') {
    after.location = 'destination';
    after.status = 'processed';
    if (operation === 'move' && finalizedAt) after.finalizedAt = finalizedAt;
  }
  if (!audioFormats.includes(track.format))
    error('UNSUPPORTED_FORMAT', track.format + ' writing is not verified in this demo. This file will be excluded.');
  for (const field of ['track','tracktotal','disc','disctotal'])
    if (after.tags[field] !== '' && !/^[1-9]\d*$/.test(String(after.tags[field])))
      error('INVALID_NUMBER', field + ' must be a positive whole number or explicitly cleared.');
  if (matchNeedsReview(track, draft?.candidate))
    warnings.push({ code: 'VERSION_DIFFERENCE', message: 'The selected version has a different duration. Review before applying.' });
  const before = JSON.parse(JSON.stringify(track));
  const approvedDraft = operation === 'move' && draft?.approvedRevision === track.revision
    ? { approvedDraft: JSON.parse(JSON.stringify(draft)) } : {};
  return { id, expectedRevision: track.revision, before, after, errors, warnings, ...approvedDraft };
}

export function buildPreview(tracks, drafts, { ids, pattern, operation, finalizedAt }) {
  const byId = new Map(tracks.map(track => [track.id, track]));
  const occupied = new Map(tracks.map(track => [track.path, track.id]));
  const items = [...new Set(ids)].filter(id => byId.has(id))
    .map(id => planItem(byId.get(id), drafts[id], { pattern, operation, finalizedAt }));
  const targets = new Map();
  for (const item of items) {
    if (item.errors.every(error => error.code === 'APPROVAL_REQUIRED'))
      targets.set(item.after.path, (targets.get(item.after.path) || 0) + 1);
  }
  for (const item of items) {
    const owner = occupied.get(item.after.path);
    if ((owner && owner !== item.id) || (targets.get(item.after.path) || 0) > 1)
      item.errors.push({ code: 'NAME_CONFLICT', message: 'This destination is already used by another file. Choose a different filename.' });
  }
  return { operation, items, applicableIds: items.filter(i => !i.errors.length).map(i => i.id),
    approvalRequiredIds: items.filter(i => i.errors.length === 1 && i.errors[0].code === 'APPROVAL_REQUIRED').map(i => i.id),
    excludedIds: items.filter(i => i.errors.length).map(i => i.id) };
}

export function inboxReview(track, draft, tracks, { pattern, failure } = {}) {
  const item = buildPreview(tracks, { [track.id]: draft }, { ids: [track.id], pattern, operation: 'move' }).items[0];
  const blocker = item?.errors.find(error => error.code !== 'APPROVAL_REQUIRED');
  const failed = failure?.item.expectedRevision === track.revision &&
    failure.item.after.path === item?.after.path &&
    JSON.stringify(failure.item.after.tags) === JSON.stringify(item?.after.tags) &&
    JSON.stringify(failure.item.after.cover) === JSON.stringify(item?.after.cover);
  const reason = blocker?.message || (failed && failure.message) || undefined;
  return {
    status: reason ? 'blocked' : draft?.approvedRevision === track.revision ? 'ready' : 'review',
    reason, provider: draft?.candidate?.provider, score: draft?.candidate?.score
  };
}
