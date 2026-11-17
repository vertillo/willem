# willem — Complete Library Prototype Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Completare un prototipo interattivo in cui l’utente gestisce la libreria, cerca match, modifica i metadati, controlla l’anteprima, applica e annulla operazioni simulate.

**Architecture:** Estendere la SPA esistente in `prototype/`, riusando fixture e logica utili. Moduli JavaScript puri gestiscono selezione, bozze, anteprima e operazioni; Svelte gestisce viste, focus e avanzamento temporizzato. Stato JSON nel browser; nessun backend fittizio, API remota o accesso ad audio reali.

**Tech Stack:** Svelte **5.57.3**, Vite **8.3.8**, JavaScript ESM, CSS, Node test runner e `node:assert/strict`, già installati. Nessuna nuova dipendenza prevista; niente aggiornamenti delle versioni per realizzare la demo.

**Spec:** `docs/superpowers/specs/2026-11-17-library-ux-design.md`, approvata; eredita i requisiti non modificati da `docs/superpowers/specs/2026-11-16-audio-tagger-design.md`.

## Global Constraints

- Prodotto `willem`, UI completamente in inglese; layout **A**, libreria ed editor affiancati su desktop, editor dedicato su telefono.
- Palette **Argento**, light/dark persistenti: giallo `#F5D239`, testo sul giallo `#363019`; altri ruoli come nella specifica approvata.
- Vista principale **Music library**; tracce in ingresso e già elaborate nello stesso insieme. Nessun player, streaming, playlist o nuovo catalogo.
- Lista continua senza pagine visibili, alternativa accessibile **Load more**, ricerca/filtri, selezione anche dei risultati non caricati.
- Solo password dimostrativa **demo**, nessuno username, password mai salvata. Dati e comportamenti simulati espliciti.
- Sviluppo e preview su **127.0.0.1:1846**, `strictPort: true`; non cambiare porta automaticamente.
- Ingresso ricorsivo, destinazione piatta `/music/`, estensione originale, pattern iniziale `{artist} - {title}`.
- Nessuna applicazione senza anteprima e conferma. Nessuna sovrascrittura, eliminazione implicita di tag o sostituzione implicita degli override.
- Undo persistente della demo, ultimo batch prima dei precedenti; quota simulata **5_000_000_000 byte**, pruning di batch conclusi interi.
- Prova completa a **360, 390, 768 e 1440 px**, tastiera e touch; niente controlli richiesti disponibili soltanto in hover.
- Prototipo completo prima del motore reale. Non implementare Go, SQLite, Compose, autenticazione reale, beets o integrazioni con le fonti.

## Review Focus

1. Un caricamento o match terminato dopo un cambio filtro/bozza non deve sostituire lo stato nuovo: test di richiesta obsoleta in Task 2 e Task 3.
2. Una selezione nascosta dal filtro o dalla finestra di righe non deve allargare silenziosamente la conferma: test di scope stabile in Task 1 e Task 5.
3. Un override vuoto, una cancellazione esplicita e un campo bulk misto non sono equivalenti: test distinti in Task 3 e Task 4.
4. Un refresh fra due file applicati deve riprendere senza duplicare scritture o undo: checkpoint e ripresa idempotente in Task 5 e Task 6.
5. Due batch consecutivi sulla stessa traccia devono potersi annullare in ordine inverso, pur incrementando le revisioni: confronto del contenuto atteso in Task 5.

---

## Punto di partenza e confini dei file

Il task 1 del piano del 16 novembre è completo: 48 tracce, filtri, selezione, login demo, temi e stato v1. Esistono solo `App.svelte`, `Icon.svelte`, `library.js`, `persistence.js` e due file di test. Editor, matching e undo **non esistono ancora**. Questo piano sostituisce la prosecuzione del vecchio piano, senza limitarsi a un ulteriore task parziale.

| File | Responsabilità |
| --- | --- |
| `prototype/src/App.svelte` | Stato Svelte, login, navigazione, integrazione e checkpoint; evitare logica di dominio nel markup |
| `prototype/src/lib/library.js` | Fixture esistenti, filtri, range e selezione; rimuovere `queryPage` soltanto dopo la migrazione di tutti i chiamanti |
| `prototype/src/lib/window.js` (nuovo) | Calcolo puro della finestra di righe visibili |
| `prototype/src/lib/demo.js` (nuovo) | Stato iniziale, candidati e scenari deterministici, sorgente sintetica estesa a generazione progressiva |
| `prototype/src/lib/editing.js` (nuovo) | Bozze, override, valori misti, candidati per traccia e mapping album |
| `prototype/src/lib/preview.js` (nuovo) | Tag finali, pattern, nomi, percorsi, conflitti e piano immutabile |
| `prototype/src/lib/covers.js` (nuovo) | Validazione e lettura di un’immagine caricata nella demo |
| `prototype/src/lib/operations.js` (nuovo) | Applicazione per file, checkpoint, quota, pruning e undo |
| `prototype/src/lib/persistence.js` | Validazione stato v2, migrazione v1, salvataggio/reset con errori dichiarati |
| `prototype/src/components/Library.svelte` (nuovo) | Tabella, selezione, finestra di righe e caricamento progressivo |
| `prototype/src/components/Editor.svelte` (nuovo) | Candidati, modifica singola/bulk, gruppo album e navigazione fra tracce |
| `prototype/src/components/Preview.svelte` (nuovo) | Confronto prima/dopo e conferma dell’ambito applicabile |
| `prototype/src/components/History.svelte` (nuovo) | Progresso/esiti, storico, quota e undo |
| `prototype/src/components/Settings.svelte` (nuovo) | Pattern/fonti e controlli espliciti degli scenari demo |
| `prototype/src/app.css`, `tokens.css`, `components/Icon.svelte` | Sistema Argento, layout e icone coerenti |
| `prototype/public/covers/` (nuovo) | Poche cover dimostrative SVG geometriche originali, nessuna dipendenza remota |
| `prototype/tests/*.test.js` | Verifiche di dominio; usare i test esistenti come regressione, aggiornarli per la lista continua |

### Contratti condivisi — decisioni del piano

Sono valori iniziali scelti dal progettista, non nuovi requisiti dell’utente: richieste da **12** tracce; cache della lista al massimo **96** tracce; al massimo **80** righe renderizzate più una eventualmente focalizzata. Righe con altezza determinata per breakpoint; contenuti lunghi troncati con dettagli accessibili nell’editor. Non aggiungere una dipendenza di virtualizzazione per questo prototipo.

- `Track`: campi esistenti `id, path, location, format, duration, status, revision, cover, tags`; mantenere gli ID delle 48 fixture. Aggiungere `tags.date` per data completa senza perdere `year`, ed eventuali identificativi fonte in `tags.sourceIds`; preservare i tag extra sconosciuti. Formati scrivibili simulati: MP3/FLAC/M4A. Gli altri sono visibili con motivazione di esclusione dalla scrittura, senza promettere supporto reale.
- `Cover`: `null` oppure `{ dataUrl, mime, width, height, bytes }`; per cover distribuite può essere un URL locale con gli stessi metadati. Nessun file laterale creato nella libreria.
- `Draft`: `{ trackId, candidate: null | Candidate, overrides: {}, cleared: [], cover: undefined | null | Cover, mode: 'single' | 'album', groupId: null | string }`. `undefined` = non toccato, `null` = rimozione esplicita della cover; una cancellazione tag passa solo da `cleared`.
- `Candidate`: `{ id, provider, tags, cover, duration, version, score, releaseId, position, total }`; score 0–100 etichettato **Similarity**, non probabilità. Ogni draft contiene il proprio candidato.
- `PreviewItem`: `{ id, expectedRevision, before, after, errors: [{ code, message }], warnings: [{ code, message }] }`. `before` e `after` sono snapshot `Track`; `Preview`: `{ items, applicableIds, excludedIds }` con ID distinti e stabili.
- `Batch`: `{ id, status, items, cursor, results, snapshotBytes, createdAt }`; `items` = scope congelato di `PreviewItem`, `results` per ID: `pending | applied | failed | skipped | undone`; `status`: `running | paused | complete | partial | cancelled | undone | blocked`. I test passano ID e timestamp espliciti, senza dipendere dall’orologio.
- `DemoState`: `{ authenticated, theme, tracks, filters, selection: { ids }, list: { scrollTop, loadedCount }, drafts, editor: { ids, activeId, mode }, view, settings: { pattern, providers }, pendingSearch, pendingBatch, history, scenario }`. `drafts` indicizzato per ID; `view`: `library | preview | history | settings`. `pendingSearch` è `null` o `{ ids, cursor, status, query, providers, candidatesById }`, con stato `running | paused | complete | cancelled`. Una sola lavorazione attiva, ricerca oppure applicazione. Nessuna password nello stato. I componenti ricevono dati/callback, senza introdurre store globale o router.
- La modalità estesa `?scale=100000` usa una sorgente che genera solo il range richiesto a partire dalle fixture; niente array iniziale di 100.000 `Track`, niente salvataggio dell’intero dataset. È una prova separata di sola lettura per render/cache, non una limitazione del flusso completo sulle 48 fixture normali. Mostrare chiaramente tale distinzione.

## Task 1: Query continua, selezione stabile e dataset

**Files:** modificare `src/lib/library.js`, `tests/library.test.js`; creare `src/lib/window.js`, `src/lib/demo.js`, `tests/window.test.js`, `tests/demo.test.js` (percorsi sotto `prototype/`).

**Interfaces:** mantenere `createDemoLibrary()` e `resolveSelection(tracks, selection)`. Produrre `matchingIds(tracks, filters): string[]`, `queryRange(tracks, { ...filters, offset=0, limit=12 }): { items, total, nextOffset }` e `getWindow({ scrollTop, viewportHeight, rowHeight, count, overscan=6 }): { start, end, paddingTop, paddingBottom }` (`end` esclusivo). `createDemoState(theme='light'): DemoState`. `readScaleRange({ offset, limit, count=100000 }): { items, total, nextOffset }` genera ID e nomi unici solo nel range richiesto.

- [ ] Scrivere test fallenti per range senza duplicati, filtro Unicode combinato, selezione di tutti i risultati oltre le 12 righe, ID obsoleti, dataset album incompleto e finestra DOM limitata. Asserzioni centrali:
  ```js
  assert.equal(queryRange(tracks, { offset: 0 }).items.length, 12);
  assert.equal(queryRange(tracks, { offset: 36 }).nextOffset, null);
  assert.equal(matchingIds(tracks, { location: 'destination' }).length, 12);
  assert.equal(queryRange(tracks, { offset: 1000 }).items.length, 0);
  const window = getWindow({ scrollTop: 64000, viewportHeight: 900, rowHeight: 64, count: 100000 });
  assert.ok(window.start <= 1000 && window.end >= 1015);
  assert.ok(window.end - window.start <= 80);
  assert.equal(readScaleRange({ offset: 99996, limit: 12 }).items.length, 4);
  ```
- [ ] Eseguire da `prototype/`: `node --test tests/library.test.js tests/window.test.js tests/demo.test.js`; atteso FAIL sulle nuove funzioni non ancora esportate.
- [ ] Implementare le firme, riusando normalizzazione NFKC e filtri esistenti. `matchingIds` riguarda le 48 fixture editabili; non usarlo per materializzare la sorgente estesa. `getWindow` limita a 80 righe e calcola spacer coerenti, anche per elenco vuoto e scroll fuori limite. Non cambiare i 48 ID o inventare tracce per completare Neon Routes.
- [ ] Rieseguire i tre test: PASS; mantenere temporaneamente `queryPage` per l’App attuale. Commit: `feat: add continuous library queries and bounded row windows`.

## Task 2: Music library Argento, lista infinita, login e porta

**Files:** modificare `src/App.svelte`, `src/app.css`, `src/tokens.css`, `src/components/Icon.svelte`, `vite.config.js`, `README.md`; creare `src/components/Library.svelte`. Usare i contratti di Task 1.

**Interfaces:** `Library` riceve `{ readRange, filters, selection, list, onFilters, onSelection, onList, onOpenTrack, onEditSelection, onFindMatches }`. `readRange({ ...filters, offset, limit }): Promise<{ items,total,nextOffset }>` è l’adattamento UI di `queryRange`/`readScaleRange`; l’ultimo filtro prevale tramite token di richiesta. Stato di caricamento e cache sono locali al componente; disconnettere observer/listener in teardown Svelte.

- [ ] Aggiungere a `tests/library.test.js` il test `all_filtered_ids_include_unloaded_tracks`: selezione dei 36 file incoming anche quando sono caricate solo 12 righe, poi filtro destination senza perdere i 36 ID. Eseguire il test prima della modifica dei chiamanti; se passa già, usarlo come regressione senza modificarlo per ottenere artificialmente un fallimento.
- [ ] Realizzare navigazione Music library/History/Settings, tabella stile playlist con cover e titolo apribile, filtri, selezione e azioni esplicite. Lista virtuale con cache 96, righe massime 80 + focus, sentinel di caricamento e Load more sempre raggiungibile. Mantenere semantica tabella, indici/conteggio e focus stabile quando una riga esce dalla finestra. Le altre viste vengono collegate nei task successivi; niente azioni che dichiarino salvataggi inesistenti.
- [ ] Applicare Argento ai ruoli CSS della specifica e ai componenti esistenti; mostrare gli stessi stati in light/dark. Sostituire il login demo con sola password `demo`, errore/vuoto e logout; eliminare riferimenti a username/account demo. Aggiornare `server` e `preview` a `{ host: '127.0.0.1', port: 1846, strictPort: true }`.
- [ ] Migrare tutti i chiamanti di `queryPage` a `queryRange` e i controlli pagina a `list`; cercare `queryPage`, `state.page`, `5173`, `Select page` con `rg`, quindi rimuovere export e test esclusivamente legati alle pagine. Conservare le regressioni equivalenti della selezione.
- [ ] Verificare `npm test` e `npm run build`: PASS. Avviare dev e verificare `http://127.0.0.1:1846`; un secondo avvio deve fallire per porta occupata. Arrestare dev prima di provare preview sulla stessa porta; verificare anche il conflitto preview.
- [ ] Verificare in browser login, tabella, tutti i risultati, scroll/Load more, errore/riprova, cambio filtro durante caricamento lento, ritorno alla posizione e `?scale=100000`: `tbody tr[data-track-id]` ≤81 e cache ≤96 dopo scorrimento profondo. Il vecchio risultato asincrono non deve comparire nel nuovo filtro. Commit: `feat: redesign music library with infinite scrolling and Argento theme`.

## Task 3: Match simulati ed editor manuale singolo/bulk

**Files:** creare `src/lib/editing.js`, `src/components/Editor.svelte`, `tests/editing.test.js`; estendere `src/lib/demo.js`; integrare `src/App.svelte`.

**Interfaces:** `createDraft(track): Draft`; `chooseCandidate(draft, candidate): Draft`; `updateDraft(draft, { field, value, clear=false }): Draft`; `effectiveTrack(track,draft): Track`; `bulkValues(tracks): { [field]: { mixed, value } }`; `groupSelection(tracks, mode): { id, trackIds, missingPositions, extraIds }[]`; `mapAlbum(groupTracks,candidates): { assignments: { trackId,candidateId }[], missingPositions, extraIds }`. Nessun match completo beets: mapping deterministico e fixture esplicite. `demoCandidates(track,{ query='', providers, scenario }): Candidate[]`; indisponibilità delle fonti è nello stato scenario, separata dalla lista vuota.

- [ ] Scrivere test fallenti con assert su titolo bootleg mantenuto dopo due candidati, campo mancante della fonte che conserva il tag, modifica bulk che non tocca commenti diversi, cancellazione esplicita, stringa vuota non trasformata in cancellazione e mapping 8/10 senza tracce inventate:
  ```js
  assert.equal(effectiveTrack(track, chooseCandidate(customDraft, alternate)).tags.title, 'My bootleg title');
  assert.equal(bulkValues([a, b]).comment.mixed, true);
  assert.equal(effectiveTrack(a, untouchedDraft).tags.comment, a.tags.comment);
  assert.equal(effectiveTrack(a, clearCommentDraft).tags.comment, '');
  assert.equal(mapAlbum(incompleteTracks, releaseCandidates).assignments.length, 8);
  ```
  Definire tutte queste fixture nel test usando `createDemoLibrary`, `createDraft`, `updateDraft` e `demoCandidates`, senza helper di produzione aggiunti solo per i test.
- [ ] Eseguire `node --test tests/editing.test.js`: FAIL. Implementare le funzioni pure senza mutare le tracce originali. Un valore `''` digitato resta una bozza invalida per un campo obbligatorio; si elimina un tag soltanto con `clear=true`. Non copiare un candidato in tutti i draft bulk.
- [ ] Aggiungere almeno due candidati plausibili per il bootleg, candidato di versione/durata diversa, no match, fonte indisponibile, fingerprint simulato, album completo/incompleto e compilation. MusicBrainz, Spotify, Deezer e Discogs sono nomi di fonti simulati, senza chiamate reali.
- [ ] Implementare editor affiancato: scegliere traccia, Matches/Edit tags, ricerca alternativa, fonte/Similarity/versione/durata, form manuale completo (titolo, artisti, artista album, album, genere, data/anno, numeri/totali traccia e disco, compositore, commento, compilation e identificativi in dettagli). Modalità singoli/album esplicita e corrispondenze rivedibili. Editor bulk mostra Mixed e controlli di cancellazione, con passaggio ai singoli draft.
- [ ] Conservare bozze al ritorno e al cambio traccia; risultati di ricerca obsoleti non sostituiscono la ricerca nuova. Gestire `pendingSearch` per ricerche bulk con progresso e cancellazione, senza lanciare un’applicazione concorrente. La ricerca continua navigando fra viste; refresh/ripresa vengono collegati al Task 6. Test browser: avviare ricerca simulata lenta, cambiare traccia/query e verificare che la risposta vecchia non cambi il draft attivo.
- [ ] `node --test tests/editing.test.js` e build: PASS. Browser: titolo apribile, checkbox distinta, Find matches/Edit tags utili, modifica manuale senza match e override dopo cambio candidato. Commit: `feat: add simulated matching and metadata editor`.

## Task 4: Cover, impostazioni e anteprima di tag/nomi/destinazioni

**Files:** creare `src/lib/covers.js`, `src/lib/preview.js`, `src/components/Preview.svelte`, `src/components/Settings.svelte`, `tests/preview.test.js`, `tests/covers.test.js`, cover locali; integrare App/Editor/demo.

**Interfaces:** `validateCover({ mime, bytes, width, height }): { ok,error? }`; `readCover(file): Promise<Cover>` valida MIME dichiarato e decodifica reale. `validatePattern(pattern): { ok,error? }`; `buildPreview(tracks,drafts,{ ids,pattern }): Preview`. Snapshot dopo = tag effettivi, cover, nome finale e `/music/<filename>`, senza mutare `tracks`. Validare la proposta di nome personalizzato per file con le stesse regole del pattern; aggiungerla a `Draft` come `filenameOverride?: string`.

- [ ] Scrivere test fallenti per pattern `{artist} - {title}`, Unicode, estensione originale, campi mancanti, `/` e traversal nei pattern/override, collisione con traccia fuori scope, collisione fra due proposte, tag sconosciuti conservati, formato non scrivibile e cover invalida:
  ```js
  assert.equal(preview.items[0].after.path, '/music/Harbor Echo - City Lights (Warehouse Edit).flac');
  assert.equal(validatePattern('../{title}').ok, false);
  assert.equal(validateCover({ mime:'image/svg+xml', bytes:500, width:32, height:32 }).ok, false);
  assert.equal(validateCover({ mime:'image/png', bytes:5_242_881, width:32, height:32 }).ok, false);
  assert.ok(collision.items.some(item => item.errors.some(e => e.code === 'NAME_CONFLICT')));
  ```
  Costruire `preview` dal bootleg `track-09` con pattern iniziale; costruire `collision` aggiungendo una destinazione già occupata alla fixture, non variando la semantica del test.
- [ ] Eseguire `node --test tests/preview.test.js tests/covers.test.js`: FAIL. Implementare pattern con soli token ammessi dalla specifica, niente esecuzione di espressioni. Normalizzare separatori nei valori dei tag destinati al nome; rifiutare path/nomi vuoti e duplicati, non sovrascrivere. Conservare nei tag i caratteri originali.
- [ ] Cover upload: PNG/JPEG/WebP, massimo **5 MiB** di input e **4096×4096** pixel; decodifica prima di accettare, miniatura massima **512×512** e **256 KiB** serializzati per contenere lo stato demo. Errori espliciti; nessuna richiesta a URL arbitrari. Un SVG di prodotto locale può essere distribuito, ma non accettato come upload. Verificare decoder/revoca URL e immagine contraffatta nel browser.
- [ ] Impostazioni: pattern validato con esempio, fonti simulate abilitate/disabilitate; valori mancanti della fonte non cancellano quelli correnti. Mostrare cover prima/dopo e rimozione esplicita. Anteprima ampia accessibile dall’editor, differenze per file, motivi di esclusione e conferma nominata `Confirm and apply to N tracks`.
- [ ] `node --test tests/preview.test.js tests/covers.test.js`, test editing e build: PASS. Browser: cambiare pattern/fonti, upload valido/errato, conflitto correggibile, file escluso, ritorno all’editor senza perdere override. Commit: `feat: add cover editing and safe change preview`.

## Task 5: Applicazione simulata, quota e undo

**Files:** creare `src/lib/operations.js`, `tests/operations.test.js`; estendere fixture demo. Nessun timer o storage dentro il modulo puro.

**Interfaces:** `createBatch(preview,{ id,createdAt }): Batch`; `reserveHistory(history,batch,{ quota=5_000_000_000 }): { ok,history,prunedIds,error? }`; `stepBatch(tracks,batch,{ failIds=[] }): { tracks,batch }` elabora al massimo un file; `cancelBatch(batch): Batch`; `undoLatest(tracks,history): { ok,tracks,history,error? }`. Snapshot byte = JSON UTF-8 dei metadati/cover/piano, non dimensione dell’audio. Fixture di quota possono dichiarare dimensioni virtuali senza allocare gigabyte; marcare questa possibilità come esclusiva degli scenari demo.

- [ ] Scrivere test fallenti: scope congelato, revisioni/nomi ricontrollati prima di ogni passo, fallimento parziale senza rollback dei riusciti, cancellazione prima del file successivo, cursor idempotente, quota/pruning e due undo consecutivi:
  ```js
  assert.deepEqual(createBatch(preview, meta).items.map(x => x.id), preview.applicableIds);
  assert.deepEqual(stepBatch(done.tracks, done.batch), done);
  assert.equal(reserveHistory([], oversized, { quota:5_000_000_000 }).ok, false);
  assert.deepEqual(secondUndo.tracks.map(t => [t.id,t.path,t.tags,t.cover]), originalContent);
  ```
  `done` è il risultato dell’ultimo passo di un batch completato; `oversized.snapshotBytes` è **5_000_000_001**; `secondUndo` deriva da due batch sulla stessa traccia annullati in ordine inverso. Aggiungere test che un file non selezionato rimanga profondamente uguale all’originale.
- [ ] Eseguire `node --test tests/operations.test.js`: FAIL. Implementare copie di stato, errore per singolo file e rilevazione conflitto tardivo, mai sovrascrittura. Prenotare quota prima del primo passo; eliminare batch conclusi interi dal più vecchio, mai un batch attivo. Se il nuovo batch da solo supera la quota, nessuna traccia cambia.
- [ ] `stepBatch` salva risultati/cursor nel valore restituito; chiamarlo di nuovo su file già conclusi non li riapplica. Applica tag, cover, nome e location allo snapshot Track, preserva audio simulato/ID e tag sconosciuti; incrementa revision.
- [ ] Undo soltanto sul batch più recente non già annullato con scritture riuscite: verificare contenuto corrente contro `after` ignorando soltanto la revision monotona; verificare vecchie destinazioni libere. Se una verifica fallisce, bloccare con motivo. Dopo ripristino incrementare revision, senza impedire l’undo del batch precedente. Nessuna falsa promessa di atomicità filesystem.
- [ ] Tutti i test operations/preview/editing: PASS. Commit: `feat: implement simulated apply batches and bounded undo history`.

## Task 6: Persistenza v2, ripresa, History e scenari percorribili

**Files:** modificare `src/lib/persistence.js`, `src/lib/demo.js`, `src/App.svelte`, `tests/persistence.test.js`, `README.md`; creare `src/components/History.svelte`, `tests/workflow.test.js`.

**Interfaces:** mantenere `loadDemo(storage): DemoState|null`, `saveDemo(storage,state): { ok,error? }`, `resetDemo(storage)`. Chiave v2 `audio-tagger-demo:v2`; migrare v1 solo se v2 assente, con tema, autenticazione demo, filtri e ID ancora validi; convertire pagina precedente in offset/lista senza conservare `page`. Non cancellare la chiave vecchia prima di avere salvato v2. Validazione dello stato completo e delle relazioni ID/snapshot, non il precedente limite fisso a quattro pagine.

- [ ] Scrivere test fallenti per migrazione v1, refresh con draft/cover/batch parziale e ricerca bulk a metà, stato corrotto con ID incoerenti, password assente da JSON, storage pieno e reset senza toccare altre chiavi. Asserzioni:
  ```js
  assert.equal('page' in migrated, false);
  assert.deepEqual(restored.drafts, saved.drafts);
  assert.equal(restored.pendingBatch.cursor, saved.pendingBatch.cursor);
  assert.equal(JSON.stringify(restored).includes('"password"'), false);
  assert.equal(saveDemo(blockedStorage, state).ok, false);
  ```
  In `workflow.test.js`: creare selezione, candidato, override, preview, batch; eseguire un passo, serializzare/ricaricare, completare e annullare; confrontare contenuto originale, escluso revision. Testare anche percorso solo manuale.
- [ ] Eseguire i due file di test: FAIL. Implementare loader/saver validando gli oggetti prima di usarli; JSON non valido torna a demo sicura con messaggio di recupero, senza renderizzare contenuto arbitrario come HTML. Reset richiede conferma quando perde bozze/storico; logout conserva il lavoro ma cambia autenticazione.
- [ ] Integrare runner UI: salvare piano e prenotazione prima di ogni nuova mutazione, poi checkpoint per file. Se lo storage fallisce prima dell’applicazione, fermare la lavorazione con messaggio; non dichiarare durabilità. Salvare anche cursore e risultati della ricerca bulk. Dopo reload, mostrare stato interrotto/paused e comando Resume per ricerca o applicazione; i timer ripartono solo dopo login e ripresa esplicita. Cancellazione interrompe prima del prossimo file; navigare tra viste non perde la lavorazione. Testare che Resume completi la ricerca rimanente senza duplicare risultati e che ricerca/applicazione non siano mai entrambe running.
- [ ] History mostra progresso, risultati per file, errore/riprova, batch completi/parziali/cancellati, quota usata e batch rimossi. Undo disponibile solo quando consentito; pruning comunica che gli undo più vecchi non sono più disponibili. Riprova dei falliti crea un nuovo preview/batch sui soli falliti, senza riapplicare i riusciti.
- [ ] In Settings aggiungere un’area `Demo scenarios` dichiarata: normal, no match, provider unavailable, load error, partial failure, name conflict, near undo quota, expired undo, external change. `expired undo` mostra l’esito del pruning e l’indisponibilità dell’undo rimosso; `external change` altera esplicitamente un file simulato dopo l’applicazione, facendo bloccare l’undo con motivazione. Controlli espliciti e deterministici rendono ogni stato raggiungibile senza manipolare localStorage o affidarsi a errori casuali. Nessuna opzione demo presentata come configurazione del prodotto reale.
- [ ] `npm test` e build: PASS. Browser: refresh durante batch, Resume, cancel, retry dei falliti, History/Undo, quota e reset confermato. Verificare l’avviso storage disabilitato e il limite documentato fra schede. Commit: `feat: persist full demo workflow and expose history scenarios`.

## Task 7: Esperienza completa da telefono e accessibilità

**Files:** App, componenti interessati, CSS/token/Icon; nessun nuovo livello applicativo.

**Interfaces:** mantenere i contratti precedenti. Mobile passa fra lista/editor/preview con Back; desktop conserva split A. La posizione lista viene applicata dopo il render tramite `list.scrollTop`, senza ricreare la selezione.

- [ ] Prima delle correzioni, eseguire in browser il percorso completo a 360/390 px e da tastiera a 1440 px; registrare i difetti concreti su `.impeccable/review/willem-complete/ux-before.md`. Non aggiungere test CSS che copiano i valori implementati.
- [ ] Correggere in un’unica passata tabella mobile, editor dedicato, campi avanzati, etichette Mixed, dialoghi di conferma/reset, focus al cambio vista e ritorno al titolo selezionato. Toolbar e tastiera non coprono le azioni. Touch target almeno 44×44; nomi lunghi/Unicode e messaggi non causano scroll orizzontale della pagina.
- [ ] Focus distinguibile e non dipendente dal giallo su bianco; niente significati comunicati solo dal colore. Errori associati ai campi; stato/progresso annunciati senza un annuncio per ogni tick. Respect reduced motion. Restituire il focus correttamente da conferme e menu.
- [ ] Ripetere la stessa matrice a 360, 390, 768, 1440 in entrambi i temi, con i flussi selezione bulk, alternativa match, bootleg, upload cover, conflitto, apply parziale e undo. Nessuna perdita di draft/selezione/scroll tornando indietro. `npm test` e build: PASS. Commit: `fix: complete responsive metadata workflow and keyboard access`.

## Task 8: Verifica finale, documentazione e consegna del prototipo

**Files:** `prototype/README.md`, `DESIGN.md`, `.impeccable/design.json`, `.impeccable/surfaces/prototype-src-app-svelte.md`, `docs/superpowers/reports/2026-11-17-complete-prototype.md`; evidenze sotto `.impeccable/review/willem-complete/`.

- [ ] Eseguire `npm test` e `npm run build` da `prototype/`, registrando output, eventuali warning e dimensione bundle senza presentarla come misura della RAM del backend. Nessun nuovo ciclo di test oltre questi se nulla cambia.
- [ ] Verifica browser con Chrome DevTools tramite browser-tester: login password, caricamento/errore/riprova/fine lista, selezione oltre le righe caricate, no match/manuale, album incompleto, bootleg con override dopo cambio candidato, cover, conflitto, conferma, partial/cancel/resume/retry, undo e quota; reload almeno in editor e durante batch. Network soltanto locale, console senza errori inattesi. Verificare nuovamente dev/preview **1846** e rifiuto porta occupata.
- [ ] Prova separata `?scale=100000`: scorrere fino in fondo e tornare, verificare ≤81 righe Track nel DOM, cache ≤96 e nessun array iniziale con tutti i Track. Testare cambio filtro sui dati normali; chiarire che la sorgente estesa è sola lettura e non misura backend/memoria di produzione.
- [ ] Catturare e aprire screenshot desktop e mobile, light/dark, editor, preview, History e conflitto. Verificare contrasto dei ruoli effettivamente renderizzati e semantica/keyboard; controllare palette anche con simulazione di deficit cromatici. Correggere difetti materiali, poi ricontrollare solo le superfici toccate.
- [ ] Usare impeccable per la revisione visiva e aggiornare per fusione il design system esistente alla scelta Argento approvata, preservando contesto prodotto e sostituendo le vecchie decisioni superate. Documentare la superficie A con lista/editor e responsive; non avviare un nuovo giro di scelta palette. Conservare la provenienza di eventuali asset raster; gli SVG geometrici originali non richiedono generazione immagini.
- [ ] Revisione indipendente finale di codice collegato e screenshot contro entrambe le specifiche: scope, override/cancellazioni, stale state, quota/undo, virtualizzazione e fedeltà visiva. Correggere rilievi materiali e ripetere i controlli pertinenti; niente auto-certificazione della sola schermata principale.
- [ ] README: avvio `npm ci`, `npm run dev`, URL/password, build/preview, sequenza di prova completa, scenari demo, dati sintetici, reset, persistenza/limiti storage e multi-scheda. Report: verifiche realmente osservate, limiti rimasti, schermate e differenze rispetto al mockup motivate.
- [ ] Commit: `docs: document and verify complete willem prototype`. Consegnare un prototipo avviabile e interamente percorribile; niente deploy pubblico o motore reale implicito.

## Documentazione tecnica verificata per il piano

Consultata tramite Context7 il 17 novembre 2026, con risoluzione preliminare dei nomi ufficiali:

- Svelte 5.57.3: [lifecycle e cleanup sincrono](https://github.com/sveltejs/svelte/blob/svelte%405.57.3/documentation/docs/06-runtime/03-lifecycle-hooks.md). Observer, listener e timer devono avere teardown; niente cleanup restituito da una callback `async` di `onMount`.
- Vite: [server options](https://github.com/vitejs/vite/blob/main/docs/config/server-options.md) e [preview options](https://github.com/vitejs/vite/blob/main/docs/config/preview-options.md). Configurare esplicitamente sia `port` sia `strictPort` per sviluppo e preview; quest’ultima non usa automaticamente la porta del server.

Non sono state verificate le API delle fonti musicali: il piano non le usa. Le verifiche delle integrazioni reali restano nel progetto successivo.

## Copertura e criterio di fine

| Richiesta | Task |
| --- | --- |
| Lista infinita, selezione non legata alle pagine, grandi elenchi | 1–2, 8 |
| Flusso metadati realmente provabile fino a undo | 3–6, 8 |
| Tabella stile playlist, layout A | 2, 7 |
| UX completa e uso da telefono | 3–8 |
| Palette Argento, light/dark | 2, 7–8 |
| Porta 1846, sviluppo e preview | 2, 8 |
| Libreria unificata e specifiche già concordate | 1–8 |
| Sola password | 2, 6, 8 |

Il piano è stato ricontrollato contro le due specifiche: firme e modelli coincidono fra i task; i cinque rischi del Review Focus hanno test assegnati; nessun task richiede un backend. La revisione finale riguarda l’intero percorso, non l’ultimo task isolato.

**Esecuzione da scegliere dopo la lettura del piano:** Native consigliata, perché i task condividono stato, contratti e gli stessi componenti; implementazione nella sessione con una revisione indipendente finale. Alternativa subagent-driven con implementatore e revisore freschi per ogni task, a costo di maggiore coordinamento. Prima dell’esecuzione applicare la skill di isolamento del workspace; non creare un worktree durante questa sola pianificazione.
