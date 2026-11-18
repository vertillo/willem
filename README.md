# willem

Willem è un’app personale per rivedere i metadati di una raccolta musicale, incorporare copertine e spostare le tracce dall’Inbox alla Music library dopo aver verificato le modifiche.

Il prototipo interattivo è disponibile e usa dati sintetici. L’app reale è in fase di pianificazione. Sarà eseguita su un mini PC Linux con Docker Compose, con un servizio Go, SQLite e l’interfaccia Svelte del prototipo nel tema **On Air Acid Mint**.

## Avvio del prototipo

```sh
cd prototype
npm ci
npm run dev
```

Apri [la demo locale](http://127.0.0.1:1846) e accedi con la password `demo`. Per provare ricerca, editing, anteprima e undo, segui la [guida al prototipo](prototype/README.md).

## Preparazione per lo sviluppo

- Metti copie dei file audio di prova in `.local/audio-samples/`. Usa MP3, FLAC e M4A, più un WAV se disponibile. Puoi mantenere le sottocartelle degli album.
- Compila `.env` nella radice del progetto. Usa ID e secret di un’app [Spotify Web API](https://developer.spotify.com/documentation/web-api/tutorials/getting-started) per `SPOTIFY_CLIENT_ID` e `SPOTIFY_CLIENT_SECRET`, un [Personal Access Token Discogs](https://www.discogs.com/settings/developers) per `DISCOGS_TOKEN` e la [chiave applicazione AcoustID](https://acoustid.org/new-application) per `ACOUSTID_APP_KEY`.
- MusicBrainz usa un `User-Agent` per le ricerche pubbliche. Una prova della ricerca nel catalogo Deezer ha restituito risultati senza chiave. Il collaudo verificherà anche gli altri endpoint necessari all’integrazione.
- Git esclude `.local/` e `.env`. Questi percorsi servono al collaudo del backend. La demo usa solo dati sintetici.

## Algoritmi di matching derivati da beets

Il porting in Go riprodurrà questi passaggi del motore di matching. I nomi e il comportamento qui descritti sono stati verificati sul sorgente di [beets v2.14.1](https://github.com/beetbox/beets/releases/tag/v2.14.1).

- **Distanza di Levenshtein con normalizzazione per lunghezza massima.** Misura il numero minimo di inserimenti, cancellazioni e sostituzioni, poi lo divide per la lunghezza della stringa più lunga dopo la normalizzazione. È la base del confronto di titoli, artisti e altri campi testuali. [Levenshtein, 1965](https://www.mathnet.ru/eng/dan31411) · [Wagner e Fischer, 1974](https://doi.org/10.1145/321796.321811) · [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/distance.py#L48-L61)
- **Regole di confronto testuale di beets.** Il confronto traslittera in ASCII, uniforma le maiuscole e ignora i caratteri non alfanumerici. Le regole riconoscono articoli spostati in coda, equivalenza tra `&` e `and` e differenze a peso ridotto, per esempio nei crediti `feat.` o nel testo tra parentesi. [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/distance.py#L32-L120)
- **Media ponderata delle penalità.** La distanza di una traccia o di un album combina i contributi dei campi confrontati usando i pesi di beets. La penalità di durata cresce linearmente oltre una tolleranza e si ferma a un massimo. Nel confronto fra album contribuiscono anche le distanze delle tracce abbinate e le penalità per tracce mancanti o in eccesso. [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/distance.py#L151-L178) · [Distanze di traccia e album](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/distance.py#L380-L519)
- **Algoritmo di Jonker–Volgenant (LAPJV).** Risolve il problema di assegnamento lineare con cammini aumentanti minimi. Beets costruisce una matrice dei costi fra file e tracce della pubblicazione e usa `lap.lapjv` per minimizzare il costo totale dell’abbinamento. Se le liste hanno lunghezze diverse, identifica anche gli elementi senza coppia. [Jonker e Volgenant, 1987](https://doi.org/10.1007/BF02278710) · [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/match.py#L53-L81)
- **Ordinamento e raccomandazione a soglie.** Beets ordina i candidati per distanza crescente e calcola il livello di raccomandazione con soglie sulla distanza migliore, il divario fra i primi due candidati e limiti per determinate penalità. È una regola decisionale dell’autotagger. [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/match.py#L269-L328)

Il piano prevede test di confronto con beets su distanze, ordine dei candidati, livelli di raccomandazione e assegnamento delle tracce.

## Documentazione

- [Requisiti del prodotto](PRODUCT.md)
- [Stile e comportamento dell’interfaccia](DESIGN.md)
- [Piano di implementazione e obiettivi di consumo](docs/superpowers/plans/2026-11-18-willem-product.md)

## Licenza

Willem è distribuito con [licenza MIT](LICENSE).
