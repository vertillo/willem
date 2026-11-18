# Willem Matching Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal** — Cercare candidati reali, riprodurre il ranking di beets e permettere la revisione delle proposte per singolo e album.

**Architecture** — Il motore puro in `internal/matching` riceve metadati normalizzati. Gli adattatori in `internal/providers` gestiscono accesso, limiti e capacità delle fonti. La ricerca usa indice, job e bozze del [piano base](2026-11-18-willem-foundation.md).

**Tech Stack** — Go e SQLite del servizio, client HTTP con timeout, Chromaprint e AcoustID. Python e beets sono strumenti per produrre fixture offline. Riferimento beets `v2.14.1`, commit `00724b78377d06151ac6c672f3b2ba23b2688bfa`.

**Spec** — [Specifica approvata](../specs/2026-11-18-willem-product-design.md)

## Global Constraints

- Fonti richieste MusicBrainz, Spotify, Deezer e Discogs. Esiti e limiti di uso documentati per ogni fonte e uso dei soli endpoint autorizzati.
- Le ricerche continuano a scheda chiusa. Scelta del candidato e ricerca non scrivono sui file. Override manuali conservati quando cambia il candidato.
- Un file alla volta per fingerprint e concorrenza limitata per fonte. Le variabili già presenti in `.env` sono usate lato server nelle prove opt-in. Credenziali, URL firmati e payload privati restano fuori dagli artefatti.

## Review Focus

- Edizioni omonime e bootleg → `TestDistinctEditions`, `TestApplyCandidateKeepsOverrides`.
- Pareggi o album incompleti → `TestBeetsAssignmentParity`.
- Limiti provider, quota Spotify o errore parziale → `TestProviderThrottle`, `TestSearchContinuesAfterProviderFailure`.
- Redirect di cover verso destinazioni non ammesse → `TestCoverDestinationPolicy`.
- Riavvio durante ricerca → `TestSearchResumeKeepsResults`.

## Task 1 — Verifica accesso alle fonti e contratto degli adattatori

**File** — `internal/providers/{provider,musicbrainz,spotify,deezer,discogs,http,provider_test,live_test}.go`, `docs/provider-capabilities.md`.

**Contratto prodotto** — `Provider.Search(ctx context.Context, query Query) ([]Candidate, error)` e `Provider.Release(ctx context.Context, releaseID string) (Release, error)` per i dettagli e la tracklist. `Query{Text, Track, Album, ExternalIDs}`, `Candidate{Source, RecordingID, ReleaseID, TrackPosition, DiscPosition, Tags, DurationMS, ArtworkURL}` e `Release{Source, ID, Tags, Tracks, ArtworkURL}`. L’identità include fonte, recording e release. Le risposte disabilitano i campi per cui il provider non consente l’uso previsto. `TestLiveProviders` usa le variabili `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET`, `DISCOGS_TOKEN` per le prove che le richiedono.

- [ ] Scrivere `TestProviderThrottle`, `TestDistinctEditions` e `TestProviderNormalization` con fixture sanificate. Verificare due release distinte con titolo/artista uguali, rispetto di `Retry-After`, tetto dei tentativi e parsing di campi mancanti. Scrivere `TestLiveProviders` con esiti distinti per ricerca, dettaglio release e cover, abilitato da `WILLEM_LIVE=1`.
- [ ] Eseguire `go test ./internal/providers -run 'TestProvider|TestDistinctEditions'` e verificare il fallimento atteso. Eseguire le prove effettive man mano che si implementa ciascun adattatore.
- [ ] Implementare ricerca a catalogo per le quattro fonti e documentare rate limit, autorizzazioni, cache, attribuzioni e provenienza delle cover. MusicBrainz usa User-Agent identificabile e un limite condiviso di un accesso al secondo. Spotify usa Client Credentials. Discogs usa token personale. Deezer usa la ricerca pubblica già provata e verifica i dettagli necessari. Se una fonte o un uso richiesto incontra un limite, registrarlo e proseguire il lavoro indipendente. Un cambio al perimetro richiede accordo prima del rilascio.
- [ ] Eseguire `go test ./internal/providers` e, con il `.env` caricato solo per il comando, `WILLEM_LIVE=1 go test ./internal/providers -run TestLiveProviders -count=1`. Registrare esito, endpoint e limitazioni per fonte senza valori segreti. Le prove offline devono passare anche in assenza di credenziali.
- [ ] Commit `feat: integrate catalog metadata providers`.

## Task 2 — Parità dell’autotagger con beets

**File** — `internal/matching/{text,distance,assign,rank,parity_test}.go`, `internal/matching/testdata/beets.json`, `tools/beets-reference/{generate.py,requirements.txt}`, `docs/third-party-notices.md`.

**Consuma** — `library.Track` e candidati normalizzati del task 1.

**Contratto prodotto** — `StringDistance(a, b *string) float64`, `TrackDistance(track library.Track, candidate providers.Candidate, includeArtist bool) Distance`, `Assign(items []library.Track, tracks []providers.Candidate) Assignment`, `Rank(input Input, candidates []providers.Candidate) []RankedCandidate`, con penalità per componente, distanza, livello di raccomandazione e assegnazioni. L’identità di candidati omonimi resta distinta. `Assignment` contiene coppie ed elementi senza coppia.

- [ ] Generare le fixture con il commit beets fissato, dipendenze del riferimento e anno di valutazione registrati. Scrivere `TestBeetsDistanceParity`, `TestBeetsAssignmentParity` e `TestBeetsRecommendationParity`. Asserire errore assoluto massimo `1e-9` per score/penalità, ordine identico in assenza di pareggi, costo equivalente nei pareggi e corrispondenza delle tracce mancanti o extra. Includere Unicode, featuring, remix/live, durate, compilation, campi mancanti e album incompleti.
- [ ] Eseguire `go test ./internal/matching -run TestBeets` e verificare il fallimento atteso con i dati di riferimento già presenti.
- [ ] Implementare normalizzazione e Levenshtein, regole testuali di beets, penalità per traccia e album, LAPJV con matrici rettangolari, ranking e soglie. Scegliere un’implementazione Go riutilizzabile se supera le fixture e il controllo di licenza, altrimenti portare i componenti necessari con le attribuzioni upstream. Conservare i riferimenti alla versione del codice portato.
- [ ] Eseguire `go test ./internal/matching` e rigenerare le fixture verificando che non ci siano differenze con lo stesso riferimento e anno. Verificare che il servizio Go si avvii senza Python.
- [ ] Commit `feat: port and verify beets matching in Go`.

## Task 3 — Fingerprint, cover e ricerca persistente nell’editor

**File** — `internal/providers/{acoustid,artwork,artwork_test}.go`, `internal/audio/fingerprint.go`, `internal/jobs/{search,search_test}.go`, `internal/store/migrations/004_search.sql`, `internal/web/search.go`, `prototype/src/production/workspace.js`, `prototype/src/components/{Editor,Artwork,Settings}.svelte`.

**Consuma** — contratti dei task 1–2, `jobs.Store`, `library.Draft`, scope persistenti.

**Contratto prodotto** — `POST /api/searches` con `{scopeId,mode,query,fingerprint}` restituisce `jobId`. `GET /api/searches/{jobId}/candidates?trackId=...&offset=n&limit=n` restituisce candidati paginati e disponibilità delle fonti. `PATCH /api/drafts/{id}/candidate` salva la scelta e l’eventuale assegnazione album con revisione attesa. `GET /api/covers/{id}` serve artwork autenticato. Fingerprint locale via Chromaprint e lookup AcoustID con `ACOUSTID_APP_KEY`.

- [ ] Scrivere `TestSearchResumeKeepsResults`, `TestSearchContinuesAfterProviderFailure`, `TestApplyCandidateKeepsOverrides`, `TestCoverDestinationPolicy` e `TestFingerprintSerial`. Asserire che una fonte guasta lasci gli altri risultati, un riavvio non ripeta un risultato già registrato, gli override manuali sopravvivano, i download rifiutino redirect vietati e sia attivo al massimo un fingerprint. Aggiungere una prova opt-in AcoustID e un test UI per ricerca alternativa e fallback.
- [ ] Eseguire `go test ./internal/providers ./internal/jobs ./internal/web -run 'TestSearch|TestApplyCandidate|TestCoverDestination|TestFingerprint'` e `npm --prefix prototype test`, verificando il fallimento dei nuovi casi.
- [ ] Implementare ricerca come job persistente per scope congelato all’avvio, con cancellazione, checkpoint e stato per fonte. Limitare candidati e copertine serviti per richiesta, validare redirect e contenuti. Collegare Matches, revisione album e scelta manuale ai risultati, mostrare fonte, durata, differenze e avvisi. Mantenere separata la conferma dei file.
- [ ] Eseguire `go test ./...`, `npm --prefix prototype test` e la prova AcoustID con chiave applicazione se disponibile. In browser completare un match alternativo, mantenere un titolo personalizzato dopo il cambio candidato e ricaricare durante una ricerca.
- [ ] Commit `feat: connect fingerprint and persistent matching to the editor`.
