# WAV, Bandcamp and table controls Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox syntax for tracking.

**Goal** — Complete WAV tagging and add Bandcamp link lookup, multi-source filtering, direct column reordering and quiet startup scans.

**Architecture** — Extend the existing Go audio, provider and job pipelines. Reuse the shared Svelte editor and collection table in production and demo.

**Tech stack** — Go, SQLite, mtag, Svelte, Go and Node tests, Chrome.

**Spec** — [Approved design](../specs/2026-11-29-willem-wav-bandcamp-and-table-controls-design.md).

## Constraints and review focus

- Keep audio bytes and non-tag RIFF chunks, including a pre-existing INFO list. A cleared value must stay cleared after reindexing.
- Route Bandcamp through the existing explicit URL lookup and normal match review. Validate link targets and redirects, bound the response and distinguish missing metadata from an upstream failure.
- Filter current ranked results at presentation time. Source toggles union their results, with **All sources** resetting the selection.
- Keep sorting, resize, touch scrolling, keyboard reordering and click-through on outside dismissal.
- Persist automatic scan origin so success stays quiet even after restart. Preserve manual outcomes and automatic failures.
- Verify affected views in both themes at desktop and phone widths, and update current guides and the design system together.

## 1. WAV

- [x] Add a round-trip test in `internal/audio/formats_test.go` for editing, cover, clear, preserved INFO and data bytes, Undo and malformed RIFF.
- [x] Run the focused audio tests with Go 1.27.4 and confirm the WAV read-only failure.
- [x] Extend the audio package's `Writable`, `layout`, `Rewrite` and metadata reading to support safe RIFF/WAVE ID3v2. Reuse mtag's ID3 model and encoder and stream the other RIFF chunks unchanged, including padding. Use RIFF data segments for payload verification and snapshots.
- [x] Verify audio, library and changes tests, plus the user's file on a temporary copy. Update `docs/audio-formats.md` and the current format summaries.

## 2. Bandcamp link lookup

- [x] Verify publicly served metadata using one album and one track. Add fixtures and tests for direct lookup, album rows, failure and rejected targets.
- [x] Confirm unsupported links fail in the provider tests before registering Bandcamp in the existing catalog link flow. Wire `NewBandcamp` into the existing `providers.Configured` registry. Use existing provider candidate models and keep regular text search unchanged.
- [x] Expose **Search on Bandcamp** with the active track's artist and title in `Editor.svelte`. Update `docs/provider-capabilities.md` and current help.

## 3. Collection and editor controls

- [x] Add a focused Node test for inserting a column before or after another and verify drop, dismissal and filtering behavior in Chrome.
- [x] Extend `prototype/src/lib/column-order.js` and `Library.svelte` for handle-based desktop and touch reordering. Preserve per-collection order and allow outside clicks without stealing focus.
- [x] Add icon-and-label multi-select toggles to `Editor.svelte`. Remove the horizontal table hint and verify **Scan folders** foreground, background, hover and disabled contrast in the authenticated workspace.
- [x] Run the Node tests and production build. Update `DESIGN.md`, `.impeccable/design.json`, the surface brief and current interaction help.

## 4. Startup scan

- [x] Add a job integration test that proves automatic success is quiet and manual success and automatic failure are recorded.
- [x] Add persisted job property `Automatic` and API field `automatic` via migration 016. Set it only on startup job creation and use it in the terminal notification trigger and workspace toast decision.
- [x] Run job, store and web tests and update `docs/operations.md`.

## 5. Integrated verification

- [x] Run the complete Go suite, Node suite, production build and Chrome checks in light and dark on desktop and phone. Close and verify any dedicated browsers.
- [x] Record actual checks against the specification. Review the diff and generated assets.

The final Docker build passed, including the Go suite and 108 frontend tests. Authenticated Chrome checks used 1440 and 375 px in both themes. Both dedicated Chrome sessions exited and the test container was stopped. The live Bandcamp check returned a track and an album, and the browser displayed a real track candidate. The WAV round-trip used a temporary copy of the reported file. Review also verified coverage for imported WAV year fallbacks, date-to-year updates on first edit and narrow headings at saved widths.

## Follow-up verification

- [x] Restore the previous dark Scan folders treatment and keep the lighter treatment in light mode. Verify both collections at 1440 and 375 px in both themes.
- [x] Remove the external Bandcamp search link and the guidance sentence. Verify the shared link form with a live Bandcamp result and check the editor at both widths and in both themes.
- [x] Remove the reorder panel. Verify direct dragging, keyboard reordering, saved order and focus retention.
- [x] Set the download cover default to 600 px. Verify fresh settings, the fallback for older settings, a saved custom value and the authenticated Settings view.
- [x] Rebuild the Docker image, update the current guides and verify exit of the dedicated Chrome process.
