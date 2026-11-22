# Willem Local Access, Inbox, Artwork and Spotify Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal** — Start Willem on loopback by default, make Spotify tags and artwork applicable, and show what makes each Inbox track ready or blocked.

**Architecture** — Keep HTTP mode selection at startup, calculate effective metadata in Go, and use the same move checks for the Inbox and preview. Persist the choice and outcome of cover preparation with the draft, then verify the final artwork on the staged file before it can be published.

**Tech Stack** — Go, SQLite, Svelte, Docker Compose.

**Spec** — [Approved design](../specs/2026-11-22-willem-local-inbox-cover-spotify-design.md).

## Global Constraints

- HTTP defaults to `http://127.0.0.1:1846`, follows the published port, and binds on host loopback. An explicit HTTPS origin selects remote mode with secure cookies. Validate the configured origin and CSRF token as before.
- Replace the entire set of managed tags when a candidate is selected. Manual values and removals have precedence. Preserve tags outside the managed set.
- A changed file revision or changed draft invalidates approval. Undo restores the draft with approval cleared.
- Only publish a replacement or removal once verification against the staged audio succeeds. Keep the download hostname, address, redirect and size controls.
- Verify that every Chrome MCP browser process launched for this work, including by delegates, has exited before delivery.

## Review Focus

- A local install on a custom port accepts writes only from that exact origin and issues a usable cookie (task 1).
- A date and year, or a track and track total, can share a physical tag representation. Clearing one cannot corrupt the other (task 2).
- A response for an old candidate or draft version cannot replace a manual cover or another edition's cover (task 3).
- Failed artwork verification must leave source and destination unchanged and report an actionable error (task 3).
- A collision removed externally immediately changes a previously approved track's readiness and its filter membership (task 4).

### Task 1 — Local Compose and remote HTTPS

**Files** — `compose.yaml`, `.env.example`, `cmd/willem/main.go`, `internal/web/server.go`, `internal/web/server_test.go`, `tests/release/smoke.{sh,py}`, `README.md`, `docs/operations.md`.

**Interfaces** — Preserve the direct binary's loopback guard and `web.New(web.Config)`. Give the loopback-bound Compose configuration a distinct, explicit startup path for container HTTP since Docker forwarding needs the listener on the container interface. The public origin remains independent of the internal port.

- [x] Add smoke cases for an unset `WILLEM_ORIGIN` with a dynamically allocated host port and for an HTTPS origin. Assert correct origin and cookie attributes, rejection for a mismatched origin, and write success with the session CSRF token.
- [x] Run the local smoke against the existing image and configuration. Expect the default origin flow to fail.
- [x] Default Compose's origin to the host loopback address and the published port. Allow container HTTP only for the loopback-origin Compose path. Retain the direct binary guard, strict explicit origin validation and HTTPS cookie behavior. Update the startup documentation.
- [x] Build the image and run both smoke modes against isolated volumes. Commit the verified startup slice.

### Task 2 — Select Spotify and replace managed tags

**Files** — `internal/providers/spotify.go`, `internal/jobs/search.go`, `internal/store/search.go`, `internal/library/workflow.go`, `internal/changes/preview.go`, `internal/audio/write.go` if paired tags need correction, `prototype/src/{components/Editor.svelte,components/Preview.svelte,lib/editing.js,production/workspace.js}`, `docs/provider-capabilities.md`, existing tests in `internal/{providers,jobs,changes,audio}` and `prototype/tests`.

**Interfaces** — Keep `PickCandidate` and `changes.BuildItem` as the existing entry points. Use the existing writable field definitions as the managed set. Editor and preview must agree with the worker's `audio.Edit.Set` and `audio.Edit.Clear`.

- [x] Replace the Spotify reference regression with a test that a Spotify link yields Spotify candidates, that one can be picked, and that a known empty field removes the existing tag on apply. Assert manual set and clear, preservation of a custom tag, and switching from a more complete candidate. Include physical round trips for date/year and track/disc totals where the formats share storage.
- [x] Run targeted provider, search and apply tests. Expect Spotify selection and the removal assertions to fail.
- [x] Normalize Spotify's supported album and track tags. Use the same direct link and general ranking paths as other providers. Remove reference-only gates in selection, preview and editor. Generate candidate-derived removals for managed fields only, honor manual precedence, and show removals in the diff. Invalidate old precomputed previews before confirmation if they carry the previous merge semantics, while preserving in-flight journaled operations.
- [x] Run provider, search, audio, preview and frontend suites. Commit the verified tag and Spotify slice.

### Task 3 — Download and verify the selected edition's cover

**Files** — `internal/library/workflow.go`, `internal/store/{drafts,search}.go`, `internal/web/search.go`, `internal/changes/{preview,apply}.go`, `internal/audio/{artwork,write}.go`, `prototype/src/{production/api.js,production/Workspace.svelte,production/workspace.js,components/Editor.svelte}` and the corresponding tests.

**Interfaces** — Extend the existing draft and artwork preparation route. The server associates a preparation attempt with the selected job, candidate, track revision and draft version. Existing cover selections without provenance are treated as explicit choices. The apply worker consumes only the approved cover choice and stored bytes.

- [x] Test selection with a cover URL, missing artwork, download failure with retry or original-cover confirmation, and a late result after a different selection or manual upload. Test artwork replacement and removal in MP3, FLAC and M4A, including loss or mismatch before publication. Run them and verify the intended failures.
- [x] Give catalog artwork a pending, failed or prepared outcome tied to the candidate. Expose retry and keep-original controls, preserve explicit uploads and removals, and let the checked download path prepare artwork for supported sources including Spotify. Resolve missing artwork to the original. Reject stale preparation writes via the same version check used by draft edits. Surface a cover issue in `BuildItem` while pending or failed.
- [x] Verify the selected front cover in the staged copy before publishing. Match the bytes when the format preserves them, and verify the equivalent image if the container normalizes its representation. Use a front-cover-specific read for removal. A verification error must not delete or move the source file.
- [x] Run artwork, storage, web, worker and frontend tests. Commit the verified cover slice.

### Task 4 — Derive the Inbox status and reason

**Files** — `internal/changes/preview.go`, `internal/library/scan.go` and track representation, `internal/store/{tracks,query,scopes,views,previews}.go`, `internal/web/changes.go`, `cmd/willem/main.go`, `prototype/src/{components/Library.svelte,production/workspace.js}` and workflow tests.

**Interfaces** — Continue using `review`, `blocked` and `ready` as API filter values. Return a concrete `statusReason` for blocked rows. Share the Go item builder and destination rules with the preview. Pass the production Inbox and library roots from startup to the store so current destination checks can accompany SQL pagination and selection.

- [x] Add workflow tests for missing filename fields, a read-only file, approved and unapproved tracks with an occupied destination, disappearance of that destination, pending cover, filtered scope membership, Undo and reimport. Assert that the track remains approved across an external collision and returns to `ready` when the collision disappears.
- [x] Run workflow tests and confirm the table and filtering fail for the new move checks.
- [x] Derive the status and first issue within the production listing and scope queries. Keep SQL pagination and counts by registering a non-deterministic SQLite scalar for the shared Go validation, taking row inputs, settings and library root. Reuse its result in selection predicates and review sort. Leave ordinary library listing on its existing path. Use current filesystem evidence for destination checks and preserve preview-only custom names and cross-selection collisions.
- [x] Show `Ready to move` and the reason below `Blocked`. Rerun workflow tests and simulate a large Inbox to check filtered pagination and scope counts. Commit the verified Inbox slice.

### Task 5 — Verify the complete workflow

- [x] Run `go test ./...` with the repository's Go toolchain and `npm --prefix prototype test` plus `npm --prefix prototype run build:app`. Build the release image and exercise both Compose modes. Record the exact commands and exit status.
- [x] Use copies of audio fixtures for browser verification of both move and library-edit flows, status filtering, cover failure controls and Undo. If Spotify credentials are available, test one live track and album; otherwise report that the catalog was exercised with fixtures. Use a representative HTTPS proxy for remote verification and report whether the user's Tailscale or Cloudflare endpoint was exercised.
- [x] Complete the branch review, verify that all Chrome MCP instances started by the work have exited, and report completion only after checking the resulting branch and test output.


## Verification notes

- Go suite, 91 frontend tests, production frontend build and release image build passed.
- Compose smoke covered local HTTP on a custom port and the configured HTTPS origin. A separate TLS proxy verified the Secure cookie, session and same-origin mutation.
- Chrome exercised a live Spotify track and album, manual tag precedence, cover hash verification in the moved FLAC, cover download failure and retry, keeping the original, library cover removal and exact audio restoration with Undo. A 375 px viewport showed the blocked reason. The isolated Chrome browser and its MCP daemon were stopped and their exit verified.
- A local synthetic Inbox of 12,000 entries returned the expected 6,000 matches for the blocked filter, with pagination and matching scope counts.
- The test endpoint was a local TLS proxy. The user's Tailscale and Cloudflare endpoints were outside the verification environment.
