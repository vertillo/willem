# Quick Track Editing Implementation Plan

> Use the Superpowers executing-plans and test-driven-development skills for the tasks below.

**Goal** Reduce the clicks needed to review tracks and keep editor actions in view.

**Architecture** Reuse library ordering, the metadata editor, match search, and the demo persistence loader. Normalize historical demo data when loading it.

**Tech stack** Svelte, CSS and Node tests.

**Spec** [Modifica rapida delle tracce](../specs/2026-11-18-quick-track-editing-design.md)

## Constraints

Keep Argento, English UI labels, the virtualized list and simulated operations. WAV stays.

## Tasks

- [ ] Extend the persistence tests with retired formats in current tracks, active and saved filters, and batch snapshots. Assert migration preserves drafts, IDs, revision and undo paths. Share the current formats between the demo generator, filter control and storage validation. Normalize retired formats when loading old payloads and browser entries. Run the Node tests.
- [ ] Wire single-row Edit tags and Find match in Library and App. Use the existing editor and search for the clicked ID, preserve selection, and block actions during active work. Add a native popover for narrow layouts and restore focus to the invoking control where possible. In the selection editor, add bounded Previous and Next in the same order as the track chooser.
- [ ] Separate the editor's scrolling fields from its footer and let the table pass vertical scroll to the page at its limits. Preserve list virtualization and measure the footer at page top, in short desktop windows, and on phones.
- [ ] Run the full tests and production build, then verify direct actions, popovers, selection and draft preservation, sticky footer, scroll and history in the browser.
