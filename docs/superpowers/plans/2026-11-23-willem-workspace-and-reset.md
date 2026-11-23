# Willem Workspace and Reset Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Ship the approved workspace changes, diagnose startup scan errors and add a recoverable full application reset.

**Architecture:** The existing virtualized table, editor and notification views remain the UI entry points. SQLite carries reset intent and the queued full scan across restarts. The application coordinates reset, scan and file workers using the existing operation gate plus exclusive access to authenticated workspace requests.

**Tech Stack:** Go, SQLite, Svelte, CSS, Docker Compose.

**Spec:** [Willem · Workspace, scansione all’avvio e reset](../specs/2026-11-23-willem-workspace-and-reset-design.md).

**Baseline, 2026-11-23:** All 99 prototype tests and all Go packages pass. Go ran inside `golang:1.27.4-alpine` because the workspace has no native `go` executable. The approved visual companion and isolated container checks are documented in the specification.

## Global Constraints

- Keep the English labels, current On Air Acid Mint palette, persistent group actions and complete comparison in **Review move**.
- Apply Impeccable to UI changes. Update affected current guides and synchronize `DESIGN.md`, `.impeccable/design.json` and the surface brief with each shipped UI change.
- **Reset Willem…** requires `RESET`. The reset preserves installation configuration, credentials, audio paths, file bytes and written metadata. Use only synthetic or copied audio and state in reset and recovery checks.
- Use existing dependencies and project entry points. Test Go locally when available or inside the Go image pinned by the Dockerfile.
- Close dedicated Chrome MCP browser instances at the end of verification and confirm their processes have exited.

## Review Focus

- A reset request times out after commit. The original browser recovers the same cycle, with one scan and no replay of stale client state (tasks 5 and 6).
- A paused upload or write is between durable steps when reset arrives. The reset returns a conflict and preserves both the journal and audio (task 5).
- Startup recovery leaves a move pending while the old index is usable. The scan waits and later finishes under the same job ID (task 4).
- A pre-upgrade preview proposes cover removal. Confirmation requires a fresh preview while already-started journal and Undo still work (task 3).
- Saved column order contains duplicates, obsolete IDs or missing new IDs. The list remains usable with correct header-to-cell and key-to-width alignment (task 1).

---

### Task 1: Reorder collection columns

**Files:** Create `prototype/src/lib/column-order.js` and `prototype/tests/column-order.test.js`. Modify `prototype/src/components/Library.svelte`, `prototype/src/app.css`, `prototype/README.md`, `README.md` and the design system files.

**Interfaces:** Export `defaultColumnOrder`, `loadColumnOrder(page, storage)`, `saveColumnOrder(page, order, storage)` and `moveColumn(order, column, delta)`. Use `willem.table-order` in `localStorage` with `inbox` and `library` arrays. Keep `willem.table-widths` in its current format.

- [x] In `column-order.test.js`, add `test('normalizes and scopes persisted column order', ...)` for malformed JSON, unknown and repeated keys, missing default keys, denied storage and separate collection orders. Add `test('moves only within data column boundaries', ...)` with `assert.deepEqual(moveColumn(['title','artist'],'artist',-1), ['artist','title'])` and the corresponding no-op at the first and last positions.
- [x] Run `node --test prototype/tests/column-order.test.js` and observe the missing implementation failure.
- [x] Define default orders from the existing header order. Keep unique valid saved keys in their saved order and append missing keys in their default order. Resolve the header label, cell renderer and width by the same key within the existing virtualized table. Render the checkbox before the ordered keys and the actions after them. Keep the scale fixture free of user controls.
- [x] Add **Columns** and **Restore default order**. Each arrow changes the order immediately, retains focus on the moved column and announces its position. Close with Escape or the close control and return focus. Keep the popover in bounds at 320 px and keep sort and resize independently operable.
- [x] Run the new unit tests, `npm --prefix prototype test` and `npm --prefix prototype run build:app`. In Chrome, move Artist before Title, sort and resize it, reload, select a row and switch collections. Confirm the column order and width survive without changing the selected tracks. Update the current table documentation and commit as `feat: reorder collection columns`.

### Task 2: Workspace theme, layout and quiet feedback

**Files:** Modify `prototype/src/components/Library.svelte`, `prototype/src/app.css`, `prototype/src/on-air.css`, `prototype/src/production/Workspace.svelte`, `prototype/src/App.svelte`, `prototype/src/components/Icon.svelte` if an icon is needed, and the relevant current guides and design metadata. Reuse the existing toast styling and live region.

**Interfaces:** Keep the existing `Library` and `Editor` props and table interactions. Use one toast per mounted workspace with the existing five-second timeout and dismiss button. Keep persistent errors and active-operation state outside that toast.

- [x] Capture the failing browser cases before edits. At 1440 and 375 px in light, inspect the computed text and background of **Scan folders** and confirm that the existing file completion banner appears after a fixture move. Finish a selected review and check its inline message. Record the discoverability and current-state semantics of the mobile navigation.
- [x] Set an explicit text, background, hover, disabled and focus treatment for **Scan folders** using the approved theme. On phone, compact the collection header and place theme and sign-out controls with the navigation header. Expose the current destination with `aria-current="page"`; show short visible labels at narrow sizes. Place a concise blocked reason under the track title when the viewport makes the status column impractical. Keep all eligible group actions visible when disabled and keep the editor footer accessible during scrolling.
- [x] Route `Draft saved.`, `No more selected tracks to review.` and ordinary scan confirmations through the shared dismissible toast. Preserve accessible inline errors and active controls, and remove the file-operation completion banner. Refresh the collection and editor as before, and preserve the completed outcome in History and applicable Notifications. Keep the existing `Preview.svelte` row presentation and highlights.
- [x] Recheck at 320, 375, 760 and 1440 px in both themes. Test focus, selected tracks outside the current filter, an actual fixture move and a partial or failed file operation. Verify that a completed move shifts no content, and that the running operation retains its stop control. Update the guides and design metadata and commit as `fix: improve workspace contrast and feedback`.

### Task 3: Remove direct cover deletion

**Files:** Modify `prototype/src/components/Editor.svelte`, `prototype/src/App.svelte`, `prototype/src/production/Workspace.svelte`, `prototype/src/lib/persistence.js`, `internal/library/workflow.go`, `internal/store/drafts.go`, `internal/store/previews.go` and `internal/web/workflow.go`. Create `internal/store/migrations/014_keep_embedded_cover.sql`. Update cover guidance in `README.md`, `prototype/README.md` and the design system.

**Interfaces:** `DraftPatch.CoverID == nil` means no explicit override, a nonempty ID supplies a replacement, and `KeepOriginalCover` preserves the embedded image. The existing `PATCH /api/drafts/{id}` and `PATCH /api/scopes/{id}/drafts` reject `{"coverId":""}` with 400 and a message to keep or replace the cover. A pre-upgrade affected preview requires regeneration before confirmation.

- [x] Add migration and confirmation cases in `internal/store/migrations_test.go` and `internal/store/workflow_test.go`. Seed old explicit removal in an uncommitted draft and a preview, a valid replacement and an already-started journal. Assert embedded-cover preference wins after migration, the old preview cannot confirm and the replacement and journal remain usable.
- [x] In `internal/web/server_test.go` assert 400 for both direct and bulk explicit removal and success for preservation and a valid replacement. In `prototype/tests/persistence.test.js` assert that a saved legacy null-cover override is removed from pending draft state while frozen historical operations still resume or undo. Run the affected Go and JS tests and confirm the new assertions fail on the old behavior.
- [x] Reject new empty cover IDs at the draft boundary. Migrate only explicit cover removal in pending drafts, preserve the original image even with a catalog proposal, and invalidate the affected pending previews while preserving journal snapshots and history. Apply the corresponding pending-draft normalization in the demo. Remove the editor button and its null upload path while preserving **Use current cover**, paste, upload and catalog replacement.
- [x] Run `go test ./internal/store ./internal/web ./internal/changes` and `npm --prefix prototype test`. Check an editor with and without existing artwork and recover an already-started legacy operation with fixtures. Update cover guides and commit as `feat: preserve or replace embedded covers`.

### Task 4: Diagnose and recover startup scans

**Files:** Modify `cmd/willem/main.go`, `internal/jobs/jobs.go`, `internal/jobs/jobs_test.go`, `internal/web/jobs.go` and `prototype/src/production/Workspace.svelte`. Exercise `internal/store/tracks.go`, `internal/store/notifications.go` and `tests/release/smoke.py`. Document outcomes in `docs/operations.md`.

**Interfaces:** Add `jobs.ErrScanWaiting` and `(*jobs.Manager).ResumeScan(ctx context.Context, id string) (jobs.Job, error)`. Use the existing `paused`, `running` and terminal states. The scan runner receives a `markRunning func() error` and invokes it after it holds the operation gate and the file journal permits scanning, just before touching the index.

- [x] Reproduce three cases with separate fixtures. A two-root startup scan finishes and publishes one successful notification; an open file journal currently produces a failed scan; a controlled scanner error leaves the preceding index readable. Record which signature matches the reported incident if production evidence becomes available. Trace and classify the actual errors rather than inferring from visible tracks.
- [x] In `internal/jobs/jobs_test.go`, assert a full job returns to the active list with `paused` when the runner returns `ErrScanWaiting`, then completes under its original ID when unblocked. Assert no failure notification while waiting, real read failures still terminate as failed, cancellation stops the retry, and reopening the store can resume a recorded full scan by ID. Cover a pre-existing scoped scan so startup still scans both roots after it finishes. Run `go test ./internal/jobs ./internal/store ./internal/web ./cmd/willem` and observe the expected failure.
- [x] Under the existing file gate, derive the wait outcome from open batches and active undos. For the startup full scan, persist the waiting message, retry at a bounded interval without holding the gate and stop on cancellation or process shutdown. Retain true error outcomes and log a diagnostic category and job ID without disclosing filesystem paths. `ResumeScan` launches the specified nonterminal scan and never creates a second job. Use the active-job area for waiting, with an actionable History path when a write needs attention, and keep the final outcome in Notifications.
- [x] Rerun Go tests. Rebuild and recreate an isolated Compose container with preserved fixture state and verify login, scope, persistent job identity and final notification. Record the exact reproduced outcome or remaining gap in `docs/operations.md` and commit as `fix: distinguish startup scan waits from failures`.

### Task 5: Durable full reset and protected HTTP entry point

**Files:** Create `internal/library/reset.go`, `internal/store/migrations/015_workspace_reset.sql`, `internal/store/reset.go`, `internal/store/reset_test.go`, `internal/reset/reset.go`, `internal/reset/reset_test.go`, `internal/web/reset.go` and `internal/web/reset_test.go`. Wire `cmd/willem/main.go` and `internal/web/server.go`. Document the two reset contracts in `docs/operations.md`.

**Interfaces:** `library.ResetState` exposes `Generation int64`, `Phase string` and `ScanJobID string` as `generation`, `phase` and `scanJobId`. Phases are `idle`, `cleaning`, `cleanup_failed` and `complete`, with initial generation `0`. The store exposes `ResetState(ctx) (library.ResetState, error)`, `BeginReset(ctx, expectedGeneration int64) (library.ResetState, error)` and `SetResetPhase(ctx, generation int64, phase string) error`. The reset manager uses task 4’s `ResumeScan`. Authenticated `GET /api/reset` reports state and `POST /api/reset` requires both `confirmation:"RESET"` and an explicit numeric `generation`. Keep `POST /api/settings/reset` preference-only. Session GET and successful login additionally return `resetGeneration`.

- [x] In `TestFullResetTransaction` seed settings, tracks and drafts, selections, views, searches, previews, changes, undo and notifications. Verify the transaction removes all old rows, increments the reset generation, resets notification acknowledgement, and leaves one queued full scan. Assert foreign-key integrity and durable phase and ID after reopen. Older requests for generation `0` while generation `1` is pending or complete recover the same state.
- [x] In `TestResetCleanupRecovery` inject a failure after the commit, reopen the store, retry and assert the generation and scan job ID are unchanged, cleanup is confined to known managed state directories, and the scan starts once after cleanup. Assert filename and digest of copied audio and a sentinel file elsewhere under the data root are preserved. In `TestResetRoutes` cover auth, CSRF, wrong confirmation, conflicts with scan/search/upload/pending journal/undo, and old sessions during or after reset. Run the targeted tests and observe the missing implementation failure.
- [x] Make `BeginReset` atomically enforce the expected generation and worker precondition, delete the dependent data, restore defaults and store reset intent plus the full scan row. Keep referential integrity and reset the notification read position. A retry during pending cleanup resumes the recorded cycle. A replay of its initiating generation after completion returns the existing result. A distinct reset requires the new current generation and idle workers. Cleanup removes only Willem-managed artifacts under `Roots.Data`, with no traversal of audio mounts or symlink targets. Resume pending cleanup at service startup before ordinary worker recovery. Leave writes and scans blocked after cleanup errors until that reset is retried.
- [x] Protect workspace API access with a shared request lock and acquire exclusive access for reset before checking job state under the file gate. Include web handlers that can create work or store files and exempt health, sessions and reset status or retry routes as appropriate. Reject reset while any worker is active or its journal nonterminal. Run accepted cleanup with the service context, allowing the initiating HTTP request to return 202 and the status endpoint to report progress. On reset acceptance, keep the initiating cookie readable for status and refresh, rotate its CSRF token and invalidate other in-memory sessions. Pending responses must not reuse older authorization. On startup or successful cleanup, resume the recorded full scan by ID and suppress a duplicate initial scan for that pending reset.
- [x] Run `go test ./internal/store ./internal/reset ./internal/web ./internal/jobs ./cmd/willem` and the same packages with `-race` where the toolchain supports it. Exercise a simulated lost response, token refresh, process restart and retry. Update the operational guide and commit as `feat: persist and recover complete workspace resets`.

### Task 6: Reset dialog, client state and release verification

**Files:** Modify `prototype/src/components/Settings.svelte`, `prototype/src/production/{App,Workspace}.svelte`, `prototype/src/production/{api,workspace}.js`, `prototype/src/app.css`, `prototype/tests/production-workspace.test.js`, `tests/release/{smoke.py,smoke.sh}`, `README.md`, `docs/operations.md` and the design system.

**Interfaces:** Add `createAPI().resetState()` and `createAPI().resetWorkspace(confirmation, generation)` for task 5. Store `willem.reset-generation` separately in local and session storage, since each tab owns its scopes. On a generation change, clear the application’s production keys `willem-theme`, `willem.table-widths` and `willem.table-order` from local storage and `willem.collection-scopes` from the affected tab. Keep unrelated keys intact.

- [x] In `production-workspace.test.js`, assert the JSON body, endpoint paths and preference-generation behavior. Initial generation `0` preserves existing preferences. A reset clears the Willem keys, including a second tab’s old scopes when that tab loads the new generation after local storage has already been updated by the first tab. Discard old editor and preview routes and preserve a sentinel key for another app. Record browser expectations for Cancel, Escape, wrong text, valid `RESET`, busy, lost response and cleanup error. Run the JS tests before the implementation.
- [x] Add **Reset Willem…** below **Save settings** with the approved warning. Use a labeled modal with focus return, exact `RESET` input, an in-flight disabled state and readable blocked/cleanup-failure feedback. On accepted reset or after a response loss, fetch session and reset status and recover the active cycle. Block old workspace interactions while cleanup is pending. After completion, clear old UI state, choose the system theme, replace the route with Inbox and remount the workspace to load the recorded scan and default preferences. Ignore prior revision and editor references on reload or history navigation. Keep demo reset within demo data.
- [x] Extend the isolated release smoke test to prepare a move with Undo, drafts, selections, notification history, changed settings and managed artifacts, then reset with the exact input. Confirm a second browser loses its old session and on sign-in sees new preferences, scan results and empty history. Compare pre/post audio digests and paths, verify permissions and test at least one interrupted reset and restart against copies.
- [x] Run `npm --prefix prototype test`, `npm --prefix prototype run build`, `npm --prefix prototype run build:app` and `go test ./...`. Build the dedicated Docker image, run the release smoke test, check the four approved views in light and dark and verify storage, routing and toast behavior by keyboard on desktop and emulated phone. Close and verify termination of dedicated Chrome MCP processes.
- [x] Synchronize the guides, labels, conditions, design sidecar and surface brief with what shipped. Append implementation and verification results to this plan and the current specification. Commit as `feat: add full reset to Settings`.

## Implementation results

- The prototype suite passes 106 tests. Both frontend builds and the full Go suite pass. The store, reset, web and jobs packages pass Go's race detector.
- Docker Compose smoke tests passed in loopback and proxy-origin modes. The reset preserved the paths and SHA-256 digests of the copied audio, expired a second session and resumed its recorded full scan after restart.
- Chrome confirmed column order and resizing, keyboard focus, mobile navigation labels, readable light scan controls, the absence of the terminal file-operation banner and a completed reset from Settings on a fixture.
- The user's specific post-login alert could not be reproduced. A controlled blocked startup scan and genuine read-error outcome are covered by the jobs tests. In isolated containers the same nonterminal journal produced a failed scan with the prior index on the old image, and a waiting scan with one completion under the same ID on the new image.

- Final review added coverage for reconnecting after a committed reset, serialized session refresh, partial Undo, shared mounts, and choosing the full startup scan for progress. Cleanup deletes recognized cover and snapshot files and leaves sibling media and subdirectories intact.
