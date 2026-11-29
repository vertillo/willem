# Accesso locale e remoto simultaneo

Con Compose, Willem continua ad accettare il login tramite `http://localhost:1846` e `http://127.0.0.1:1846` quando `WILLEM_ORIGIN` è vuota. `WILLEM_REMOTE_ORIGIN` aggiunge una singola origine HTTPS, con la porta se diversa da 443. La modalità HTTPS esistente resta disponibile impostando solo `WILLEM_ORIGIN`.

Il proxy conserva l'header `Host` e inoltra alla porta HTTP su loopback. Willem associa l'host all'origine configurata, usa un cookie Secure per HTTPS e vincola la sessione alla sua origine. Login e scritture verificano l'origine esatta e le scritture richiedono il token anti-CSRF.

Configurazione e verifica nella [guida operativa](../../operations.md).
