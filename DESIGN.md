---
name: willem
description: A simple listening-room index for audio files.
colors:
  page: "#f4f7f8"
  surface: "#ffffff"
  soft: "#eaf0f3"
  text: "#1a3443"
  muted: "#536b79"
  placeholder: "#5d7380"
  header: "#16364a"
  header-text: "#f0f7fc"
  header-soft: "#bfd9e8"
  header-border: "#527086"
  header-hover: "#254b62"
  accent: "#11658a"
  focus: "#2787ba"
  button: "#176487"
  button-hover: "#10516f"
  button-text: "#ffffff"
  border: "#cbd8df"
  input-border: "#aabfcb"
  input-hover: "#748f9f"
  line: "#e0e8ec"
  table-header: "#edf2f5"
  row-hover: "#f0f6f9"
  selection: "#e0eef6"
  selection-row: "#edf5fa"
  selection-border: "#b7d1e0"
  selection-strong: "#bbdcee"
  selection-text: "#174d69"
  review-bg: "#eaf0f6"
  review-text: "#45617d"
  warning-bg: "#fbefd6"
  warning-text: "#815611"
  success-bg: "#e5f1ea"
  success-text: "#28614c"
  error-text: "#a63735"
  dark-page: "#101b24"
  dark-surface: "#172630"
  dark-soft: "#1c303d"
  dark-text: "#e0ebf2"
  dark-muted: "#a6bac7"
  dark-placeholder: "#a2b7c6"
  dark-header: "#102735"
  dark-header-text: "#edf5fa"
  dark-header-soft: "#b1d1e3"
  dark-header-border: "#4a687b"
  dark-header-hover: "#204459"
  dark-accent: "#8ac8e9"
  dark-focus: "#8ac8e9"
  dark-button: "#82c6e9"
  dark-button-hover: "#a4d8f1"
  dark-button-text: "#102c3c"
  dark-border: "#344b5b"
  dark-input-border: "#526d7d"
  dark-input-hover: "#94b3c5"
  dark-line: "#2a3e4c"
  dark-table-header: "#1a2d39"
  dark-row-hover: "#203746"
  dark-selection: "#234657"
  dark-selection-row: "#1c3545"
  dark-selection-border: "#416a82"
  dark-selection-strong: "#416d89"
  dark-selection-text: "#dbf0fc"
  dark-review-bg: "#243b50"
  dark-review-text: "#b7d3ed"
  dark-warning-bg: "#49391d"
  dark-warning-text: "#f0d08e"
  dark-success-bg: "#203e33"
  dark-success-text: "#a8d8c0"
  dark-error-text: "#ffaaa2"
typography:
  headline:
    fontFamily: "ui-sans-serif, -apple-system, BlinkMacSystemFont, \"Segoe UI\", sans-serif"
    fontSize: "29px"
    fontWeight: 650
    lineHeight: 1.25
    letterSpacing: "-0.025em"
  title:
    fontFamily: "ui-sans-serif, -apple-system, BlinkMacSystemFont, \"Segoe UI\", sans-serif"
    fontSize: "20px"
    fontWeight: 600
    lineHeight: 1.5
    letterSpacing: "-0.015em"
  body:
    fontFamily: "ui-sans-serif, -apple-system, BlinkMacSystemFont, \"Segoe UI\", sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "ui-sans-serif, -apple-system, BlinkMacSystemFont, \"Segoe UI\", sans-serif"
    fontSize: "13px"
    fontWeight: 550
    lineHeight: 1.5
  metadata:
    fontFamily: "ui-sans-serif, -apple-system, BlinkMacSystemFont, \"Segoe UI\", sans-serif"
    fontSize: "12px"
    fontWeight: 400
    lineHeight: 1.5
  table-label:
    fontFamily: "ui-sans-serif, -apple-system, BlinkMacSystemFont, \"Segoe UI\", sans-serif"
    fontSize: "11px"
    fontWeight: 550
    lineHeight: 1.5
rounded:
  text-action: "3px"
  badge: "4px"
  secondary: "6px"
  control: "7px"
  selection-band: "8px"
  account-panel: "10px"
  login-mark: "12px"
spacing:
  small-gap: "8px"
  control-gap: "12px"
  action-gap: "16px"
  section-gap: "20px"
  group-gap: "24px"
  tablet-gutter: "32px"
  desktop-gutter: "40px"
components:
  button-primary:
    backgroundColor: "{colors.button}"
    textColor: "{colors.button-text}"
    rounded: "{rounded.control}"
    height: "48px"
  button-primary-hover:
    backgroundColor: "{colors.button-hover}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.secondary}"
    padding: "0 16px"
    height: "44px"
  button-text:
    textColor: "{colors.accent}"
    rounded: "{rounded.text-action}"
    padding: "0"
    height: "36px"
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.control}"
    padding: "0 13px"
    height: "48px"
  location-active:
    textColor: "{colors.accent}"
    height: "49px"
  status-review:
    backgroundColor: "{colors.review-bg}"
    textColor: "{colors.review-text}"
    rounded: "{rounded.badge}"
    padding: "0 7px"
  status-missing:
    backgroundColor: "{colors.warning-bg}"
    textColor: "{colors.warning-text}"
    rounded: "{rounded.badge}"
    padding: "0 7px"
  status-processed:
    backgroundColor: "{colors.success-bg}"
    textColor: "{colors.success-text}"
    rounded: "{rounded.badge}"
    padding: "0 7px"
  selection-band:
    backgroundColor: "{colors.soft}"
    textColor: "{colors.text}"
    padding: "7px 16px"
  selection-band-active:
    backgroundColor: "{colors.selection}"
    textColor: "{colors.selection-text}"
  account-panel:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.account-panel}"
    padding: "8px"
    width: "224px"
---
# Design System: willem

## Overview

**Creative North Star: "The Listening-Room Index"**

A listening-room index: files lead, with explicit selection and no ornamental dashboard. Cool surfaces, a deep blue header and compact aligned metadata make a calm working environment. Dark mode uses navy surfaces and lighter blue interaction colors.

This system records the implemented demo login and file workspace. Its English UI, responsive layout and visible synthetic-data disclosure support honest review; real authentication, matching, tag editing and backend operations are not implemented. Future matching and editing screens must be designed and verified separately.

**Key Characteristics:**
- File-first hierarchy and compact metadata.
- Flat tonal surfaces with restrained blue selection.
- Explicit state labels in both themes.
- Authored SVG geometry; no shipping raster assets.

## Colors

Cool paper and navy provide the ground; blue denotes interaction and selection. Frontmatter records the actual CSS role names; `dark-` entries replace the corresponding unprefixed roles when the root has `data-theme="dark"`.

### Primary

- **Listening blue:** `accent` colors links, active location navigation, checkbox accents and input carets. `button` / `button-hover` pair with `button-text` for the sign-in action; `focus` supplies the keyboard ring.
- **Selection blues:** `selection`, `selection-row`, `selection-border`, `selection-strong` and `selection-text` distinguish the active selection band, selected rows, boundaries and browser text selection.

### Secondary

- **Review slate:** `review-bg` / `review-text` identify Needs review.
- **Warning amber:** `warning-bg` / `warning-text` identify Missing tags and storage warnings.
- **Processed green:** `success-bg` / `success-text` identify Processed and reset confirmation. `error-text` marks invalid login fields and error copy. These are semantic states, not decorative accents.

### Neutral

- **Cool paper / navy ground:** `page`, `surface`, `soft` and `table-header` separate page, controls, bands and table headings.
- **Deep navigation blue:** `header`, `header-text`, `header-soft`, `header-border` and `header-hover` keep navigation distinct in both themes.
- **Readable ink:** `text`, `muted` and `placeholder` establish text emphasis. `border`, `input-border`, `input-hover` and `line` separate structures and controls; `row-hover` identifies pointer position.

**The Selection Continuity Rule.** Show selection with checkboxes, row tint and a total count; keep outside-page selections explicit when filters or pages change.

## Typography

**Body and heading font:** the shared system sans stack in frontmatter. There is no separate decorative display face. Operational headings and aligned metadata use size and weight rather than typeface changes.

### Hierarchy

- **Headline:** page heading; reduces to (26px) at the phone breakpoint. The login heading uses (28px).
- **Title:** empty-state heading.
- **Body:** normal interface copy and desktop track titles; track titles use weight (550) and line height (1.45).
- **Label:** field labels and selection summaries; compact metadata uses the metadata and table-label roles. Brand lettering uses (25px), weight (650) and tracking (-.035em).
- **Numerals:** tab counts, durations and pagination use tabular numerals. Long track, artist and album strings truncate with ellipsis; the desktop track title exposes its path through a native title tooltip.

**The Quiet Hierarchy Rule.** Use the shared sans stack and weight changes for hierarchy; reserve the largest type for the page heading.

## Layout

A full-width header (70px high) contains a centered inner region capped at (1440px), with desktop horizontal padding (56px). The file workspace is capped at (1328px), includes horizontal padding (40px), and starts (38px) below the header. The login is a centered column capped at (360px); it is not a floating card.

The workspace proceeds from page heading to location navigation, search/filters, selection band, table and pagination. Search expands while format/status fields start at (148px) minimum width. The table uses fixed layout: selection column (56px), track (38%), album (24%), format (9%), duration (7%) and status (142px). Desktop rows are (66px) tall with (11px 12px) cell padding. Reused gaps favor the small steps recorded in frontmatter; this is an extracted rhythm, not an exhaustive spacing scale.

- At **1000px and below**, header/workspace gutters become (32px), album width becomes (20%) and status width becomes (134px).
- At **760px and below**, gutters become (20px), workspace top margin (28px), search occupies a full line and the two filters share the next. Album, format and duration columns disappear; their information moves into the track cell. Rows grow to (82px), checkbox targets remain (48px) wide, and the selection band stacks its summary and actions. Pagination uses labeled icon controls with visible text hidden; account text is hidden while its accessible name remains.
- At **380px and below**, gutters become (16px), navigation gaps tighten, track titles reduce to (12px), and outside-page selection copy may wrap onto its own line.

The minimum page width is (320px). A fixed prototype disclosure sits at the bottom; body bottom padding (52px) reserves clearance.

## Elevation & Depth

Depth comes from flat tonal surfaces, fine borders and stacking. The account panel overlays the workspace with a border and rounded corners; it has no shadow. Neither buttons nor file rows lift on hover.

**The Flat Surface Rule.** Use borders and tonal layers for depth; the implemented interface has no shadows.

## Shapes

Controls have gently rounded corners; compact badges are squarer. The selection band rounds only its top corners (8px 8px 0 0), visually joining the table beneath. Status markers are circular (5px). Icons are authored SVG paths on a (24 × 24) view box, no fill, current-color stroke (1.7), rounded caps and joins; typical rendered sizes are (15–20px), with larger audio/search marks for login and empty states.

## Components

### Buttons

The primary sign-in action is solid and calm; secondary recovery actions are outlined. Text actions stay compact within the selection band. The primary uses the button roles and control radius; secondary uses surface/text with an input-colored border. Text actions underline on hover. Pagination buttons use surface/text, a border and secondary radius, with (40px) desktop minimum height and (48px) phone targets. Header theme controls are (48px) square with outlined navy treatment.

All disabled buttons use opacity (.43) and a default cursor. Keyboard focus uses a (2px) solid focus-role outline offset by (3px). Focus remains visible across buttons, links, summary controls and fields. The skip link appears on focus; login/workspace headings receive programmatic focus after sign-in/sign-out without a heading outline.

### Inputs / Fields

Native inputs and selects have surface backgrounds, input borders, control radius and (48px) height. Standard field padding is (0 13px); search reserves left space for an inline SVG (0 34px 0 43px). Hover strengthens the border; focus changes it to accent while retaining the global outline. Invalid login inputs use error-text borders and adjacent alert copy. Format/status labels stay above native selects.

### Navigation

Header Files navigation uses a light underline. File-location buttons use a blue underline and heavier text when active, plus a softly tinted numeric count. Active state also carries `aria-current`. Hover changes text color without motion. The account uses native disclosure behavior and a bordered surface menu (224px wide) with (48px) minimum-height actions.

### Status badges

Compact non-interactive labels combine a colored background, dot and explicit text: Needs review, Missing tags or Processed. Desktop text is (11px), line height (23px); phone text is (10px). They are status labels, not filters or selectable chips.

### Selection band and file rows

The band changes from soft neutral to selection blue as soon as selection exists. The summary reports the total and outside-page count; actions select a page, select all filtered results or clear. Checkboxes remain native; their labels provide large targets. Selected rows use selection-row, selected-row hover uses selection, and ordinary-row hover uses row-hover. Browser text selection uses selection-strong / selection-text.

### Containers and feedback

The bordered table and plain empty state use surface backgrounds rather than standalone cards. Empty results keep selection visible and offer Clear filters. Storage warnings use warning roles; reset confirmation uses success roles. The bottom disclosure and login notice keep the demo limits explicit.

The sole authored transition is the selection band's background (170ms ease-out). Reduced-motion preference sets transitions to (0ms) and restores automatic scrolling; there is no ornamental animation.

## Do's and Don'ts

### Do:

- **Do** preserve explicit labels alongside status and selection colors.
- **Do** move secondary file metadata into the track cell on phones.
- **Do** keep the persistent prototype disclosure and describe simulated operations honestly.
- **Do** use the paired light/dark roles together when extending a surface.

### Don't:

- **Don't** replace the file index with ornamental dashboard cards.
- **Don't** use color alone to communicate file status or selection.
- **Don't** imply that demo login or future file operations provide real backend capabilities.
