# Prototype Workflow Refinements Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep review inside the selected Inbox queue, approve metadata in Review move, and make navigation and interaction predictable.

**Architecture:** Reuse the existing list state, drafts, preview planner and checkpoints. Browser entries carry view context, with persistent demo data as the authority for drafts and operations. Extend the existing Argento UI tokens and components.

**Tech Stack:** Svelte, Vite, Node test runner, browser history.

**Spec:** [Prototype workflow refinements](../specs/2026-11-18-prototype-workflow-refinement-design.md)

## Global Constraints

- English interface, Argento Light and Dark, and persistent top-bar theme switch.
- Synthetic data and simulated operations. Preserve prior saved sessions, drafts, approvals and undo history.
- Use existing controls and data flow. Keep list virtualization and mobile editor layout.

## Review Focus

- Selection changes mid-review. A deselected current track still advances past its position, and new selections wait for reopening.
- Saved Artist filters are removed without resetting other saved state.
- Unapproved tracks with conflicting proposed paths show a conflict before approval.
- Browser Back and Forward restore view context without replaying or reverting data mutations.
- Mobile editor scrolling and keyboard dismissal of enlarged artwork remain available.

### Task 1 — Selection and saved filters

**Files:** `prototype/src/lib/library.js`, `prototype/src/lib/persistence.js`, `prototype/src/App.svelte`, `prototype/src/components/Library.svelte`, `prototype/tests/review-tools.test.js`, `prototype/tests/persistence.test.js`.

- [ ] Add tests for `nextReviewId(selectedIds, currentId, reviewById, queue)` with a deselected current ID, a newly selected ID absent from `queue` and a selected out-of-filter ID in `queue`. Test that load strips old Artist fields from both active and saved filters while preserving other fields.
- [ ] Run `cd prototype && node --test tests/review-tools.test.js tests/persistence.test.js` and identify the expected failures.
- [ ] Build the ordered selection snapshot when opening the editor. Keep it across **Save & next** calls. Limit next IDs to the current selection and continue from the frozen queue position. Make non-interactive track row clicks toggle selection. Remove **Select loaded** and dropdown **Artist**. Remove the obsolete filter when loading saved state.
- [ ] Rerun the targeted tests, verify row and title separation in the browser, and record the change.

### Task 2 — Approve inside Review move

**Files:** `prototype/src/lib/preview.js`, `prototype/src/App.svelte`, `prototype/src/components/Library.svelte`, `prototype/src/components/Editor.svelte`, `prototype/src/components/Preview.svelte`, `prototype/tests/inbox-workflow.test.js`.

- [ ] Test `buildPreview` with two unapproved tracks targeting the same name. Both report `NAME_CONFLICT` before approval. Test a mixed scope with a ready item, an approval-only item, and a blocked item.
- [ ] Run `cd prototype && node --test tests/inbox-workflow.test.js` and confirm the pre-approval conflict assertion fails.
- [ ] In `buildPreview`, count items without errors other than `APPROVAL_REQUIRED` when checking destination duplicates. Share those results with the preview UI. Route Inbox actions to Review move. Gate approval by current revision, blockers and the existing `approvalSummary` rules. Checkpoint approvals while leaving `Confirm move` as the separate operation.
- [ ] Rerun the targeted tests and verify mixed approval in the browser.

### Task 3 — History, scroll, cover and icons

**Files:** `prototype/src/App.svelte`, `prototype/src/components/Editor.svelte`, `prototype/src/components/Settings.svelte`, `prototype/src/components/Preview.svelte`, `prototype/src/components/Icon.svelte`, `prototype/src/app.css`, `DESIGN.md`.

- [ ] Verify before changes that preview navigation lacks browser history entries. After implementation, repeat `editor → preview → Back → Forward`, `History → retry preview → Back`, and `preview → reload → Back` and verify draft preservation.
- [ ] Add same-document browser history entries with page, view, editor and preview context for intentional transitions. Restore these on `popstate`, validate track references against current data, and use the preview's actual origin for its Back button. Verify the history restoration against current authentication.
- [ ] Contain desktop editor scroll and size artwork dialogs against both viewport axes. Add source and status icons with visible text. Keep the quick switch and the existing two palettes.
- [ ] Run `cd prototype && npm test && npm run build`. Verify interactions at desktop and phone widths, keyboard focus, theme persistence, and the cover controls.
