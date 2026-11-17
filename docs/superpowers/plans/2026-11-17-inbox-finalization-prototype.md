# willem — Inbox Finalization Prototype Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Provare la revisione e la finalizzazione delle tracce nella Inbox, la modifica delle tracce in Music library e le scorciatoie di revisione.

**Architecture:** Estendere la SPA e lo stato locale esistenti in `prototype/`. I moduli di dominio preparano filtri, anteprime e batch, l’app orchestra checkpoint e navigazione, i componenti riusano tabella virtualizzata, editor e storico. Il secondo passaggio aggiunge strumenti sulla stessa Inbox dopo la verifica del primo.

**Tech Stack:** JavaScript ESM, Svelte 5.57.3, Vite 8.3.8, CSS, Node test runner, localStorage.

**Spec:** [Inbox e Music library](../specs/2026-11-17-inbox-finalization-design.md), con i vincoli ereditati dalla [revisione UX precedente](../specs/2026-11-17-library-ux-design.md).

## Global Constraints

- Il prototipo usa dati sintetici e simula tutte le scritture. Riutilizzare le dipendenze installate e mantenere `127.0.0.1:1846`.
- UI in inglese, supporto a tastiera, touch e temi light e dark. Editor affiancato su desktop e dedicato su telefono, tema Argento. Invocare Impeccable per le decisioni UX e leggere il relativo riferimento prima di modificare le viste.
- La lista resta continua e a finestra limitata, con **Load more** e modalità di scala da 100.000 righe a sola lettura. Per il dataset normale si possono ricavare gli ID dei risultati dalle fixture locali.
- Destinazione piatta `/music/`, estensione originale, pattern predefinito `{artist} - {title}`. Nessuna sovrascrittura o aggiunta automatica di suffissi. Scrittura simulata per MP3, FLAC e M4A.
- Mantiene bozze, sessioni precedenti, checkpoint, ripresa, annullamento e quota simulata di 5.000.000.000 byte.
- Eseguire i comandi Node e npm da `prototype/`. Baseline prima del piano: 53 test superati e build riuscita.

## Review Focus

1. Ricarica una sessione precedente con un batch a metà: formato storico e snapshot devono ancora consentire resume e undo (task 1).
2. Un cambio della fonte o dei tag dopo l’approvazione blocca la scrittura anche a parità di ID candidato (task 2).
3. Due file propongono lo stesso nome, oppure il nome diventa occupato dopo l’anteprima: nessun file sovrascritto e risultati indipendenti (task 2).
4. Nascondere la lista sul telefono o ricevere una risposta di range tardiva non deve perdere l’ancora della lista (task 3).
5. Riprovare da History dopo una correzione usa la bozza attuale e la sua approvazione, senza ripetere i file riusciti (task 5).

---

## Mappa dei file

| File in `prototype/` | Responsabilità |
| --- | --- |
| `src/lib/demo.js`, `src/lib/persistence.js`, `src/lib/library.js` | Fixture, migrazione e validazione, ordinamento e range comuni |
| `src/lib/editing.js`, `src/lib/preview.js`, `src/lib/operations.js` | Approvazione legata alla bozza, piano di scrittura distinto per azione, storico e undo |
| `src/App.svelte` | Contesto della pagina, checkpoint, transizioni, ricerca esistente e integrazione delle operazioni |
| `src/components/Library.svelte`, `src/components/Editor.svelte`, `src/components/Preview.svelte`, `src/components/Artwork.svelte`, `src/app.css` | Tabella e filtri, revisione e anteprima, apertura delle cover, focus e layout |
| `src/components/History.svelte` | Risultati per file e accesso ai tentativi successivi |
| `tests/`, `README.md` | Regressioni di dominio e istruzioni della demo |

## Passaggio 1 — Flusso principale

### Task 1 — Stato, migrazione, query e ordinamento

**File:** `src/lib/{demo,persistence,library}.js`, nuovo `tests/inbox-state.test.js`, test esistenti di persistenza, range e scenari.

**Interfacce:** `pages.inbox` e `pages.library` hanno forma `{ filters, sort, selection: { ids }, list: { scrollTop, loadedCount, anchorId } }`. `page: 'inbox' | 'library'` rimane l’origine durante preview e History. `matchingIds(tracks, options)` e `queryRange(tracks, options)` condividono filtro e ordinamento, con opzioni `{ page, filters, sort, reviewById, offset?, limit? }`. Le query senza `page` mantengono il contratto esistente finché ci sono chiamanti legacy. `reviewById` è una mappa di `{ status, reason?, provider?, score? }` alimentata dal task 2.

- [ ] **Scrivere i test di migrazione.** Usare snapshot v1 e v2 reali per forma, inclusa una v2 con uno dei due file già scritto e uno pendente. Asserire `state.pendingBatch.status === 'paused'`, `cursor === 1`, uguaglianza degli snapshot dei due file, selezione partizionata per `location`, bozze identiche e date assenti ancora sconosciute. Dopo resume e undo, verificare entrambi i percorsi originali.
- [ ] **Scrivere i test di query.** Su fixture con ID `a,b,c` verificare che Inbox e Music library siano disgiunte, che formato più sottocartella più similarità includano il solo ID previsto, e che concatenare i range restituisca esattamente `matchingIds`. Coprire i limiti inclusivi di similarità 0 e 100, parità risolta per ID e data mancante in fondo.
- [ ] **Eseguire il rosso.** `node --test tests/inbox-state.test.js` deve fallire su contesti indipendenti e query della pagina.
- [ ] **Implementare stato e migrazione.** Leggere v1 e v2 con i rispettivi controlli, normalizzare i contesti per posizione e aggiungere la forma v3. Salvare v3 in uno slot distinto per proteggere la sessione se viene riaperta una versione precedente. Estendere il reset a tutti gli slot. Conservare byte di quota e contenuto dei batch legacy. Inizializzare le nuove sessioni in Inbox. Validare filtri, selezioni e campi opzionali prima di salvare.
- [ ] **Estendere la query.** Inbox: ricerca, stato, formato, sottocartella, presenza di tag o cover, fonte e similarità della proposta, problemi di spostamento. Tag mancanti significa titolo, artista o album vuoto. Music library: ricerca, artista, formato, album, anno, genere, cover e intervallo inclusivo di finalizzazione. Usare dati effettivi del file per tag e cover; fonte e score provengono dalla proposta. Aggiungere data di arrivo deterministica alle nuove fixture Inbox, data di finalizzazione alle sole fixture nuove già in Music library e posizione di ingresso come fallback stabile per record legacy senza data. Conservare la ricerca su titolo, artista, album e nome del file.
- [ ] **Verificare e salvare il task.** `npm test` esce con zero fallimenti. Commit `feat: add per-page prototype state and filters`.

### Task 2 — Approvazione, anteprima, spostamento e undo

**File:** `src/lib/{editing,preview,operations,persistence}.js`, nuovo `tests/inbox-workflow.test.js`.

**Interfacce:** `approvalSummary(tracks, drafts, ids, { individual = false } = {}) -> { eligibleIds, skipped }`, con `skipped` che associa ID a motivi. `approveDraft(track, draft) -> Draft` aggiunge `approvedRevision`; le mutazioni dei contenuti della bozza rimuovono l’approvazione. `buildPreview(tracks, drafts, { ids, pattern, operation, finalizedAt })`, con `operation: 'move' | 'library-edit'` e comportamento legacy se omessa. Un item di spostamento salva la bozza approvata in `approvedDraft`. `createBatch` propaga `operation` e include la bozza nella quota. `undoLatest` restituisce `restoredDrafts` per gli spostamenti riusciti annullati.

- [ ] **Scrivere i test di approvazione.** In un gruppo con candidato selezionato, avviso di durata, override manuale e traccia senza match, asserire che il riepilogo escluda avviso e assenza di candidato. Approvare individualmente entrambi. Verificare file e percorso identici dopo l’approvazione, override intatto, perdita dell’approvazione dopo cambio tag, cover o candidato anche con stesso ID, conservazione dopo cambio del solo nome e invalidità quando cambia `track.revision`.
- [ ] **Scrivere i test di anteprima e batch.** Due nomi uguali nello scope escludono entrambe le tracce e non cambiano il loro stato di lista se il conflitto è solo nel gruppo. Un terzo file valido si sposta e riceve il timestamp passato. Una destinazione occupata tra anteprima e step restituisce errore con il file sorgente invariato. Undo ripristina posizione, tag, cover e bozza riapprovata per la nuova revisione. Una modifica in Music library conserva percorso e data, anche con pattern invalido, e una rinomina esplicita cambia il nome conservando l’estensione. Verificare ricarica dopo il primo file e fallimento del secondo.
- [ ] **Eseguire il rosso.** `node --test tests/inbox-workflow.test.js` deve fallire sui nuovi contratti.
- [ ] **Implementare revisione e anteprima.** Riutilizzare `effectiveTrack` e la regola esistente di avviso su durata oltre 15 secondi, condividendola con l’editor. L’azione bulk usa il match già assegnato, compreso quello preselezionato. Aggiungere `inboxReview(track, draft, tracks, { pattern, failure? }) -> { status, reason?, provider?, score? }`. Usare `review | ready | blocked` nel lookup, con etichette **Needs review**, **Ready to move**, **Blocked**. Riutilizzare la validazione del nome e dei formati; distinguere gli impedimenti per singolo file dalle collisioni limitate allo scope. Un errore storico vale per la revisione del file e per il piano che l’ha prodotto; una correzione pertinente permette di ricalcolare l’idoneità.
- [ ] **Estendere checkpoint e undo.** Validare operazione, timestamp e bozza nello snapshot. Congelare gli applicabili, usare la stessa data di finalizzazione nel batch e preservare i controlli su occupazione e revisione al momento della scrittura. Riassociare la bozza ripristinata alla revisione prodotta da undo. Preservare i percorsi esistenti per batch legacy.
- [ ] **Verificare e salvare il task.** `npm test` esce con zero fallimenti. Commit `feat: separate approval from simulated finalization`.

### Task 3 — Flussi nelle due pagine, scroll e cover

**File:** `src/App.svelte`, `src/components/{Library,Editor,Preview,Artwork,History}.svelte`, `src/app.css`, `README.md`; aggiornare `src/lib/demo.js` per mantenere utilizzabili gli scenari.

**Interfacce:** `Preview` riceve `operation` e `onBack`. `App` congela gli ID del riepilogo quando si apre la conferma e li rivalida prima del checkpoint. `Library` riporta ancora di riga e offset nel contesto della pagina. `Artwork` usa il dato attuale o proposto già ricevuto dai chiamanti.

- [ ] **Riprodurre il reset dello scroll prima di modificare il codice.** Usare Chrome DevTools a 390 e 1440 px, partire a metà lista, aprire e chiudere l’editor e passare dall’anteprima. Registrare prima riga visibile e `scrollTop`. Ripetere con cambio breakpoint e range asincrono.
- [ ] **Collegare navigazione, filtri e azioni.** Usare il contesto indipendente per pagina e dare nomi accessibili alle voci nav sul telefono. Mostrare in Inbox ricerca, stato e formato, e in Music library ricerca, artista e formato. Gli altri filtri vanno in **More filters**. Separare **Sort** dai filtri, con arrivo e priorità in Inbox e titolo, artista, anno e finalizzazione in Music library. Riutilizzare **Select all results** per fissare l’ambito del filtro e dichiarare le selezioni nascoste nel riepilogo. Aggiungere approvazione individuale, **Accept all proposals** e **Move to Music library** in Inbox. Collegare **Find matches**, conferma dei tag e rinomina esplicita in Music library. Mantenere etichette e motivi di esclusione in Inbox e in anteprima e distinguere le operazioni in History. Se lo scope cambia o diventa obsoleto, ricalcolare l’anteprima prima di consentire la conferma.
- [ ] **Collegare checkpoint, undo e stato della pagina.** Rimuovere la bozza e la selezione Inbox di una traccia riuscita nel checkpoint che la trasferisce, senza aspettare la fine del batch. Applicare `restoredDrafts` nello stesso checkpoint di undo che ripristina file e storico. Conservare il contesto della pagina di origine per tornare dalla preview e riutilizzare i campioni esistenti per mostrare il conflitto di nome e il fallimento parziale.
- [ ] **Correggere la continuità nella lista condivisa.** Ancorare alla prima riga visibile e al suo offset. Ripristinare solo quando viewport e righe sono disponibili. Ignorare misure ed eventi da contenitori nascosti e risposte da richieste obsolete; ripristinare il focus con `preventScroll`. Se la riga non è più visibile usare il successore, poi il predecessore. Azzerare l’ancora solo su cambio esplicito di filtri o ordine. La modalità di scala resta a sola lettura e conserva render e cache limitati.
- [ ] **Rendere le cover effettive interattive.** Usare un dialog raggiungibile dai pulsanti delle cover e visualizzare il file con proporzioni originali. **Close** ed Esc chiudono e riportano il focus al pulsante oppure a un controllo visibile della sezione. Verificare che i segnaposto siano statici e che un click sulla cover non selezioni la traccia.
- [ ] **Verificare il passaggio 1.** Eseguire `npm test`, `npm run build` e provare a 360, 390, 768 e 1440 px, in light/dark e da tastiera. Verificare scope oltre le righe caricate, persistenza di approvazione, esclusioni dopo correzione, conflitto parziale, refresh, undo e modifiche in Music library. Ripetere le prove di scroll iniziali e verificare ancora invariata dopo la risposta tardiva. In `?scale=100000` verificare cache ≤96, righe renderizzate ≤80 più eventuale riga focalizzata. Aggiornare la guida demo e registrare i risultati per la prova del flusso principale.
- [ ] **Salvare il task.** Commit `feat: expose Inbox and Music library workflows`.

## Passaggio 2 — Strumenti di revisione

### Task 4 — Prossima traccia, viste salvate, gruppi e duplicati

**File:** `src/lib/{library,demo,persistence}.js`, `src/App.svelte`, `src/components/{Library,Editor}.svelte`, nuovo `tests/review-tools.test.js`.

**Interfacce:** `nextReviewId(orderedIds, currentId, reviewById) -> string | null`; `duplicateCandidates(tracks, track) -> Track[]`. `savedViews` per pagina, con record `{ id, name, filters, sort }`. La revisione di album richiama `groupSelection(tracks, 'album')`; quella per cartella usa la sottocartella di origine.

- [ ] **Scrivere i test.** Con ordine `[a,b,c]`, dopo `a` e con `b` pronta restituire `c`, poi `null`. Una vista ripristina filtro e ordinamento dopo reload, con selezione e bozze intatte; rinomina ed eliminazione riguardano soltanto la vista. Il gruppo per cartella distingue due percorsi con la stessa ultima directory ma antenati diversi. Due tracce in pagine diverse con titolo e artista equivalenti dopo normalizzazione sono candidate; escludere la traccia corrente e i valori mancanti.
- [ ] **Eseguire il rosso.** `node --test tests/review-tools.test.js` deve fallire sui nuovi contratti.
- [ ] **Implementare dati e controlli.** **Save & next** fa checkpoint e passa alla prima traccia successiva con stato `review` nel filtro corrente; conserva bozza e mostra fine coda quando esaurita. Le viste salvate usano copie dei filtri e ordinamento e accettano nomi non vuoti. La revisione di gruppo elenca i membri e riusa selezione ed edit bulk; l’album conserva posizioni mancanti e mapping individuale. Nel confronto duplicati mostrare durata, formato e percorso e offrire apertura della traccia nella propria pagina. Aggiungere almeno una coppia deterministica nelle fixture dimostrative, conservando ID e conteggi.
- [ ] **Verificare e salvare il task.** `npm test` e `npm run build` escono con codice 0. Ripetere in browser i quattro flussi, incluse una vista salvata dopo refresh e l’apertura di una candidata nell’altra pagina. Commit `feat: speed up Inbox review`.

### Task 5 — Recupero da History

**File:** `src/lib/operations.js`, `src/App.svelte`, `src/components/History.svelte`, `README.md`, `tests/inbox-workflow.test.js`.

**Interfacce:** `retryScope(batch, tracks) -> { operation, ids }` risolve il tipo dell’operazione e seleziona soltanto gli esiti `failed` ancora pertinenti alla posizione corrente del file. `onOpenFile(id)` risolve pagina e traccia dallo stato corrente. `onRetry(batch)` apre l’anteprima con lo scope restituito.

- [ ] **Scrivere il test di retry.** Da risultati `{ a: 'applied', b: 'failed', c: 'skipped' }` asserire scope `['b']`. Correggere la bozza di `b` dopo il fallimento e asserire che l’anteprima usi i nuovi tag, resti esclusa finché serve riapprovazione e non riporti il vecchio percorso o contenuto da History.
- [ ] **Eseguire il rosso.** `node --test tests/inbox-workflow.test.js` deve fallire sul nuovo contratto di recupero.
- [ ] **Collegare esiti e retry.** Per ogni fallimento mostrare il motivo e aprire la traccia corretta, anche se fuori dal filtro corrente. Rimuovere la ricostruzione che sovrascrive la bozza dal batch storico; calcolare una nuova anteprima dallo stato corrente. Segnalare file non più presenti o non pertinenti alla stessa azione. Per i batch legacy riconoscere dal confronto fra i percorsi salvati se il tentativo era uno spostamento o una modifica nella cartella finale. Lasciare l’azione bloccata mentre è in corso un’operazione incompatibile.
- [ ] **Verificare e salvare il task.** `npm test` e `npm run build` escono con codice 0. Provare da History una correzione seguita da retry con un file già riuscito. Aggiornare `README.md` e fare verifica finale con Impeccable; commit `feat: recover failed files from History`.
