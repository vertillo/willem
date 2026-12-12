# Installazione e gestione di Willem

## Primo avvio

Usa Docker con Compose. Le indicazioni per macOS sono nel [README](../README.md). Scegli tre directory locali distinte. Il container scrive nella Inbox, nella Music library e nello stato di Willem. Crea le directory di prova con il proprietario indicato da `WILLEM_UID` e `WILLEM_GID` e verifica i permessi con lo stesso utente prima di collegare una raccolta esistente. Usa come directory di stato una cartella dedicata a Willem. Consulta lo [stato del rilascio](releases/current-check.md) per le verifiche aperte.

Crea `.env` dalla [configurazione di esempio](../.env.example) se il file non esiste. Se hai già configurato le chiavi, aggiungi le variabili mancanti al file esistente. Limita l'accesso con `chmod 600 .env`. Imposta i percorsi assoluti `INBOX_DIR`, `MUSIC_LIBRARY_DIR` e `WILLEM_DATA_DIR`. I campi provider sono facoltativi e sono descritti nel [README](../README.md).

Costruisci l'immagine dalla repo. Se preferisci configurare l'hash invece della password in chiaro, generalo con lo script.

```bash
docker compose build
bash tools/hash-password.sh
```

Compose usa `willem:local` per impostazione predefinita. Per avviare un'immagine già costruita, imposta `WILLEM_IMAGE` sul suo riferimento. Per usare lo stesso riferimento con lo script dell'hash, esporta la variabile nella shell.

Imposta la password in `WILLEM_PASSWORD='…'`, da 12 a 1024 byte, tra apici singoli perché Compose non interpreti i caratteri `$`; all'avvio Willem ne calcola l'hash in memoria. In alternativa copia l'hash Argon2id in `WILLEM_PASSWORD_HASH='…'`, con gli apici singoli per conservare i caratteri `$`. Se imposti entrambe le variabili, l'avvio fallisce. Per accedere dal computer di Willem, lascia vuoto `WILLEM_ORIGIN` e apri `http://127.0.0.1:1846` o `http://localhost:1846`. Se cambi `WILLEM_HOST_PORT`, usa quella porta nel browser.

Compose pubblica la porta su tutte le interfacce. Dagli altri dispositivi della rete locale apri `http://<IP privato del server>:1846`, ad esempio `http://192.168.1.20:1846`, senza altre impostazioni. Willem accetta in HTTP solo localhost, gli indirizzi IP privati (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, fc00::/7) e quelli di Tailscale (100.64.0.0/10) sulla porta pubblicata, insieme ai nomi senza punti (`minipc`) e ai nomi MagicDNS che terminano in `.ts.net`. Gli altri nomi, come `minipc.lan` o `minipc.local`, sono rifiutati perché un sito esterno potrebbe puntarli sull'indirizzo del server. Il client deve avere un indirizzo privato, Tailscale o di loopback. Con un indirizzo pubblico, anche IPv6, la richiesta viene rifiutata. In LAN password e cookie di sessione viaggiano in chiaro. Se il server ha anche un indirizzo pubblico, blocca la porta per le reti esterne nella catena `DOCKER-USER` di iptables: le porte pubblicate da Docker non rispettano le regole di ufw. Per IPv6 usa la stessa catena di ip6tables.

Per aggiungere l'accesso remoto, imposta `WILLEM_REMOTE_ORIGIN` sull'origine HTTPS esatta, ad esempio `https://willem.example.com`. Includi la porta se diversa da 443. L'origine contiene solo schema, host e porta eventuale. Il proxy deve conservare l'header `Host` del browser e inoltrare a `http://127.0.0.1:1846` o alla porta pubblicata da Compose. Se l'installazione adopera già `WILLEM_ORIGIN` con HTTPS, sposta il valore in `WILLEM_REMOTE_ORIGIN` e lascia vuoto `WILLEM_ORIGIN` per attivare entrambi gli accessi. Per la modalità solo HTTPS, imposta `WILLEM_ORIGIN` e lascia vuoto `WILLEM_REMOTE_ORIGIN`.

Senza `.env`, Compose legge le stesse variabili dall'ambiente. Con Infisical avvia Willem con `infisical run -- docker compose up -d --no-build --wait`.

Applica la configurazione con `docker compose config --quiet` e `docker compose up -d --no-build --wait`. La sessione HTTPS usa un cookie Secure. Le richieste di scrittura verificano origine e token anti-CSRF. Prova `/healthz`, login, una modifica su una copia e **Sign out** da ciascuna origine configurata.

## Installare un rilascio da GHCR

Le [note di rilascio](https://github.com/vertillo/willem/releases) riportano il commit, la piattaforma `linux/arm64` e il riferimento esatto dell’immagine. Per accedere al pacchetto privato, autentica Docker con un account GitHub che può leggere il pacchetto e usa un token personale classico con permesso `read:packages` come password. [Autenticazione a GHCR](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry#authenticating-with-a-personal-access-token-classic)

```sh
docker login ghcr.io -u NOME_GITHUB
```

Copia nelle impostazioni locali il riferimento completo dalle note, nella forma `WILLEM_IMAGE=ghcr.io/vertillo/willem@sha256:…`. Configura i volumi e la password come nel [primo avvio](#primo-avvio). Per generare l’hash con l’immagine scaricata, esporta anche `WILLEM_IMAGE` nella shell prima di eseguire lo script. Per un aggiornamento, esegui prima il [backup](#backup-e-ripristino) e prova la migrazione su una copia.

```sh
docker compose config --quiet
docker compose pull willem
docker compose up -d --no-build --wait
```

## Verifica dell’immagine

La build del frontend e l’audit npm usano la stessa immagine Node.js 26.13.1 LTS, fissata per digest. Le action JavaScript di GitHub dichiarano il runtime Node.js 24 gestito dal runner.

I tag Git numerici nel formato `MAJOR.MINOR.PATCH` avviano il workflow di rilascio. Dopo build, smoke test, ripristino e audit, il workflow pubblica su GHCR l’immagine collaudata e genera le note di rilascio. I push ordinari e le pull request eseguono la CI. La CI esegue Trivy sull’immagine runtime e blocca i riscontri di gravità alta o critica. Il Dockerfile richiede almeno la revisione Alpine `3.5.9-r2` di `libcrypto3` e `libssl3`, che corregge CVE-2026-124709, e la revisione `1.37.0-r21` di `busybox`, `busybox-binsh` e `ssl_client`, che corregge CVE-2026-140044. Il binario Go è compilato con Go 1.27.5, che corregge GO-2026-7038, GO-2026-7049, GO-2026-7051 e GO-2026-7052.

## Backup e ripristino

1. Ferma le nuove lavorazioni. Lascia finire gli upload e gli undo. Per i batch di scrittura, attendi la fine oppure usa **Stop before next file** e attendi uno stato terminale. Se un batch resta sospeso per conflitto, risolvilo o conserva l'intero stato insieme ai due mount audio.
2. Verifica spazio disponibile per stato, audio ed eventuali file temporanei. Usa `docker compose stop` e controlla in `docker compose ps -a` che il servizio sia fermo.
3. Copia l'intera directory di stato preservando proprietario e permessi. Include `willem.db`, eventuali file SQLite WAL/SHM, `undo/` e `covers/`. Conserva configurazione e versione dell'immagine con accesso ristretto. Esegui il backup separato di Inbox e Music library nello stesso intervallo di arresto. Gli snapshot di undo contengono metadati e copertine.
4. Su una copia del backup di stato, verifica `sqlite3 willem.db 'PRAGMA integrity_check; PRAGMA foreign_key_check; PRAGMA user_version;'`. Attendi `ok`, nessuna riga di violazione e la revisione dello schema. Confronta conteggi e inventario con il backup audio.
5. Per aggiornare, testa la nuova immagine e la migrazione con copie del backup. Se costruisci dalla repo, esegui `docker compose build`. Se usi un rilascio, aggiorna `WILLEM_IMAGE` al digest dalle note e scaricalo con `docker compose pull willem`. Avvia con `docker compose up -d --no-build --wait`. Per tornare alla versione precedente, ferma il servizio, conserva una copia dello stato aggiornato e ripristina su directory separate lo stato **e l'audio dello stesso backup**. Imposta nel file di configurazione i tre percorsi ripristinati e il riferimento dell’immagine precedente. Dopo l'avvio verifica login, indice, bozze e storico. Prova undo su una copia.
6. Per ruotare password o chiavi aggiorna `.env` o i segreti in Infisical e ricrea il servizio con `docker compose up -d --force-recreate --wait`, preceduto da `infisical run --` se usi Infisical. I riavvii invalidano le sessioni esistenti.

`bash tests/release/restore.sh` esercita questa procedura su volumi usa e getta e confronta l'audio ripristinato byte per byte.

## Dati e ripristino delle impostazioni

`willem.db` conserva l'indice dei file e dei tag, le date e le revisioni delle tracce, le bozze e le approvazioni, le selezioni, le impostazioni, le ricerche, le notifiche e lo storico dei job e delle scritture. La chiamata di compatibilità `POST /api/settings/reset` ripristina le sole preferenze applicative. Il comando **Reset Willem…** in Settings cancella anche bozze, selezioni, ricerche, notifiche, storico e Undo. Mantiene il file audio, il suo percorso e i metadati già scritti. Mantiene anche la configurazione di installazione. Il reset richiede `RESET` e parte solo quando gli altri lavori possono essere chiusi in sicurezza. Se la pulizia si interrompe, Willem riprende lo stesso reset dopo il riavvio, oppure con **Retry reset**. La pulizia rimuove i file delle cover e gli snapshot Undo creati da Willem e lascia le directory e i file estranei. La nuova scansione viene accodata nello stesso reset e parte dopo la pulizia. Altri browser devono rientrare.

Se un upload è salvato ma l'indice non è stato aggiornato, **Upload** mostra l'esito per quel file. In **Inbox**, usa **Scan folders** per rilevarlo. All'avvio Willem rimuove i propri file temporanei rimasti da trasferimenti interrotti.

## Log e misure

`docker compose logs --no-log-prefix willem` mostra i log JSON con `timestamp`, `level` ed `event`. Gli eventi di scrittura, recupero e provider includono identificativi, stato e codice di errore quando disponibili. In Grafana Alloy raccogli il servizio con `discovery.docker` e `loki.source.docker`, inoltra con `loki.write` e filtra per nome servizio. Mantieni ID file e batch come campi JSON del messaggio per limitarne la cardinalità. Cerca `{service="willem"} | json | outcome="failed"` dopo aver impostato l'etichetta `service` nel collector.

Per il collaudo sull’ambiente di destinazione, esegui `bash tests/release/measure.sh` con l'immagine candidata. Registra architettura, filesystem, durata e campioni di RAM del cgroup, CPU e I/O. Gli obiettivi sono 256 MiB a riposo e 512 MiB al picco con una lavorazione alla volta.


All’avvio Willem riprende una scansione interrotta e aggiorna entrambe le raccolte. Se il journal di un’operazione sui file è ancora aperto, la scansione resta in attesa. Apri **History** per verificare l’operazione. La scansione riparte automaticamente quando il journal torna disponibile. Il successo della scansione automatica all’avvio è registrato nei log. **Notifications** mostra gli esiti delle scansioni manuali, anche dopo un riavvio, e gli errori delle scansioni all’avvio. Un errore effettivo mantiene l’indice precedente. Nei log, cerca `library_scan_waiting` per l’attesa o `library_scan` con `outcome=failed` e `cause` per un fallimento.
