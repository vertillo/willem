# Willem File Operations Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal** — Applicare tag, cover, rinomina e spostamento dopo conferma, con ripresa e undo persistenti.

**Architecture** — `internal/audio` legge i metadati e riscrive su file temporanei. `internal/changes` governa anteprime, conferme e ripristini. I job usano il journal SQLite e lavorano un file alla volta. Indice, bozze e job di base sono definiti nel [piano base](2026-11-18-willem-foundation.md).

**Tech Stack** — Go, SQLite e filesystem Linux locali. La scelta del motore audio dipende dalle prove del task 1. Si riusano Preview, Artwork e History di Svelte.

**Spec** — [Specifica approvata](../specs/2026-11-18-willem-product-design.md)

## Global Constraints

- MP3, FLAC e M4A scrivibili. WAV indicizzato. Dichiarare ulteriori formati scrivibili dopo verifica. Audio codificato, estensione e metadati non toccati vengono preservati.
- Inbox ricorsiva, destinazione piatta, operazioni seriali, conferma esplicita, destinazione senza sovrascrittura. Il server costruisce il piano da revisioni e ID stabili.
- Quota undo di `5_000_000_000` byte attribuibili all’undo. Prenotazione prima di mutare, nessuna copia integrale nello storico, batch più vecchi espulsi solo se conclusi e dispensabili per il recupero.

## Review Focus

- Tag sconosciuti e più copertine → `TestAudioRoundTrip`.
- Revoca di approvazione solo quando cambia la bozza effettiva → `TestApprovalRevision`.
- Conflitto tardivo, spazio esaurito o mount diverso → `TestMutationConflicts`, `TestCrossMountCopy`, `TestCrashRecovery`.
- Quota insufficiente prima del primo file → `TestUndoQuotaReservation`.
- Conflitti undo prima e durante il batch → `TestUndoPreflightBlocksEntireBatch` e `TestUndoResumeAfterLateConflict`.

## Task 1 — Qualifica dei formati e adattatore di scrittura

**File** — `internal/audio/{probe,write,snapshot,formats_test}.go`, `internal/audio/testdata/`, `tools/audio-fixtures/`, `docs/audio-formats.md`.

**Consuma** — `audio.Probe` e `library.Tags` del piano base.

**Contratto prodotto** — `audio.ReadSnapshot(ctx context.Context, file *os.File) (Snapshot, error)`, `audio.Rewrite(ctx context.Context, source, temp *os.File, edit Edit) error`, `audio.Restore(ctx context.Context, source, temp *os.File, snapshot Snapshot) error`. `Edit{Set map[string][]string, Clear []string, CoverID *string}` usa `nil` per conservare la cover, stringa vuota per rimuoverla e ID per sostituirla. `Snapshot` conserva i metadati necessari al ripristino, il formato e i riferimenti a cover, con lunghezza verificabile. Conservare l’impronta del contenuto audio codificato per le verifiche di round-trip.

- [ ] Generare campioni con modifiche mirate e testi multivalore, cover multiple e tag non esposti. Scrivere `TestAudioRoundTrip` e `TestReadOnlyFormats`. Per MP3, FLAC e M4A asserire che `audioPrima == audioDopo == audioRipristinato`, che i campi intatti restino uguali e che i metadati ripristinati siano equivalenti. Verificare WAV in lettura. Provare scrittura WAV, Ogg Vorbis, Opus e AIFF prima di dichiararli scrivibili.
- [ ] Eseguire `go test ./internal/audio -run 'TestAudioRoundTrip|TestReadOnlyFormats'` e verificare il fallimento atteso delle nuove scritture. Eseguire gli stessi casi, ove disponibili, su copie temporanee dei campioni locali.
- [ ] Implementare il primo adattatore che supera il round-trip, conserva audio e tag sconosciuti e soddisfa i limiti di memoria. Provare TagLib come candidato nativo se le soluzioni Go disponibili falliscono i round-trip. Fissare versione e dipendenze dopo la prova su Linux. Pubblicare mappatura campi, limiti per formato e verifica dell’audio. L’API espone le capacità effettivamente verificate.
- [ ] Verificare `go test ./internal/audio` e ripetere su Linux con i formati dichiarati. MP3, FLAC e M4A devono tutti superare le prove per chiudere il task.
- [ ] Commit `feat: qualify lossless tagging and metadata snapshots`.

## Task 2 — Anteprima, approvazione, Pattern e cover manuali

**File** — `internal/changes/{preview,approval,pattern,preview_test}.go`, `internal/store/migrations/005_changes.sql`, `internal/web/changes.go`, `prototype/src/production/{api,workspace}.js`, `prototype/src/components/{Preview,Artwork,Editor,Settings}.svelte`.

**Consuma** — scope, tracce, bozze e candidati definiti nei piani base e matching. L’anteprima manuale funziona anche con un candidato assente.

**Contratto prodotto** — `POST /api/previews` con `{scopeId,operation}` crea l’anteprima. `operation` è `move` o `library-edit`. `GET /api/previews/{id}?offset=n` restituisce finestra, `version` e conteggi. `PATCH /api/previews/{id}/files/{trackId}` cambia nome, `POST /api/previews/{id}/approve` accetta singolo ID o proposte idonee, `POST /api/previews/{id}/confirm` riceve la versione attesa e crea il batch immutabile con `jobId`. `POST /api/covers` carica l’immagine e restituisce `coverId`. `changes.ValidatePattern(pattern string) error` valida i token e il percorso.

- [ ] Scrivere `TestApprovalRevision`, `TestPreviewScopeIsolation`, `TestPatternAndCollisions` e `TestArtworkUploadLimits`. Asserire che approvazione singola permetta una bozza manuale, approvazione bulk escluda proposte con avvisi, cambio di candidato/tag/cover revochi approvazione, cambio del solo nome la conservi e conferma con versione obsoleta venga rifiutata. Provare due destinazioni uguali, campi mancanti, separatori di percorso e formati cover non ammessi.
- [ ] Eseguire `go test ./internal/changes ./internal/web -run 'TestApproval|TestPreview|TestPattern|TestArtwork'` e `npm --prefix prototype test`, verificando il fallimento dei nuovi casi.
- [ ] Implementare preview e approvazione sul server riusando le regole di `prototype/src/lib/{editing,preview}.js`. Proporre `{artist} - {title}`. Validare sul server il tipo effettivo PNG, JPEG o WebP, fino a 5 MiB e 4096 px per lato come nel prototipo. Mostrare esclusioni e differenze e conservare il nome in Music library fino a rinomina esplicita. `confirm` congela solo i file idonei. La UI recupera lista ed editor al ritorno.
- [ ] Verificare `go test ./internal/changes ./internal/web` e `npm --prefix prototype test`. Ripetere in browser con una traccia manuale, una con avviso e una con conflitto nello stesso Review move.
- [ ] Commit `feat: preview and approve real library changes`.

## Task 3 — Journal e mutazioni recuperabili

**File** — `internal/changes/{apply,recover,filesystem_linux,apply_test}.go`, `internal/store/{journal,snapshots}.go`, `internal/store/migrations/006_journal.sql`, `internal/jobs/changes.go`.

**Consuma** — conferme immutabili del task 2, `audio.Rewrite`, `audio.ReadSnapshot` e percorsi con ID dall’indice.

**Contratto prodotto** — `changes.Apply(ctx context.Context, jobID string) error` e `changes.Recover(ctx context.Context) error`. Il journal registra per file stato di piano, snapshot durabile, temporaneo verificato, destinazione pubblicata e finalizzazione. I codici distinguono almeno `FILE_CHANGED`, `DESTINATION_EXISTS`, `NO_SPACE`, `UNDO_QUOTA` e `IO_ERROR`. La cancellazione si ferma fra file. Il riavvio riprende una sola volta il lavoro per file.

- [ ] Scrivere `TestMutationConflicts`, `TestCrossMountCopy`, `TestCrashRecovery`, `TestCancelBetweenFiles` e `TestUndoQuotaReservation`. Asserire `bytes(destinazioneOccupata) == prima`, mantenimento della sorgente fino alla verifica, stati coerenti dopo stop a ogni transizione, conservazione del successo parziale e zero mutazioni se il batch supera da solo `5_000_000_000` byte. Eseguire anche su due mount Linux nella verifica opt-in.
- [ ] Eseguire `go test ./internal/changes -run 'TestMutation|TestCrossMount|TestCrash|TestCancel|TestUndoQuota'` e verificare il fallimento atteso.
- [ ] Implementare prenotazione quota, snapshot durabile e journal prima di pubblicare. Controllare identità, revisione e destinazione, creare i temporanei sul mount corretto, verificare audio e tag e sincronizzare file e directory nelle fasi critiche. Usare una pubblicazione atomica senza sovrascrittura per un nome diverso. Per un aggiornamento sullo stesso percorso, ricontrollare l’identità prima della sostituzione atomica. Rimuovere la sorgente solo dopo pubblicazione durabile e verifica. Riconciliare i fatti osservati sul filesystem prima di riprendere un record incompleto.
- [ ] Verificare `go test ./internal/changes ./internal/store ./internal/jobs` e ripetere il caso di recupero interrompendo un processo di prova Linux alle transizioni del journal. Un riavvio conserva al massimo una pubblicazione per file.
- [ ] Commit `feat: apply recoverable file mutations with a durable journal`.

## Task 4 — Undo persistente, History e riprova dei fallimenti

**File** — `internal/changes/{undo,undo_test}.go`, `internal/web/history.go`, `prototype/src/production/workspace.js`, `prototype/src/components/History.svelte`.

**Consuma** — journal, snapshot e stati del task 3, `audio.Restore`, anteprime del task 2.

**Contratto prodotto** — `changes.Undo(ctx context.Context, batchID string) error`, con preflight di tutti i file applicati. `GET /api/history` restituisce batch e occupazione quota, `GET /api/history/{id}/files` pagina gli esiti, `POST /api/history/{id}/undo` avvia o riprende l’undo del batch più recente ammissibile e `POST /api/history/{id}/retry-preview` crea l’anteprima dei soli falliti.

- [ ] Scrivere `TestUndoPreflightBlocksEntireBatch`, `TestUndoResumeAfterLateConflict`, `TestUndoRestoresDraftAndOriginalPath`, `TestHistoryPrunesOldestEligibleBatch` e `TestRetryIncludesOnlyFailures`. Asserire assenza di modifiche per conflitto iniziale, arresto su conflitto tardivo, ripresa senza ripetere i successi, blocco dei batch più vecchi durante ripresa, scarto dei soli batch espellibili e ritorno in Inbox con bozza approvata.
- [ ] Eseguire `go test ./internal/changes ./internal/web -run 'TestUndo|TestHistory|TestRetry'` e `npm --prefix prototype test`, verificando il fallimento dei nuovi casi.
- [ ] Implementare undo come lavoro journalizzato con il motore del task 3 e integrazione di History. Le anteprime di retry ricalcolano tag, nomi e revisioni correnti per i soli falliti. Mostrare esito e apertura della traccia nella vista pertinente. Distinguere operazioni annullate, parziali, bloccate e scadute.
- [ ] Eseguire `go test ./...`, `npm --prefix prototype test` e una prova browser di move, modifica in Music library, undo in ordine inverso dopo riavvio e retry di un batch parziale.
- [ ] Commit `feat: restore retained batches and retry failed files`.
