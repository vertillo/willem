# willem

Willem è un’app personale per rivedere i metadati di una raccolta musicale, incorporare copertine e spostare le tracce dall’Inbox alla Music library dopo aver verificato le modifiche.

Willem usa un servizio Go, SQLite e l’interfaccia Svelte del prototipo nel tema **On Air Acid Mint**. Il servizio si distribuisce con Docker Compose su Linux. La demo interattiva resta disponibile con dati sintetici.

## Avvio di Willem con Docker Compose

Esegui i comandi dalla radice del progetto con Docker e il plugin Compose. Per installare un’immagine di rilascio già verificata, segui le [istruzioni per GHCR](docs/operations.md#installare-un-rilascio-da-ghcr). Se il prototipo è in esecuzione, fermalo per liberare la porta `1846`.

1. Crea `.env` da [`.env.example`](.env.example) se assente. Se esiste già, aggiungi le variabili mancanti e imposta `WILLEM_HOST_PORT=1846`.
2. Imposta `INBOX_DIR`, `MUSIC_LIBRARY_DIR` e `WILLEM_DATA_DIR` su tre directory distinte già esistenti. L’utente del container, definito da `WILLEM_UID` e `WILLEM_GID`, deve poterci scrivere.

   Su macOS con Docker Desktop puoi creare le directory con `mkdir -p .local/willem/{inbox,music,state}` e usare i loro percorsi assoluti al posto dei percorsi di esempio sotto `/srv`. Imposta `WILLEM_UID` e `WILLEM_GID` ai valori restituiti da `id -u` e `id -g`.

3. Esegui `docker compose build` per costruire Willem dalla repo. Imposta la password in chiaro in `WILLEM_PASSWORD`, da 12 a 1024 byte, tra apici singoli. In alternativa genera l’hash con `bash tools/hash-password.sh` e inseriscilo in `WILLEM_PASSWORD_HASH` tra apici singoli. Se imposti entrambe le variabili, Willem non si avvia.
4. Lascia vuoto `WILLEM_ORIGIN` per usare l’accesso locale e da LAN. Per aggiungere l’accesso remoto, imposta `WILLEM_REMOTE_ORIGIN` sull’origine HTTPS esatta (senza slash finale) e configura il proxy perché conservi l’header `Host` e inoltri a `http://127.0.0.1:1846`.

```sh
docker compose config --quiet
docker compose up -d --no-build --wait
curl -fsS http://127.0.0.1:1846/healthz
```

Il controllo deve restituire `{"status":"ok"}`. Apri [Willem in locale](http://localhost:1846) oppure usa `http://127.0.0.1:1846`. Dagli altri dispositivi della rete locale o di Tailscale usa l’IP del server su quella rete, ad esempio `http://192.168.1.20:1846`, oppure il suo nome Tailscale, come `http://minipc:1846` o `http://minipc.<tailnet>.ts.net:1846`. Da remoto apri l’indirizzo HTTPS impostato in `WILLEM_REMOTE_ORIGIN`. Accedi con la password scelta. Per fermare Willem usa `docker compose stop`. Per la configurazione del proxy, il backup e il ripristino consulta la [guida operativa](docs/operations.md).

## Uso di Willem

- **Upload.** Seleziona o trascina i file audio e premi **Upload**. I file vengono salvati e indicizzati nella Inbox configurata. Il limite è 512 MiB per file. Un nome già presente viene segnalato come duplicato. Se interrompi un trasferimento, puoi selezionare di nuovo i file incompleti.
- **Inbox e Music library.** Clicca il nome di una colonna, inclusa **Format**, per ordinare l’intero risultato. Trascina la maniglia nell’intestazione per spostare la colonna o trascina il bordo per ridimensionarla. Da tastiera, metti a fuoco il nome della colonna e premi **Shift + freccia sinistra** o **Shift + freccia destra**. L’ordine e le larghezze sono salvati nel browser per raccolta. **Added** indica quando Willem ha indicizzato il file in Inbox per la prima volta. **Added to library** indica data e ora dello spostamento registrato da Willem, oppure `—` per i file indicizzati direttamente in libreria.
- **Selezione.** I pulsanti sopra la tabella rimangono visibili e si abilitano quando l'azione è disponibile. **Selected only** mostra le tracce spuntate che corrispondono ai filtri attivi lungo tutta la lista. Il conteggio indica anche le tracce selezionate fuori filtro. Le azioni di gruppo lavorano sull'intera selezione.
- **Match.** Usa **Find match** per una traccia o **Find matches** per la selezione. In **Matches** puoi selezionare più fonti insieme o tornare a **All sources**. Usa **Paste track or release link** e **Look up link** per un link di Bandcamp o di un altro catalogo supportato. **Use this match** e **Reapply match** ripartono dai tag e dalla cover della proposta. Willem chiede conferma prima di sostituire tag o cover modificati manualmente nella bozza.
- **Review move e Apply.** Approva le tracce in **Review move**, poi conferma con **Move to Music library**. Dopo l’ultima approvazione, il riepilogo resta aperto. Dopo Move o Apply torni alla raccolta di origine. L’esito è disponibile in **History**, e gli spostamenti compaiono anche in **Notifications**. **Undo last operation** è in **History**.
- **Cover e impostazioni.** L’editor distingue **In file** da **Proposed**. Puoi scegliere **Use current cover** quando il file contiene una cover, oppure usare **Paste image** o **Upload image**. Clicca una cover per aprirne il popup, che mostra lo stato di caricamento e si chiude con **Close**, Escape o un clic sullo sfondo. In **Settings**, **Maximum side (pixels)** controlla il ridimensionamento delle cover scaricate e ha un valore predefinito di 600 pixel. **Reset Willem…** richiede di digitare `RESET` e cancella tutto lo stato dell’app, inclusi bozze, notifiche, storico e Undo. L’indice si ricrea dai file esistenti. Audio, percorsi, tag e cover già scritti restano sul disco.
- **Notifications.** Mostra gli esiti delle scansioni manuali, gli errori delle scansioni all’avvio, le ricerche su più tracce e gli spostamenti, con un contatore per quelli da leggere.

## Avvio del prototipo

Usa Node.js 26 LTS per eseguire il prototipo. La build Docker fissa Node.js 26.13.1.

```sh
cd prototype
npm ci
npm run dev
```

Apri [la demo locale](http://127.0.0.1:1846) e accedi con la password `demo`. Per provare ricerca, editing, anteprima e undo, segui la [guida al prototipo](prototype/README.md).

## Preparazione per lo sviluppo

- Metti copie dei file audio di prova in `.local/audio-samples/`. Usa MP3, FLAC, M4A e WAV. Puoi mantenere le sottocartelle degli album.
- Compila `.env` nella radice del progetto. Usa ID e secret di un’app [Spotify Web API](https://developer.spotify.com/documentation/web-api/tutorials/getting-started) per `SPOTIFY_CLIENT_ID` e `SPOTIFY_CLIENT_SECRET`, un [Personal Access Token Discogs](https://www.discogs.com/settings/developers) per `DISCOGS_TOKEN` e la [chiave applicazione AcoustID](https://acoustid.org/new-application) per `ACOUSTID_APP_KEY`.
- MusicBrainz usa un `User-Agent` per le ricerche pubbliche. Le ricerche e le liste delle tracce di Deezer sono state verificate senza chiave. Consulta la [matrice delle fonti](docs/provider-capabilities.md) e i [formati audio](docs/audio-formats.md).
- Git esclude `.local/` e `.env`. Questi percorsi servono al collaudo del backend. La demo usa solo dati sintetici.

## Algoritmi di matching derivati da beets

Il porting in Go riproduce questi passaggi del motore di matching. I nomi e il comportamento qui descritti sono stati verificati sul sorgente di [beets v2.14.1](https://github.com/beetbox/beets/releases/tag/v2.14.1).

- **Distanza di Levenshtein con normalizzazione per lunghezza massima.** Misura il numero minimo di inserimenti, cancellazioni e sostituzioni, poi lo divide per la lunghezza della stringa più lunga dopo la normalizzazione. È la base del confronto di titoli, artisti e altri campi testuali. [Levenshtein, 1965](https://www.mathnet.ru/eng/dan31411) · [Wagner e Fischer, 1974](https://doi.org/10.1145/321796.321811) · [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/distance.py#L48-L61)
- **Regole di confronto testuale di beets.** Il confronto traslittera in ASCII, uniforma le maiuscole e ignora i caratteri non alfanumerici. Le regole riconoscono articoli spostati in coda, equivalenza tra `&` e `and` e differenze a peso ridotto, per esempio nei crediti `feat.` o nel testo tra parentesi. [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/distance.py#L32-L120)
- **Media ponderata delle penalità.** La distanza di una traccia o di un album combina i contributi dei campi confrontati usando i pesi di beets. La penalità di durata cresce linearmente oltre una tolleranza e si ferma a un massimo. Nel confronto fra album contribuiscono anche le distanze delle tracce abbinate e le penalità per tracce mancanti o in eccesso. [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/distance.py#L151-L178) · [Distanze di traccia e album](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/distance.py#L380-L519)
- **Algoritmo di Jonker–Volgenant (LAPJV).** Risolve il problema di assegnamento lineare con cammini aumentanti minimi. Beets costruisce una matrice dei costi fra file e tracce della pubblicazione e usa `lap.lapjv` per minimizzare il costo totale dell’abbinamento. Se le liste hanno lunghezze diverse, identifica anche gli elementi senza coppia. [Jonker e Volgenant, 1987](https://doi.org/10.1007/BF02278710) · [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/match.py#L53-L81)
- **Ordinamento e raccomandazione a soglie.** Beets ordina i candidati per distanza crescente e calcola il livello di raccomandazione con soglie sulla distanza migliore, il divario fra i primi due candidati e limiti per determinate penalità. È una regola decisionale dell’autotagger. [Sorgente beets](https://github.com/beetbox/beets/blob/00724b78377d06151ac6c672f3b2ba23b2688bfa/beets/autotag/match.py#L269-L328)

La suite include fixture di confronto con beets su distanze, raccomandazione e assegnamento delle tracce.

## Documentazione

- [Requisiti del prodotto](PRODUCT.md)
- [Stile e comportamento dell’interfaccia](.impeccable/design-full.md) ([mappa sintetica](DESIGN.md))
- [Installazione, backup e obiettivi di consumo](docs/operations.md)
- [Stato del rilascio](docs/releases/current-check.md)
- [Specifiche, piani e resoconti per data](docs/superpowers/)

## Licenza

Willem è distribuito con [licenza MIT](LICENSE). Le attribuzioni sono negli [avvisi sulle dipendenze](docs/third-party-notices.md).
