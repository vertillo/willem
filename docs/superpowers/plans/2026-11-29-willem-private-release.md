# Piano per il rilascio privato di Willem

> Per chi implementa, usare `superpowers:executing-plans` per l’esecuzione in questa sessione o `superpowers:subagent-driven-development` per l’esecuzione delegata.

**Obiettivo** — Pubblicare su GHCR l’immagine verificata per ogni tag di rilascio e registrarne il digest nelle note GitHub.

**Architettura** — Riutilizzare la sequenza di build, smoke test, ripristino e audit di `.github/workflows/ci.yml`. La pubblicazione avviene sul runner ARM64 dopo i controlli, usando l’immagine già costruita.

**Strumenti** — GitHub Actions, Docker, GitHub Container Registry e GitHub CLI.

**Specifica** — [Rilascio privato di Willem](../specs/2026-11-29-willem-private-release-design.md).

## Vincoli e casi da verificare

- Le pull request e i push ordinari eseguono la CI su `linux/amd64` con permessi di lettura. Solo i tag Git numerici `MAJOR.MINOR.PATCH`, come `0.1.0`, possono pubblicare.
- Un controllo fallito impedisce la pubblicazione di una nuova immagine. Tag estranei come `v0.1.0` e `0.1.0-rc.1` sono esclusi.
- Se l’immagine è già stata pubblicata e le note sono fallite, un nuovo tentativo riusa il digest associato al commit del tag. Un digest appartenente a un altro commit blocca il nuovo tentativo.
- Il pacchetto e il repository sono privati. Il rilascio non modifica l’installazione in uso.

## 1. Verificare e pubblicare l’immagine

File di lavoro `.github/workflows/ci.yml` e gli script di supporto in `tests/release/` se necessari. Il flusso riceve ref e SHA da GitHub e produce un riferimento `ghcr.io/vertillo/willem@sha256:…` nelle note di rilascio.

- [x] Verificare che il workflow attuale esegua i controlli su `0.1.0` ma lasci l’immagine sul runner. Preparare casi di verifica per una pull request, un push su `main`, un tag numerico e due tag esclusi.
- [x] Riutilizzare i controlli con un runner ARM64 per la release e AMD64 per la CI ordinaria. Mantenere le credenziali di pubblicazione fuori dai job eseguiti per le pull request e i push ordinari.
- [x] Pubblicare l’immagine collaudata con il tag numerico e registrare commit, piattaforma e digest nella release GitHub. Prima di un nuovo push controllare se il tag di immagine esiste già. Serializzare i tentativi dello stesso tag e riusare l’immagine esistente solo se associata allo SHA atteso.
- [x] Validare il workflow con `actionlint` e verificare il controllo dei tag e il recupero dopo pubblicazione parziale.
- [ ] Verificare su GitHub, al primo rilascio, che il pacchetto sia privato e che un pull autenticato per digest recuperi l’immagine ARM64.

## 2. Documentare installazione e rollback

File di lavoro `README.md`, `docs/operations.md` e `docs/releases/current-check.md`. Le istruzioni usano il digest dalle note e la variabile `WILLEM_IMAGE`.

- [x] Documentare autenticazione a GHCR, download per digest, avvio senza rebuild e rollback con immagine precedente e backup coerente di stato e audio.
- [x] Controllare collegamenti e comandi. Registrare nella checklist gli esiti disponibili e lasciare aperto il collaudo operativo fino alla prova su copie dei dati.
- [x] Committare workflow, verifiche e documentazione.
- [ ] Prima di pubblicare il tag `0.1.0`, verificare che la CI ordinaria sia verde sul commit da taggare.


## Verifiche locali del 30 novembre 2026

`actionlint` e gli scenari simulati di pubblicazione sono passati. La verifica delle condizioni del workflow ha confermato i permessi di lettura per la CI ordinaria e la dipendenza della pubblicazione dal successo del job di test. Su ARM64, build Docker, controllo dell’immagine, smoke test in entrambe le modalità, ripristino e audit Go, JavaScript e Trivy sono passati. Il passaggio tramite `docker save` e `docker load` ha conservato ID, piattaforma, origine e revisione.

Il recupero del digest usa la lettura del manifest da GHCR. La verifica della visibilità controlla che GHCR neghi un token di pull anonimo, sia prima sia dopo la pubblicazione.
