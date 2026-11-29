# Stato del rilascio di Willem

Aggiornato il 29 novembre 2026. Per avvio, backup e ripristino segui la [guida operativa](../operations.md).

## CI e accesso remoto

- [x] CI verde su `main` al commit `fd40a29`. Build, smoke test, ripristino e audit completati. Il workflow assegna all’immagine il tag dello SHA sul runner e la run ha zero artefatti scaricabili. Per costruire il candidato verificato in locale, usa `docker compose build` dal commit indicato. [Run GitHub Actions](https://github.com/vertillo/willem/actions/runs/46293707828)
- [x] Accesso via Tailscale confermato.
- [ ] Collaudare il dominio HTTPS tramite Cloudflare Tunnel da una rete esterna con Tailscale disattivato. Verificare `/healthz`, login, salvataggio di una modifica su un file di prova e logout.

## Collaudo sull’ambiente di destinazione

- [ ] Registrare commit e identificativo dell’immagine candidata. Verificare avvio e permessi su tre directory di prova per Inbox, Music library e stato di Willem.
- [ ] Provare da desktop e telefono ricerca, editing singolo e di gruppo, copertine, Review move, anteprima nella Music library, batch parziale, retry e Undo. Verificare tastiera, touch e focus dei dialoghi.
- [ ] Verificare la ripartenza dopo il riavvio dell’host e il ripristino di stato e audio da uno stesso backup. Verificare la ricezione dei log se è configurato un collector.
- [ ] Misurare RAM, CPU, I/O e reattività sul filesystem di destinazione. Gli obiettivi sono 256 MiB a riposo e 512 MiB al picco con una lavorazione alla volta.
- [ ] Collegare la raccolta principale dopo il collaudo. Verificare l’accesso HTTPS sull’host di destinazione prima di usarlo da remoto.

Per la compatibilità attuale consulta la [matrice audio](../audio-formats.md) e la [matrice delle fonti](../provider-capabilities.md). Il [primo collaudo locale](first-production-check.md) conserva le misure e gli esiti dell’immagine provata all’epoca.
