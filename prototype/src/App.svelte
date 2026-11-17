<script>
  import { tick } from 'svelte';
  import Icon from './components/Icon.svelte';
  import Library from './components/Library.svelte';
  import Editor from './components/Editor.svelte';
  import Preview from './components/Preview.svelte';
  import Settings from './components/Settings.svelte';
  import History from './components/History.svelte';
  import { buildPreview, inboxReview } from './lib/preview.js';
  import { readCover } from './lib/covers.js';
  import { createDemoState,readScaleRange,demoCandidates,applyScenario } from './lib/demo.js';
  import { createDraft,updateDraft,chooseCandidate,approvalSummary,approveDraft,groupSelection,mapAlbum } from './lib/editing.js';
  import { queryRange,matchingIds,defaultFilters,pageSorts,parentFolder,reconcilePageSelections,nearestTrackId,nextReviewId,captureView,reviewGroup,duplicateCandidates } from './lib/library.js';
  import { loadDemo,saveDemo,resetDemo } from './lib/persistence.js';
  import { createBatch,reserveHistory,stepBatch,cancelBatch,undoLatest,retryScope } from './lib/operations.js';
  let storage;try { storage=localStorage; } catch { storage=null; }
  const initialTheme=matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light';
  const loadWarnings=[];
  const saved=loadDemo(storage,message=>loadWarnings.push(message));
  const scale=new URLSearchParams(location.search).get('scale')==='100000';
  const freshDemo = createDemoState(saved?.theme || initialTheme);
  let state = $state(scale ? { ...freshDemo, authenticated: saved?.authenticated ?? false, page: 'library' } : saved ?? freshDemo);
  let password=$state(''),loginError=$state(''),storageError=$state(''),notice=$state(loadWarnings.join(' '));
  let heading=$state(), editorSession=$state(0);
  let reviewOrder = [];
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
  let query = $derived({ page: state.page, filters: context.filters, sort: context.sort, reviewById });
  let ids = $derived(matchingIds(state.tracks, query));
  let filterOptions = $derived.by(() => {
    const tracks = state.tracks.filter(track => track.location === (inbox ? 'incoming' : 'destination'));
    const values = key => [...new Set(tracks.map(track => String(track.tags[key] || '')).filter(Boolean))].sort();
    return { artist: values('artist'), album: values('album'), year: values('year'), genre: values('genre'),
      folder: [...new Set(tracks.map(track => parentFolder(track.path)))].sort(),
      trackNames: Object.fromEntries(tracks.map(track => [track.id, track.tags.title || track.path.split('/').at(-1)])) };
  });
  let activeTrack = $derived(state.tracks.find(t => t.id === state.editor.activeId));
  let previewScope = $derived(state.previewScope || { ids: state.editor.ids, operation: inbox ? 'move' : 'library-edit' });
  let preview = $derived(state.view === 'preview' ? buildPreview(state.tracks, state.drafts, {
    ...previewScope, pattern: state.settings.pattern
  }) : null);
  let approvalIds = $state(null);
  let outsidePreview = $derived(previewScope.ids.filter(id => !ids.includes(id)).length);
  let approval = $derived(approvalIds ? approvalSummary(state.tracks, state.drafts, approvalIds) : null);
  $effect(()=>{document.documentElement.dataset.theme=state.theme;document.querySelector('meta[name="theme-color"]')?.setAttribute('content',state.theme==='dark'?'#354653':'#465564');});
  $effect(()=>{if(scale)return;const result=saveDemo(storage,$state.snapshot(state));storageError=result.ok?'':result.error;});
  async function signIn(event){event.preventDefault();if(password==='demo'){state.authenticated=true;password='';loginError='';await tick();heading?.focus();}else loginError='Incorrect password. Use demo for this prototype.';}
  function resetPosition() {
    context.list = { scrollTop: 0, loadedCount: 12, anchorId: null };
  }
  function setFilter(key, value) {
    if (key === 'reset') {
      context.filters = defaultFilters(state.page);
      context.sort = pageSorts[state.page][0];
    } else if (key === 'sort') context.sort = value;
    else context.filters[key] = value;
    resetPosition();
    reviewOrder = [...ids];
  }
  function ensureDrafts(ids){for(const id of ids){const track=state.tracks.find(t=>t.id===id);if(track&&!state.drafts[id])state.drafts[id]=createDraft(track);}}
  async function navigate(view) {
    approvalIds = null;
    state.view = view;
    await tick();
    const h = document.querySelector('#main h1');
    if (h) { h.tabIndex = -1; h.focus({ preventScroll: true }); }
  }
  function openPage(page) {
    state.page = page;
    state.editor = { ids: [], activeId: null, mode: 'single' };
    delete state.previewScope;
    navigate('library');
  }
  async function focusEditor(){await tick();document.getElementById('editor-heading')?.focus({ preventScroll: true });}
  async function closeEditor(){
    const id=state.editor.activeId;state.editor.activeId=null;await tick();
    (document.getElementById('track-link-'+id)||document.querySelector('#main h1'))?.focus({ preventScroll: true });
  }
  function editTracks(ids, mode = 'single') {
    if (state.pendingBatch || !ids.length) return;
    ensureDrafts(ids);
    state.editor = { ids: [...ids], activeId: ids[0], mode };
    editorSession++;
    reviewOrder = [...ids];
    state.view = 'library';
    focusEditor();
  }
  function openTrack(id) { editTracks([id]); }
  function editSelection() { editTracks(context.selection.ids); }
  function saveAndNext() {
    if (busy || !activeTrack || !checkpoint($state.snapshot(state))) return;
    const next = nextReviewId(ids, activeTrack.id, reviewById, reviewOrder.length ? reviewOrder : ids);
    if (next) {
      notice = '';
      editTracks([next]);
    } else notice = 'Draft saved. No more tracks to review in this view.';
  }
  function editGroup(kind) {
    if (!activeTrack || !inbox || busy) return;
    const group = reviewGroup(state.tracks, activeTrack, kind);
    const members = [activeTrack.id, ...group.map(track => track.id).filter(id => id !== activeTrack.id)];
    context.selection.ids = members;
    editTracks(members, kind === 'album' ? 'album' : 'single');
  }
  function openFile(id) {
    const track = state.tracks.find(item => item.id === id);
    if (!track || state.pendingBatch) return;
    const page = track.location === 'incoming' ? 'inbox' : 'library';
    state.page = page;
    notice = '';
    editTracks([id]);
  }
  function saveView(name) {
    const title = name.trim();
    if (!title || (context.savedViews?.length ?? 0) >= 64) return false;
    const next = $state.snapshot(state);
    captureView(next.pages[state.page], crypto.randomUUID(), title);
    return checkpoint(next);
  }
  function restoreView(view) {
    context.filters = { ...view.filters };
    context.sort = view.sort;
    resetPosition();
    reviewOrder = [...ids];
  }
  function changeView(id, name) {
    const next = $state.snapshot(state);
    const page = next.pages[state.page];
    if (name === undefined) page.savedViews = page.savedViews.filter(view => view.id !== id);
    else if (name.trim()) {
      const view = page.savedViews.find(view => view.id === id);
      if (view) view.name = name.trim();
    }
    checkpoint(next);
  }
  function openPreview(ids, operation = inbox ? 'move' : 'library-edit') {
    if (busy || !ids.length) return;
    state.previewScope = { ids: [...ids], operation };
    navigate('preview');
  }
  function approve(ids, individual = false) {
    if (busy) return;
    const summary = approvalSummary(state.tracks, state.drafts, ids, { individual });
    if (!summary.eligibleIds.length) return;
    const next = $state.snapshot(state);
    for (const id of summary.eligibleIds)
      next.drafts[id] = approveDraft(next.tracks.find(track => track.id === id), next.drafts[id]);
    if (!checkpoint(next)) return;
    approvalIds = null;
    notice = summary.eligibleIds.length + ' tracks approved. Ready files can now be moved.';
  }
  function changeTags({ids,field,value,clear}){ensureDrafts(ids);for(const id of ids)state.drafts[id]=updateDraft(state.drafts[id],{field,value,clear});}
  function pick(id,candidate){ensureDrafts([id]);state.drafts[id]=chooseCandidate(state.drafts[id],candidate);}
  function beginSearch(ids,query='',fingerprint=false){if(state.pendingBatch||!ids.length){notice='Finish or cancel the current operation first.';return;}ensureDrafts(ids);state.pendingSearch={ids:[...ids],cursor:0,status:'running',query,fingerprint,mode:state.editor.mode,providers:[...state.settings.providers],candidatesById:{}};}
  function findSelection(){editSelection();if(!state.pendingBatch)beginSearch(context.selection.ids);}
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
    const next=$state.snapshot(state);next.history=reservation.history;next.pendingBatch=batch;next.view='history';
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
    state.page = scope.operation === 'move' ? 'inbox' : 'library';
    state.editor = { ids: [], activeId: null, mode: 'single' };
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
  function reset(){if(!confirm('Reset the demo? All drafts, changes and history will be removed.'))return;const theme=state.theme;resetDemo(storage);state={...createDemoState(theme),authenticated:true};notice='Demo reset. All sample tracks are back to their original state.';}
  function signOut(){state.authenticated=false;password='';loginError='';}
</script>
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
    <aside class="sidebar"><a class="brand" href="/"><Icon name="audio" size={27}/><span>willem</span></a>
    {#if scale}<a class="back-to-demo" href="/">Back to demo</a>{:else}<nav aria-label="Main navigation">
      <button class:active={inbox && ['library','preview'].includes(state.view)} aria-current={inbox && state.view === 'library' ? 'page' : undefined} class="collection-nav" aria-label="Inbox" onclick={()=>openPage('inbox')}><Icon name="inbox"/><span>Inbox</span></button>
      <button class:active={!inbox && ['library','preview'].includes(state.view)} aria-current={!inbox && state.view === 'library' ? 'page' : undefined} class="collection-nav" aria-label="Music library" onclick={()=>openPage('library')}><Icon name="folder"/><span>Music library</span><span class="short-label" aria-hidden="true">Library</span></button>
      <button class:active={state.view==='history'} aria-label="History" onclick={()=>navigate('history')}><Icon name="reset"/>History</button>
      <button class:active={state.view==='settings'} aria-label="Settings" onclick={()=>navigate('settings')}><Icon name="settings"/>Settings</button>
    </nav><div class="sidebar-bottom"><span>Made for your collection.</span><button onclick={signOut}><Icon name="logout" size={17}/>Lock library</button></div>{/if}</aside>
    <div class="main-column"><header class="topbar"><strong tabindex="-1" bind:this={heading}>Your music, in order.</strong><div><span class="demo-pill">Interactive demo</span><button class="icon-button" aria-label={state.theme==='light'?'Switch to dark mode':'Switch to light mode'} onclick={()=>state.theme=state.theme==='light'?'dark':'light'}><Icon name={state.theme==='light'?'moon':'sun'}/></button><button class="mobile-lock icon-button" aria-label="Lock library" onclick={signOut}><Icon name="logout"/></button></div></header>
    <main id="main" class="workspace">
      {#if storageError}<p class="message error" role="alert">{storageError}</p>{/if}{#if notice}<p class="message" role="status">{notice}<button class="text-button" onclick={()=>notice=''}>Dismiss</button></p>{/if}
      {#if state.pendingBatch&&state.view!=='history'}<div class="message"><span>Operation {state.pendingBatch.status} · {state.pendingBatch.cursor}/{state.pendingBatch.items.length}</span><button onclick={()=>state.view='history'}>View progress</button></div>{/if}
      {#if state.pendingSearch?.status==='paused'&&state.view!=='history'}<div class="message"><span>Search paused after reload.</span><button onclick={()=>state.view='history'}>Resume in History</button></div>{/if}
      {#if state.view==='library'}
        <div class="library-layout" class:editing={!!activeTrack&&!state.pendingBatch}>
          {#key state.page}
            <Library readRange={async options=>scale?readScaleRange(options):queryRange(state.tracks,{...query,...options})}
              page={state.page} filters={context.filters} sort={context.sort} selection={context.selection} list={context.list}
              {filterOptions} {reviewById} allIds={ids} {scale} scenario={state.scenario}
              refreshKey={state.tracks.map(t=>t.id+':'+t.revision).join(',')+ids.join(',')}
              onFilters={setFilter} onSelection={selected=>context.selection.ids=selected}
              onList={value=>{if(!scale)context.list=value;}} onOpenTrack={openTrack} onEditSelection={editSelection}
              onFindMatches={findSelection} {busy}
              onAccept={()=>approvalIds=[...context.selection.ids]} onMove={()=>openPreview(context.selection.ids)}
              savedViews={context.savedViews ?? []} onSaveView={saveView} onRestoreView={restoreView} onChangeView={changeView}
              {approval} {approvalIds} onConfirmApproval={()=>approve(approvalIds)} onCancelApproval={()=>approvalIds=null}/>
          {/key}
          {#if activeTrack&&!state.pendingBatch}{#key editorSession}<Editor tracks={state.tracks} drafts={state.drafts} editor={state.editor} search={state.pendingSearch}
            scenario={state.scenario} {inbox} review={reviewById[activeTrack.id]} onApprove={()=>approve([activeTrack.id],true)}
            onChange={changeTags} onPick={pick} onSearch={beginSearch} onCancelSearch={()=>cancel('search')}
            onActive={id=>state.editor.activeId=id} onMode={mode=>state.editor.mode=mode} onClose={closeEditor}
            onPreview={openPreview} onCover={changeCover} onNext={saveAndNext}
            albumGroup={inbox ? reviewGroup(state.tracks, activeTrack, 'album') : []}
            folderGroup={inbox ? reviewGroup(state.tracks, activeTrack, 'folder') : []}
            onGroup={editGroup} duplicates={duplicateCandidates(state.tracks, activeTrack)} onOpenFile={openFile}/>{/key}{/if}

        </div>
      {:else if state.view==='history'}<History tracks={state.tracks} onOpenFile={openFile} history={state.history} pendingBatch={state.pendingBatch} pendingSearch={state.pendingSearch} scenario={state.scenario} onResume={resume} onCancel={cancel} onUndo={undo} onRetry={retryFiles}/>
      {:else if state.view==='settings'}<Settings settings={state.settings} scenario={state.scenario} onSave={settings=>{state.settings=settings;notice='Settings updated in this demo.';}} onScenario={scenario} onReset={reset}/>
      {:else if state.view==='preview'&&preview}<Preview {preview} outsideCount={outsidePreview} drafts={state.drafts} onFilename={filename} onBack={()=>{navigate('library');if(activeTrack)focusEditor();}} onApply={applyChanges} {busy}/>{/if}
    </main><footer class="demo-footer"><Icon name="info" size={16}/><span>Prototype · Synthetic data. No real music files are changed.</span>{#if !scale}<button class="text-button" onclick={reset}>Reset demo</button>{/if}</footer>
    </div>
  </div>
{/if}
