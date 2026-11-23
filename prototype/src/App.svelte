<script>
  import { onMount, tick, untrack } from 'svelte';
  import Toast from './components/Toast.svelte';
  import Icon from './components/Icon.svelte';
  import Library from './components/Library.svelte';
  import Editor from './components/Editor.svelte';
  import Preview from './components/Preview.svelte';
  import Settings from './components/Settings.svelte';
  import History from './components/History.svelte';
  import { buildPreview, inboxReview } from './lib/preview.js';
  import { readCover } from './lib/covers.js';
  import { createDemoState,readScaleRange,demoCandidates,applyScenario } from './lib/demo.js';
  import { createDraft,updateDraft,chooseCandidate,confirmCandidate,approvalSummary,approveDraft,groupSelection,mapAlbum } from './lib/editing.js';
  import { queryRange,matchingIds,defaultFilters,pageLocations,pageSorts,defaultSortDirection,reconcilePageSelections,nearestTrackId,nextReviewId,reviewGroup,duplicateCandidates } from './lib/library.js';
  import { loadDemo,saveDemo,resetDemo } from './lib/persistence.js';
  import { createBatch,reserveHistory,stepBatch,cancelBatch,undoLatest,retryScope } from './lib/operations.js';
  let { storageKind = 'localStorage', home = '/' } = $props();
  let storage;try { storage=untrack(() => window[storageKind]); } catch { storage=null; }
  const initialTheme=matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light';
  const loadWarnings=[];
  const saved=loadDemo(storage,message=>loadWarnings.push(message));
  const scale=new URLSearchParams(location.search).get('scale')==='100000';
  const freshDemo = createDemoState(saved?.theme || initialTheme);
  function quickFilters(page, filters) {
    return { ...defaultFilters(page), query: filters.query,
      ...(page === 'inbox' ? { status: filters.status } : {}) };
  }
  for (const page of ['inbox', 'library']) {
    if (saved) saved.pages[page].filters = quickFilters(page, saved.pages[page].filters);
    if (saved?.pages[page].sort === 'review') saved.pages[page].sort = 'arrival';
  }
  let state = $state(scale ? { ...freshDemo, authenticated: saved?.authenticated ?? false, page: 'library' } : saved ?? freshDemo);
  let toast = $state(null);
  let password=$state(''),loginError=$state(''),storageError=$state(''),notice=$state(loadWarnings.join(' '));
  let heading=$state(), editorSession=$state(0), listSession=$state(0);
  let reviewOrder = $state(null);
  let selectedOnly = $state({ inbox: false, library: false });
  let editorOpener = $state();
  let editorTab = $state('edit');
  let editorBulk = $state(untrack(() => state.editor.ids.length > 1));
  let context = $derived(state.pages[state.page]);
  let inbox = $derived(state.page === 'inbox');
  let busy = $derived(!!state.pendingBatch || state.pendingSearch?.status === 'running');
  let reviewById = $derived.by(() => {
    const failures = new Map();
    for (const batch of [...state.history, state.pendingBatch].filter(Boolean)) {
      for (const item of batch.items) {
        if (batch.results[item.id] === 'failed') failures.set(item.id, { item, message: batch.errors[item.id] });
        if (batch.results[item.id] === 'applied') failures.delete(item.id);
      }
    }
    return Object.fromEntries(state.tracks.filter(track => track.location === 'incoming')
      .map(track => [track.id, inboxReview(track, state.drafts[track.id], state.tracks,
        { pattern: state.settings.pattern, failure: failures.get(track.id) })]));
  });
  let direction = $derived(context.direction || defaultSortDirection(context.sort));
  let query = $derived({ page: state.page, filters: context.filters, sort: context.sort, direction, reviewById });
  let ids = $derived(matchingIds(state.tracks, query));
  let listQuery = $derived(selectedOnly[state.page] ? { ...query, selectedIds: context.selection.ids } : query);
  let listIds = $derived(listQuery === query ? ids : matchingIds(state.tracks, listQuery));
  let editorScope = $derived({ ...state.editor, ids: selectedReviewOrder(state.editor.ids) });
  let activeTrack = $derived(state.tracks.find(t => t.id === state.editor.activeId));
  let previewScope = $derived(state.previewScope || { ids: state.editor.ids, operation: inbox ? 'move' : 'library-edit' });
  let preview = $derived(state.view === 'preview' ? buildPreview(state.tracks, state.drafts, {
    ...previewScope, pattern: state.settings.pattern
  }) : null);
  let outsidePreview = $derived(previewScope.ids.filter(id => !ids.includes(id)).length);
  let bulkApprovalIds = $derived(preview?.operation === 'move'
    ? approvalSummary(state.tracks, state.drafts, preview.approvalRequiredIds).eligibleIds : []);
  $effect(() => {
    const root = document.documentElement;
    root.dataset.theme = state.theme;
    const rail = getComputedStyle(root).getPropertyValue('--rail').trim();
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', rail);
  });
  $effect(()=>{if(scale)return;const result=saveDemo(storage,$state.snapshot(state));storageError=result.ok?'':result.error;});
  async function signIn(event){event.preventDefault();if(password==='demo'){state.authenticated=true;password='';loginError='';await tick();heading?.focus();}else loginError='Incorrect password. Use demo for this prototype.';}
  function resetPosition() {
    context.list = { scrollTop: 0, loadedCount: 12, anchorId: null };
  }
  function setFilter(key, value) {
    if (key === 'reset') {
      context.filters = defaultFilters(state.page);
      context.sort = pageSorts[state.page][0];
    } else if (key === 'sort') {
      context.direction = context.sort === value ? (direction === 'asc' ? 'desc' : 'asc') : defaultSortDirection(value);
      context.sort = value;
    } else context.filters[key] = value;
    resetPosition();
  }
  function ensureDrafts(ids){for(const id of ids){const track=state.tracks.find(t=>t.id===id);if(track&&!state.drafts[id])state.drafts[id]=createDraft(track);}}
  function navigationEntry(back = false, scrollY = window.scrollY) {
    const { filters, sort, selection, list, direction } = context;
    return { page: state.page, view: state.view, editor: $state.snapshot(state.editor),
      previewScope: state.view === 'preview' ? $state.snapshot(previewScope) : undefined,
      reviewOrder: $state.snapshot(reviewOrder), editorTab, editorBulk, editorOpener, scrollY, back,
      listContext: $state.snapshot({ filters, sort, selection, list, direction }) };
  }
  function rememberNavigation() {
    if (scale || !state.authenticated) return;
    history.replaceState({ willem: navigationEntry(history.state?.willem?.back) }, '');
  }
  function revealEditorActions() {
    const footer = document.querySelector('.editor-footer');
    const bounds = footer?.getBoundingClientRect();
    if (bounds && (bounds.top < 0 || bounds.bottom > innerHeight)) footer.scrollIntoView({ block: 'nearest' });
  }
  async function focusView(scrollY = 0) {
    await tick();
    window.scrollTo(0, scrollY);
    const editorHeading = state.view === 'library' && document.getElementById('editor-heading');
    if (editorHeading) revealEditorActions();
    const h = editorHeading || document.querySelector('#main h1');
    if (h) { h.tabIndex = -1; h.focus({ preventScroll: true }); }
  }
  function restoreNavigation(entry) {
    const { page, view, editor, previewScope: scope } = entry;
    if (!Object.hasOwn(pageLocations, page) || !['library','preview','history','settings'].includes(view)) return;
    const tracks = state.tracks.filter(track => track.location === pageLocations[page]);
    const trackIds = new Set(tracks.map(track => track.id));
    const editorIds = editor.ids.filter(id => trackIds.has(id));
    state.page = page;
    if (entry.listContext) {
      const { filters, sort, selection, list, direction } = entry.listContext;
      const pageState = state.pages[page];
      pageState.filters = quickFilters(page, filters);
      pageState.sort = sort === 'review' ? 'arrival' : sort;
      pageState.direction = direction;
      pageState.selection.ids = selection.ids.filter(id => trackIds.has(id));
      pageState.list = { ...list, anchorId: trackIds.has(list.anchorId) ? list.anchorId : null };
      listSession++;
    }
    state.editor = { ids: editorIds, activeId: editorIds.includes(editor.activeId) ? editor.activeId : null, mode: editor.mode };
    reviewOrder = entry.reviewOrder?.filter(id => trackIds.has(id)) ?? null;
    editorTab = entry.editorTab;
    editorBulk = entry.editorBulk && editorIds.length > 1;
    editorOpener = entry.editorOpener;
    editorSession++;
    const scopeIds = scope?.ids.filter(id => trackIds.has(id));
    if (scopeIds?.length) state.previewScope = { ids: scopeIds, operation: scope.operation };
    else delete state.previewScope;
    state.view = view === 'preview' && !scopeIds?.length ? 'library' : view;
  }
  onMount(() => {
    if (scale) return;
    history.scrollRestoration = 'manual';
    const initial = history.state?.willem;
    if (initial && state.authenticated) {
      restoreNavigation(initial);
      focusView(initial.scrollY);
    }
  });
  $effect(() => {
    if (scale || !state.authenticated) return;
    // Editor changes must survive a reload before the list position settles.
    state.editor.activeId; editorTab; editorBulk; editorOpener;
    untrack(rememberNavigation);
  });
  $effect(() => {
    if (scale || !state.authenticated) return;
    // Scroll events can arrive every frame. Save the settled list position as one update.
    const entry = navigationEntry(history.state?.willem?.back);
    const timer = setTimeout(() => history.replaceState({ willem: { ...entry, scrollY: window.scrollY } }, ''), 200);
    return () => clearTimeout(timer);
  });
  function popNavigation(event) {
    if (scale || !state.authenticated || !event.state?.willem) return;
    restoreNavigation(event.state.willem);
    focusView(event.state.willem.scrollY);
  }
  function navigate(view, update, replace = false) {
    if (!update && !replace && state.view === view) return;
    rememberNavigation();
    update?.();
    state.view = view;
    if (!scale) {
      const entry = { willem: navigationEntry(view === 'preview' && !replace, 0) };
      if (replace) history.replaceState(entry, '');
      else history.pushState(entry, '');
    }
    focusView();
  }
  function openPage(page) {
    if (state.view === 'library' && state.page === page && !state.editor.activeId) return;
    navigate('library', () => {
      state.page = page;
      state.editor = { ids: [], activeId: null, mode: 'single' };
      editorOpener = undefined;
      reviewOrder = null;
      delete state.previewScope;
    });
  }
  async function focusEditor(){
    await tick();
    const phone = matchMedia('(max-width: 760px)').matches;
    document.querySelector('.editor-body')?.scrollTo({ top: 0 });
    document.getElementById('editor-heading')?.focus({ preventScroll: !phone });
    revealEditorActions();
  }
  async function closeEditor(){
    const id=state.editor.activeId;state.editor.activeId=null;reviewOrder=null;await tick();
    const opener = document.getElementById(editorOpener);
    editorOpener = undefined;
    const target = opener?.getClientRects().length && !opener.disabled ? opener : document.getElementById('track-select-'+id)||document.querySelector('#main h1');
    target?.focus({ preventScroll: !matchMedia('(max-width: 760px)').matches });
  }
  function selectedReviewOrder(selectionIds = context.selection.ids) {
    const selected = new Set(selectionIds);
    const visible = new Set(ids);
    return [...ids.filter(id => selected.has(id)), ...selectionIds.filter(id => !visible.has(id))];
  }
  function editTracks(trackIds, { mode = 'single', continuing = false, activeId = trackIds[0], bulk = trackIds.length > 1 } = {}) {
    if (state.pendingBatch || !trackIds.length) return;
    if (!continuing) {
      editorOpener = undefined;
      reviewOrder = selectedReviewOrder();
    }
    ensureDrafts(trackIds);
    state.editor = { ids: [...trackIds], activeId, mode };
    editorTab = state.pendingSearch?.status === 'running' ? 'matches' : 'edit';
    editorBulk = bulk;
    editorSession++;
  }
  function openTrack(id, opener, trackIds = [id]) {
    editTracks(trackIds, { activeId: id, bulk: false });
    editorOpener = opener;
    focusEditor();
  }
  function editRowTrack(id, opener) {
    openTrack(id, opener, context.selection.ids.includes(id) ? selectedReviewOrder() : [id]);
  }
  function editSelection() { editTracks(selectedReviewOrder(), { bulk: false }); focusEditor(); }
  function saveAndNext() {
    if (busy || !activeTrack || !checkpoint($state.snapshot(state))) return;
    reviewOrder ??= selectedReviewOrder();
    const next = nextReviewId(context.selection.ids, activeTrack.id, reviewById, reviewOrder);
    if (next) {
      notice = '';
      if (state.editor.ids.includes(next)) {
        state.editor.activeId = next;
        editorTab = 'edit';
      } else editTracks([next], { continuing: true });
      focusEditor();
    } else toast = { text: 'No more selected tracks to review.' };
  }
  function editGroup(kind) {
    if (!activeTrack || !inbox || busy) return;
    const activeId = activeTrack.id;
    const group = reviewGroup(state.tracks, activeTrack, kind);
    const members = [activeId, ...group.map(track => track.id).filter(id => id !== activeId)];
    context.selection.ids = members;
    editTracks(selectedReviewOrder(), { activeId, mode: kind === 'album' ? 'album' : 'single' });
    focusEditor();
  }
  function openFile(id) {
    const track = state.tracks.find(item => item.id === id);
    if (!track || state.pendingBatch) return;
    const page = track.location === 'incoming' ? 'inbox' : 'library';
    notice = '';
    if (state.view === 'library' && state.page === page) return openTrack(id);
    navigate('library', () => {
      state.page = page;
      editTracks([id]);
    });
  }
  function openPreview(ids, operation = inbox ? 'move' : 'library-edit') {
    if (busy || !ids.length) return;
    navigate('preview', () => {
      const page = operation === 'move' ? 'inbox' : 'library';
      if (state.page !== page || state.view === 'history') {
        state.page = page;
        state.editor = { ids: [], activeId: null, mode: 'single' };
        reviewOrder = null;
      }
      state.previewScope = { ids: [...ids], operation };
    });
  }
  function backFromPreview() {
    if (history.state?.willem?.back) history.back();
    else navigate('library', () => { delete state.previewScope; }, true);
  }
  function approve(trackId) {
    if (busy || preview?.operation !== 'move') return;
    const individual = trackId !== undefined;
    const scope = individual ? preview.approvalRequiredIds.filter(id => id === trackId) : bulkApprovalIds;
    const summary = approvalSummary(state.tracks, state.drafts, scope, { individual });
    if (!summary.eligibleIds.length) return;
    const next = $state.snapshot(state);
    for (const id of summary.eligibleIds)
      next.drafts[id] = approveDraft(next.tracks.find(track => track.id === id), next.drafts[id]);
    if (!checkpoint(next)) return;
    const count = summary.eligibleIds.length;
    notice = `Metadata approved for ${count} ${count === 1 ? 'track' : 'tracks'}.`;
  }
  function changeTags({ids,field,value,clear}){ensureDrafts(ids);for(const id of ids)state.drafts[id]=updateDraft(state.drafts[id],{field,value,clear});}
  function pick(id, candidate) {
    ensureDrafts([id]);
    const draft = state.drafts[id];
    if (confirmCandidate(draft)) state.drafts[id] = chooseCandidate(draft, candidate, true);
  }
  function keepOriginalCover() {
    const id = activeTrack.id;
    ensureDrafts([id]);
    state.drafts[id] = updateDraft(state.drafts[id], { field: 'cover', value: activeTrack.cover });
  }
  function beginSearch(ids,query='',fingerprint=false){if(state.pendingBatch||!ids.length){notice='Finish or cancel the current operation first.';return;}ensureDrafts(ids);state.pendingSearch={ids:[...ids],cursor:0,status:'running',query,fingerprint,mode:state.editor.mode,providers:[...state.settings.providers],candidatesById:{}};}
  function findSelection() {
    if (busy || !context.selection.ids.length) return;
    editTracks(selectedReviewOrder());
    focusEditor();
    editorTab = 'matches';
    beginSearch(state.editor.ids);
  }
  function findTrack(id, opener) {
    if (busy) return;
    openTrack(id, opener);
    editorTab = 'matches';
    beginSearch([id]);
  }
  async function changeCover(file,ids){if(file===undefined)return;const cover=file===null?null:await readCover(file);ensureDrafts(ids);for(const id of ids)state.drafts[id]=updateDraft(state.drafts[id],{field:'cover',value:cover});}
  function filename(id,value){ensureDrafts([id]);const draft={...state.drafts[id]};if(value==='')delete draft.filenameOverride;else draft.filenameOverride=value;state.drafts[id]=draft;}
  function checkpoint(next){
    const result=saveDemo(storage,next);
    if(!result.ok){storageError=result.error;notice='Checkpoint could not be saved. No next file was changed.';return false;}
    state=next;return true;
  }
  function reanchorAfterChange(next, page) {
    const { filters, sort, list } = next.pages[page];
    if (!list.anchorId) return;
    const options = { page, filters, sort, reviewById };
    const before = matchingIds(state.tracks, options);
    const after = matchingIds(next.tracks, options);
    list.anchorId = nearestTrackId(before, after, list.anchorId);
  }
  function applyChanges(){
    if(state.pendingBatch||state.pendingSearch?.status==='running'){notice='Finish or cancel the current operation first.';return;}
    const finalizedAt = new Date().toISOString();
    const fresh = buildPreview(state.tracks, state.drafts, {
      ...previewScope, pattern: state.settings.pattern, finalizedAt
    });
    if(!fresh.applicableIds.length)return;
    const batch=createBatch(fresh,{id:crypto.randomUUID(),createdAt:finalizedAt});
    const reservation=reserveHistory(state.history,batch);
    if(!reservation.ok){notice=reservation.error;return;}
    const next=$state.snapshot(state);next.history=reservation.history;next.pendingBatch=batch;
    if(next.pendingSearch?.status==='paused')next.pendingSearch.status='cancelled';
    if(!checkpoint(next))return;
    navigate('history');
    if(reservation.prunedIds.length)notice=reservation.prunedIds.length+' older batches were removed to reserve undo history. Their undo is no longer available.';
  }
  function resume(kind){
    if(kind==='batch'&&state.pendingSearch?.status==='running'||kind==='search'&&state.pendingBatch){notice='Only one operation can run at a time.';return;}
    const next=$state.snapshot(state),operation=kind==='batch'?next.pendingBatch:next.pendingSearch;
    if(operation){operation.status='running';checkpoint(next);}
  }
  function cancel(kind){
    const next=$state.snapshot(state);
    if(kind==='search'){if(next.pendingSearch)next.pendingSearch.status='cancelled';}
    else if(next.pendingBatch){next.history.push(cancelBatch(next.pendingBatch));next.pendingBatch=null;}
    checkpoint(next);
  }
  function undo(){
    const result=undoLatest(state.tracks,state.history);
    if(!result.ok){notice=result.error;return;}
    const next=$state.snapshot(state);next.tracks=result.tracks;next.history=result.history;
    Object.assign(next.drafts, result.restoredDrafts);
    reconcilePageSelections(next.pages, next.tracks);
    reanchorAfterChange(next, 'inbox');
    reanchorAfterChange(next, 'library');
    if(checkpoint(next))notice='Operation undone. Original metadata, covers and paths restored.';
  }
  function retryFiles(batch, operation) {
    if (busy) return;
    const scope = retryScope(batch, state.tracks, operation);
    if (!scope.ids.length) {
      notice = 'The failed files are no longer available for this operation.';
      return;
    }
    if (state.scenario === 'partial failure') state.scenario = 'normal';
    openPreview(scope.ids, scope.operation);
  }
  function scenario(value){
    if(state.pendingBatch||state.pendingSearch?.status==='running'){notice='Finish or cancel the current operation before changing scenarios.';return;}
    const result=applyScenario($state.snapshot(state),value);state=result.state;notice=result.message;
  }
  $effect(()=>{
    const search=state.pendingSearch;
    if(!state.authenticated||search?.status!=='running')return;
    const cursor=search.cursor;
    const timer=setTimeout(()=>{
      const next=$state.snapshot(state),pending=next.pendingSearch;
      const id=pending.ids[cursor],track=next.tracks.find(t=>t.id===id);
      if(track){const candidates=demoCandidates(track,{query:pending.query,providers:pending.providers,scenario:next.scenario,fingerprint:pending.fingerprint});pending.candidatesById[id]=candidates;if(candidates[0]&&pending.mode!=='album')next.drafts[id]=chooseCandidate(next.drafts[id],candidates[0]);}
      pending.cursor=cursor+1;
      if(pending.cursor>=pending.ids.length){
        pending.status='complete';
        if(pending.mode==='album'){
          const members=next.tracks.filter(track=>pending.ids.includes(track.id));
          for(const group of groupSelection(members,'album')){
            const groupTracks=members.filter(track=>group.trackIds.includes(track.id));
            const candidates=groupTracks.flatMap(track=>(pending.candidatesById[track.id]||[]).slice(0,1));
            const mapping=mapAlbum(groupTracks,candidates);
            for(const {trackId,candidateId} of mapping.assignments){
              const candidate=candidates.find(item=>item.id===candidateId);
              next.drafts[trackId]={...chooseCandidate(next.drafts[trackId],candidate),mode:'album',groupId:group.id};
            }
          }
        }
      }
      if(!checkpoint(next)&&state.pendingSearch)state.pendingSearch.status='paused';
    },450);
    return ()=>clearTimeout(timer);
  });
  $effect(()=>{
    const batch=state.pendingBatch;
    if(!state.authenticated||batch?.status!=='running')return;
    const cursor=batch.cursor;
    const timer=setTimeout(()=>{
      if(state.pendingBatch?.id!==batch.id||state.pendingBatch.cursor!==cursor)return;
      const next=$state.snapshot(state);
      const failIds=next.scenario==='partial failure'?next.pendingBatch.items.slice(1,2).map(i=>i.id):[];
      const result=stepBatch(next.tracks,next.pendingBatch,{failIds});
      next.tracks=result.tracks;next.pendingBatch=result.batch;
      const item = batch.items[cursor];
      if (item && result.batch.results[item.id] === 'applied') {
        delete next.drafts[item.id];
        if (item.before.location === 'incoming' && item.after.location === 'destination') {
          reconcilePageSelections(next.pages, next.tracks);
          reanchorAfterChange(next, 'inbox');
        } else reanchorAfterChange(next, 'library');
      }
      if(result.batch.status!=='running'){
        next.history.push(result.batch);next.pendingBatch=null;
        if(next.scenario==='external change'){const external=applyScenario(next,'external change');if(checkpoint(external.state))notice=external.message;return;}
      }
      if(!checkpoint(next)&&state.pendingBatch)state.pendingBatch.status='paused';
    },650);
    return ()=>clearTimeout(timer);
  });
  function reset(){if(!confirm('Reset the demo? All drafts, changes and history will be removed.'))return;const theme=state.theme;resetDemo(storage);state={...createDemoState(theme),authenticated:true};reviewOrder=null;history.replaceState({willem:navigationEntry()},'');notice='Demo reset. All sample tracks are back to their original state.';}
  function signOut(){state.authenticated=false;password='';loginError='';}
</script>
<svelte:window onpopstate={popNavigation} onpagehide={rememberNavigation}/>
<svelte:head><title>{state.authenticated?(inbox?'Inbox':'Music library'):'Sign in'} · willem</title></svelte:head>
<a class="skip-link" href="#main">Skip to content</a>
{#if !state.authenticated}
  <main id="main" class="login-page">
    <div class="login-brand"><Icon name="audio" size={32}/><span>willem</span></div>
    <button class="theme-login icon-button" aria-label="Toggle color theme" onclick={()=>state.theme=state.theme==='light'?'dark':'light'}><Icon name={state.theme==='light'?'moon':'sun'}/></button>
    <section class="login-form"><h1>Your music.<br/>A little more in order.</h1><p>A personal workspace for your music library.</p><form onsubmit={signIn}><label for="password">Password</label><input id="password" type="password" autocomplete="current-password" bind:value={password} required aria-describedby="demo-login" aria-invalid={!!loginError}/>{#if loginError}<p class="error" role="alert">{loginError}</p>{/if}<button class="primary" type="submit">Open your library <Icon name="arrow" size={18}/></button></form><p id="demo-login" class="small">Demo password: <strong>demo</strong></p><div class="demo-login"><Icon name="info"/><span>Interactive prototype with synthetic tracks.<br/>No real authentication or access to your music.</span></div></section>
  </main>
{:else}
  <div class="app-shell">
    <aside class="sidebar"><a class="brand" href={home}><Icon name="audio" size={27}/><span>willem</span></a>
    {#if scale}<a class="back-to-demo" href="/">Back to demo</a>{:else}<nav aria-label="Main navigation">
      <button class:active={inbox && ['library','preview'].includes(state.view)} aria-current={inbox && state.view === 'library' ? 'page' : undefined} class="collection-nav" aria-label="Inbox" onclick={()=>openPage('inbox')}><Icon name="inbox"/><span>Inbox</span></button>
      <button class:active={!inbox && ['library','preview'].includes(state.view)} aria-current={!inbox && state.view === 'library' ? 'page' : undefined} class="collection-nav" aria-label="Music library" onclick={()=>openPage('library')}><Icon name="folder"/><span>Music library</span><span class="short-label" aria-hidden="true">Library</span></button>
      <button class:active={state.view==='history'} aria-label="History" onclick={()=>navigate('history')}><Icon name="reset"/>History</button>
      <button class:active={state.view==='settings'} aria-label="Settings" onclick={()=>navigate('settings')}><Icon name="settings"/>Settings</button>
    </nav><div class="sidebar-bottom"><span>Made for your collection.</span><button onclick={signOut}><Icon name="logout" size={17}/>Lock library</button></div>{/if}</aside>
    <div class="main-column"><header class="topbar"><strong tabindex="-1" bind:this={heading}>Your music, in order.</strong><div><span class="demo-pill">Interactive demo</span><button class="icon-button" aria-label={state.theme==='light'?'Switch to dark mode':'Switch to light mode'} onclick={()=>state.theme=state.theme==='light'?'dark':'light'}><Icon name={state.theme==='light'?'moon':'sun'}/></button><button class="mobile-lock icon-button" aria-label="Lock library" onclick={signOut}><Icon name="logout"/></button></div></header>
    <main id="main" class="workspace">
      {#if storageError}<p class="message error" role="alert">{storageError}</p>{/if}{#if notice}<p class="message" role="status">{notice}<button class="text-button" onclick={()=>notice=''}>Dismiss</button></p>{/if}
      {#if state.pendingBatch&&state.view!=='history'}<div class="message"><span>Operation {state.pendingBatch.status} · {state.pendingBatch.cursor}/{state.pendingBatch.items.length}</span><button onclick={()=>navigate('history')}>View progress</button></div>{/if}
      {#if state.pendingSearch?.status==='paused'&&state.view!=='history'}<div class="message"><span>Search paused after reload.</span><button onclick={()=>navigate('history')}>Resume in History</button></div>{/if}
      {#if state.view==='library'}
        <div class="library-layout" class:editing={!!activeTrack&&!state.pendingBatch}>
          {#key state.page + listSession}
            <Library readRange={async options=>scale?readScaleRange(options):queryRange(state.tracks,{...listQuery,...options})}
              page={state.page} filters={context.filters} sort={context.sort} {direction} selection={context.selection} list={context.list}
              {reviewById} allIds={listIds} selectedOnly={selectedOnly[state.page]}
              onSelectedOnly={enabled => selectedOnly[state.page] = enabled} {scale} scenario={state.scenario}
              refreshKey={state.tracks.map(t=>t.id+':'+t.revision).join(',')+ids.join(',')}
              onFilters={setFilter} onSelection={selected=>context.selection.ids=selected}
              onList={value=>{if(!scale)context.list=value;}} onEditTrack={editRowTrack} onFindTrack={findTrack} onEditSelection={editSelection}
              onFindMatches={findSelection} {busy}
              onMove={()=>openPreview(context.selection.ids)}/>
          {/key}
          {#if activeTrack&&!state.pendingBatch}{#key editorSession}<Editor tracks={state.tracks} drafts={state.drafts} editor={editorScope} search={state.pendingSearch}
            bind:tab={editorTab} bind:bulk={editorBulk}
            scenario={state.scenario} {inbox} review={reviewById[activeTrack.id]}
            onChange={changeTags} onPick={pick} onSearch={beginSearch} onCancelSearch={()=>cancel('search')}
            onActive={id=>state.editor.activeId=id} onMode={mode=>state.editor.mode=mode} onClose={closeEditor}
            onPreview={openPreview} onCover={changeCover} onKeepOriginalCover={keepOriginalCover} onNext={saveAndNext}
            albumGroup={inbox ? reviewGroup(state.tracks, activeTrack, 'album') : []}
            folderGroup={inbox ? reviewGroup(state.tracks, activeTrack, 'folder') : []}
            onGroup={editGroup} duplicates={duplicateCandidates(state.tracks, activeTrack)} onOpenFile={openFile}/>{/key}{/if}

        </div>
      {:else if state.view==='history'}<History tracks={state.tracks} onOpenFile={openFile} history={state.history} pendingBatch={state.pendingBatch} pendingSearch={state.pendingSearch} scenario={state.scenario} onResume={resume} onCancel={cancel} onUndo={undo} onRetry={retryFiles}/>
      {:else if state.view==='settings'}<Settings settings={state.settings} scenario={state.scenario} onSave={settings=>{state.settings=settings;notice='Settings updated in this demo.';}} onScenario={scenario} onReset={reset}/>
      {:else if state.view==='preview'&&preview}<Preview {preview} {bulkApprovalIds} outsideCount={outsidePreview} drafts={state.drafts} onFilename={filename} onBack={backFromPreview} onApply={applyChanges} onApprove={approve} {busy}/>{/if}
    </main><footer class="demo-footer"><Icon name="info" size={16}/><span>Prototype · Synthetic data. No real music files are changed.</span>{#if !scale}<button class="text-button" onclick={reset}>Reset demo</button>{/if}</footer>
    </div>
  </div>
  <Toast message={toast} onDismiss={() => toast = null}/>
{/if}
