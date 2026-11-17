# Audio Tagger Prototype Implementation Plan

**Superseded for future execution:** proseguire con `2026-11-17-complete-library-prototype.md`, basato sulla revisione UX approvata. Questo documento conserva la cronologia del task 1 completato; paginazione, palette e login qui descritti sono superati.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Costruire un prototipo Svelte interattivo e responsive, in inglese, con cui correggere le specifiche prima del motore reale.

**Architecture:** SPA con dati sintetici e operazioni simulate nel browser; nessuna API esterna e nessun accesso alla musica reale. Modello JavaScript puro per selezione, modifiche e undo, componenti Svelte per i flussi, localStorage per ripristinare la demo nello stesso browser. Il backend Go/SQLite e il Compose dell'app reale restano fuori da questo piano.

**Tech Stack:** Svelte 5, Vite, JavaScript ESM, CSS, Node.js test runner e assert standard; nessuna libreria UI, router, store esterno o backend fittizio separato. Le versioni compatibili vengono risolte all'avvio e fissate nel lockfile. Ambiente rilevato: Node 22.23.1, npm 10.9.8.

**Spec:** `docs/superpowers/specs/2026-11-16-audio-tagger-design.md`, approvata dall'utente, con UI in inglese.

**Execution scope (updated by user):** implementare solo Task 1 in questa sessione; nome prodotto `willem`. Le schermate del task hanno già qualità visiva da prodotto finale. I test end-to-end usano Chrome DevTools MCP e le relative skill, esclusivamente tramite subagent Luna con effort medium.

**Theme update:** Task 1 include light e dark mode, scelta persistita e disponibile anche nel login; primo avvio secondo la preferenza del sistema operativo.

## Global Constraints

- UI in inglese, inclusi etichette, pulsanti, messaggi di errore e testi del prototipo.
- UI molto semplice, responsive e completamente utilizzabile da telefono; progettazione con impeccable.
- Ingresso ricorsivo; destinazione piatta; formato di rinomina configurabile.
- Cover esclusivamente incorporate nei file simulati; nessuna immagine laterale nella libreria.
- Anteprima e conferma prima dell'applicazione; conflitti mai risolti sovrascrivendo altri file.
- Undo dall'ultima operazione applicata alla precedente; quota simulata di 5 GB decimali con pruning di batch interi.
- Nessuna chiamata alle fonti reali, fingerprint reale, scrittura audio o autenticazione reale.
- Il prototipo dichiara dati e comportamenti simulati; non rappresenta un benchmark della libreria reale.
- Verificare almeno 360, 390, 768 e 1440 px, tastiera e touch.
- Niente implementazione del prodotto reale prima del feedback sul prototipo e dell'approvazione delle specifiche riviste.

## Review Focus

1. Cambiare candidato dopo un titolo personalizzato deve preservare l'override; test del task 2.
2. Selezioni attraverso pagine e filtri non devono applicare modifiche a file involontari; test del task 1 e task 3.
3. Un'applicazione parziale o un refresh devono mantenere distinguibili file completati e file falliti, con undo corretto; task 3.
4. Pattern e nomi Unicode, valori mancanti e collisioni tra più file selezionati devono fermare le scritture interessate; task 2 e task 3.
5. Su telefono, editor, tastiera, conferma e azioni bulk non devono nascondere controlli o perdere la selezione; verifica del task 4.

## Files and interfaces

Prototipo in `prototype/`, separato dalla futura applicazione reale.

- `package.json`, `package-lock.json`, `vite.config.js`, `index.html`: build e avvio locale.
- `src/main.js`, `src/App.svelte`, `src/app.css`: montaggio, navigazione fra viste, sessione dimostrativa e stile condiviso.
- `src/lib/library.js`: fixture, pagina, filtri e selezione stabile.
- `src/lib/editing.js`: candidati simulati, override, campi misti e anteprima.
- `src/lib/operations.js`: applicazione simulata, storico, quota e undo.
- `src/lib/persistence.js`: serializzazione e ripristino della demo con gestione degli errori del browser.
- `src/components/Library.svelte`, `Editor.svelte`, `Review.svelte`, `History.svelte`: superfici principali; impostazioni e scenari demo possono restare in App se piccoli.
- `tests/library.test.js`, `editing.test.js`, `operations.test.js`, `persistence.test.js`: test della logica con `node:test` e `node:assert/strict`.
- `README.md`: avvio, percorso di prova, credenziali dimostrative, reset e limiti.
- `public/covers/`: poche immagini dimostrative locali e riutilizzabili, con provenienza registrata se generate o scaricate; nessun caricamento remoto obbligatorio.
- Alla radice: `DESIGN.md`, `.impeccable/design.json` e il surface brief richiesto da impeccable; screenshot in `.impeccable/review/`.

Il modello usa oggetti serializzabili: `Track` con id stabile, percorso, formato, durata, tag, cover e revisione; `Draft` con candidato, override e campi esplicitamente cancellati; `PreviewItem` con valori prima/dopo, destinazione ed errori; `Batch` con ID, stato, esiti per file e dati per undo. L'ID non cambia dopo la rinomina. I dettagli interni non usati dalla UI non vanno aggiunti.

## Task 1: Demo navigabile, dataset e selezione

**Stato:** completato. Verifiche e revisione in `docs/superpowers/reports/2026-11-17-task1-completion.md`. Task 2–5 non eseguiti.

**Files:** configurazione in `prototype/`, `src/main.js`, `src/App.svelte`, `src/lib/library.js`, `src/lib/persistence.js`, `tests/library.test.js`, `tests/persistence.test.js`.

**Interfaces:**
- `createDemoLibrary(): Track[]`: 48 tracce deterministiche; almeno album completo, album incompleto, compilation, bootleg, tag mancanti, file già in destinazione, formati MP3/FLAC/M4A/Ogg/Opus/WAV/AIFF e nomi Unicode/lunghi.
- `queryPage(tracks, { query, location, format, status, page, pageSize }): { items, total }`, pagina iniziale di 12 elementi.
- `resolveSelection(tracks, selection): string[]`: selezione esplicita o snapshot dei risultati filtrati; non dipende dalla pagina visualizzata.
- `loadDemo(storage): object | null`, `saveDemo(storage, state): { ok, error? }`, `resetDemo(storage): void`, usando la chiave versionata `audio-tagger-demo:v1`.

- [x] Scrivere i test: `page_contains_12_of_48_tracks`, `selection_survives_pagination`, `select_all_freezes_current_filter_results`, `clear_selection_affects_no_tracks`, `invalid_saved_state_falls_back_safely`, `storage_failure_does_not_claim_persistence`. Asserire esattamente gli ID selezionati prima e dopo il cambio filtro.
- [x] Avviare la configurazione minima npm per eseguire `node --test`; eseguire i test e osservare errori per implementazioni mancanti.
- [x] Implementare fixture, filtri e selezione senza servizi o librerie aggiuntive; persistere solo stato serializzabile e versione, gestendo JSON corrotto e localStorage indisponibile.
- [x] Aggiungere Svelte/Vite, entry e schermata dimostrativa essenziale. Login con `demo` / `demo`, avviso permanente `Prototype — simulated data. No real files are changed.` Logout conserva i dati della demo; reset li ripristina. Nessuna pretesa di protezione reale.
- [x] Eseguire `npm test` e `npm run build` dentro `prototype/`; tutti i test devono passare e il build produrre `dist/`.
- [x] Commit dei soli file del task, dopo verifica del diff.

## Task 2: Candidati, editor e anteprima di tag/percorsi

**Files:** `src/lib/editing.js`, `tests/editing.test.js`; cover locali in `public/covers/`.

**Interfaces:**
- `searchCandidates(track, { query, provider, mode }): Candidate[]`: fixture coerenti di MusicBrainz, Spotify, Deezer e Discogs; modalità singoli/album e fingerprint soltanto simulati.
- `resolveDraft(track, candidate, overrides): object`: tag e cover finali, con override manuali prioritari; i valori mancanti dalla fonte non cancellano quelli esistenti.
- `getMixedFields(tracks): object`: valore condiviso o stato misto esplicito per ogni campo.
- `buildPreview(tracks, drafts, { pattern, destination }): PreviewItem[]`: verifica anche collisioni fra selezionati e file già nella destinazione.

- [ ] Scrivere test con queste asserzioni: titolo `Original title (Bootleg edit)` invariato dopo cambio candidato; campo bulk non toccato conserva artisti diversi; cancellazione esplicita svuota soltanto il campo scelto; cover sostituita solo sugli ID interessati.
- [ ] Aggiungere test per pattern `{artist} - {title}`, estensione preservata, ingresso annidato che termina in destinazione piatta, nome personalizzato singolo, Unicode, campo vuoto, `/`, `..`, placeholder sconosciuto e collisione tra due file. Gli errori impediscono la conferma del file coinvolto.
- [ ] Eseguire i test e confermare il fallimento prima dell'implementazione.
- [ ] Implementare ricerca simulata, override e preview. Il pattern supporta `{artist}`, `{albumartist}`, `{title}`, `{album}`, `{year}`, `{track}` e `{disc}`; non aggiunge estensioni configurabili né directory. Default `/music/{artist} - {title}.ext` con estensione reale. Conservare i tag nascosti della fixture.
- [ ] Per album, fornire almeno un gruppo con candidato release e mapping tracce rivedibile; una selezione mista non deve diventare un album per default. Il punteggio è etichettato `Similarity`, senza fingere di essere il porting beets.
- [ ] Eseguire `npm test`; verificare fixture per risultati assenti, versioni alternative e provider non disponibile. Commit del task.

## Task 3: Applicazione, interruzioni, storico e undo simulati

**Files:** `src/lib/operations.js`, `tests/operations.test.js`, integrazione in `src/lib/persistence.js`.

**Interfaces:**
- `startBatch(state, preview, options): object`: stato successivo con selezione e preview congelate, ID batch e spazio undo prenotato.
- `advanceBatch(state): object`: completa un solo file o registra il suo errore; nessuna mutazione della sorgente ricevuta.
- `cancelBatch(state): object`: ferma prima del file successivo mantenendo gli esiti già completati.
- `undoLatestBatch(state): object`: ripristina soltanto file completati e non alterati esternamente, segnala conflitti e mantiene retry dei file bloccati.
- Le dimensioni undo sono contatori sintetici espliciti; limite esatto `5_000_000_000`. Non allocare gigabyte né fingere una vera occupazione filesystem.

- [ ] Scrivere test: selezione di tre ID cambia solo quei file; un errore sul secondo non annulla il primo; stop mantiene i completati; riavvio da stato serializzato riprende senza doppia applicazione; undo ripristina tag/cover/percorso/revisione e conserva i file esclusi.
- [ ] Scrivere test per modifica esterna e percorso originale occupato: undo segnala conflitto e non sovrascrive. Quota: rimuovere solo batch conclusi più vecchi; un batch oltre `5_000_000_000` non cambia nessun file né elimina lo storico esistente; mai espellere il batch attivo.
- [ ] Eseguire i test e osservare fallimenti prima di implementare.
- [ ] Implementare stato e transizioni deterministiche; ritardo visivo breve gestito dalla UI, senza dipendere da timer nei test. Un solo batch attivo. Ogni passo viene salvato; le revisioni impediscono applicazione di preview obsolete.
- [ ] Aggiungere scenari riproducibili e dichiarati nel pannello demo: errore provider, errore file, modifica esterna, collisione e quota quasi piena. Il reset riporta al dataset originale.
- [ ] Eseguire `npm test`; controllare applicazione parziale seguita da refresh e undo con lo stesso stato serializzato. Commit del task.

## Task 4: UI completa, semplice e responsive con impeccable

**Files:** `src/App.svelte`, `src/app.css`, componenti principali; surface brief e artefatti impeccable.

**Interfaces:** i componenti consumano direttamente le funzioni dei task 1–3 e aggiornano lo stato nella radice Svelte. Nessun router/store esterno o interfaccia API fittizia.

- [ ] Riprendere impeccable dal contesto già caricato: leggere `PRODUCT.md`, specifica e `reference/new-work.md`; completare concept-seed/direzione e il contratto richiesti prima di scrivere la UI. La richiesta di semplicità e il tema chiaro approvato vincolano le alternative; modalità `Operate`, percorso code-first per app screen. Non riaprire requisiti già confermati.
- [ ] Leggere `reference/craft-floor.md` immediatamente prima delle modifiche UI. Definire layout, tipografia, contrasto e comportamento mobile; usare controlli semantici con label e focus visibile.
- [ ] Implementare elenco, ricerca, filtri, paginazione e selezione tra pagine. Mostrare conteggio selezionato, scope `Select page` / `Select all results`, progresso e accesso a storico e impostazioni.
- [ ] Implementare editor singolo/bulk con `Mixed values`, ricerca alternativa, modalità album/singoli, valori correnti/proposti, campi manuali e cover upload locale validato. I file demo non supportati in scrittura sono chiaramente indicati e esclusi dall'applicazione. File immagine invalido produce un errore leggibile.
- [ ] Implementare preview con pattern configurabile e conflitti, conferma esplicita dei soli file validi, progresso applicazione/cancellazione, storico/undo e feedback sui conflitti. Eventuali errori non possono essere nascosti dietro un messaggio di successo globale.
- [ ] Su telefono usare una vista editor dedicata con ritorno all'elenco che mantiene selezione e posizione. Verificare tutti i campi comuni della specifica, ricerca e conferma tramite touch; nessuna azione solo hover o drag.
- [ ] Eseguire `npm test` e `npm run build`. Avviare `npm run dev -- --host 127.0.0.1` e verificare in browser i flussi a 360, 390, 768 e 1440 px; acquisire schermate valide, incluse editor/preview/history e stati vuoti/errore.
- [ ] Provare anche tastiera, focus, testo lungo, zoom e selezione di cover; correggere in un unico batch ciò che emerge dal primo giro. Seguire i limiti di verifica e le eventuali revisioni previste da impeccable. Commit del task.

## Task 5: Verifica finale, documentazione e consegna per feedback

**Files:** `prototype/README.md`, screenshot, `DESIGN.md`, `.impeccable/design.json`; aggiornamenti documentali se servono.

- [ ] Eseguire una prova completa: login demo → selezione tra pagine → ricerca → match alternativo → titolo bootleg manuale → cover → pattern → conflitto risolto → applicazione parziale → refresh → undo. Ripetere i passaggi essenziali a 390 px.
- [ ] Eseguire `npm test` e `npm run build`; riportare risultati reali, non attesi. Controllare che il browser non invii richieste alle fonti musicali e che non esista alcuna API filesystem.
- [ ] Completare detector, revisione indipendente e documentazione richiesti da impeccable, passando spec, contratto, percorso prototipo e tutte le schermate. Dichiarare che si tratta di un prototipo; non richiedere al revisore garanzie sul backend assente.
- [ ] Scrivere README con avvio `npm ci` e `npm run dev -- --host 127.0.0.1`, build `npm run build`, test `npm test`, credenziali demo, reset, scenari e limiti. Il prototipo non deve essere pubblicato sul proprio endpoint remoto come app autenticata.
- [ ] Controllare diff, lockfile, assenza di segreti e file generati non necessari; commit dei file finali e documenti. I commit non includono dipendenze installate, dist o screenshot scartati.
- [ ] Consegnare link alla preview e percorso del prototipo con invito a provare il flusso. Fermarsi prima dell'app reale; incorporare il feedback nelle specifiche prima del nuovo piano.

## Self-review del piano

- Copertura: i requisiti del prototipo della sezione 14 sono distribuiti nei task 1–5. La generazione facoltativa di 100.000 righe non viene realizzata qui: 48 fixture bastano a validare i flussi e non danno false garanzie di scala.
- Il limite undo è un comportamento simulato, non un archivio da 5 GB nel browser. Sicurezza reale, API, formati e memoria del container rimangono nel successivo piano del motore.
- Tutte le firme richiamate nei task sono definite sopra; selezione stabile e revisioni viaggiano attraverso preview/applicazione/undo.
- I cinque rischi indicati in Review Focus hanno prove assegnate. Nessun test aggiunto soltanto per confermare CSS o dettagli di implementazione.
- L'esecuzione richiede prima la revisione del piano e la scelta della modalità previste da writing-plans; eventuale isolamento Git va stabilito all'avvio dell'esecuzione, considerando che il repository era inizialmente senza commit.

## Documentazione consultata

Documentazione Svelte risolta e consultata tramite Context7, libreria `/sveltejs/svelte`: integrazione ufficiale con Vite tramite `@sveltejs/vite-plugin-svelte`, montaggio mediante `mount`, build statica in `dist/`. Riferimenti: https://svelte.dev/docs/svelte/getting-started e https://svelte.dev/docs/svelte/imperative-component-api. Versioni bloccate al momento dell'installazione, senza dipendere da istruzioni per una versione precedente.
