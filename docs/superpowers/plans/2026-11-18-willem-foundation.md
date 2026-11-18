# Willem Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal** — Avviare un servizio autenticato che indicizza file veri e presenta le due liste, l’editor e le bozze persistenti con lo stile del prototipo.

**Architecture** — Un modulo Go alla radice, con `cmd/willem`, `internal/{web,library,store,audio,jobs}` e asset Svelte serviti dalla stessa origine. `prototype/` conserva l’entry point della demo e compila anche l’entry point reale, riusando componenti, CSS e navigazione.

**Tech Stack** — Go 1.27.4 come versione iniziale, Node 22.23.1 e toolchain Svelte/Vite già fissata nel lockfile del prototipo, SQLite. Usare `database/sql` e provare `modernc.org/sqlite` come primo driver. Fissare la versione del driver in `go.mod` dopo la prova di migrazione e persistenza su Linux. [Cronologia Go](https://go.dev/doc/devel/release)

**Spec** — [Specifica approvata](../specs/2026-11-18-willem-product-design.md)

## Global Constraints

- Ubuntu 26.04 LTS, un account locale, servizio Go unico e tre radici distinte. Inbox ricorsiva e Music library piatta, anche su mount locali diversi.
- UI in inglese, On Air Acid Mint chiaro e scuro. Demo di riferimento `dad9a45`. Segreti e campioni entrano solo nelle prove locali autorizzate.
- Obiettivi a 100.000 record: 256 MiB a riposo, picco di 512 MiB durante una lavorazione seriale. Pagine limitate e aggiornamenti di avanzamento durante i lavori.

## Review Focus

- Radici sovrapposte e symlink esterni → `TestValidateRoots` e `TestScanSkipsSymlinks`.
- Shutdown durante scansione → `TestInterruptedScanKeepsExistingIndex`.
- Selezioni fuori filtro e modifica concorrente → `TestScopeCounts` e `TestFreezeRejectsChangedScope`.
- Bozza bulk con valori precedenti diversi → `TestDraftPatchKeepsUntouchedFields`.
- Sessione scaduta o richiesta di mutazione da un’origine diversa → `TestSessionAndOrigin`.

## Task 1 — Servizio autenticato e compilazioni separate

**File** — `go.mod`, `cmd/willem/main.go`, `internal/web/{server,auth,server_test}.go`, `internal/web/dist/`, `prototype/{app.html,package.json,vite.config.js}`, `prototype/src/production/{main.js,App.svelte}`, `.gitignore`.

**Contratto prodotto** — Modulo Go `willem`. `web.New(cfg Config) (http.Handler, error)`. `GET /healthz` restituisce solo lo stato del processo. `POST /api/session` accetta `{password}`, `GET /api/session` restituisce stato e token CSRF autenticato, `DELETE /api/session` invalida la sessione. Errori API con `{code,message}` in inglese. `WILLEM_PASSWORD_HASH` e `WILLEM_ORIGIN` sono obbligatori. Il binario include un comando `hash-password` che legge da stdin. La demo continua sulla porta 1846. `npm run build:app` emette gli asset da incorporare in `internal/web/dist`.

- [ ] Scrivere `TestSessionAndOrigin` con `assert` equivalenti a `status(unauthenticated) == 401`, `status(wrongOrigin) == 403`, `status(expiredSession) == 401` e `cookie.HttpOnly && cookie.Secure` sulla configurazione HTTPS. Aggiungere `TestMissingPasswordHash` e `TestHealthDoesNotExposeConfig`.
- [ ] Eseguire `go test ./internal/web -run 'TestSessionAndOrigin|TestMissingPasswordHash|TestHealthDoesNotExposeConfig'` dopo il solo bootstrap del modulo e verificare che i test falliscano sulle interfacce o sui comportamenti mancanti.
- [ ] Implementare i contratti. Usare hash Argon2id con memoria e concorrenza misurate, token di sessione casuali, durata limitata, logout e rate limit con memoria limitata. Controllare l’origine per il login e origine e CSRF per le mutazioni autenticate. Consentire HTTP solo su loopback in sviluppo, con opzione esplicita. Usare un entry point reale separato da demo e theme preview. Tenere compilabili i test Go senza asset generati con una directory incorporata contenente un segnaposto tracciato. Il binario di rilascio richiede la build reale.
- [ ] Verificare `go test ./internal/web` e `npm --prefix prototype ci`, `npm --prefix prototype test`, `npm --prefix prototype run build`, `npm --prefix prototype run build:app`. Le due build producono entry point distinti e quella reale si carica dal binario Go.
- [ ] Commit `feat: add authenticated willem service and app build`.

## Task 2 — Indice, modelli condivisi e scansione incrementale

**File** — `internal/library/{models,scan,scan_test}.go`, `internal/store/{store,tracks,migrations_test}.go`, `internal/store/migrations/001_library.sql`, `internal/audio/probe.go`, `internal/web/library.go`.

**Contratto prodotto** — `store.Open(path string) (*Store, error)`, `library.ValidateRoots(roots Roots) error`, `library.Scan(ctx context.Context, roots Roots, index ScanIndex, probe Prober) error`. `Track{ID, Root, RelativePath, Revision, Format, Tags, DurationMS, CoverID, Writable, ArrivedAt, FinalizedAt}`. `Tags` è `map[string][]string`, con campi e valori multivalore della specifica. `Prober` è una funzione con la firma di `audio.Probe(ctx context.Context, file *os.File) (audio.Metadata, error)`. Il pacchetto audio restituisce tag, durata, cover e formato e resta indipendente dall’indice. `GET /api/tracks/{id}` autenticato. Impostazioni server `WILLEM_INBOX`, `WILLEM_LIBRARY`, `WILLEM_DATA`.

- [ ] Scrivere `TestValidateRoots`, `TestScanSkipsSymlinks`, `TestScanIsIncremental`, `TestInterruptedScanKeepsExistingIndex` e `TestMigrationsPersist`. Asserire che un file esterno sia escluso, una riga invariata conservi ID e revisione, un file rimosso scompaia dopo una scansione conclusa, una scansione interrotta conservi l’indice precedente e una riapertura conservi i dati.
- [ ] Eseguire `go test ./internal/library ./internal/store` e verificare il fallimento sulle parti mancanti.
- [ ] Implementare scansione per generazioni, con batch limitati e pubblicazione delle rimozioni solo dopo completamento. Risolvere percorsi con handle radicati e rifiutare symlink in ingresso. Indicizzare Inbox ricorsiva e livello principale di Music library, file esistenti inclusi. Impostare limiti SQLite, applicare migrazioni transazionali e usare una revisione monotona quando cambia il file. Inserire MP3, FLAC, M4A e WAV nell’indice e lasciare `Writable` dipendente dalla matrice verificata nel piano scritture.
- [ ] Verificare `go test ./internal/library ./internal/store ./internal/web` e rieseguire il caso di persistenza su Linux con il driver scelto.
- [ ] Commit `feat: index real tracks with bounded incremental scans`.

## Task 3 — Query, selezione, bozze e viste

**File** — `internal/library/{query,scope,drafts,review,workflow_test}.go`, `internal/store/{views,scopes,drafts}.go`, `internal/store/migrations/002_workflow.sql`, `internal/web/{tracks,workflow}.go`.

**Consuma** — `store.Store`, `library.Track`, `library.Tags` del task 2.

**Contratto prodotto** — `GET /api/tracks?view=inbox|library&offset=n&limit=n` restituisce `{items,total,generation}` con 100 righe al massimo e criteri ammessi per vista. `POST /api/scopes` crea uno scope con filtro o ID espliciti, `PATCH /api/scopes/{id}` aggiorna inclusioni ed esclusioni e restituisce `{selected,outsideFilter}`. `library.FreezeScope(ctx, scopeID, generation, visitor)` percorre `{trackID,revision}` in ordine stabile. `PATCH /api/drafts/{id}` e `PATCH /api/scopes/{id}/drafts` accettano `{set,clear,coverId}` con revisione attesa. `GET /api/tracks/{id}/related?kind=album|folder|duplicates`, CRUD `/api/views` e `/api/settings`. `library.Draft` conserva override, candidato scelto, revisione base e approvazione, quando presente.

- [ ] Scrivere `TestScopeCounts`, `TestFreezeRejectsChangedScope`, `TestDraftPatchKeepsUntouchedFields`, `TestPageLimitAndStableOrder`, `TestReviewAcrossRoots` e `TestSavedViewsRoundTrip`. Asserire che filtro con risultati non caricati li includa senza lista ID lato client, una revisione diversa invalida lo scope confermato, il bulk conservi tutti i campi non toccati, due titoli uguali abbiano ordine stabile e i duplicati possano provenire da entrambe le radici.
- [ ] Eseguire `go test ./internal/library ./internal/store ./internal/web -run 'TestScope|TestFreeze|TestDraftPatch|TestPageLimit|TestReview|TestSavedViews'` e verificare il fallimento atteso.
- [ ] Implementare ricerca, filtri e ordinamenti di `prototype/src/lib/library.js` nel lato server. Usare ID come ultimo criterio e revisioni di lista per riconoscere cambi fra pagine. Compilare le query da campi consentiti con parametri. Mantenere scope grandi in SQLite e le visite limitate in memoria. Salvare bozze e viste con transazioni e errori leggibili per revisioni obsolete. Usare titolo e artista normalizzati per i duplicati e restituire durata, formato e percorso.
- [ ] Verificare `go test ./internal/library ./internal/store ./internal/web` su dati con campi misti e 100.000 righe generate. Il browser riceve in ogni risposta al massimo 100 righe, anche con selezione totale.
- [ ] Commit `feat: persist filtered scopes, drafts and saved views`.

## Task 4 — UI reale e stato dei lavori

**File** — `prototype/src/production/{App.svelte,api.js,workspace.js}`, `prototype/src/components/{Library,Editor,Settings,Artwork}.svelte`, `prototype/tests/production-workspace.test.js`, `internal/jobs/{jobs,jobs_test}.go`, `internal/store/migrations/003_jobs.sql`, `internal/web/jobs.go`.

**Consuma** — API dei task 1–3, `getWindow` e componenti/stili condivisi del prototipo.

**Contratto prodotto** — `createWorkspace(api)` gestisce autenticazione, lista, pagina e ancora, selezione, editor, ritorno da anteprima e job attivi. `jobs.Store` registra ID, tipo, stato, contatori e arresto richiesto. `POST /api/scans` crea una scansione e restituisce `jobId`. `GET /api/jobs/active` riscopre i lavori in corso, anche da un nuovo browser. `GET /api/jobs/{id}` e `POST /api/jobs/{id}/cancel` servono scansioni, ricerca e operazioni successive. Lavori e stato restano nel server dopo una ricarica.

- [ ] Scrivere `production-workspace.test.js` per verificare richiesta delle sole pagine visibili, ritorno all’ancora e stato del filtro dopo back, selezione fuori filtro, Save & next sulla prossima selezionata da rivedere e fine coda, vista salvata dopo refresh. Scrivere `TestJobSurvivesRestart` e `TestCancelHasPersistentState`.
- [ ] Eseguire `npm --prefix prototype test` e `go test ./internal/jobs` e verificare che falliscano i nuovi casi.
- [ ] Collegare i componenti del prototipo a `createWorkspace(api)`. Conservare design e azioni di riga, editor singolo/bulk, review di album/cartella, duplicati e controlli tastiera/touch. Usare stato server per bozze, viste e lavori e limitare lo stato locale a navigazione e preferenze UI. Aggiornare il progresso solo finché un lavoro è attivo.
- [ ] Verificare `npm --prefix prototype test`, `npm --prefix prototype run build:app` e `go test ./...`. In browser aprire dati di prova, salvare una bozza, tornare alla stessa riga e ricaricare. La demo rimane avviabile mediante il proprio entry point.
- [ ] Commit `feat: connect prototype workspace to the real service`.
