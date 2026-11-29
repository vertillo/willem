<script>
  import { onMount, tick } from 'svelte';
  import Toast from '../components/Toast.svelte';
  import Icon from '../components/Icon.svelte';
  import Library from '../components/Library.svelte';
  import Editor from '../components/Editor.svelte';
  import Settings from '../components/Settings.svelte';
  import Preview from '../components/Preview.svelte';
  import History from './History.svelte';
  import Notifications from './Notifications.svelte';
  import Upload from '../components/Upload.svelte';
  import { confirmCandidate, updateDraft } from '../lib/editing.js';
  import { createAPI } from './api.js';
  import { createPages, createWorkspace, workspaceJob, workspaceRoute, workspaceURL, presentTrack, presentDraft, presentPreviewItem } from './workspace.js';

  let { session, theme, onTheme, onLock, onReset, onExpired, error: sessionError = '' } = $props();
  const api = createAPI(() => session.csrfToken);
  const selectionKey = 'willem.collection-scopes';
  function rememberedSelections() {
    try { return JSON.parse(sessionStorage.getItem(selectionKey) || '{}'); }
    catch { return {}; }
  }
  let pages = $state(createPages(rememberedSelections()));
  $effect(() => {
    const scopes = { inbox: pages.inbox.selection.id, library: pages.library.selection.id };
    try { sessionStorage.setItem(selectionKey, JSON.stringify(scopes)); } catch {}
  });
  let settings = $state(null);
  let editorRequest = 0;
  let matchRequest = 0;
  const initialRoute = workspaceRoute(window.location.pathname);
  let page = $state(initialRoute.page);
  let view = $state(initialRoute.view);
  let error = $state('');
  let routeError = $state('');
  let toast = $state(null);
  let notificationPage = $state(null);
  let notificationsLoading = $state(false);
  let notificationError = $state('');
  let unreadNotifications = $state(0);
  let badgeGeneration = 0;
  let badgeInFlight;
  let notificationRequest = 0;
  let acknowledgements = 0;
  let mounted = false;
  let revision = $state(0);
  let job = $state(null);
  let searchJob = $state(null);
  let searchStarting = $state(false);
  let searchBusy = $derived(searchStarting || ['queued', 'running'].includes(searchJob?.status));
  let matchResult = $state(null);
  let lookup = $state(null);
  let editor = $state(null);
  let preview = $state(null);
  let previewOffset = $state(0);
  let previewBusy = $state(false);
  let previewTrack = $state();
  let previewOutside = $state(0);
  let historyPage = $state(0);
  let operationHistory = $state(null);
  let drafts = $state({});
  let tab = $state('edit');
  let bulk = $state(false);
  let scopeValues = $state(null);
  let heading = $state(null);
  let saving = Promise.resolve(true);
  let saveTimer, filterTimer, returnFocus;
  let pending = [];
  let active = $derived(pages[page]);
  const workspace = createWorkspace(api, pages);

  function report(err) {
    if (err.status === 401) onExpired();
    else error = err.message;
  }

  async function refreshNotificationBadge() {
    if (!mounted || document.hidden || acknowledgements) return;
    const generation = badgeGeneration;
    if (badgeInFlight === generation) return;
    badgeInFlight = generation;
    try {
      const { unread } = await api.notifications(0, 0);
      if (mounted && generation === badgeGeneration) unreadNotifications = unread;
    } catch (err) {
      if (mounted && generation === badgeGeneration && err.status === 401) onExpired();
    } finally {
      if (badgeInFlight === generation) badgeInFlight = undefined;
    }
  }

  async function loadNotifications(before = 0, acknowledge = false) {
    const request = ++notificationRequest;
    notificationsLoading = true;
    notificationError = '';
    try {
      const data = await api.notifications(before);
      if (request !== notificationRequest) return;
      notificationPage = data;
      if (acknowledge && data.unread) {
        const generation = ++badgeGeneration;
        acknowledgements++;
        try {
          const { unread } = await api.readNotifications(data.latest);
          if (mounted && generation === badgeGeneration) unreadNotifications = unread;
        } finally {
          acknowledgements--;
        }
      } else {
        void refreshNotificationBadge();
      }
    } catch (err) {
      if (request === notificationRequest) {
        if (err.status === 401) onExpired();
        else notificationError = err.message;
      }
    } finally {
      if (request === notificationRequest) notificationsLoading = false;
    }
  }

  $effect(() => {
    if (view !== 'notifications') return;
    notificationPage = null;
    void loadNotifications(0, true);
    return () => { notificationRequest++; };
  });

  function showToast(text) { toast = { text }; }


  function recordRoute(context = {}, method = 'pushState') {
    const entry = { page, view, ...context, resetGeneration: session.resetGeneration ?? 0 };
    history[method]({ willem: entry }, '', workspaceURL(page, view, entry));
  }

  async function resolveHistory() {
    const request = ++editorRequest;
    if (!await flush() || request !== editorRequest) return;
    let stored = history.state?.willem;
    if (stored && (stored.resetGeneration ?? 0) !== (session.resetGeneration ?? 0)) {
      history.replaceState(null, '', '/inbox');
      stored = null;
    }
    const path = window.location.pathname;
    const context = stored && workspaceURL(stored.page, stored.view, stored) === path ? stored : {};
    const entry = { ...context, ...workspaceRoute(path, context.page) };
    page = entry.page;
    view = entry.view;
    routeError = '';
    editor = null;
    preview = null;
    previewOffset = 0;
    previewTrack = undefined;
    previewOutside = 0;
    if (entry.previewId) {
      try {
        const value = await api.preview(entry.previewId);
        if (request !== editorRequest) return;
        if (value.operation !== (page === 'inbox' ? 'move' : 'library-edit')) {
          routeError = 'This review belongs to a different collection.';
          return;
        }
        preview = value;
      } catch (err) {
        if (request !== editorRequest) return;
        if (err.status === 401) report(err);
        else routeError = err.message;
      }
    } else if (entry.view === 'preview') {
      routeError = 'This review link is missing its identifier.';
    } else if (entry.track) {
      await openTrack(entry.track, null, false, entry.scopeId, entry.index, entry.total, entry.bulk, entry.tab, true, entry.page);
    }
  }

  onMount(() => {
    mounted = true;
    void refreshNotificationBadge();
    const notificationTimer = setInterval(refreshNotificationBadge, 15000);
    window.addEventListener('focus', refreshNotificationBadge);
    document.addEventListener('visibilitychange', refreshNotificationBadge);
    void resolveHistory();
    for (const collection of ['inbox', 'library']) {
      if (pages[collection].selection.id) void workspace.updateScopeFilter(collection).catch(err => {
        if (err.status !== 404) report(err);
      });
    }
    api.settings().then(value => settings = value).catch(report);
    api.activeJobs().then(items => {
      if (!job) job = workspaceJob(items);
      if (!searchStarting && !searchJob) searchJob = items.find(item => item.kind === 'search') || null;
    }).catch(report);
    window.addEventListener('popstate', resolveHistory);
    return () => {
      mounted = false;
      clearInterval(notificationTimer);
      window.removeEventListener('focus', refreshNotificationBadge);
      document.removeEventListener('visibilitychange', refreshNotificationBadge);
      clearTimeout(filterTimer);
      clearTimeout(saveTimer);
      window.removeEventListener('popstate', resolveHistory);
    };
  });

  $effect(() => {
    const activeJob = job;
    if (!activeJob || !['queued', 'running', 'paused'].includes(activeJob.status)) return;
    const timer = setTimeout(async () => {
      try {
        const updated = await api.job(activeJob.id);
        if (job !== activeJob) return;
        job = updated;
        if (!['queued', 'running', 'paused'].includes(job.status)) {
          if (job.kind === 'scan') {
            if (job.status === 'failed') error = job.message || 'The library could not be scanned.';
            else if (!job.automatic || job.status !== 'complete') showToast(job.message || 'Scan finished.');
          }
          void refreshNotificationBadge();
          revision++;
          if (job.kind === 'changes') void refreshWrittenTrack();
          const finished = job;
          const active = await api.activeJobs();
          if (mounted && job === finished) job = workspaceJob(active);
        }
      } catch (err) { report(err); }
    }, 1200);
    return () => clearTimeout(timer);
  });

  async function refreshWrittenTrack() {
    const current = editor;
    if (!current || !await flush() || editor !== current) return;
    const previous = current.draft;
    try {
      const [track, draft] = await Promise.all([api.track(current.id), api.draft(current.id)]);
      if (editor !== current || current.draft !== previous || track.revision !== draft.trackRevision ||
          track.revision <= current.tracks[0].revision || track.root !== page) return;
      current.tracks = [presentTrack(track)];
      current.draft = draft;
      drafts[current.id] = presentDraft(draft);
    } catch (err) { if (editor === current) report(err); }
  }

  $effect(() => {
    const current = searchJob;
    if (searchStarting || !current || !['queued', 'running', 'paused'].includes(current.status)) return;
    const timer = setTimeout(async () => {
      try {
        const updated = await api.job(current.id);
        if (searchStarting || searchJob !== current) return;
        searchJob = updated;
        if (!['queued', 'running', 'paused'].includes(updated.status)) void refreshNotificationBadge();
        if (editor && (updated.completed !== current.completed || updated.status === 'complete')) await loadMatches(current.id, editor.id);
        if (searchJob?.id === current.id && updated.status === 'failed') {
          const message = updated.message || 'The search could not finish.';
          if (lookup?.trackId === editor?.id && lookup?.jobId === current.id) lookup.error = message;
          else error = message;
        }
      } catch (err) { report(err); }
    }, 1000);
    return () => clearTimeout(timer);
  });

  async function loadMatches(jobId, trackId) {
    const request = ++matchRequest;
    const currentEditor = editor;
    try {
      const result = await workspace.matches(jobId, trackId);
      if (result && editor === currentEditor && editor?.id === trackId && request === matchRequest) matchResult = result;
    } catch (err) {
      if (err.status !== 404) report(err);
    }
  }

  async function searchTracks(ids, query = '', fingerprint = false, selected = false, mode = 'single', sourceUrl = '') {
    if (searchBusy) return;
    const request = editorRequest;
    lookup = !selected && editor ? { trackId: editor.id, query, fingerprint, sourceUrl, error: '', jobId: '' } : null;
    const attempt = lookup;
    searchStarting = true;
    try {
      if (!await flush() || request !== editorRequest) return;
      if (selected) await workspace.selectionReady(page);
      if (request !== editorRequest) return;
      const scopeId = selected ? active.selection.id : null;
      if (!scopeId && !editor) return;
      const scope = scopeId ? { id: scopeId, ...(await api.scopeTracks(scopeId, 0, 1)) }
        : await api.createScope({ query: workspace.query(page), ids: ids || [editor.id] });
      if (request !== editorRequest) return;
      if (selected && (!scope.items.length ||
        !await openTrack(scope.items[0].id, null, true, scopeId, 0, scope.total, false, 'matches', false))) return;
      const current = editor;
      searchJob = await api.search({ scopeId: scope.id, generation: scope.generation, mode, query, fingerprint, ...(sourceUrl ? { sourceUrl } : {}) });
      if (attempt && lookup === attempt && editor === current) attempt.jobId = searchJob.id;
      if (editor === current && current) {
        matchRequest++;
        matchResult = null;
        tab = 'matches';
        current.mode = mode;
      }
    } catch (err) {
      if (attempt && lookup === attempt && attempt.trackId === editor?.id && err.status !== 401) attempt.error = err.message;
      else if (request === editorRequest || selected || err.status === 401) report(err);
    }
    finally { searchStarting = false; }
  }

  function retryLookup() {
    if (lookup?.trackId === editor?.id) {
      void searchTracks([lookup.trackId], lookup.query, lookup.fingerprint, false, 'single', lookup.sourceUrl);
    }
  }

  async function searchRow(id, trigger) {
    await openTrack(id, trigger);
    if (editor?.id === id) await searchTracks([id]);
  }

  async function pickCandidate(id, candidate) {
    const current = editor;
    if (current?.id !== id || current.pickingMatch) return;
    current.pickingMatch = true;
    saving = flush().then(async ready => {
      if (!ready || editor !== current) return ready;
      const before = current.draft;
      if (!confirmCandidate(presentDraft(before))) return true;
      const pick = version => api.pickCandidate(id, {
        jobId: candidate.jobId, candidateId: candidate.id, trackRevision: before.trackRevision, version,
      });
      const next = await pick(before.version).catch(async err => {
        if (err.status !== 409 || !before.catalogCover || before.catalogCover.id || before.catalogCover.error) throw err;
        const latest = await api.draft(id);
        if (editor !== current || latest.trackRevision !== before.trackRevision || latest.version !== before.version + 1 ||
            latest.candidateId !== before.candidateId || latest.catalogCover?.url !== before.catalogCover.url ||
            (!latest.catalogCover.id && !latest.catalogCover.error)) throw err;
        return pick(latest.version);
      });
      if (editor === current) {
        current.draft = next;
        drafts[id] = presentDraft(next);
        if (next.catalogCover && !next.catalogCover.id) void prepareCover(current, next);
      }
      revision++;
      return true;
    }).catch(err => { report(err); return true; }).finally(() => { current.pickingMatch = false; });
    await saving;
  }

  async function cancelSearch() {
    const current = searchJob;
    if (searchStarting || !current) return;
    try {
      await api.cancelJob(current.id);
      const updated = await api.job(current.id);
      if (searchJob?.id === current.id) {
        searchJob = updated;
        void refreshNotificationBadge();
      }
    } catch (err) { report(err); }
  }

  async function navigate(target, section = 'list') {
    if (!await flush()) return;
    editorRequest++;
    page = target;
    view = section;
    editor = null;
    routeError = '';
    recordRoute();
    await tick();
    (heading?.getClientRects().length ? heading : document.querySelector('#main'))?.focus();
  }

  $effect(() => {
    const target = page;
    revision;
    const scopeId = pages[target].selection.id;
    if (view === 'list' && scopeId) void workspace.refreshSelection(target).catch(err => {
      if (err.status !== 404) report(err);
      else if (pages[target].selection.id === scopeId) pages[target].selection = { id: '', selected: 0, outsideFilter: 0, ids: [] };
    });
  });

  async function readRange(range, accept) {
    const target = page;
    const result = await workspace.readRange(target, range);
    if (!result) return null;
    const accepts = () => target === page && accept(result);
    const selected = await workspace.refreshRangeSelection(target, result.items.map(item => item.id), accepts);
    return selected ? { items: result.items.map(presentTrack), total: result.total } : null;
  }

  function setFilters(field, value) {
    workspace.setFilter(page, field, value);
    clearTimeout(filterTimer);
    const target = page;
    if (field === 'query') filterTimer = setTimeout(() => workspace.updateScopeFilter(target).catch(report), 250);
    else void workspace.updateScopeFilter(target).catch(report);
  }

  async function changeSelection(id) {
    const target = page;
    try {
      await workspace.toggleSelection(target, id);
      if (pages[target].selectedOnly) revision++;
    } catch (err) { report(err); }
  }

  async function selectAll(checked) {
    try { await workspace.selectAll(page, checked); revision++; } catch (err) { report(err); }
  }

  function clearSelection() {
    active.selection = { id: '', selected: 0, outsideFilter: 0, ids: [] };
    if (active.selectedOnly) revision++;
  }

  async function openTrack(id, trigger, record = true, scopeId = null, index = 0, total = 1, editAll = false, startTab = 'edit', readMatches = true, expectedPage = null) {
    const request = ++editorRequest;
    if (!await flush() || request !== editorRequest) return;
    try {
      const requestedRevision = revision;
      let [track, draft, album, duplicates] = await Promise.all([
        api.track(id), api.draft(id), api.related(id, 'album'), api.related(id, 'duplicates'),
      ]);
      if (request !== editorRequest) return;
      if (!scopeId && active.selection.id && active.selection.ids.includes(id)) {
        const position = await api.scopePosition(active.selection.id, id);
        scopeId = active.selection.id;
        index = position.position;
        total = position.total;
      }
      if (request !== editorRequest) return;
      if (requestedRevision !== revision || track.revision !== draft.trackRevision) {
        [track, draft] = await Promise.all([api.track(id), api.draft(id)]);
        if (request !== editorRequest) return;
        if (track.revision !== draft.trackRevision) throw new Error('This file changed while opening. Try again.');
      }
      if (expectedPage && track.root !== expectedPage) {
        routeError = 'This track belongs to a different collection.';
        return false;
      }
      page = track.root;
      view = 'list';
      routeError = '';
      returnFocus = trigger || returnFocus;
      drafts = { [id]: presentDraft(draft) };
      editor = { id, tracks: [presentTrack(track)], draft, scopeId, index, total, mode: 'single',
        album: album.map(presentTrack), duplicates: duplicates.map(presentTrack) };
      if (draft.catalogCover && !draft.catalogCover.id && !draft.catalogCover.error) void prepareCover(editor, draft);
      bulk = editAll;
      tab = startTab;
      matchResult = null;
      const match = ++matchRequest;
      if (readMatches) api.latestSearch(id).then(({ jobId }) => {
        if (jobId && match === matchRequest && request === editorRequest) return loadMatches(jobId, id);
      }).catch(report);
      if (record || !expectedPage) recordRoute({ track: id, scopeId, index, total, bulk: editAll, tab: startTab }, record ? 'pushState' : 'replaceState');
      await tick();
      if (request !== editorRequest) return false;
      document.getElementById('editor-heading')?.focus({ preventScroll: true });
      return true;
    } catch (err) {
      if (request === editorRequest) {
        if (expectedPage && err.status !== 401) routeError = err.message;
        else report(err);
      }
      return false;
    }
  }

  $effect(() => {
    const scope = editor?.scopeId;
    revision;
    if (!bulk || !scope) return;
    let current = true;
    api.scopeValues(scope).then(result => {
      if (!current) return;
      scopeValues = Object.fromEntries(Object.entries(result).map(([field, item]) => [field, {
        mixed: item.mixed,
        value: field === 'compilation' ? item.value?.[0] === 'true' : (item.value || []).join('; '),
      }]));
    }).catch(report);
    return () => { current = false; };
  });

  async function editSelection() {
    const request = ++editorRequest;
    try {
      await workspace.selectionReady(page);
      if (request !== editorRequest) return;
      const fromScope = active.selection.id;
      if (!fromScope) return;
      const scope = await api.createScope({ query: workspace.query(page), fromScope });
      if (request !== editorRequest) return;
      const { items, total } = await api.scopeTracks(scope.id, 0, 1);
      if (request === editorRequest && items.length) await openTrack(items[0].id, null, true, scope.id, 0, total, total > 1);
    } catch (err) { report(err); }
  }

  async function stepEditor(direction) {
    if (!editor?.scopeId) return;
    const next = editor.index + direction;
    if (next < 0 || next >= editor.total) return;
    try {
      const current = editor;
      const { items, total } = await api.scopeTracks(current.scopeId, next, 1);
      if (items.length && editor === current) await openTrack(items[0].id, null, false, current.scopeId, next, total, false, tab);
    } catch (err) { report(err); }
  }

  async function saveAndNext() {
    if (!await flush()) return;
    if (!editor?.scopeId) { showToast('Draft saved.'); return; }
    try {
      const current = editor;
      const next = await workspace.nextReview(current.scopeId, current.index);
      if (editor !== current) return;
      if (next) await openTrack(next.track.id, null, false, current.scopeId, next.index, current.total, false, tab);
      else showToast('No more selected tracks to review.');
    } catch (err) { report(err); }
  }

  async function closeEditor() {
    if (!await flush()) return;
    editorRequest++;
    editor = null;
    recordRoute({}, 'replaceState');
    await tick();
    document.getElementById(returnFocus)?.focus({ preventScroll: true });
  }

  async function openGroup(kind) {
    if (!editor) return;
    const request = ++editorRequest;
    try {
      const scope = await api.groupScope(editor.id, kind);
      if (request !== editorRequest) return;
      const { items, total } = await api.scopeTracks(scope.id, 0, 1);
      if (request === editorRequest && items.length) await openTrack(items[0].id, null, true, scope.id, 0, total, total > 1);
    } catch (err) { report(err); }
  }

  function changeDraft({ field, value, clear }) {
    if (!editor) return;
    const mode = bulk && editor.scopeId ? 'scope' : 'track';
    const id = mode === 'scope' ? editor.scopeId : editor.id;
    pending = pending.filter(item => item.id !== id || item.field !== field);
    pending.push({ id, mode, field, value, clear });
    if (mode === 'scope' && scopeValues) scopeValues[field] = { mixed: false, value: clear ? '' : value };
    drafts[editor.id] = updateDraft(drafts[editor.id], { field, value, clear });
    clearTimeout(saveTimer);
    saveTimer = setTimeout(() => void flush(), 300);
  }

  function flush() {
    clearTimeout(saveTimer);
    if (!pending.length) return saving;
    const queued = pending;
    pending = [];
    saving = saving.then(async () => {
      const byID = Map.groupBy(queued, ({ id }) => id);
      try {
        for (const [id, entries] of byID) {
          const patch = {
            set: Object.fromEntries(entries.filter(item => !item.clear).map(item => [item.field, [String(item.value)]])),
            clear: entries.filter(item => item.clear).map(item => item.field),
          };
          if (entries[0].mode === 'scope') {
            const info = await api.scopeTracks(id, 0, 1);
            await api.patchScope(id, { ...patch, generation: info.generation });
            if (editor?.scopeId === id) reflectArtworkDraft(editor, await api.draft(editor.id));
          } else {
            const before = editor?.id === id ? editor.draft : await api.draft(id);
            const after = await api.patchDraft(id, { ...patch, trackRevision: before.trackRevision, version: before.version });
            if (editor?.id === id) reflectArtworkDraft(editor, after);
          }
          byID.delete(id);
        }
        revision++;
        return true;
      } catch (err) {
        const failed = [...byID.values()].flat();
        pending = [...failed.filter(item => !pending.some(newer => newer.id === item.id && newer.field === item.field)), ...pending];
        report(err);
        return false;
      }
    });
    return saving;
  }

  async function openPreview(ids, selected = false) {
    const request = editorRequest;
    if (!await flush() || request !== editorRequest) return;
    try {
      if (selected) await workspace.selectionReady(page);
      if (request !== editorRequest) return;
      const scopeId = selected ? active.selection.id : (page === 'inbox' || bulk ? editor?.scopeId : null);
      if (selected && !scopeId) return;
      const scope = scopeId ? await api.scope(scopeId) : await api.createScope({ query: workspace.query(page), ids });
      if (request !== editorRequest) return;
      const next = await api.createPreview({ scopeId: scope.id, operation: page === 'inbox' ? 'move' : 'library-edit' });
      if (request !== editorRequest) return;
      ++editorRequest;
      preview = next;
      previewOutside = scope.outsideFilter;
      previewOffset = 0;
      previewTrack = undefined;
      view = 'preview';
      recordRoute({ previewId: preview.id });
    } catch (err) { report(err); }
  }

  function displayPreview(value) {
    const items = value.items.map(presentPreviewItem);
    return { ...value, items, approvalRequiredIds: items.filter(item => item.errors.length === 1 && item.errors[0].code === 'APPROVAL_REQUIRED').map(item => item.id),
      applicableIds: items.filter(item => !item.errors.length).map(item => item.id),
      excludedIds: items.filter(item => item.errors.length).map(item => item.id) };
  }

  async function changePreview(callback) {
    if (!preview || previewBusy) return;
    previewBusy = true;
    try {
      const id = preview.id;
      const request = editorRequest;
      const offset = previewOffset;
      const stillCurrent = () => view === 'preview' && preview?.id === id && request === editorRequest;
      const updated = await callback(id, offset, stillCurrent);
      if (!updated && stillCurrent()) {
        const next = await api.preview(id, offset);
        if (stillCurrent()) preview = next;
      }
    } catch (err) { report(err); }
    finally { previewBusy = false; }
  }

  async function approvePreview(track) {
    await changePreview(async (id, offset, stillCurrent) => {
      await api.approvePreview(id, track);
      if (stillCurrent()) {
        const next = track ? await workspace.nextApproval(id, offset, track) : { preview: await api.preview(id, offset), offset };
        if (!stillCurrent()) return true;
        previewOffset = next.offset;
        if (track || !next.preview.needsApproval) previewTrack = next.trackId ?? null;
        preview = next.preview;
        await tick();
        if (stillCurrent()) document.getElementById(previewTrack ? 'preview-summary-' + previewTrack : 'preview-summary')?.focus();
        return true;
      }
    });
  }

  async function turnPreview(direction) {
    await changePreview(async (id, offset, stillCurrent) => {
      const target = offset + 30 * direction;
      const next = await api.preview(id, target);
      if (stillCurrent()) {
        preview = next;
        previewOffset = target;
        previewTrack = undefined;
      }
      return true;
    });
  }

  async function backFromPreview() {
    const request = ++editorRequest;
    view = 'list';
    if (editor) {
      const updated = await api.draft(editor.id).catch(report);
      if (request !== editorRequest) return;
      if (updated) {
        editor.draft = updated;
        drafts[editor.id] = presentDraft(updated);
      }
    }
    recordRoute(editor ? { track: editor.id, scopeId: editor.scopeId, index: editor.index, total: editor.total, bulk, tab } : {}, 'replaceState');
    await tick();
    document.getElementById('editor-heading')?.focus({ preventScroll: true });
  }

  async function applyPreview() {
    if (previewBusy) return;
    previewBusy = true;
    error = '';
    try {
      const request = editorRequest;
      job = await api.confirmPreview(preview.id, preview.version);
      if (request !== editorRequest) return;
      ++editorRequest;
      page = preview.operation === 'move' ? 'inbox' : 'library';
      view = 'list';
      recordRoute({}, 'replaceState');
      revision++;
      editor = null;
      await tick();
      document.querySelector('.library-heading h1')?.focus({ preventScroll: true });
    } catch (err) { report(err); }
    finally { previewBusy = false; }
  }

  async function refreshHistory(offset = historyPage) {
    try {
      operationHistory = await api.history(offset);
      historyPage = offset;
    } catch (err) { report(err); }
  }

  $effect(() => {
    if (view === 'history') void refreshHistory(historyPage);
  });

  $effect(() => {
    const undoPending = operationHistory?.batches.some(batch => batch.undoStatus === 'running');
    const historyPending = view === 'history' && operationHistory?.batches.some(batch => ['queued', 'running'].includes(batch.status));
    if (!undoPending && !historyPending) return;
    const timer = setTimeout(async () => {
      await refreshHistory();
      revision++;
      if (undoPending) void refreshWrittenTrack();
    }, 1000);
    return () => clearTimeout(timer);
  });

  async function historyAction(action, id) {
    try {
      await api[action](id);
      await refreshHistory();
    } catch (err) { report(err); }
  }

  async function retryPreview(id) {
    try {
      const request = editorRequest;
      const next = await api.retryPreview(id);
      if (request !== editorRequest) return;
      ++editorRequest;
      preview = next;
      previewTrack = undefined;
      previewOutside = 0;
      previewOffset = 0;
      page = preview.operation === 'move' ? 'inbox' : 'library';
      view = 'preview';
      recordRoute({ previewId: preview.id });
    } catch (err) { report(err); }
  }

  function saveCover(load, scopeId = null, keepOriginalCover = false) {
    const current = editor;
    if (!current) return Promise.resolve();
    const pending = flush();
    const update = pending.then(async ready => {
      if (!ready) return false;
      const coverId = await load();
      let draft;
      if (scopeId) {
        const scope = await api.scope(scopeId);
        await api.patchScope(scopeId, { coverId, generation: scope.generation });
        draft = await api.draft(current.id);
      } else {
        const before = current.draft;
        const { trackRevision, version } = before;
        const patch = { trackRevision, version, coverId, keepOriginalCover };
        try {
          draft = await api.patchDraft(current.id, patch);
        } catch (err) {
          if (err.status !== 409 || !before.catalogCover || before.catalogCover.id || before.catalogCover.error) throw err;
          const latest = await api.draft(current.id);
          if (latest.trackRevision !== trackRevision || latest.version !== version + 1 || latest.candidateId !== before.candidateId ||
              latest.coverId !== before.coverId || !latest.catalogCover || (!latest.catalogCover.id && !latest.catalogCover.error)) throw err;
          draft = await api.patchDraft(current.id, { ...patch, version: latest.version });
        }
      }
      current.draft = draft;
      if (editor === current) drafts[current.id] = presentDraft(draft);
      revision++;
      return true;
    });
    saving = update.catch(err => { report(err); return true; });
    return update;
  }

  function reflectArtworkDraft(current, draft) {
    current.draft = draft;
    const { cover, catalogCover } = presentDraft(draft);
    drafts[current.id] = { ...drafts[current.id], cover, catalogCover };
  }

  async function prepareCover(current, before) {
    const { trackRevision, version, candidateId } = before;
    if (current.coverPreparing === version) return;
    current.coverPreparing = version;
    try {
      const next = await api.prepareCover(current.id, { trackRevision, version, candidateId });
      if (editor === current && current.draft.version === version) {
        reflectArtworkDraft(current, next);
      }
      revision++;
    } catch (err) {
      if (err.status === 409 && editor === current && current.draft.version === version) {
        const latest = await api.draft(current.id).catch(() => null);
        if (latest && editor === current && current.draft.version === version) {
          if (latest.candidateId === candidateId) reflectArtworkDraft(current, latest);
          else {
            current.draft = latest;
            drafts[current.id] = presentDraft(latest);
          }
          revision++;
        }
      }
      if (err.status === 409 && editor === current && current.draft.version > version &&
          current.draft.candidateId === candidateId && current.draft.catalogCover &&
          !current.draft.catalogCover.id && !current.draft.catalogCover.error) {
        void prepareCover(current, current.draft);
      } else if (err.status !== 409) report(err);
    } finally {
      if (current.coverPreparing === version) current.coverPreparing = undefined;
    }
  }

  async function retryCover() {
    const current = editor;
    if (await flush() && current && editor === current) await prepareCover(current, current.draft);
  }

  function keepOriginalCover() {
    return saveCover(() => undefined, null, true);
  }

  function coverDraft(file, ids) {
    if (!file || !ids.includes(editor?.id)) return;
    return saveCover(async () => (await api.uploadCover(file)).coverId, bulk ? editor?.scopeId : null);
  }

  async function saveSettings(data) {
    try { settings = await api.saveSettings(data); revision++; showToast('Settings saved.'); } catch (err) { report(err); }
  }

  async function scan() {
    try { job = await api.scan(page); } catch (err) { report(err); }
  }

  async function cancel() {
    try { await api.cancelJob(job.id); job = await api.job(job.id); } catch (err) { report(err); }
  }

  async function lock() { if (await flush()) await onLock(); }
</script>

<svelte:head>
  <title>{view === 'upload' ? 'Upload' : view === 'settings' ? 'Settings' : view === 'history' ? 'History' : view === 'notifications' ? 'Notifications' :
    view === 'preview' ? (page === 'inbox' ? 'Review move' : 'Review changes') : page === 'inbox' ? 'Inbox' : 'Music library'} · willem</title>
</svelte:head>

<div class="app-shell production-shell">
  <aside class="sidebar">
    <div class="workspace-brand">
      <a class="brand" href="/" aria-label="willem home"><Icon name="audio" size={27}/><span>willem</span></a>
      <div class="brand-actions">
        <button class="icon-button" aria-label={theme === 'light' ? 'Switch to dark mode' : 'Switch to light mode'} onclick={onTheme}><Icon name={theme === 'light' ? 'moon' : 'sun'}/></button>
        <button class="icon-button" aria-label="Sign out" onclick={lock}><Icon name="logout"/></button>
      </div>
    </div>
    <nav aria-label="Main navigation">
      <button class="collection-nav" class:active={page === 'inbox' && ['list', 'preview'].includes(view)} aria-current={page === 'inbox' && ['list', 'preview'].includes(view) ? 'page' : undefined} aria-label="Inbox" onclick={() => navigate('inbox')}><Icon name="inbox"/><span>Inbox</span></button>
      <button class="collection-nav" class:active={page === 'library' && ['list', 'preview'].includes(view)} aria-current={page === 'library' && ['list', 'preview'].includes(view) ? 'page' : undefined} aria-label="Music library" onclick={() => navigate('library')}><Icon name="folder"/><span>Music library</span><span class="short-label" aria-hidden="true">Library</span></button>
      <button class="collection-nav" class:active={view === 'upload'} aria-current={view === 'upload' ? 'page' : undefined} aria-label="Upload" onclick={() => navigate(page, 'upload')}><Icon name="upload"/><span>Upload</span></button>
      <button class:active={view === 'history'} aria-current={view === 'history' ? 'page' : undefined} aria-label="History" onclick={() => navigate(page, 'history')}><Icon name="reset"/><span>History</span></button>
      <button class="notification-nav" class:active={view === 'notifications'} aria-current={view === 'notifications' ? 'page' : undefined}
        aria-label={unreadNotifications ? 'Notifications, ' + unreadNotifications + ' unread' : 'Notifications'}
        onclick={() => navigate(page, 'notifications')}>
        <Icon name="bell"/><span>Notifications</span><span class="short-label" aria-hidden="true">Alerts</span>
        {#if unreadNotifications}<span class="notification-badge" aria-hidden="true">{unreadNotifications > 99 ? '99+' : unreadNotifications}</span>{/if}
      </button>
      <button class:active={view === 'settings'} aria-current={view === 'settings' ? 'page' : undefined} aria-label="Settings" onclick={() => navigate(page, 'settings')}><Icon name="settings"/><span>Settings</span></button>
    </nav>
    <div class="sidebar-bottom"><button onclick={lock}><Icon name="logout" size={17}/>Sign out</button></div>
  </aside>
  <div class="main-column">
    <header class="topbar"><strong tabindex="-1" bind:this={heading}>Your music, in order.</strong><div>
      <button class="icon-button" aria-label={theme === 'light' ? 'Switch to dark mode' : 'Switch to light mode'} onclick={onTheme}><Icon name={theme === 'light' ? 'moon' : 'sun'}/></button>
    </div></header>
    <main id="main" class="workspace" tabindex="-1">
      {#if error || sessionError}<p class="message error" role="alert">{error || sessionError}<button onclick={() => { error = ''; void flush(); }}>Dismiss</button></p>{/if}
      {#if job && ['running', 'queued', 'paused'].includes(job.status)}
        <p class="message" role="status">{job.kind==='scan'?'Library scan':'File operation'} {job.status}{#if job.message} · {job.message}{/if}
          <button onclick={cancel}>{job.kind==='scan'?'Cancel scan':'Stop before next file'}</button>
          {#if (job.kind === 'changes' && view === 'list') || (job.kind === 'scan' && job.status === 'paused' && job.message?.startsWith('Waiting for'))}<button onclick={() => navigate(page, 'history')}>View details</button>{/if}
        </p>
      {/if}
      {#if searchJob && ['running', 'queued', 'paused'].includes(searchJob.status) && !editor}
        <p class="message" role="status">Finding matches · {searchJob.completed} of {searchJob.total}<button onclick={cancelSearch}>Cancel search</button></p>
      {/if}
      {#if routeError}
        <p role="alert" class="message error">{routeError}</p>
        <a href={workspaceURL(page, 'list')}>Back to {page === 'inbox' ? 'Inbox' : 'Music Library'}</a>
      {:else if view === 'preview' && preview}
        <Preview preview={displayPreview(preview)} drafts={Object.fromEntries(preview.items.map(item => [item.id,{ ...presentDraft(item.draft), filenameOverride: item.filename }]))}
          bulkApprovalIds={[]} outsideCount={previewOutside} busy={previewBusy}
          remote={{ ...preview, openTrack: previewTrack, offset: previewOffset, turn: turnPreview }}
          onBack={backFromPreview} onApply={applyPreview}
          onFilename={(track,filename)=>changePreview(id=>api.renamePreview(id,track,filename))}
          onApprove={approvePreview}/>
      {:else if view === 'preview'}
        <p role="status" class="message">Loading review…</p>
      {:else if view === 'upload'}
        <Upload onUpload={api.uploadTrack} {onExpired} onOpenInbox={() => navigate('inbox')}/>
      {:else if view === 'settings' && settings}
        <Settings {settings} production onSave={saveSettings} {onReset}/>
      {:else if view === 'notifications'}
        <Notifications data={notificationPage} loading={notificationsLoading} error={notificationError}
          onPage={loadNotifications} onRefresh={() => loadNotifications()} onHistory={() => navigate(page, 'history')}/>
      {:else if view === 'history' && operationHistory}
        <History history={operationHistory} page={historyPage} onPage={refreshHistory}
          onUndo={id => historyAction('undo', id)} onResume={id => historyAction('resume', id)}
          onCancel={id => historyAction('cancelJob', id)} onRetry={retryPreview} onOpen={openTrack}
          loadFiles={(id,offset)=>api.historyFiles(id,offset).catch(report)}/>
      {:else}
        <div class="library-layout" class:editing={!!editor}>
          {#key page}
            <Library {page} readRange={readRange} filters={active.filters} sort={active.sort} direction={active.direction}
              reviewById={{}} selection={active.selection} selectedOnly={active.selectedOnly}
              onSelectedOnly={enabled => workspace.setSelectedOnly(page, enabled)}
              list={active.list} remoteTotal={active.total} refreshKey={revision} busy={false} onFilters={setFilters}
              onScan={scan} scanning={job?.kind === 'scan' && ['queued', 'running', 'paused'].includes(job.status)}
              selectionLocked={!!editor?.scopeId}
              onSelection={clearSelection} onSelectAll={selectAll} onToggle={changeSelection}
              onList={change => workspace.setPosition(page, change)}
              onEditTrack={openTrack} onEditSelection={editSelection} onMove={() => openPreview([], true)} onFindTrack={searchBusy ? null : searchRow} onFindMatches={searchBusy ? null : () => searchTracks(null, '', false, true)}/>
          {/key}
          {#if editor}{#key editor.id}
            <Editor tracks={editor.tracks} {drafts} editor={{ ids: [editor.id], activeId: editor.id, mode: editor.mode }}
              inbox={page === 'inbox'} production bind:tab bind:bulk
              search={matchResult || searchJob || searchStarting ? { ...matchResult, status: searchStarting ? 'queued' : searchJob?.status, cursor: searchStarting ? 0 : searchJob?.completed, total: searchStarting ? 0 : searchJob?.total } : null}
              lookup={lookup?.trackId === editor.id ? lookup : null} onRetry={retryLookup}
              onSearch={searchTracks} onPick={pickCandidate} pickingMatch={editor.pickingMatch} onCancelSearch={searchStarting ? null : cancelSearch} onCover={coverDraft} onRetryCover={retryCover} onKeepOriginalCover={keepOriginalCover} coverPreparing={editor.coverPreparing !== undefined} onPreview={openPreview}
              remoteNavigation={{ index: editor.index, step: stepEditor }} scopeCount={editor.total} {scopeValues}
              albumGroup={editor.album} duplicates={editor.duplicates}
              onClose={closeEditor} onActive={openTrack} onOpenFile={openTrack} onNext={saveAndNext}
              onChange={changeDraft} onMode={mode => editor.mode = mode} onGroup={openGroup}/>
          {/key}{/if}
        </div>
      {/if}
    </main>
  </div>
</div>

<Toast message={toast} onDismiss={() => toast = null}/>
