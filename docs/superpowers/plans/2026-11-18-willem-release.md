# Willem Production Readiness Implementation Plan

Per il candidato e le verifiche aperte consulta lo [stato del rilascio](../../releases/current-check.md).

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal** — Consegnare una versione di willem distribuibile, monitorabile e ripristinabile sul mini PC.

**Architecture** — CI verifica e costruisce un’immagine versionata. Compose avvia il servizio con i tre mount previsti. Il collaudo usa volumi separati e la stessa immagine destinata alla produzione. L’endpoint HTTPS si collauda quando è disponibile.

**Tech Stack** — Docker Compose, CI del repository, suite Go e Node, verifica browser su desktop e mobile, log strutturati su stdout per Grafana/Loki.

**Spec** — [Specifica approvata](../specs/2026-11-18-willem-product-design.md)

## Global Constraints

- Richiede il completamento dei piani [base](2026-11-18-willem-foundation.md), [matching](2026-11-18-willem-matching.md) e [scritture](2026-11-18-willem-file-operations.md).
- Ubuntu 26.04 LTS, filesystem locali, HTTPS prima dell’accesso remoto. La prima prova sul mini PC usa copie della raccolta, con tre volumi di prova.
- L’app e i processi ausiliari rientrano negli obiettivi di RAM definiti dalla specifica e si misurano con 100.000 record. Il rilascio include MIT e attribuzioni applicabili.

## Review Focus

- Configurazione locale o credenziali finite nel build → `tests/release/check-image.sh`.
- Health check, riavvio e mount con UID non privilegiato → `tests/release/smoke.sh`.
- Migrazione interrotta e backup privo di stato o cover → `tests/release/restore.sh`.
- Memoria ausiliaria, idle CPU e I/O → `tests/release/measure.sh`.
- Stato di focus, workflow mobile, temi e consumo del browser → scheda di collaudo del task 4.

## Task 1 — Build, CI, container e accesso

**File** — `Dockerfile`, `.dockerignore`, `compose.yaml`, `.env.example`, `.github/workflows/ci.yml`, `tests/release/{check-image,smoke}.sh`, `docs/operations.md`.

**Consuma** — binario `willem`, `/healthz`, `build:app` e configurazione del piano base, adattatori audio e fingerprint effettivamente scelti.

**Contratto prodotto** — `docker compose up -d` esegue l’immagine identificata da `WILLEM_IMAGE` con volumi Inbox, Music library e dati. Compose passa solo le variabili previste e usa una porta vincolata all’interfaccia di accesso configurata. Il processo ha UID/GID dedicati non root. La build include asset, licenza e runtime necessari.

- [ ] Scrivere `tests/release/check-image.sh` e `tests/release/smoke.sh` con `test` o `assert` equivalenti a UID diverso da zero, immagine priva di `.env` e campioni, `/healthz` a 200, `/api/tracks` a 401 senza sessione, dati persistenti dopo riavvio e mounts scrivibili solo dove previsto. Usare una stringa sentinella locale in un contesto di prova isolato per escludere la sua presenza nell’immagine e nei log.
- [ ] Eseguire i due script con una build di prova e registrare i fallimenti relativi a pacchetto, mount e configurazione mancanti.
- [ ] Implementare build multistage con toolchain e base image fissate, `npm ci`, test Go/Node e produzione dell’immagine. Escludere `.env`, `.local` e artefatti di sviluppo dal contesto. Configurare health check, arresto ordinato e privilegi minimi. Documentare configurazione, hash password, volumi, host/proxy HTTPS e chiavi provider. Includere controlli dipendenze Go/Node e immagine in CI e correggere i riscontri alti o critici applicabili.
- [ ] Eseguire `docker compose config --quiet`, `docker compose build`, `bash tests/release/check-image.sh` e `bash tests/release/smoke.sh` sui mount di prova. Ripetere lo smoke dopo il riavvio dell’host. Verificare che il proxy effettivo serva le richieste mediante HTTPS e che sessioni e logout funzionino prima del rollout remoto.
- [ ] Commit `build: ship versioned and hardened willem image`.

## Task 2 — Backup, aggiornamento e ripristino

**File** — `docs/operations.md`, `tests/release/restore.sh`, `internal/store/migrations_test.go`.

**Consuma** — schema SQLite, journal e volumi documentati, immagine versionata del task 1.

**Contratto prodotto** — Il runbook sospende i job, arresta in modo ordinato il servizio prima di copiare il volume dati, salva SQLite e stato, documenta il backup separato della raccolta e ripristina su un volume separato con la versione di applicazione compatibile.

- [ ] Scrivere `tests/release/restore.sh` e `TestUpgradeFromPreviousSchema`. Verificare che backup e ripristino conservino viste, bozze, journal e cover di undo, e che il servizio riprenda senza perdita di stato dopo aggiornamento su una copia del database precedente.
- [ ] Eseguire lo script su un ambiente isolato prima di completare il runbook e verificare il fallimento atteso della procedura incompleta.
- [ ] Completare la procedura per spazio necessario, pause dei batch, copia coerente, verifica del backup, aggiornamento, ripristino della copia precedente e rotazione dei segreti. Includere la prova di recupero dei file audio dalla loro copia separata.
- [ ] Eseguire `go test ./internal/store -run TestUpgradeFromPreviousSchema` e `bash tests/release/restore.sh` partendo dalla versione di collaudo e da un backup reale delle cartelle di prova. Registrare versione, schema iniziale e finale ed esito del rollback.
- [ ] Commit `docs: verify backup, upgrades and rollback procedures`.

## Task 3 — Osservabilità e budget di risorse

**File** — `cmd/willem/main.go`, `internal/jobs/logging_test.go`, `tests/release/measure.sh`, `docs/operations.md`, `docs/releases/first-production-check.md`.

**Contratto prodotto** — Log JSON con `timestamp`, `level`, `event`, `operation_id`, `batch_id`, `file_id`, `provider`, `stage`, `duration_ms`, `outcome`, `error_code`, `retryable` quando pertinenti. Identificativi dei singoli file, lavori e batch sono campi dei log. `measure.sh` produce dati a riposo e sotto carico per cgroup o container, includendo i processi ausiliari.

- [ ] Scrivere `TestOperationalLogsRedactSecrets` e il primo controllo di `measure.sh`. Asserire che una scrittura fallita, una ripresa e un provider indisponibile abbiano gli eventi attesi e che nessun log contenga la credenziale sentinella. Registrare memoria a riposo, picco, CPU, I/O e latenza lista durante scansione, fingerprint e scrittura.
- [ ] Eseguire `go test ./internal/jobs -run TestOperationalLogsRedactSecrets` e la misurazione su un’installazione di prova. Verificare il fallimento per i campi o i controlli ancora mancanti.
- [ ] Collegare i log operativi al servizio e documentare il collector Grafana/Loki. Per la misura usare 100.000 record generati e copie audio rappresentative. Campionare un intervallo a riposo dopo indicizzazione, poi i tre lavori separati. Riportare soglie e misure comparabili, con 256 MiB a riposo, picco di 512 MiB nella prova seriale e andamento di CPU e disco a riposo.
- [ ] Eseguire `go test ./internal/jobs` e `bash tests/release/measure.sh` sul mini PC. Verificare la ricezione degli eventi nel collector esterno, pubblicando nel report risultati e condizioni della prova. Se manca un obiettivo, aprire il relativo intervento prima del via libera.
- [ ] Commit `feat: add operational telemetry and release resource checks`.

## Task 4 — Accettazione finale e documentazione

**File** — `docs/releases/first-production-check.md`, `docs/operations.md`, `docs/third-party-notices.md`, `README.md`, `LICENSE`.

**Consuma** — immagine finale, report formati e fonti, esiti di backup e misure dei task precedenti.

- [ ] Scrivere la scheda di accettazione con esiti attesi per login, selezione oltre le righe caricate, match alternativo, modifica manuale e bulk, cover, Review move, preview in Music library, batch parziale, retry, riavvio e undo. Aggiungere i controlli di focus, tastiera e touch, chiaro/scuro e viewports 360, 390, 768 e 1440 px.
- [ ] Eseguire la prima prova browser con l’immagine di collaudo e registrare scostamenti rispetto alla demo `dad9a45`. Eseguire `go test ./...`, `npm --prefix prototype test` e le prove provider opt-in del piano matching. Registrare eventuali condizioni che impediscono il via libera.
- [ ] Correggere gli scostamenti emersi e aggiornare istruzioni di avvio, checklist di produzione e report di compatibilità. Includere testo MIT, avvisi di beets e dipendenze effettive, versioni e condizioni d’uso delle integrazioni verificate.
- [ ] Ripetere la prova da desktop e telefono sul mini PC, con mount di prova e immagine finale. Registrare versione, test, misure, restore, disponibilità per fonte e matrice formati. Montare la raccolta principale dopo i controlli locali superati. Registrare il controllo HTTPS separatamente se l’endpoint non è ancora disponibile.
- [ ] Commit `docs: record willem production release acceptance`.
