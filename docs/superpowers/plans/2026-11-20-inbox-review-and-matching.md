# Piano di implementazione per Inbox, matching e approvazione

> **Per chi implementa** — Usare superpowers:subagent-driven-development oppure superpowers:executing-plans. Le caselle indicano i passi da completare.

**Obiettivo** — Rendere verificabile il flusso dalla scansione all’undo per una selezione di tracce, con risultati e copertine coerenti con i file.

**Architettura** — Estendere i job, le selezioni e le anteprime già gestiti dal server. Conservare la selezione nel server e usare il workspace Svelte per mostrare lo stato, il contesto di navigazione e le azioni applicabili.

**Tecnologie** — Go 1.27.4, SQLite, Svelte 5, Node test runner.

**Specifica** — `docs/superpowers/specs/2026-11-20-inbox-review-and-matching-design.md`.

## Vincoli comuni

- Usare Impeccable come unico riferimento UI/UX e mantenere le etichette inglesi.
- Riutilizzare workflow, archiviazione e job esistenti. Conservare il supporto ai dati già presenti e il comportamento delle fonti documentato in `docs/provider-capabilities.md`.
- Dopo ogni tappa implementata, eseguire una review indipendente con GPT-6.2 Sol e ragionamento high.
- Ogni tappa termina con il test indicato, `git diff --check` e un commit limitato ai file della tappa. Eseguire i test prima e dopo la modifica e verificare che falliscano prima per il comportamento previsto.

## Casi da verificare

- Una traccia cambia root tra selezione e conferma oppure scompare dopo l’anteprima. Il job esclude quel file e la selezione mostra il conteggio effettivo.
- La prossima traccia da approvare cade oltre la pagina corrente e la selezione contiene tracce fuori dal filtro. La revisione prosegue nell’ordine dell’anteprima.
- Un MP3 immutato ha durata zero nell’indice. La scansione della singola root recupera la durata senza riconciliare l’altra root.
- Una risposta di ricerca o di navigazione arriva dopo un cambio di traccia. Risultati e query appartengono alla traccia corrente.
- Una copertina supera limite di pixel e peso. Il popup conserva il dettaglio originale e la copia mostrata in anteprima coincide con quella incorporata.

## A. Selezione e operazioni sui file

### 1. Selezione valida e spostamento parziale

**File** — `internal/store/scopes.go`, `internal/store/previews.go`, `internal/store/undo.go`, `internal/changes/apply.go` dove necessario, `internal/web/workflow.go`.

- [ ] Estendere i test dello store e delle operazioni per selezionare tre tracce Inbox, spostarne una, verificare due membri rimasti, poi togliere dal disco una delle due dopo la creazione dell’anteprima. Verificare che il file assente non venga spostato. Dopo l’undo della prima traccia, verificare file e tag ripristinati, bozza presente e approvazione azzerata.
- [ ] Eseguire `go test ./internal/store ./internal/changes ./internal/web` e verificare che le nuove asserzioni isolino i difetti.
- [ ] In `scopeStats`, `ScopeTracks`, `FreezeScope`, `ScopeMembership` e `ScopePosition` applicare l’appartenenza alla root della selezione a prescindere dai filtri. Esporre la lettura delle statistiche correnti tramite `GET /api/scopes/{id}`, con lo stesso schema usato dalle mutazioni della selezione. Verificare nel worker/anteprima le precondizioni dei file e mantenere il controllo di versione di `ConfirmPreview`. In `FinishUndoRecord` ripristinare la bozza con `ApprovedRevision = 0`.
- [ ] Ripetere i test Go e confermare che passino.

### 2. Revisione dell’intera selezione, approvazione e storico

**File** — `prototype/src/production/{Workspace.svelte,workspace.js,api.js,History.svelte}`, `prototype/src/components/{Editor,Library,Preview}.svelte`, `internal/store/previews.go`, `prototype/tests/production-workspace.test.js`.

- [ ] Verificare il flusso con tre tracce, una fuori filtro, e tre match distinti. `Review move` deve mostrare tre tracce, `Approve this track` deve portare alla successiva anche oltre la pagina e il comando `Move 1 approved track` deve lasciarne due selezionate in Inbox. History deve riportare artista e titolo finali della traccia spostata.
- [ ] Verificare che il flusso corrente fallisca sui conteggi o sull’avanzamento.
- [ ] In `openPreview` usare lo scope dell’editor per il move. Rimuovere `Edit all` e attivare l’editing condiviso tramite `Edit tags for N tracks` dalla tabella. Leggere dal server lo stato corrente della selezione quando termina il job e quando si rientra in Inbox. Dopo l’approvazione singola, usare l’ordine dell’anteprima e l’offset del prossimo elemento in attesa, anche quando nessun elemento della pagina corrente resta da approvare. Usare il totale globale degli elementi applicabili per l’etichetta di conferma. In History usare `record.item.after` per gli elementi applicati e conservare i valori precedenti nei dettagli.
- [ ] Eseguire `npm --prefix prototype test`, `npm --prefix prototype run build:app` e ripetere il flusso nel browser.

## B. Indice e navigazione

### 3. Scansione per pagina e durata degli MP3

**File** — `internal/library/scan.go`, `internal/audio/probe.go`, `internal/jobs/jobs.go`, `internal/web/jobs.go`, punto di composizione in `cmd/`, `prototype/src/production/{api.js,Workspace.svelte,workspace.js}`, `prototype/src/components/{Settings,Library,Editor}.svelte`.

- [ ] Estendere `internal/library/scan_test.go` con un file immutato indicizzato a zero e una seconda root con una riga che la scansione mirata deve preservare. Misurare il file Badflite con il prober effettivo di Go e confrontare con il valore di riferimento di 176,36 s, con tolleranza di 1 s.
- [ ] Eseguire `go test ./internal/library ./internal/audio ./internal/jobs ./internal/web` e isolare se il valore viene perso nel prober o nel riuso dell’indice.
- [ ] Accettare `{root: "inbox" | "library"}` in `POST /api/scans` e mantenere il comportamento di scansione completa per i chiamanti esistenti senza root. Limitare scansione e riconciliazione alla root richiesta. Correggere la lettura nel punto isolato e riprovare la lettura dei valori nulli o zero già in indice. Spostare il pulsante da Settings alla pagina della root e riusare il job esistente per avanzamento ed esito. Visualizzare una durata sconosciuta come `—`.
- [ ] Ripetere i test Go, eseguire `npm --prefix prototype test` e verificare nel browser l’aggiunta di un file mentre Inbox è aperta.

### 4. URL delle pagine

**File** — `prototype/src/production/{Workspace.svelte,workspace.js}`, entrypoint SPA in `internal/web/server.go`, `prototype/tests/production-workspace.test.js`.

- [ ] Aggiungere casi per `/inbox`, `/library`, `/settings`, `/history`, apertura diretta e Avanti/Indietro. L’origine iniziale deve rimanere invariata.
- [ ] Eseguire `npm --prefix prototype test` e verificare il fallimento dei nuovi casi.
- [ ] Derivare la pagina iniziale da `location.pathname`. Passare l’URL relativo a `pushState` e `replaceState`, conservando il dettaglio dell’editor e dell’anteprima nello stato della cronologia. Servire l’entrypoint SPA sulle quattro route e mantenere un comportamento prevedibile per la radice.
- [ ] Eseguire test Go e frontend, poi verificare refresh e navigazione dal browser.

## C. Matching e copertine

### 5. Ricerca multipla e semplificazione dell’editor

**File** — `prototype/src/production/Workspace.svelte`, `prototype/src/components/{Editor,Library}.svelte`, `prototype/tests/production-workspace.test.js`.

- [ ] Riprodurre una ricerca da tre righe selezionate con editor chiuso, apertura della prima riga in Matches e risultati per la seconda dopo il cambio. Verificare che la query torni vuota e che una risposta tardiva della prima riga venga ignorata.
- [ ] Eseguire `npm --prefix prototype test` e riprodurre la mancata apertura dell’editor nel browser.
- [ ] Fare aprire a `Find matches` la prima traccia dello scope prima di avviare il job. Associare i risultati a job e traccia correnti. Resettare la query al cambio ID. Togliere `Review one track` e `Review source folder`. Presentare il matching album e l’editing album come azioni distinte. Con Impeccable, integrare nome fonte, link, cover e azione principale in una riga accessibile. Rendere subito visibile il comportamento di riferimento per Spotify.
- [ ] Ripetere test e build e verificare desktop e mobile.

### 6. Recupero di una proposta tramite link

**File** — `internal/providers/{provider,spotify,deezer,musicbrainz,discogs}.go`, `internal/jobs/search.go`, `internal/web/search.go`, `prototype/src/production/{Workspace.svelte,api.js}`, `prototype/src/components/Editor.svelte`.

- [ ] Coprire con client provider simulati URL valido per ciascuna fonte, host sconosciuto, ID non disponibile, pubblicazione con più tracce e risposta Spotify di solo riferimento.
- [ ] Eseguire `go test ./internal/providers ./internal/jobs ./internal/web` e verificare che fallisca il percorso di lookup.
- [ ] Estendere la richiesta esistente a `POST /api/searches` con `sourceUrl`, applicabile alla sola traccia attiva. Identificare la fonte dal dominio e risolvere l’ID mediante il client del provider. In caso di pubblicazione mostrare le tracce disponibili per scelta esplicita. Riutilizzare candidati, scadenza dei risultati e applicazione esistente. Un host sconosciuto produce errore di input prima di fare richieste di rete.
- [ ] Ripetere test Go e frontend e verificare il percorso di incolla, scelta e applicazione. Consultare Context7 per le API dei provider toccati prima di implementarne il lookup.

### 7. Copertine a risoluzione piena e limiti di scrittura

**File** — `internal/providers/artwork.go`, client provider che scelgono la risorsa, `internal/web/{search,changes,workflow}.go`, `internal/audio/{artwork,cover_store}.go`, store delle impostazioni, `prototype/src/production/{Workspace.svelte,workspace.js}`, `prototype/src/components/{Artwork,Editor,Settings,Preview}.svelte`.

- [ ] Coprire un originale 1600×1600 con un limite impostato a 1000 px, un’immagine che supera il peso scelto e bozze storiche prive di impostazioni. Verificare che la proposta Deezer mostri la cover di riferimento, che una cover selezionabile compaia in Review move e che, dopo l’operazione, l’ID della cover incorporata corrisponda a quello letto in Music Library.
- [ ] Eseguire `go test ./internal/providers ./internal/audio ./internal/store ./internal/web` e riprodurre la differenza fra cover di riferimento e cover del file.
- [ ] Servire l’immagine originale o la variante più grande al popup. Salvare `downloadedCoverMaxPixels` e `downloadedCoverMaxBytes`, con valori iniziali pari ai limiti server esistenti e conversione MB nell’interfaccia. Applicarli solo alla copia scaricata destinata alla scrittura e restituirne il `coverId` prima della conferma. Rendere riconoscibili cover corrente, riferimento e cover scelta. Usare il `coverId` effettivo nel popup di anteprima e nell’indice dopo la scrittura, aggiornando le immagini quando cambia l’ID.
- [ ] Ripetere test Go, test frontend e build. Verificare il caso The Way Out se disponibile e controllare il popup a dimensione desktop e telefono.

## Verifica integrata

Eseguire `go test ./...`, `npm --prefix prototype test` e `npm --prefix prototype run build:app`. Nel browser verificare scansione, selezione di tre file, ricerca e scelta di tre match, approvazione singola, move parziale, History, ritorno in Inbox, seconda anteprima e undo. Usare file temporanei per le scritture e il file Badflite in sola lettura per la misura.
