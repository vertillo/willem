# Willem Upload, Tables, and Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a simple Inbox uploader, put sorting and selection in the track tables, and make review, cover editing, and job completion show the actual state of each file.

**Architecture:** Keep the Go server and SQLite index responsible for file publication, sorting, and selection membership. Reuse the Svelte workspace, server drafts, and existing writer and history jobs. Each numbered task leaves an independently testable change. Upload uses the same Inbox index as Review move.

**Tech Stack:** Go, SQLite, Svelte, Node test runner, Docker Compose, Chrome DevTools MCP.

**Spec:** `docs/superpowers/specs/2026-11-22-willem-upload-tables-review-design.md`

## Global Constraints

- Keep UI copy in English. Use Impeccable guidance for the new page, table controls, editor, error feedback, and final desktop and phone review.
- Keep authenticated mutations protected by the existing session, origin, and CSRF controls. Use temporary fixture roots for tests.
- Preserve existing audio, drafts, undo, and saved view records. Ignore obsolete filter values in the revised UI.
- Sort and change whole-filter selections on the server before pagination. Preserve bounded browser windows and stable row IDs.
- Keep provider behavior and ranking in scope only where cover preparation changes. Keep the protected, authenticated loopback and HTTPS deployment paths.

## Review Focus

1. **Existing Inbox symlink or a concurrent upload of the same name** → leave the destination untouched and report the conflict. Task 4.
2. **Selection request completes after the user changes filters** → apply the captured filter only and report membership against the current filter. Task 3.
3. **Old editor fetch completes after a write and re-open** → the latest revision wins and the prior editor response cannot overwrite it. Task 1.
4. **A late catalog-cover response follows an image paste** → the accepted manual choice wins. Task 2.
5. **An upload overlaps an Inbox scan** → the upload appears once and existing rows survive. Tasks 4 and 6.

### Task 1: Review and write completion

**Files:** `prototype/src/production/{Workspace.svelte,workspace.js}`, `prototype/src/components/Preview.svelte`, `prototype/src/App.svelte` if the shared control requires a demo caller change. Tests in `prototype/tests/production-workspace.test.js`.

**Interfaces:** Keep `workspace.nextApproval(id, offset, approvedId)` returning `{preview, offset, trackId}`, with `trackId: null` when no review remains. In the `Preview` remote prop use `openTrack: undefined` for a fresh page default, `null` for collapsed rows, and a track ID for that row.

- [ ] Extend the approval tests with `ends the review queue without reopening the first row`. Assert `trackId: null`, the same offset, and the refreshed preview. In browser assert no opened row and focus on the move summary. Exercise the existing wrap when an earlier eligible track remains.
- [ ] Reproduce the stale cover with a library fixture whose original and proposed images differ. Verify the artwork endpoint bytes, revision, row, and editor with and without re-opening while a job is running. Capture a delayed old editor response and assert it cannot replace the newer revision.
- [ ] In `approvePreview(track)`, distinguish the initial page from the exhausted queue and focus the summary when no ID remains. Fire the same exhausted state after bulk approval if the full preview reports zero outstanding approvals. Use the existing global counts for ready and blocked items.
- [ ] In `applyPreview()`, return to the collection list after confirmation, keep its filters and scroll anchor, close the applied editor and show job state with **View details**. Reuse job polling and guarded list and editor requests to refresh from the index on completion and on navigation. Leave the preview recoverable on request failure. Display terminal and partial results on the source page and keep the existing History retry and undo paths.
- [ ] Verify with `npm test --prefix prototype` and the browser scenarios in Task 6. Commit the review and completion change.

### Task 2: Cover editor and Settings

**Files:** `prototype/src/components/{Editor,Preview,Settings,Artwork}.svelte`, adjacent styles in `prototype/src/app.css`, `prototype/src/production/{api.js,Workspace.svelte}`, `internal/{audio/artwork,library/workflow,store/views,web/search,web/workflow}.go`. Extend `internal/audio/formats_test.go`, `internal/store/workflow_test.go`, and the cover/workspace tests.

**Interfaces:** `audio.LimitDownloadedArtwork(data []byte, maxSide int) ([]byte, error)` uses the existing internal byte bounds. Add authenticated `POST /api/settings/reset` returning the saved Settings via `api.resetSettings()`. Keep `Editor.onCover(file, ids)` for both paste and picker.

- [ ] Extend the artwork test with `1600×800` to `600×300` and unchanged artwork within bounds. Add `TestCoverSettingsIgnoreLegacyByteLimit` using an old persisted payload containing `downloadedCoverMaxBytes`. Add `TestResetSettingsPreservesWorkflowData` to check the default values and compare the existing file, draft, and history before and after reset.
- [ ] Run the new tests against the old code to observe the old byte-limit/reset behavior. Remove the setting from the app and server model, and update all callers. Keep transfer, decode, encoded byte and format checks and the current resizing proportions. Reset through the existing settings store write path to reuse generation invalidation.
- [ ] In the editor bind the summary artwork to the track, label the cover comparison **In file** and **Proposed**, and place pending and failed download actions next to the proposed image. The move preview uses **In file** and **After move**. Use the existing preview image source for keep, replace, and remove and surface load failures. Align **Change match** with the match details.
- [ ] Route an image received through **Paste image** or a paste event in the cover area to `onCover`; leave text paste in tag fields intact. Keep picker access when clipboard reads fail. Add a regression with a delayed preparation response and verify a pasted cover remains the manual override. Refresh the rendered Settings fields from the reset response.
- [ ] Run the Go and JS suites and verify the cover and settings cases in Task 6. Commit the change.

### Task 3: Sortable tables and in-table actions

**Files:** `internal/{library/workflow,store/query,store/scopes}.go`, `prototype/src/production/{workspace.js,Workspace.svelte}`, `prototype/src/{App.svelte,lib/library.js,components/Library.svelte,app.css}`, related prototype readme if it documents hidden controls. Tests in `internal/store/workflow_test.go` and `prototype/tests/{library,production-workspace}.test.js`.

**Interfaces:** Add `Query.Direction string` (`direction`, `asc` or `desc`, optional). Use sort keys `title`, `artist`, `album`, `duration`, `status`, `arrival`, `year`, `genre`, `finalized`, per the columns in the spec. Continue reading legacy `review` and empty direction. Add `ScopeEdit.SelectMatching *bool` (`selectMatching`) with a same-view `Filter`, to add or remove all matches transactionally.

- [ ] Add `TestColumnSortAcrossTrackPages` for ascending and descending windows with equal values, null years and dates, numeric lengths, and title fallback. Add `TestFilteredSelectionPreservesOutsideTracks` to assert IDs and counts after filtered select and deselect. Add `ignores stale selection counts when selecting all results` with a selection response arriving after a filter switch.
- [ ] Implement allowlisted SQL expressions for sort keys and direction. Use nulls last and track ID as a stable tie-breaker. Keep the same sort in track pages, scope pages, and position lookup. Change matching membership with one SQL set operation in the existing scope transaction. Capture the clicked filter, serialize membership and filter updates for that scope using the existing client queue, and discard stale count responses by filter sequence. Keep order changes independent of membership.
- [ ] Update both collection tables with the columns from the spec, default order **Added** descending / **Title** ascending, keyboard-accessible sort buttons, and `aria-sort`. Keep action and checkbox controls accessible on a phone. Keep row-level actions. Implement the mixed checkbox from selected-in-filter and total counts. Put total and outside-filter count beside the checkbox, and **Clear selection**, **Find matches**, **Edit selected**, and where relevant **Review move** in **Actions**.
- [ ] Remove advanced filters, saved-view controls and legacy dropdowns from both collection pages. Keep search, format, and Inbox status. Ensure browser restoration and existing server scope IDs load with visible criteria only. Remove unused component wiring while keeping legacy saved records readable.
- [ ] Run the Go and JS suites. In Task 6 verify multiple pages, filter changes, sort during selection, action scope, and keyboard access. Commit the table change.

### Task 4: Authenticated Upload and incremental Inbox index

**Files:** Add `internal/library/upload.go`, `internal/web/upload.go`, `prototype/src/components/Upload.svelte`. Modify `internal/{library/scan,store/tracks,web/server}.go`, `cmd/willem/main.go`, and `prototype/src/production/{api.js,workspace.js,Workspace.svelte}`. Tests in `internal/{library/upload_test,web/upload_test,store/workflow_test}.go`, `prototype/tests/production-workspace.test.js`, and `tests/release/smoke.py`.

**Interfaces:** `POST /api/uploads?name=…` accepts one audio body per request and returns `{name, status}` on publication. Status is `indexed` or `index_pending`. Invalid payloads and conflicts use the existing error envelope. Add `api.uploadTrack(file, onProgress, signal)`, stream the file bytes directly, and abort the outstanding transfer when leaving Upload. `GET /upload` serves the app. `workspaceRoute` and `workspaceURL` use view `upload`. Add `Store.UpdateTrack(ctx context.Context, update func(library.ScanWriter) error) error` for a single-file index transaction without pruning.

- [ ] Add `TestUploadRequiresSessionAndCSRF`, `TestUploadPublishesOnlyCompleteAudio`, and `TestUploadDoesNotReplaceDestination` for valid fixtures, invalid audio, traversal including backslashes, oversized input, symlink and same-name races, truncated body, and cleanup. Add `TestUploadReportsPublishedFileAfterIndexFailure` and `TestIncrementalIndexAfterFullScan`. Assert destination bytes, absence of temporary files, and that a concurrent full scan leaves the uploaded track and existing tracks present.
- [ ] Validate the supplied filename as a basename. Stream the bounded audio body into a private `.willem-` temporary file in Inbox. Probe the bytes and publish through a rooted no-replace filesystem operation. A duplicate gets a conflict, even if created concurrently. Close and clean temporary files on all outcomes. Maintain the existing supported formats and writability rules.
- [ ] Reuse scan metadata and stamp handling for incremental indexing. Serialize with the existing store write transaction, recheck the published path and stamp and update generation on change. Do not call a pruning scan for one path. Separate success of publication from index errors in the response so the UI can offer **Scan folders**.
- [ ] Add **Upload** to the production nav and support deep links and browser navigation. Provide picker, drop target, list, upload button, current progress and per-file result. Process requests in selection order; keep earlier successes available, distinguish duplicate/failed/index-pending, and link **Open Inbox** after any published file. Refresh Inbox count when returning.
- [ ] Run the Go and JS suites. Extend Compose smoke to start the existing move flow from an authenticated upload and verify the track and original bytes after Undo. Commit Upload.

### Task 5: Default installation

**Files:** `.env.example`, `README.md`, `docs/operations.md`, `tools/hash-password.sh` only if the default build and hash path needs it.

**Interfaces:** `docker compose build` produces the default `willem:local` image. `bash tools/hash-password.sh` runs against the same default. Keep explicit `WILLEM_IMAGE` override for prebuilt releases, smoke tests, and rollback.

- [ ] Remove the initial requirement to set a tag. Document build, hash and start in working order, including existing Compose variables required to build. Preserve the explicit image override for operator workflows.
- [ ] Verify the resolved image and default hash path in a temporary Compose project without the override. Also check the override via the release smoke. Commit the documentation and any required script adjustment.

### Task 6: Integrated verification and Impeccable review

**Files:** `tests/release/smoke.py` and the test files owned by Tasks 1–4 for any regressions uncovered. Read the relevant Impeccable and Chrome DevTools skills before browser work.

- [ ] Run `npm test --prefix prototype` and `go test ./...`. If Go is unavailable on the host, use the Dockerfile’s Go build stage. Build a test image and run `tests/release/smoke.sh` with that tag in the standard and loopback configurations. Confirm login, uploads, approvals, file write, restart, history, and byte-identical Undo.
- [ ] In a clean production browser session on desktop and phone, upload two valid files with a duplicate and an invalid file. Refresh during a transfer and retry incomplete files. Observe the recovered Inbox without dupes. Sort across pages, combine a filter and selections, verify group scope, and complete the Inbox move flow. Check focused states, final button, blocked-item handling, return to Inbox, History, and Undo.
- [ ] In Music library, apply metadata and cover edits and re-open the track before and after completion. Compare displayed cover with the embedded image, including absent, kept, replaced, and removed cover cases. Exercise controlled catalog download failure and retry, late response, manual paste and pixel resizing. Verify a partial job and a failure before confirm. Confirm Reset settings, then check an existing draft and history entry still work.
- [ ] Review the upload, table, editor and failure states with Impeccable. Review responsive layout, keyboard navigation, focus, error recovery and **Change match** alignment. Fix and repeat directly affected checks.
- [ ] Close all Chrome MCP instances launched for this work, including delegated sessions, and verify the dedicated browser processes stopped. Check `git diff --check` and report verified paths plus any scenarios still unverified.
