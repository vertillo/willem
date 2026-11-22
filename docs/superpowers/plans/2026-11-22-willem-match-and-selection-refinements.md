# Willem Match and Selection Refinements Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Make match and cover actions predictable and let users review the selected tracks that match their active filters.

**Architecture:** Apply explicit match choices in the existing versioned draft transaction. Keep selection membership on the server and intersect it with the normal track query only for listing. Reuse the shared editor, cover dialog and collection table.

**Tech Stack:** Go, SQLite, Svelte, Vite.

**Spec:** `docs/superpowers/specs/2026-11-22-willem-match-and-selection-refinements-design.md`

## Global Constraints

- Keep English UI copy and the existing light and dark themes on desktop and phones.
- Match selection changes the draft. Audio writes remain in the review and apply flow.
- Group actions use the entire selection. `Selected only` affects the table and the header checkbox.
- Stop the dedicated Chrome process after browser verification.

## Review Focus

- A cancelled match confirmation retains an uploaded or removed cover and every manual tag edit.
- A draft saved while a cover download is pending retains its newest version and discards the old proposal on a confirmed match choice.
- The cover popup keeps its loading state during a fallback to the thumbnail and returns focus on dismissal.
- A search or status filter can hide selected tracks on other pages. Deselecting visible results keeps those hidden tracks selected.
- Old saved format filters disappear in the new UI while existing column widths remain usable.

### Task 1. Apply or reapply a match and keep the embedded cover

**Files:** `internal/store/search.go`, `internal/jobs/search_test.go`, `prototype/src/lib/editing.js`, `prototype/tests/editing.test.js`, `prototype/src/components/Editor.svelte`, `prototype/src/production/Workspace.svelte`, `prototype/src/production/workspace.js`, `prototype/src/App.svelte`.

**Interfaces:** Keep `Store.PickCandidate(ctx, track, id, key, revision, version)` and `chooseCandidate(draft, candidate)`. Share confirmation using the draft’s manual tag and cover state. Use the existing `keepOriginalCover` patch for a single track.

- [x] Update the candidate test to assert that a different match and the same match clear `Set`, `Clear`, `CoverID` and `KeepOriginalCover` and restore the match artwork proposal. Add the corresponding local draft test and a confirmation cancellation check.
- [x] Run the targeted Go and Node tests and confirm the current behavior fails the new assertions.
- [x] Reset manual edits in the match transaction and the local draft helper. In production, confirm against the current draft after pending edits flush, before sending the versioned choice. Keep any stale write protection and invalidate approval when the proposal changes.
- [x] Label the selected candidate action `Reapply match`. Offer `Use current cover` alongside `In file` for a track with an embedded cover, including after removal. Show an accurate override hint in the editor.
- [x] Run `go test ./internal/jobs ./internal/store` and `npm --prefix prototype test`.

### Task 2. Show cover loading and dismiss the popup from its backdrop

**Files:** `prototype/src/components/Artwork.svelte`, `prototype/src/components/Preview.svelte`, `prototype/src/app.css`.

- [x] Exercise a delayed image and a primary image failure in the browser. Assert the loading announcement stays visible until the full image or fallback loads. Check that a backdrop click closes the dialog and restores focus.
- [x] Track the image download for the active popup source and render the existing cover error when both sources fail. Handle backdrop clicks without closing on the dialog content. Preserve `Close` and Escape.
- [x] Join the populated provider, version and similarity labels in `Preview.svelte`. Verify `Spotify · Similarity 66/100` with a blank version.

### Task 3. Keep group controls visible and add the selection view and format column

**Files:** `internal/library/workflow.go`, `internal/store/query.go`, `internal/store/workflow_test.go`, `prototype/src/production/workspace.js`, `prototype/src/production/Workspace.svelte`, `prototype/src/App.svelte`, `prototype/src/components/Library.svelte`, `prototype/src/lib/library.js`, `prototype/src/lib/column-widths.js`, `prototype/src/app.css`.

**Interfaces:** A list-only `library.Query.SelectedScope` string carries the selected scope through `GET /api/tracks`. `readRange(view, { offset, limit })` adds it when the page’s `selectedOnly` state is active. Keep `query(view)` independent of `selectedOnly` so selection edits and saved views use the normal filter.

- [x] In a store test select tracks from different search results and assert that a paginated selected-scope query counts and returns only their intersection with the search. Extend the sort test to cover both directions for distinct formats and tied formats. In the workspace test check that toggling the view changes row reads without altering selection updates and that deselecting filtered rows preserves hidden selections.
- [x] Run `go test ./internal/store -run 'TestSelectedTrackQuery|TestColumnSortAcrossTrackPages'` and the workspace Node test before implementing the new behavior.
- [x] Intersect membership inside `ListTracks`, use it for both count and rows, and support `format` in the validated order keys for both collections. Refresh selected-only rows after membership updates.
- [x] Keep the group controls mounted. Add the pressed `Selected only` button and an empty state that can return to the normal view. Replace the format menu and inline format with a sortable, resizable `Format` column. Ignore saved format filters at UI entry points and preserve all existing saved widths.
- [x] Run `go test ./...`, `npm --prefix prototype test`, `npm --prefix prototype run build` and `npm --prefix prototype run build:app`. Verify desktop, mobile, light and dark controls in a dedicated browser, then stop its process.
