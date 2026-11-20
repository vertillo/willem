# Willem Review and Navigation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal** — Rendere affidabili le approvazioni, gli URL diretti, il confronto delle cover, le ricerche a catalogo e lo scroll della tabella di Willem.

**Architecture** — SQLite resta la fonte per bozze, approvazioni e anteprime. Il router di produzione legge lo stato della schermata dall’URL. Le ricerche riusano il job e la selezione dei candidati esistenti, mentre la tabella conserva in memoria un numero limitato di righe.

**Tech Stack** — Go, SQLite, Svelte, Node test runner, Docker Compose.

**Spec** — [Revisione dei metadati, navigazione e ricerca in Willem](../specs/2026-11-20-willem-review-and-navigation-design.md)

## Global Constraints

- Conservare le approvazioni pregresse valide e l’approvazione esplicita prima dello spostamento.
- Gli URL sono relativi all’origine in uso, compreso l’host Tailscale.
- Il link Spotify identifica la traccia. La proposta scrivibile proviene da un catalogo abilitato a proporre tag.
- Usare la cover preparata per la scrittura in Review move. L’artwork di riferimento resta nel risultato del catalogo.
- Limitare righe in memoria, richieste ai cataloghi e lavori in parallelo. Usare le dipendenze già presenti.

## Review Focus

- Bozza con revisione diversa da quella approvata → il vecchio stato non riappare durante il refresh. Task 1.
- Anteprima aperta da un URL della raccolta sbagliata → messaggio e ritorno alla raccolta, senza azioni sulla revisione. Task 2.
- Cover rimossa esplicitamente → colonna proposta vuota, senza ripiego sulla cover corrente. Task 3.
- Risposta Spotify con album omonimi o versioni diverse → proposte attribuite alle fonti effettive e nessuna scelta automatica. Task 6.
- Risposta lenta dal filtro precedente durante un cambio di query → posizione e risultati della nuova query restano validi. Task 7.

---

### Task 1 — Approvazione e riepilogo dell’editor

**File** — `internal/store/{drafts,workflow_test}.go`, `internal/changes/preview.go`, `prototype/src/components/{Library,Editor}.svelte`, `prototype/src/production/{Workspace,App}.svelte`, `prototype/tests/production-workspace.test.js`.

**Interfacce** — Usare lo stato interno `ready`, `ApprovedRevision` e `workspace.nextReview(scope, index)` esistenti. La tabella Inbox di produzione traduce `ready` in `Approved · not moved`.

- [ ] Aggiungere `TestInboxExplicitApprovalSurvivesReopen` al test dello store. Asserire che una bozza salvata non sia `ready`, l’approvazione esplicita persista alla riapertura, e un cambio di bozza o di revisione invalidi lo stato. Riutilizzare il test di undo per verificare la traccia ripristinata. Nel test JS coprire la coda con una traccia approvata, una non modificabile e una da rivedere.
- [ ] Eseguire `go test ./internal/store ./internal/changes` e `node --test prototype/tests/production-workspace.test.js`. Correggere eventuali regressioni osservate del backend alla transizione che genera lo stato.
- [ ] In produzione mostrare `Next to review` solo per revisione singola con più tracce selezionate. Attendere `flush()`, cercare in avanti con `nextReview` e mostrare `No more selected tracks to review.` a fine coda. Lasciare le frecce sequenziali. Togliere il pulsante di matching album di produzione e il ramo chiamato unicamente da quel pulsante dopo averne verificato i chiamanti. Mantenere il backend necessario ai job già salvati.
- [ ] Mostrare album e durata della traccia locale nel riepilogo dell’editor, con trattino per valore assente. Chiamare `Sign out` entrambi i pulsanti di produzione e aggiornare il messaggio di errore corrispondente.
- [ ] Rieseguire i test mirati e verificare in browser un editor aperto da una riga, da due righe e in modifica in blocco. Commit `fix: clarify inbox approval and editor actions`.

### Task 2 — URL diretti

**File** — `prototype/src/production/{workspace.js,Workspace.svelte,App.svelte}`, `internal/web/{server.go,server_test.go}`, `prototype/tests/production-workspace.test.js`.

**Interfacce** — Estendere `workspaceRoute(path, collection = 'inbox')` con `track` o `previewId` secondo il percorso. Estendere `workspaceURL(page, view, { track, previewId } = {})` per produrre gli stessi percorsi. L’editor ha `view: 'list'` con `track`; l’anteprima ha `view: 'preview'` con `previewId`. Le schede dell’editor condividono il percorso.

- [ ] Estendere il test JS di round trip dei percorsi con `/inbox/tracks/t1/edit`, `/library/tracks/t1/edit`, `/inbox/review-move/p1` e `/library/review-changes/p2`. In `TestWorkspaceDeepLinksServeApp` asserire 200 per questi percorsi e le pagine principali con una fixture `app.html`; una rotta API inesistente conserva la protezione della sessione.
- [ ] Eseguire `node --test prototype/tests/production-workspace.test.js` e `go test ./internal/web -run TestWorkspaceDeepLinksServeApp` e verificare che manchino i nuovi percorsi.
- [ ] Registrare nello stesso mux i quattro percorsi dinamici della SPA. In Workspace risolvere l’URL al mount e al popstate, riusando `history.state` per selezione, scheda e focus solo se corrisponde al percorso corrente. Allineare apertura e chiusura editor, apertura anteprima, ripresa da History e ritorno alla raccolta. Preservare il percorso durante il login.
- [ ] All’apertura diretta chiamare `api.preview(previewId)` e controllare che l’operazione sia coerente con la raccolta. Se ID o traccia sono assenti o incoerenti, mostrare un errore e un link alla raccolta. Ignorare risposte dopo il cambio di schermata.
- [ ] Rieseguire i test mirati e controllare URL incollato da una nuova scheda senza sessione, login, refresh, Avanti/Indietro e anteprima della raccolta sbagliata. Commit `feat: deep link track editors and change previews`.

### Task 3 — Cover corrente e cover proposta

**File** — `prototype/src/{components/Preview.svelte,components/Artwork.svelte,components/Editor.svelte,production/workspace.js,production/Workspace.svelte}`, `prototype/tests/production-workspace.test.js`; leggere `internal/changes/preview.go` e `internal/web/search.go` per il contratto già disponibile.

**Interfacce** — `presentPreviewItem(item)` restituisce l’item con `before` e `after` presentati tramite `presentTrack` e `coverChange: 'unchanged' | 'replaced' | 'removed'`. `item.edit.coverId` nullo o assente conserva la cover, una stringa vuota la rimuove, un ID la sostituisce.

- [ ] Aggiungere il test JS `presents the exact cover that will be written`. Asserire che `before.cover.dataUrl` punti all’artwork incorporato, una sostituzione punti a `/api/covers/<id>`, un’assenza mantenga `null` e una rimozione non ricada sull’immagine corrente.
- [ ] Eseguire `node --test prototype/tests/production-workspace.test.js` e verificare il fallimento del caso nuovo.
- [ ] Usare `presentPreviewItem` nella vista di produzione. Mostrare sempre le due colonne di cover anche senza modifiche. Rendere visibile la distinzione tra assenza e caricamento fallito, con stato legato all’URL corrente dell’immagine. Usare `Add cover to draft` e una nota separata sul permesso d’uso nel picker.
- [ ] Verificare l’anteprima e la cover incorporata dopo conferma su file di prova con cover conservata, caricata, scelta da Cover Art Archive e rimossa. Simulare un errore immagine e ripetere la suite JS. Commit `fix: show current and proposed file covers accurately`.

### Task 4 — Link Discogs e feedback dei cataloghi

**File** — `internal/providers/{links,links_test,http}.go`, `internal/jobs/{search,search_test}.go`, `prototype/src/{components/Editor.svelte,production/Workspace.svelte,production/workspace.js}`.

**Interfacce** — Estendere `ParseCatalogLink(raw string) (CatalogLink, error)` senza cambiare host o tipo supportato. Conservare la mappa `sources` con stati leggibili; classificare gli errori da `context.DeadlineExceeded` e `providers.HTTPError.Status` senza includere URL, token o payload nei log.

- [ ] Estendere `TestCatalogLinkAcceptsOnlySupportedEntities` con il link Badflite esatto e l’ID `24857960`. Asserire anche il rifiuto di host estranei, ID malformati e tipi diversi da `release`. In `TestSearchContinuesAfterProviderFailure` simulare MusicBrainz 429 e timeout e asserire che i risultati Deezer restino disponibili.
- [ ] Eseguire `go test ./internal/providers ./internal/jobs` e verificare i fallimenti attesi. Riconoscere il segmento di lingua Discogs e mantenere l’estrazione dell’ID numerico dal suffisso. Distinguere fonte disabilitata, configurazione mancante, soglia temporanea, timeout, risposta non disponibile e risposta valida senza risultati.
- [ ] Agganciare esito e azione per riprovare al form del link o della ricerca che ha generato la richiesta. Mostrare caricamento dall’avvio della richiesta, comprese le risposte di validazione prima che esista un job, e ignorare gli esiti di una traccia lasciata nel frattempo.
- [ ] Rieseguire i test Go e verificare nel browser link invalido, richiesta in corso, Discogs senza token e successo con fixture. Controllare i log diagnostici con `go test ./internal/jobs -run TestOperationalLogsRedactSecrets`. Commit `fix: support localized Discogs links and explain lookup failures`.

### Task 5 — Fallback Deezer per pubblicazione

**File** — `internal/providers/{deezer,provider_test}.go`, `internal/jobs/{search,search_test}.go`.

**Interfacce** — Aggiungere `(*Deezer).SearchAlbums(ctx context.Context, q Query) ([]Candidate, error)`. Ogni risultato ha `Source: "Deezer"` e `ReleaseID`, così il job può consultare `Release` e classificare le tracce. Il contratto `Provider` resta invariato.

- [ ] Aggiungere `TestDeezerAlbumFallback` con ricerca tracce vuota, ricerca album per la frase esatta e release `1121323762` contenente `Love Is Not Enough` di Project One. Asserire che la traccia compaia tra i candidati, che un buon risultato Deezer da ricerca tracce eviti il fallback, e che un errore del fallback conservi i risultati già ottenuti.
- [ ] Eseguire `go test ./internal/providers ./internal/jobs -run DeezerAlbumFallback` dopo aver scritto i test e verificare il fallimento prima dell’implementazione.
- [ ] Implementare l’endpoint di ricerca album con la stessa query Deezer e al massimo tre release espanse. Eseguire il fallback se il primo risultato della sola fonte Deezer è assente o ha raccomandazione `low` o `none` secondo `matching.Rank`. Deduplicare le tracce con `Candidate.Key()`.
- [ ] Rieseguire i test mirati e riprovare il caso live con la query e il link. Registrare separatamente un’eventuale indisponibilità esterna. Commit `fix: find Deezer releases when track search misses`.

### Task 6 — Proposte applicabili da link Spotify

**File** — `internal/providers/{provider,spotify,musicbrainz,deezer}.go`, `internal/jobs/{search,search_test}.go`, `internal/store/search.go`, `prototype/src/components/Editor.svelte`, `docs/provider-capabilities.md`.

**Interfacce** — `SearchRequest.SourceURL` e il risultato di `lookup` restano invariati. Usare `Query.ExternalIDs["isrc"]` se l’API lo offre e il catalogo di destinazione lo supporta. Mantenere il candidato Spotify e la fonte reale di ciascun candidato applicabile.

- [ ] Aggiungere `TestSpotifyLinkFindsWritableCatalogCandidates`. Asserire che un link Spotify trovi il candidato Spotify e una proposta Deezer o MusicBrainz, che le versioni alternative restino scelte esplicite e che il draft ottenuto applicando una proposta contenga i tag della fonte scelta. Asserire che scegliere il candidato Spotify direttamente non scriva i suoi tag.
- [ ] Eseguire `go test ./internal/jobs -run TestSpotifyLinkFindsWritableCatalogCandidates` e verificare che il risultato di oggi contenga solo il riferimento Spotify.
- [ ] Estendere il ramo per link Spotify nel job. Cercare nelle fonti non Spotify abilitate, partendo da ISRC dove disponibile o da titolo e artista, e classificare anche con album e durata. Per un album, confrontare le tracce restituite con il file attivo e limitare il numero di interrogazioni. Conservare il riferimento Spotify distinguibile, con link attribuito, anche se manca una proposta applicabile.
- [ ] Rieseguire i test e verificare nel browser riferimento, proposte applicabili, fonti e approvazione esplicita. Documentare il percorso e l’esito della verifica dei termini Spotify. La scrittura diretta diventa un intervento separato se emerge un’autorizzazione applicabile. Commit `feat: find applicable tags from Spotify links`.

### Task 7 — Scroll continuo con latenza

**File** — `prototype/src/components/Library.svelte`, `prototype/src/lib/window.js`, `prototype/src/production/workspace.js`, `prototype/tests/{range,production-workspace}.test.js`. Misurare l’artwork di `prototype/src/components/Artwork.svelte` e `internal/web/search.go` separatamente dalla risposta delle righe.

**Interfacce** — Conservare `readRange({ offset, limit })` e `setPosition(view, change)`. Il buffer usa gli indici assoluti della query corrente e la finestra di rendering proviene da `getWindow({ scrollTop, viewportHeight, rowHeight, count })`.

- [ ] Misurare prima della modifica richieste di righe e immagini, tempo di caricamento e spostamenti della tabella. Usare l’istanza Tailscale se accessibile senza chiedere credenziali, altrimenti usare la raccolta di prova con latenza applicata dal browser.
- [ ] Aggiungere un caso al test di range per rientro verso pagine già caricate e invalidazione su cambio filtro. Asserire che il buffer includa le righe visibili durante un caricamento adiacente, rispetti il limite di memoria scelto e non ripopoli una query con una risposta precedente. Verificare lo stesso flusso in browser con una risposta ritardata e scroll rapido in entrambe le direzioni.
- [ ] Eseguire `node --test prototype/tests/range.test.js prototype/tests/production-workspace.test.js` e la riproduzione browser prima della correzione.
- [ ] Caricare righe adiacenti in blocchi, mantenere le righe già mostrate e invalidare il buffer al cambio di raccolta, filtro, ordinamento o generazione dei dati. Usare uno spazio segnaposto fisso per righe davvero mancanti e ripristinare l’ancora solo durante una transizione di navigazione o layout, interrompendola all’interazione dell’utente. Scegliere limite e soglia di anticipo in base alla misura, rispettando il limite API.
- [ ] Ripetere i test e il controllo via Tailscale o con ritardo simulato. Confrontare richieste di righe, comparsa di vuoti, posizione dopo ritorno dall’editor e tenuta della selezione. Commit `fix: keep track scrolling stable while loading rows`.

## Verifica integrata

- [ ] Eseguire `npm --prefix prototype test`, `npm --prefix prototype run build:app` e `CGO_ENABLED=0 go test ./...`; tutti devono terminare con codice 0.
- [ ] Eseguire lo smoke di rilascio con una build locale e mount temporanei secondo `docs/operations.md` e `tests/release/smoke.sh`. Ripetere in browser selezione multipla → match → editor → URL diretto → confronto cover → approvazione → spostamento parziale → History → undo.
- [ ] Riportare separatamente l’esito dei controlli live Discogs, Deezer, MusicBrainz, Spotify e Tailscale dal risultato dei test deterministici. Richiedere una revisione dell’intera modifica prima dell’integrazione.
