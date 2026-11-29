# Collaudo del primo rilascio

Questo resoconto conserva i risultati del primo collaudo locale. Per il candidato, i formati supportati e le verifiche aperte consulta lo [stato del rilascio](current-check.md).

Il ramo `willem-production` contiene il candidato di rilascio. Il collaudo locale usa Docker Desktop, container Linux arm64, directory temporanee e Chrome. Il primo avvio sul mini PC va fatto seguendo la [guida operativa](../operations.md).

| Area | Risultato locale |
| --- | --- |
| Build | Suite Go, 79 test Node, build del prototipo e build degli asset incorporati. Immagine con `fpcalc`, utente senza privilegi e avvisi di licenza. |
| Accesso | Health check 200, API 401 senza sessione, controllo di origine, cookie Secure in Compose e logout. |
| Browser | Login, editor, modifica manuale, confronto prima/dopo, approvazione individuale, spostamento, undo e Lock. Verificati 1440, 768, 390 e 360 px con Chrome. A 390 e 360 px l'editor si apre in layout mobile con puntatore touch emulato. Verificati focus iniziale dell'editor, ritorno del focus e selettore dei temi. |
| Ripristino | SQLite schema 8, controllo di integrità e delle chiavi esterne. Copia di stato e audio su mount separati, con viste, copertina, storico, ripristino della bozza e confronto byte per byte dell'audio. Verificato anche l'aggiornamento dello schema precedente con fixture. |
| Lavori | Test di cancellazione, conflitti, retry, quota, interruzione forzata dopo la pubblicazione e copia fra mount Linux distinti. |
| Formati | Tag e cover MP3, FLAC e M4A qualificati con dati sintetici e cinque campioni rappresentativi. WAV, OGG, Opus e AIFF consultabili secondo la [matrice dei formati](../audio-formats.md). |
| Fonti | Ricerca e tracce di pubblicazione verificate con MusicBrainz, Spotify, Deezer e Discogs. AcoustID ha accettato l'impronta sintetica ottenuta con Chromaprint. I limiti di utilizzo sono riportati nella [matrice delle fonti](../provider-capabilities.md). |
| Dipendenze | Audit JavaScript senza segnalazioni, govulncheck senza vulnerabilità raggiungibili nel sorgente e scansione Trivy senza riscontri alti o critici nel container collaudato. |

## Misure

Lo script `bash tests/release/measure.sh` genera 100.000 file FLAC di prova nella Music library, esegue la scansione e campiona RAM del cgroup, CPU, I/O e latenza della lista. Esegue poi 30 chiamate seriali a Chromaprint e un batch di scrittura. Gli obiettivi sono 256 MiB a riposo e 512 MiB al picco. I campioni locali usano file piccoli generati dalla stessa fixture audio. La prova ha rispettato entrambi gli obiettivi di RAM.

| Fase | RAM massima campionata | Latenza massima della lista |
| --- | ---: | ---: |
| Scansione | 140,7 MiB | 721 ms |
| Riposo, 12 s senza richieste alla lista | 129,3 MiB | — |
| Chromaprint | 132,9 MiB | 264 ms |
| Scrittura di una traccia con copertina | 108,4 MiB | 268 ms |

Il picco registrato dal cgroup è stato 153,3 MiB. La CPU a riposo ha accumulato 174 ms, compreso il campionamento. Docker Desktop non ha esposto contatori disco per i bind mount nella prova. La scrittura è stata troppo breve per stimare il consumo CPU della fase. Durante il primo scan completo SQLite può rimandare la scrittura delle bozze. Usare la prova sul mini PC per misurare il disco e i batch con file rappresentativi.

## Via libera sul mini PC

Ripetere da desktop e telefono con la stessa immagine e con tre directory di prova. Registrare RAM, CPU, I/O e reattività sul filesystem di destinazione. Verificare ricerca alternativa, selezione oltre le righe visibili, editing singolo e bulk, copertina, Review move, anteprima della Music library, batch parziale, retry e undo. Verificare tastiera, touch e focus dei dialog. Controllare il recupero dei volumi di prova dopo riavvio dell'host e l'arrivo degli eventi nel collector, se configurato.

Collaudare cookie, login e logout attraverso il reverse proxy HTTPS quando sarà disponibile l'endpoint. L'installazione sulla raccolta principale segue il collaudo sulla macchina di destinazione.
