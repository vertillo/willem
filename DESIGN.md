---
name: willem
description: Music library and metadata editor in On Air Acid Mint.
colors:
  page: "#f2f2f5"
  surface: "#fcfcfe"
  soft: "#e4e4eb"
  text: "#19191e"
  muted: "#535360"
  line: "#cfcfd8"
  border: "#7d7d8c"
  rail: "#e9e9ee"
  accent: "#d2f648"
  accent-text: "#18171e"
  accent-hover: "#e2fc81"
  secondary: "#42dba3"
  selection: "color-mix(in srgb, #83bdad 23%, #fcfcfe)"
  section: "color-mix(in srgb, #42dba3 15%, #fcfcfe)"
  link: "#355600"
  billboard: "#202027"
  billboard-ink: "#fcfcff"
  success: "#245528"
  warning: "#783a00"
  error: "#98252a"
  dark-page: "#131317"
  dark-surface: "#1d1d23"
  dark-soft: "#2c2c36"
  dark-text: "#f4f3f8"
  dark-muted: "#c3c2ce"
  dark-line: "#464653"
  dark-border: "#838392"
  dark-rail: "#18181d"
  dark-selection: "color-mix(in srgb, #83bdad 17%, #1d1d23)"
  dark-section: "color-mix(in srgb, #42dba3 17%, #1d1d23)"
  dark-link: "#dcf998"
  dark-success: "#a6e8a4"
  dark-warning: "#ffce82"
  dark-error: "#ffaaa8"
typography:
  display:
    fontFamily: '"Avenir Next", "Segoe UI", system-ui, sans-serif'
    fontSize: "clamp(2rem, 4.5vw, 3.75rem)"
    fontWeight: 750
    lineHeight: 1.05
    letterSpacing: "-.04em"
  body:
    fontFamily: "system-ui, sans-serif"
    fontSize: "14px"
    lineHeight: 1.5
rounded:
  control: "12px"
  panel: "17px"
  pill: "100px"
spacing:
  workspace: "30px"
  desktop-split: "24px"
  mobile-gutter: "16px"
components:
  primary-button:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.accent-text}"
    rounded: "{rounded.pill}"
  editor-panel:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.panel}"
---

# Design System: willem

## Overview

Use Inbox for incoming tracks and Music library for finalized tracks. On desktop the list stays beside the editor. On phones the editor takes the workspace. Review changes has a wider surface for comparing old and new metadata, artwork and paths.

## Colors

On Air Acid Mint uses cool neutral surfaces and a lime accent for primary actions and active navigation in both light and dark. The prototype defaults to Sections and actions. Selected rows and changed fields use a muted mint tint. The editor track card uses a brighter mint tint, and collection headings keep a charcoal background with disc grooves. Green marks success, orange marks work that needs attention and red marks errors. Visible labels communicate each status.

## Typography

Use the display stack for headings and the wordmark. The main heading scales from 32 to 60 px with the viewport. The interface uses a 14 px system sans-serif base, with 12–13 px for compact controls and supporting track details. Track titles use 14 px at weight 650. Duration uses tabular numerals.

## Layout

Desktop uses a navigation rail and a 350 px editor column at the standard desktop width. The library has continuous scrolling and a fixed-height track viewport. Rows are 64 px on desktop and 80 px on phones. At 760 px and below, navigation moves above the content and the editor replaces the list until closed.

## Elevation & Depth

Panels use borders and surface tint. The track header sticks inside its scroll region. Vertical scrolling continues on the page at the ends of the track list. The desktop editor scrolls its fields independently of the page. On phones the editor scrolls with the workspace. Its action bar stays visible in both layouts.

## Shapes

Controls use a 12 px radius and workspace panels use 17 px. Primary actions, filter chips and editor tabs use a pill shape. Table artwork has subtly rounded corners. The distinction between titles and artists helps readers scan the table.

## Components

The cover opens the artwork at viewport scale. The editor heading shows the embedded cover, and the cover section compares it with the proposal. Edit track and Find match appear directly on desktop and in a row actions popover on phones. Column buttons sort the full result set. The selection checkbox sits in the first column header. Group actions sit above the table, followed by the selection count and the number of selected tracks outside the current filter. Data headers offer a separate control for resizing columns. Editor sections separate matches from manual tags. Review move shows tracks needing approval, ready tracks and blockers before confirmation. The source collection shows the operation result and links to History. History reports outcomes per file and exposes undo for the most recent retained operation.

Upload uses one file picker, a drop area, one upload button and a result per file. Successful uploads go straight to Inbox, which the user can open from the results.

## Do’s and Don’ts

Keep keyboard focus visible and surface the selection scope before applying changes. Distinguish simulated data and operations in the interface. Keep tagging work in the library, editor, preview and history without adding playback controls.
