# Accesso da LAN e password in chiaro: piano di implementazione

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Aprire Willem da LAN con `http://<IP privato>:<porta>` e accettare `WILLEM_PASSWORD` in chiaro come alternativa a `WILLEM_PASSWORD_HASH`.

**Architecture:** `requestOrigin` in `internal/web/server.go` accetta in modalità HTTP un host IP privato sulla porta dell'origine locale. Compose pubblica la porta su tutte le interfacce. `web.Config` riceve `Password` e `New` ne calcola l'hash con `HashPassword`.

**Tech Stack:** Go (`net`, `net/http`), Docker Compose.

**Spec:** `docs/superpowers/specs/2026-12-12-willem-lan-and-plain-password-design.md`

## Global Constraints

- Intervalli accettati: quelli di `net.IP.IsPrivate()` (10/8, 172.16/12, 192.168/16, fc00::/7). Solo IP letterali, mai nomi di dominio.
- Solo in modalità HTTP (origine locale di loopback). Con `WILLEM_ORIGIN` HTTPS non cambia nulla.
- Porta della richiesta uguale alla porta di `WILLEM_ORIGIN`.
- Cookie di sessione per l'host LAN senza `Secure`, come per localhost.
- `WILLEM_PASSWORD` e `WILLEM_PASSWORD_HASH` insieme: errore all'avvio.
- `WILLEM_PASSWORD` rispetta i limiti di `HashPassword` (da 12 a 1024 byte).
- Documentazione in italiano; testi della UI invariati.

## Review Focus

- Host IPv6 privato tra parentesi (`[fd00::5]:1846`): deve essere accettato. Test nel Task 1.
- Origin di un altro IP privato rispetto all'Host (CSRF tra dispositivi LAN): `403`. Test nel Task 1.
- Host IP pubblico o `willem.lan` in HTTP: `403`. Test nel Task 1.
- Modalità solo HTTPS con Host IP privato: `403`, nessun cookie. Test nel Task 1.
- Password in chiaro troppo corta: `New` fallisce invece di avviarsi senza login possibile. Test nel Task 2.

---

### Task 1: Origine LAN

**Files:**
- Modify: `internal/web/server.go` (struct `server`, `New`, `requestOrigin` alle righe 169-181)
- Modify: `compose.yaml:12-13`
- Modify: `README.md` (passi 4 e riga 25), `docs/operations.md:18-20`
- Test: `internal/web/server_test.go`

**Interfaces:**
- Produces: campo `localPort string` in `server`, valorizzato da `origin.Port()` in `New` solo quando `!secure`.

- [ ] **Step 1: Write the failing test** `TestLANSessions` in `internal/web/server_test.go`

Config `{Origin: "http://127.0.0.1:1846", RemoteOrigin: testOrigin, AllowInsecureLoopback: true, PasswordHash: hash}`. Con `sessionRequestAt(handler, "POST", address, origin, "", password, nil)`:
- `address == origin` per `http://192.168.1.20:1846`, `http://10.0.0.7:1846`, `http://[fd00::5]:1846`: status `200`, un cookie con `Secure == false`.
- address `http://192.168.1.20:1846` e origin `http://192.168.1.30:1846`: `403`.
- `address == origin` per `http://203.0.113.9:1846`, `http://willem.lan:1846`, `http://192.168.1.20:8080`: `403`.
- Con `Config{Origin: testOrigin, PasswordHash: hash}`, address e origin `http://192.168.1.20:1846`: `403`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/web -run TestLANSessions -v`
Expected: FAIL, i login sugli IP privati restituiscono `403`.

- [ ] **Step 3: Implement**

In `requestOrigin`, dopo il controllo su `localAlias`: `net.SplitHostPort(r.Host)`, `net.ParseIP(host)` non nullo e `IsPrivate()`, porta uguale a `s.localPort` → ritorna `local`. Il ramo `s.secure` resta il primo.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/web/...`
Expected: PASS, compresi `TestSessionAndOrigin` e `TestLocalAndRemoteSessions`.

- [ ] **Step 5: Compose e documentazione**

`compose.yaml`: `"${WILLEM_HOST_PORT:-1846}:8080"`. README e `docs/operations.md`: accesso da LAN con `http://<IP del server>:1846` senza configurazione; avviso di bloccare la porta dal firewall se il server ha un IP pubblico; il proxy può inoltrare a `http://127.0.0.1:1846` come prima. Run: `docker compose config --quiet` con le variabili di `.env.example` → nessun errore.

- [ ] **Step 6: Commit**

```bash
git add internal/web/server.go internal/web/server_test.go compose.yaml README.md docs/operations.md
git commit -m "feat: accept LAN access on private IP addresses"
```

### Task 2: `WILLEM_PASSWORD` in chiaro

**Files:**
- Modify: `internal/web/server.go` (`Config`, `New` prima di `parsePasswordHash`)
- Modify: `cmd/willem/main.go:140`
- Modify: `.env.example`, `README.md` (passo 3), `docs/operations.md:18` e `:53`
- Modify: `docs/superpowers/specs/2026-12-12-willem-lan-and-plain-password-design.md` (stato: approvato, verifiche effettive)
- Test: `internal/web/server_test.go`

**Interfaces:**
- Produces: `Config.Password string`.

- [ ] **Step 1: Write the failing test** `TestPlainPassword`

- `New(Config{Origin: testOrigin, Password: "music password"})`: nessun errore; `sessionRequest(handler, "POST", testOrigin, "", "music password", nil)` → `200`; con `"wrong password"` → `401`.
- `Password` e `PasswordHash` entrambi impostati: errore.
- `Password: "short"`: errore.
- `TestMissingPasswordHash` resta valido senza modifiche.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/web -run TestPlainPassword -v`
Expected: FAIL (campo `Password` inesistente).

- [ ] **Step 3: Implement**

In `New`: se `cfg.Password != ""` e `cfg.PasswordHash != ""` → `errors.New("set either WILLEM_PASSWORD or WILLEM_PASSWORD_HASH, not both")`; se solo `cfg.Password` → `cfg.PasswordHash, err = HashPassword(cfg.Password)`, con l'errore restituito. In `main.go`: `Password: os.Getenv("WILLEM_PASSWORD")`. In `compose.yaml` aggiungere `WILLEM_PASSWORD: ${WILLEM_PASSWORD:-}`. Aggiornare il messaggio di `parsePasswordHash` in modo che citi anche `WILLEM_PASSWORD`.

- [ ] **Step 4: Run tests**

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 5: Documentazione**

`.env.example`: `WILLEM_PASSWORD=` con il commento "in chiaro, oppure lascia vuoto e usa l'hash". README passo 3 e `docs/operations.md`: le due alternative, l'errore se sono impostate entrambe, l'avvio con `infisical run -- docker compose up -d` e la rotazione tramite Infisical oltre che tramite `.env`. Aggiornare lo stato della spec.

- [ ] **Step 6: Verifica di rilascio**

Run: `bash tests/release/smoke.sh`
Expected: termina con successo (usa ancora `WILLEM_PASSWORD_HASH`).

- [ ] **Step 7: Commit**

```bash
git add internal/web/server.go internal/web/server_test.go cmd/willem/main.go compose.yaml .env.example README.md docs/operations.md docs/superpowers/specs/2026-12-12-willem-lan-and-plain-password-design.md docs/superpowers/plans/2026-12-12-willem-lan-and-plain-password.md
git commit -m "feat: accept a plain WILLEM_PASSWORD"
```
