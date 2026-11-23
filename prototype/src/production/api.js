function encode(value) {
  return encodeURIComponent(value);
}

export function createAPI(getToken) {
  async function request(path, options = {}) {
    const { method = 'GET', body } = options;
    const headers = {};
    if (body !== undefined) headers['Content-Type'] = 'application/json';
    if (method !== 'GET' && getToken()) headers['X-CSRF-Token'] = getToken();
    const response = await fetch(path, {
      method, headers, body: body === undefined ? undefined : JSON.stringify(body),
    });
    if (response.status === 204) return null;
    const data = await response.json();
    if (!response.ok) throw Object.assign(new Error(data.message || 'The request failed.'), { status: response.status });
    return data;
  }
  return {
    tracks: (query, offset, limit) => request('/api/tracks?' + new URLSearchParams({ filters: JSON.stringify(query), offset, limit })),
    facets: view => request('/api/facets?view=' + encode(view)),
    track: id => request('/api/tracks/' + encode(id)),
    createScope: body => request('/api/scopes', { method: 'POST', body }),
    scope: id => request('/api/scopes/' + encode(id)),
    editScope: (id, body) => request('/api/scopes/' + encode(id), { method: 'PATCH', body }),
    scopeTracks: (id, offset, limit) => request('/api/scopes/' + encode(id) + '/tracks?' + new URLSearchParams({ offset, limit })),
    scopeMembership: (id, ids) => request('/api/scopes/' + encode(id) + '/membership', { method: 'POST', body: { ids } }),
    scopePosition: (id, track) => request('/api/scopes/' + encode(id) + '/position/' + encode(track)),
    scopeValues: id => request('/api/scopes/' + encode(id) + '/values'),
    draft: id => request('/api/drafts/' + encode(id)),
    patchDraft: (id, body) => request('/api/drafts/' + encode(id), { method: 'PATCH', body }),
    patchScope: (id, body) => request('/api/scopes/' + encode(id) + '/drafts', { method: 'PATCH', body }),
    related: (id, kind) => request('/api/tracks/' + encode(id) + '/related?' + new URLSearchParams({ kind })),
    groupScope: (id, kind) => request('/api/tracks/' + encode(id) + '/group-scope?' + new URLSearchParams({ kind }), { method: 'POST' }),
    views: () => request('/api/views'),
    saveView: (body, id) => request('/api/views' + (id ? '/' + encode(id) : ''), { method: id ? 'PUT' : 'POST', body }),
    deleteView: id => request('/api/views/' + encode(id), { method: 'DELETE' }),
    notifications: (before = 0, limit = 30) => request('/api/notifications?' + new URLSearchParams({ before, limit })),
    readNotifications: through => request('/api/notifications/read', { method: 'POST', body: { through } }),
    settings: () => request('/api/settings'),
    saveSettings: body => request('/api/settings', { method: 'PUT', body }),
    resetState: () => request('/api/reset'),
    resetWorkspace: (confirmation, generation) => request('/api/reset', { method: 'POST', body: { confirmation, generation } }),
    search: body => request('/api/searches', { method: 'POST', body }),
    candidates: (job, track, offset = 0) => request('/api/searches/' + encode(job) + '/candidates?' + new URLSearchParams({ trackId: track, offset, limit: 100 })),
    latestSearch: track => request('/api/tracks/' + encode(track) + '/search'),
    pickCandidate: (id, body) => request('/api/drafts/' + encode(id) + '/candidate', { method: 'PATCH', body }),
    createPreview: body => request('/api/previews', { method: 'POST', body }),
    preview: (id, offset = 0) => request('/api/previews/' + encode(id) + '?' + new URLSearchParams({ offset, limit: 30 })),
    nextApproval: (id, after) => request('/api/previews/' + encode(id) + '/next-approval?' + new URLSearchParams({ after })),
    renamePreview: (id, track, filename) => request('/api/previews/' + encode(id) + '/files/' + encode(track), { method: 'PATCH', body: { filename } }),
    approvePreview: (id, trackId = '') => request('/api/previews/' + encode(id) + '/approve', { method: 'POST', body: { trackId } }),
    confirmPreview: (id, version) => request('/api/previews/' + encode(id) + '/confirm', { method: 'POST', body: { version } }),
    prepareCover: (id, body) => request('/api/drafts/' + encode(id) + '/artwork', { method: 'POST', body }),
    uploadTrack(file, onProgress, signal) {
      return new Promise((resolve, reject) => {
        const request = new XMLHttpRequest();
        const abort = () => request.abort();
        if (signal.aborted) { reject(signal.reason); return; }
        request.open('POST', '/api/uploads?name=' + encode(file.name));
        request.responseType = 'json';
        request.setRequestHeader('Content-Type', 'application/octet-stream');
        request.setRequestHeader('X-CSRF-Token', getToken());
        request.upload.onprogress = event => {
          if (event.lengthComputable) onProgress(Math.floor(100 * event.loaded / event.total));
        };
        request.onload = () => {
          const data = request.response;
          if (request.status === 200 && data) resolve(data);
          else reject(Object.assign(new Error(data?.message || 'Could not upload this file. Try again.'), {
            status: request.status, code: data?.code,
          }));
        };
        request.onerror = () => reject(new Error('Connection interrupted. Try again.'));
        request.onabort = () => reject(signal.reason);
        request.onloadend = () => signal.removeEventListener('abort', abort);
        signal.addEventListener('abort', abort, { once: true });
        request.send(file);
      });
    },
    async uploadCover(file) {
      const response = await fetch('/api/covers', { method: 'POST', body: file, headers: { 'X-CSRF-Token': getToken() } });
      const data = await response.json();
      if (!response.ok) throw Object.assign(new Error(data.message), { status: response.status });
      return data;
    },
    history: offset => request('/api/history?' + new URLSearchParams({ offset, limit: 30 })),
    historyFiles: (id, offset) => request('/api/history/' + encode(id) + '/files?' + new URLSearchParams({ offset, limit: 30 })),
    undo: id => request('/api/history/' + encode(id) + '/undo', { method: 'POST' }),
    resume: id => request('/api/history/' + encode(id) + '/resume', { method: 'POST' }),
    retryPreview: id => request('/api/history/' + encode(id) + '/retry-preview', { method: 'POST' }),
    scan: root => request('/api/scans', { method: 'POST', body: { root } }),
    activeJobs: () => request('/api/jobs/active'),
    job: id => request('/api/jobs/' + encode(id)),
    cancelJob: id => request('/api/jobs/' + encode(id) + '/cancel', { method: 'POST' }),
  };
}
