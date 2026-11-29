# willem

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Scelta confermata: servizio Go unico con SQLite e UI Svelte compilata in asset statici incorporati. Un container applicativo avviato mediante Docker Compose. Nessun server Node richiesto in produzione. Le versioni di compilazione sono fissate nel Dockerfile, in `go.mod` e nel lockfile del frontend.

## Users

Un solo utente, proprietario di circa 100.000 tracce audio. Accesso da browser desktop e telefono, anche remoto attraverso un endpoint già disponibile.

## Product Purpose

Identificare e correggere i metadati della raccolta, incorporare le copertine, modificare manualmente i tag e rinominare/spostare i file in bulk. L'utente deve poter correggere un match e personalizzarlo prima di scrivere sui file.

## Positioning

Motore di tagging con porting fedele in Go della logica di similarità di beets, verificato con test di confronto. Non si richiedono le funzionalità di catalogo musicale di beets.

## Operating Context

- Distribuzione con Docker Compose. Gli obiettivi sono 256 MiB di RAM a riposo e 512 MiB al picco con una lavorazione alla volta. Le verifiche sono nello [stato del rilascio](docs/releases/current-check.md).
- Cartella di ingresso potenzialmente organizzata in sottocartelle; destinazione finale piatta.
- Raccolta mista: album, singoli, compilation, bootleg e file con tag mancanti o errati.
- La scrittura di tag e cover è verificata per MP3, FLAC, M4A e RIFF/WAVE. I dettagli di compatibilità sono nella [matrice audio](docs/audio-formats.md).
- Monitoraggio esterno con Grafana e Loki, tramite log ricchi e strutturati.

## Capabilities and Constraints

- Elenco dei file, selezione multipla e aggiornamenti bulk. La vista delle tracce selezionate rispetta i filtri attivi. Le azioni di gruppo usano l’intera selezione.
- Miglior candidato proposto, ricerca alternativa e scelta manuale.
- La ricerca automatica usa MusicBrainz, Spotify, Deezer e Discogs. Bandcamp è disponibile tramite link a una traccia o a un album. I risultati si possono filtrare per più fonti insieme. Le verifiche sono nella [matrice delle fonti](docs/provider-capabilities.md).
- Riconoscimento tramite impronta acustica.
- I tag restano modificabili dopo la scelta del match, per esempio per personalizzare il titolo di un bootleg. Applicare o riapplicare un match ripristina i tag e la cover della proposta previa conferma se ci sono modifiche manuali.
- Copertine incorporate nel file audio, senza immagini laterali nella libreria. La bozza può usare la cover del file, quella del match o un’immagine aggiunta manualmente.
- Rinomina secondo un formato scelto dall'utente e spostamento nella directory finale piatta.
- Autenticazione obbligatoria.
- Undo persistente senza copie complete nello storico, con tetto di 5 GB ed eliminazione automatica delle operazioni più vecchie approvata dall'utente.
- UI semplice, gradevole e responsive, con funzionalità utilizzabili dal telefono.
- Lingua della UI: inglese, inclusi etichette, pulsanti, messaggi e testi del prototipo.
- Modalità light e dark in produzione e nel prototipo.
- Prima specifiche, poi prototipo funzionante con comportamento simulato per rivedere le specifiche, infine implementazione finale.

## Brand Commitments

Nome del progetto: willem. Stile molto semplice. UI/UX da progettare con la skill impeccable.

## Evidence on Hand

Il prototipo dichiara dati sintetici e operazioni simulate. La [matrice audio](docs/audio-formats.md) descrive il supporto corrente. I risultati e i campioni del primo collaudo locale sono nel [resoconto storico](docs/releases/first-production-check.md).

## Product Principles

- Il match è una proposta modificabile dall'utente.
- Il lavoro in bulk deve rendere chiare le conseguenze prima di applicarle.
- Il contenimento della RAM guida scansione, visualizzazione ed elaborazione.
- Nessuna sovrascrittura accidentale di file o perdita silenziosa di tag.
- Il prototipo serve a correggere i requisiti, non a dimostrare che il motore reale è già implementato.
