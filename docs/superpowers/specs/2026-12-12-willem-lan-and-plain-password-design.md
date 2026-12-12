# Accesso da LAN e password in chiaro

Data: 2026-12-12. Stato: approvato e implementato. Verifiche: `go test ./...`, `docker compose config --quiet` e `tests/release/smoke.sh`.

## Intento

- Aprire Willem da altri dispositivi della rete di casa con `http://<IP del server>:1846`, senza proxy e senza configurazione aggiuntiva. L'IP del server è statico. In LAN la sicurezza del trasporto non è un requisito.
- Per lo sviluppo, scrivere nel `.env` la password in chiaro invece dell'hash. In produzione i segreti arrivano da Infisical, senza `.env`.

## Obiettivi

- In HTTP il server accetta, oltre a localhost, le richieste il cui host è un IP privato (10/8, 172.16/12, 192.168/16, fc00::/7) sulla porta dell'origine locale.
- Compose pubblica la porta su tutte le interfacce.
- Nuova variabile `WILLEM_PASSWORD` con la password in chiaro, ammessa in qualunque ambiente. All'avvio il server ne calcola l'hash Argon2id in memoria con `web.HashPassword`.

## Non obiettivi

- Nessuna variabile dedicata alla LAN: `WILLEM_REMOTE_ORIGIN` resta l'unica per l'endpoint pubblico HTTPS.
- Nessun cambio alle regole di verifica nel browser in AGENTS.md (Lightpanda è escluso).
- Nessuna integrazione diretta con Infisical: compose legge già le variabili dall'ambiente.

## Anti-obiettivi

- HTTP accettato per IP pubblici o nomi di dominio.
- Ambiguità su quale password valga.

## Vincoli

- Il controllo dell'origine e il CSRF restano attivi. Per l'host LAN l'origine attesa è `http://<host>` della richiesta, e il cookie di sessione è senza `Secure`, come per localhost.
- L'accesso remoto HTTPS tramite proxy non cambia.
- Se sono impostate sia `WILLEM_PASSWORD` sia `WILLEM_PASSWORD_HASH`, l'avvio fallisce con un errore esplicito.

## Approcci considerati

1. **Variabile `WILLEM_LAN_ORIGIN` con l'IP esatto.** È la più restrittiva, ma è stata scartata: l'utente vuole una sola variabile, quella per l'endpoint pubblico.
2. **Accettare qualunque IP privato sulla porta locale.** Scelta: funziona senza configurazione e rifiuta comunque gli indirizzi pubblici.
3. **HTTPS in LAN tramite proxy.** Scartata: l'utente vuole usare solo l'IP.

Per la password:

1. **Password in chiaro ammessa ovunque.** Scelta: Infisical protegge già il segreto in produzione.
2. **Password in chiaro solo con un segnale di sviluppo (`WILLEM_DEV=1`).** Scartata: aggiunge una variabile in più senza un vantaggio concreto.

## Decisioni dell'utente

- La LAN usa l'IP, senza variabili nuove.
- `WILLEM_PASSWORD` in chiaro è ammessa ovunque.
- Lightpanda: nessuna modifica.
- Dopo l'implementazione: accettati anche gli indirizzi Tailscale (100.64.0.0/10), sia come host sia come client. Gli IPv6 di Tailscale rientrano già in fc00::/7.
- Dopo la revisione: l'indirizzo del client deve essere privato, Tailscale o di loopback, non solo l'host richiesto.

## Nomi Tailscale (aggiunta del 2026-12-12)

Intento: aprire Willem con `http://minipc:1846` dai dispositivi collegati via Tailscale, come l'utente fa di solito.

- Oltre agli IP, in HTTP sono accettati come host i nomi senza punti (`minipc`) e quelli che finiscono in `.ts.net` (`minipc.<tailnet>.ts.net`), senza distinzione tra maiuscole e minuscole, sulla porta pubblicata.
- Il client deve comunque avere un indirizzo privato, Tailscale o di loopback.
- Esclusi gli altri nomi (`minipc.lan`, `minipc.local`, domini pubblici): un sito esterno potrebbe puntarli sull'IP del server e tentare password, bloccando il login per il limite di 5 tentativi al minuto.

Approcci considerati: (A) solo nomi senza punti e `.ts.net`, scelto; (B) qualunque nome da client privato, scartato per il rischio descritto sopra; una variabile con l'elenco dei nomi, scartata perché l'utente vuole una sola variabile, quella per l'endpoint pubblico.

## Lasciato a chi implementa

- Dove leggere `WILLEM_PASSWORD`: in `cmd/willem/main.go` prima di `web.New`, oppure in `web.Config`.
- Il testo esatto dei messaggi d'errore.
- Aggiornare README, `docs/operations.md` e `.env.example`: la variabile nuova, l'accesso da LAN, l'avviso sul firewall se il server ha un IP pubblico e l'avvio con `infisical run -- docker compose up -d`.
- Aggiornare i test esistenti sull'origine e aggiungere i casi LAN: IP privato accettato, IP pubblico rifiutato, nome di dominio rifiutato, porta diversa rifiutata.
