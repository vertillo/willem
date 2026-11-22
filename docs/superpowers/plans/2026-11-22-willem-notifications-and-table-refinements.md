# Willem Notifications and Table Refinements Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add shared operation notifications and short confirmations, restore direct table actions, remember column widths, show local move times, and repair the MusicBrainz cover popup.

**Architecture:** SQLite records eligible terminal job transitions and a shared read position. The production workspace exposes them through authenticated routes and uses shared table and artwork components for the remaining changes.

**Tech Stack:** Go, SQLite, Svelte, CSS, Node test runner, Chrome DevTools MCP.

**Spec:** [Approved design](../specs/2026-11-22-willem-notifications-and-table-refinements-design.md)

## Global constraints

- UI labels remain in English. Keep the existing selection rules, ordering, row actions, review navigation and artwork download validation.
- Use existing session and CSRF controls. The shared notification read position belongs to this single-user installation and column widths belong to each collection in the current browser.
- Update `DESIGN.md` for the relocated selection controls. Close dedicated Chrome MCP instances after verification and confirm their browser processes have exited.

## Review focus

- A new job finishes between fetching Notifications and acknowledging it. It stays unread (task 1).
- A move stops after writing some files, while a repeated worker finish must not duplicate its notification (task 1).
- A badge refresh in another tab must reflect the shared read state and delayed responses must not restore an old badge (task 2).
- A filter hides part of the selection while a column is resized or sorted. The selected IDs and bulk scope remain intact (task 3).
- An original cover fails after a valid thumbnail loaded, or both sources fail. The popup still gives the user a usable result (task 4).

### Task 1: Shared notification storage and API

**Files.** Create `internal/store/migrations/013_notifications.sql`, `internal/store/notifications.go`, `internal/store/notifications_test.go`, `internal/web/notifications.go`, and `internal/web/notifications_test.go`. Modify `internal/web/server.go` and `cmd/willem/main.go` for routing and store injection. Use existing terminal transitions in `internal/store/jobs.go` and `internal/store/journal.go` as reference.

**Interfaces.** `(*store.Store).Notifications(ctx context.Context, before int64, limit int) (store.NotificationPage, error)` and `(*store.Store).ReadNotifications(ctx context.Context, through int64) (int, error)`. `GET /api/notifications?before=<sequence>&limit=<count>` returns `{items, unread, latest, nextBefore}`. Each item has `{sequence, jobId, kind, status, completedAt, completed, total, message}`, with `kind` mapped to `scan`, `search` or `move`, and `completedAt` encoded as RFC 3339. `before=0` is the latest page, `limit=0` requests metadata only, and `nextBefore=0` ends paging. `POST /api/notifications/read` accepts `{through}` and returns `{unread}`.

- [ ] **Write persistence tests.** In `TestNotificationTerminalTransitions`, assert zero entries after upgrading a DB with completed jobs, then one each for new scan completion, a cancelled scan, cancelled multi-track search, and a partial or cancelled move with recorded progress. Assert no row for a single-track search or `library-edit`, a repeated terminal status leaves its original sequence intact, and closing/reopening the DB preserves the results. In `TestNotificationReadThrough`, load an initial page, finish another eligible job and acknowledge the initial `Latest`. Assert `Unread == 1`; a lower repeated acknowledgement leaves it at `1`; paging before the first page preserves ordering and produces no duplicate. Reject a negative or future acknowledgement without moving the cursor.
- [ ] **Write HTTP tests.** In `TestNotificationRoutes`, exercise unauthenticated GET, authenticated listing, acknowledgement with missing CSRF and with a valid token, bad page parameters, and a malformed acknowledgement. Assert the expected 401, 200, 403 and 400 responses through the production router.
- [ ] Run `go test ./internal/store ./internal/web -run 'TestNotification'`. Confirm failure due to the missing API or implementation.
- [ ] Capture transitions to `complete`, `failed`, `partial` or `cancelled` from an active status using an `AFTER UPDATE OF status` SQLite trigger. Insert a monotonic sequence, unique job ID and completion time within the existing job transaction. Include scans, searches with `total >= 2`, and jobs joined to `batches.operation='move'`. Use the existing job record for status, message and counts. Use one monotonic read position, validate it against the current maximum, and read page, unread count and latest sequence in one snapshot. Install the trigger without backfilling prior jobs. Protect GET and POST with the existing session middleware and validate query/body bounds before calling the store.
- [ ] Run `go test ./internal/store ./internal/web ./cmd/willem`. Commit the task files as `feat: store and expose shared job notifications`.

### Task 2: Notifications view, unread count and settings toasts

**Files.** Create `prototype/src/production/Notifications.svelte`. Modify `prototype/src/production/Workspace.svelte`, `prototype/src/production/api.js`, `prototype/src/production/workspace.js`, `prototype/src/components/Icon.svelte`, `prototype/src/app.css`, `prototype/tests/production-workspace.test.js`, and `internal/web/server.go` for the top-level SPA path.

**Interfaces.** `createAPI().notifications(before = 0, limit = 30)` and `createAPI().readNotifications(through)` use task 1. `workspaceRoute('/notifications', 'library')` returns `{page: 'library', view: 'notifications'}`; `workspaceURL('library', 'notifications')` returns `'/notifications'`. Keep operation details in the existing History view. Add a `View details` link to History for moves.

- [ ] Add routing and request contract assertions in `prototype/tests/production-workspace.test.js` for the route round-trip and POST JSON body. Verify refresh of `/notifications` in the SPA with the existing web route harness. Run `npm test --prefix prototype` and the targeted Go routing test to confirm the new assertions fail before implementation.
- [ ] Add **Notifications** to desktop and mobile navigation. Present status, local timestamp and available job detail with paging and an empty state. Load on entry, acknowledge the `latest` from that response once per opening, and use the returned `unread`. Later refreshes while open update the badge without acknowledging new entries. Refresh badge metadata on workspace mount, focus or visibility restoration, and known job completion, with a modest refresh interval while visible for work completed in another browser. Prevent stale refreshes overwriting a newer count. Hide the badge at zero and include the count in the button’s accessible name.
- [ ] Route only the settings save and reset confirmations through one dismissible toast using `role="status"` and a five-second timeout. Restart the timeout on repeated saves and clear it on teardown. Keep actionable errors, progress and cancellation controls in their current locations.
- [ ] Run `npm test --prefix prototype`, `npm run build:app --prefix prototype` and the targeted Go routing test. In two signed-in browsers, complete a job, check the count before and after opening Notifications, and verify that a new job finishing while the page is open stays unread. Check badge and toasts on desktop and 360px mobile, with keyboard focus and sign-out or navigation during refresh. Commit as `feat: show notifications and settings toasts`.

### Task 3: Table actions, column sizing and added time

**Files.** Modify `prototype/src/components/Library.svelte`, `prototype/src/app.css`, and `DESIGN.md`. Use `prototype/tests/library.test.js` for width persistence checks if the width calculation or storage validation is extracted into a shared helper. Exercise both `prototype/src/App.svelte` and `prototype/src/production/Workspace.svelte` as callers without changing their selection or editor APIs.

**Interfaces.** Use the existing `Library` callbacks `onFindMatches`, `onEditSelection`, `onMove`, `onSelection`, `onEditTrack` and `onFindTrack`. Store only customized widths as pixel values keyed by collection and column under `willem.table-widths` in `localStorage`.

- [ ] Record the expected browser regression cases before editing. On a selection with 12 rows including 3 outside the current filter, expect visible toolbar buttons followed by `12 selected · 3 outside current filter` and only a checkbox in the first header. Resize Artist without sorting, reload and assert the width is restored only for that collection. Use keyboard arrows on the resize control and verify sorting by clicking its adjacent header button. Check that malformed browser preferences leave the default widths usable.
- [ ] Restore **Find matches**, **Edit selected**, Inbox **Review move**, and **Clear selection**. Group the buttons before the live selection count and allow the count to wrap underneath on mobile. Remove the table-level actions menu and its styles. Preserve disabled and locked states, scope semantics, and the existing row controls. The checkbox continues to cover all current filtered results, including rows outside the viewport.
- [ ] Give each data header a separate focusable column boundary with pointer capture, keyboard arrows and a width minimum. Use resolved pixel widths when resizing so the table scrolls horizontally instead of squeezing neighboring columns, and keep control columns at their responsive widths. Persist only validated, finite widths with guarded reads and writes. Add `timeStyle: 'short'` for `finalizedAt` using the browser locale and time zone. Keep the Inbox date formatter, timestamp sort, and `—` for missing dates.
- [ ] Run `npm test --prefix prototype` and `npm run build:app --prefix prototype`. Repeat the browser cases on both collections and check mouse, touch and keyboard; resize and sort with outside-filter tracks selected; confirm group versus row search scope and `Next to review`. Check a known move timestamp in two browser time zones. Commit as `feat: restore group actions and remember table widths`.

### Task 4: MusicBrainz artwork popup

**Files.** Inspect `prototype/src/components/Artwork.svelte`, `prototype/src/production/workspace.js`, `internal/web/search.go`, and `internal/providers/artwork.go`. Modify the component and styles in `prototype/src/app.css`; touch the serving path only if the diagnosis shows a failure there. Add a focused `internal/web/search_artwork_test.go` if changing variant resolution on the server.

**Interfaces.** Continue using `cover.dataUrl` for the original and `cover.thumbnailUrl` for the displayed thumbnail. Preserve the existing `Artwork` props and the authenticated artwork endpoint.

- [ ] Reproduce with the MusicBrainz result for «Where Legends Rise» if available. Record the candidate release and request outcomes for both image sizes. In controlled browser checks, assert that 200 for the original displays it, failure for the original with 200 for the thumbnail displays the thumbnail, and failure for both displays `Cover could not be loaded` with a working Close button. Confirm the failing cases before the fix.
- [ ] Fix the demonstrated cause at the point of failure. In the popup try the original first and retry the distinct, already known thumbnail URL once. Display the inline error if both fail. Reset per opening or candidate change, preserve Escape and return focus, and avoid retry loops for embedded artwork where the URLs are identical. Keep SSRF, size, decoding and redirect controls as they are.
- [ ] Repeat the controlled cases and the real candidate check where possible. Run `go test ./...`, `npm test --prefix prototype` and `npm run build:app --prefix prototype`. Verify the authenticated app on desktop and phone, close dedicated Chrome MCP instances and verify their processes are gone. Commit as `fix: fall back to thumbnails in the cover popup`.
