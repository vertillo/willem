---
version: 1
slug: "prototype-src-app-svelte"
primary_target: "prototype/src/App.svelte"
related_targets: ["prototype/src/app.css"]
---

# willem — Task 1 file workspace

Mode: Operate. Scope: demo login, file list, filters, pagination, cross-page selection, persistence and light/dark theme. Task 1 only; no matching, tagging or undo implementation. All UI copy English.

## Direction contract

THESIS: A listening-room index: the files lead, with explicit selection and no ornamental dashboard.

OWN-WORLD: Cool light surfaces, a deep blue navigation bar, restrained blue selected rows, humanist system sans and compact aligned metadata. Dark mode uses navy surfaces and lighter blue selection; states retain distinct text labels and contrast.

STORY: Enter the demo, find incoming or processed files, narrow the list, select tracks across pages, and keep that selection through refresh. The persistent prototype notice makes the limits clear.

FIRST VIEWPORT: Slim full-width blue header with willem on the left and theme/account controls on the right; centered workspace below with Your audio files, location tabs, search and format/status filters; a selection toolbar directly above a white compact file table. Artist below track, album/format/status in aligned columns. Phone moves secondary metadata into the track area and wraps filters; no horizontal page scrolling. The signature interaction is the selection band: selection count and visible row tint stay consistent as pages and filters change, including off-screen selections.

FORM: Public music-library listening-room wayfinding, candidate 6; seed:4462aeae9696e66b. User selected listening-room on the decision page, code-first. Chosen sketch: .impeccable/questions/task1-listening-room.html. Subsequent explicit requests add name willem and light/dark mode. No decision raster was generated.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance

## Checks

1440px desktop; 768px tablet; 390px and 360px phones. Chrome DevTools MCP only through Luna/medium subagent. Review both themes, login/error, selection/pagination/filter, empty state, reset/logout and restored session. Demo dataset 48 synthetic files, no real backend.
