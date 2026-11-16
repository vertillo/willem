# willem

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Scelta confermata: servizio Go unico con SQLite e UI Svelte compilata in asset statici incorporati. Un container applicativo avviato mediante Docker Compose. Nessun server Node richiesto in produzione. Versioni e strumenti di compilazione da fissare nel piano.

## Users

Un solo utente, proprietario di circa 100.000 tracce audio. Accesso da browser desktop e telefono, anche remoto attraverso un endpoint già disponibile.

## Product Purpose

Identificare e correggere i metadati della raccolta, incorporare le copertine, modificare manualmente i tag e rinominare/spostare i file in bulk. L'utente deve poter correggere un match e personalizzarlo prima di scrivere sui file.

## Positioning

Motore di tagging con porting fedele in Go della logica di similarità di beets, verificato con test di confronto. Non si richiedono le funzionalità di catalogo musicale di beets.

## Operating Context

- Mini PC Linux, con priorità al contenimento della RAM; budget numerico ancora non specificato.
- Cartella di ingresso potenzialmente organizzata in sottocartelle; destinazione finale piatta.
- Raccolta mista: album, singoli, compilation, bootleg e file con tag mancanti o errati.
- Formati popolari, esplicitamente MP3, FLAC e M4A; matrice estesa da verificare prima di promettere supporto in scrittura.
- Monitoraggio esterno con Grafana e Loki, tramite log ricchi e strutturati.

## Capabilities and Constraints

- Elenco dei file, selezione multipla e aggiornamenti bulk.
- Miglior candidato proposto, ricerca alternativa e scelta manuale.
- Fonti richieste: MusicBrainz, Spotify, Deezer e Discogs. Disponibilità effettiva delle integrazioni da validare; l'utente dispone di Spotify Premium.
- Riconoscimento tramite impronta acustica.
- Modifica manuale dei tag, anche dopo aver selezionato un match; esempio: titolo personalizzato di un bootleg partendo dalla traccia originale.
- Copertine salvate esclusivamente dentro il file audio, senza immagini laterali nella libreria.
- Rinomina secondo un formato scelto dall'utente e spostamento nella directory finale piatta.
- Autenticazione obbligatoria.
- Undo persistente senza copie complete nello storico, con tetto di 5 GB ed eliminazione automatica delle operazioni più vecchie approvata dall'utente.
- UI semplice, gradevole e responsive, con funzionalità utilizzabili dal telefono.
- Lingua della UI: inglese, inclusi etichette, pulsanti, messaggi e testi del prototipo.
- Modalità light e dark, disponibili già nel task 1 del prototipo.
- Prima specifiche, poi prototipo funzionante con comportamento simulato per rivedere le specifiche, infine implementazione finale.

## Brand Commitments

Nome del progetto: willem. Stile molto semplice. UI/UX da progettare con la skill impeccable.

## Evidence on Hand

Requisiti raccolti nella conversazione. Nessuna traccia reale, credenziale, copertina o campione della libreria fornito. Il prototipo deve dichiarare i dati sintetici e le operazioni simulate.

## Product Principles

- Il match è una proposta modificabile dall'utente.
- Il lavoro in bulk deve rendere chiare le conseguenze prima di applicarle.
- Il contenimento della RAM guida scansione, visualizzazione ed elaborazione.
- Nessuna sovrascrittura accidentale di file o perdita silenziosa di tag.
- Il prototipo serve a correggere i requisiti, non a dimostrare che il motore reale è già implementato.
