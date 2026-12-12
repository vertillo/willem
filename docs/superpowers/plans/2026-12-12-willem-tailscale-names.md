# Nomi Tailscale: piano di implementazione

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Aprire Willem con `http://minipc:1846` e `http://minipc.<tailnet>.ts.net:1846` dai dispositivi Tailscale e LAN.

**Architecture:** Il ramo LAN di `requestOrigin` in `internal/web/server.go` accetta come host, oltre agli IP privati e Tailscale, un nome senza punti o che termina in `.ts.net`. Il controllo sull'indirizzo del client resta invariato.

**Tech Stack:** Go (`net`, `strings`).

**Spec:** `docs/superpowers/specs/2026-12-12-willem-lan-and-plain-password-design.md`, sezione "Nomi Tailscale".

## Global Constraints

- Nomi accettati: senza punti, oppure con suffisso `.ts.net`, senza distinzione tra maiuscole e minuscole.
- Stessa porta dell'origine locale; client privato, Tailscale (100.64.0.0/10) o di loopback.
- Esclusi `minipc.lan`, `minipc.local` e i domini pubblici.
- Modalità solo HTTPS invariata.

## Review Focus

- Host in maiuscolo (`MiniPC:1846`): il browser lo normalizza in minuscolo, ma un'origine con maiuscole deve funzionare se Host e Origin coincidono. Test nel Task 1.
- Nome che contiene `ts.net` senza esserne un sottodominio (`ts.net.example.com`, `evilts.net`): `403`. Test nel Task 1.
- Nome senza punti da client pubblico: `403`. Test nel Task 1.
- `minipc.lan`: `403`. Test nel Task 1.
- Nome senza porta, o su un'altra porta: `403`. Coperto dal controllo esistente sulla porta.

---

### Task 1: Nomi senza punti e `.ts.net`

**Files:**
- Modify: `internal/web/server.go` (`requestOrigin`, vicino a `privateAddress`)
- Modify: `README.md`, `docs/operations.md` (paragrafo sull'accesso da LAN)
- Test: `internal/web/server_test.go` (`TestLANSessions`)

**Interfaces:**
- Produces: `localName(host string) bool` in `internal/web/server.go`.

- [ ] **Step 1: Write the failing test** in `TestLANSessions`, con client `lanClient("100.101.102.103:40000")`:
  - Host e Origin uguali: `http://minipc:1846`, `http://minipc.tail1234.ts.net:1846`, `http://MiniPC:1846` → `200`.
  - Host e Origin uguali: `http://minipc.example.com:1846`, `http://ts.net.example.com:1846`, `http://evilts.net:1846`, `http://minipc.lan:1846` → `403`.
  - `http://minipc:1846` da `lanClient("203.0.113.5:40000")` → `403`.
  - Togliere `http://willem.lan:1846` dalla lista dei rifiutati esistente solo se diventa ridondante; altrimenti lasciarla.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/web -run TestLANSessions`
Expected: FAIL sui casi `minipc` con `403`.

- [ ] **Step 3: Implement**

`localName(host)`: `net.ParseIP(host) == nil` e, in minuscolo, `!strings.Contains(host, ".")` oppure `strings.HasSuffix(host, ".ts.net")`. Nel ramo LAN la condizione sull'host diventa `privateAddress(host) || localName(host)`.

- [ ] **Step 4: Run tests**

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 5: Verifica nel container**

Costruire `willem:lan-test`, avviare compose su una porta libera con directory temporanee e `WILLEM_PASSWORD`, poi `curl` di login con `Host`/`Origin` `http://minipc:<porta>` verso `127.0.0.1` → `200`; con `http://minipc.example.com:<porta>` → `403`. Fermare compose e rimuovere l'immagine.

- [ ] **Step 6: Documentazione e commit**

README e `docs/operations.md`: si può usare `http://minipc:1846` o il nome `.ts.net` di MagicDNS; gli altri nomi sono rifiutati.

```bash
git add internal/web/server.go internal/web/server_test.go README.md docs/operations.md docs/superpowers/specs/2026-12-12-willem-lan-and-plain-password-design.md docs/superpowers/plans/2026-12-12-willem-tailscale-names.md
git commit -m "feat: accept Tailscale and single-label host names"
```
