# Accesso locale e remoto simultaneo

La [specifica](../specs/2026-11-29-willem-remote-origin-design.md) definisce la configurazione e la gestione delle sessioni.

- [x] Verificare login locale su entrambi gli indirizzi, login HTTPS, cookie, lettura della sessione, logout e richieste da un'origine diversa.
- [x] Collegare la variabile al servizio Compose e al server Go. Aggiornare il file di esempio e le guide correnti.
- [x] Eseguire i test Go e verificare entrambe le origini sul container.

`go test ./...` e la build Compose sono passati. Sul container attivo, le richieste con corpo vuoto hanno superato il controllo dell'origine per entrambi gli indirizzi locali e per l'host HTTPS configurato. La stessa origine HTTPS inviata all'host locale è stata rifiutata. Durante la prova, la richiesta HTTPS diretta si è interrotta durante l'handshake TLS. Restava da verificare il login da un secondo dispositivo della tailnet.

Le verifiche successive per Tailscale e per il dominio Cloudflare sono registrate nello [stato del rilascio](../../releases/current-check.md).
