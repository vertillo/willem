const KEY = 'audio-tagger-demo:v1';
const options = { location: ['all', 'incoming', 'destination'], status: ['all', 'review', 'missing', 'processed'], format: ['all', 'MP3', 'FLAC', 'M4A', 'OGG', 'OPUS', 'WAV', 'AIFF'] };

function validState(state) {
  return state && typeof state.authenticated === 'boolean' &&
    (state.theme === undefined || ['light', 'dark'].includes(state.theme)) &&
    Number.isInteger(state.page) && state.page >= 1 && state.page <= 4 &&
    Array.isArray(state.selection?.ids) && state.selection.ids.length <= 48 &&
    state.selection.ids.every(id => typeof id === 'string' && /^track-[0-9]{2}$/.test(id)) &&
    typeof state.filters?.query === 'string' && state.filters.query.length <= 500 &&
    Object.entries(options).every(([key, values]) => values.includes(state.filters[key]));
}

export function loadDemo(storage) {
  try {
    const current = JSON.parse(storage.getItem('audio-tagger-demo:v2'));
    if (current?.version === 2 && validV2(current.state)) return current.state;
    const saved = JSON.parse(storage.getItem(KEY));
    return saved?.version === 1 && validState(saved.state) ? saved.state : null;
  } catch { return null; }
}

export function saveDemo(storage, state) {
  try {
    if (state?.tracks) {
      if (!validV2(state)) return { ok: false, error: 'The demo state could not be saved. Reset the demo to start again.' };
      storage.setItem('audio-tagger-demo:v2', JSON.stringify({ version: 2, state }));
      return { ok: true };
    }
    if (!validState(state)) return { ok: false, error: 'The demo state could not be saved. Reset the demo to start again.' };
    storage.setItem(KEY, JSON.stringify({ version: 1, state }));
    return { ok: true };
  } catch {
    return { ok: false, error: 'Browser storage is unavailable. Changes will be lost when you refresh.' };
  }
}

export function resetDemo(storage) {
  try { storage.removeItem(KEY); storage.removeItem('audio-tagger-demo:v2'); } catch { /* Storage warning is shown by the caller. */ }
}

function validV2(state) {
  return state && typeof state.authenticated === 'boolean' && ['light','dark'].includes(state.theme) &&
    Array.isArray(state.tracks) && Array.isArray(state.selection?.ids) && state.filters && state.list &&
    state.drafts && Array.isArray(state.history) && state.settings && !('password' in state);
}
