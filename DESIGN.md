---
name: willem
description: Music library and metadata editor with the Argento palette.
colors:
  page: "#f5f7f9"
  surface: "#fff"
  soft: "#edf1f5"
  text: "#293745"
  muted: "#576572"
  line: "#d4dde3"
  border: "#a6b2bd"
  rail: "#465564"
  rail-text: "#edf3f8"
  accent: "#f5d239"
  accent-text: "#363019"
  accent-hover: "#e7c326"
  selection: "#e3eaf0"
  link: "#425768"
  focus: "#745b00"
  success: "#276248"
  warning: "#913f1e"
  error: "#a52f34"
  dark-page: "#1b2229"
  dark-surface: "#26313b"
  dark-soft: "#2d3b47"
  dark-text: "#f0f4f8"
  dark-muted: "#bbc8d2"
  dark-line: "#465564"
  dark-border: "#6c8192"
  dark-rail: "#354653"
  dark-rail-text: "#edf3f8"
  dark-selection: "#354653"
  dark-link: "#f5d239"
  dark-focus: "#f5d239"
  dark-success: "#9ad9b4"
  dark-warning: "#ffbc97"
  dark-error: "#ffb0b3"
rounded:
  control: "6px"
  panel: "10px"
spacing:
  workspace: "30px"
  desktop-split: "24px"
  mobile-gutter: "16px"
components:
  primary-button:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.accent-text}"
    rounded: "{rounded.control}"
  editor-panel:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.panel}"
---

# Design System: willem

## Overview

Music library is the starting point for finding, selecting and editing tracks. On desktop the list stays beside the editor. On phones the editor takes the workspace. Review changes has a wider surface for comparing old and new metadata, artwork and paths.

## Colors

Argento uses slate for navigation, cool neutral surfaces and yellow for the primary action and active navigation. Selected rows use a slate tint so they stay distinct from primary buttons. Green marks success, orange marks work that needs attention and red marks errors. Visible labels communicate each status. The dark theme keeps the yellow action and uses muted blue-gray surfaces.

## Typography

Use the system sans-serif stack. The library heading is 29 px on desktop and 26 px on phones. The interface uses a 14 px base, with 12–13 px for compact controls and supporting track details. Duration uses tabular numerals.

## Layout

Desktop uses a navigation rail and a 350 px editor column at the standard desktop width. The library has continuous scrolling and a fixed-height track viewport. Rows are 64 px on desktop and 80 px on phones. At 760 px and below, navigation moves above the content and the editor replaces the list until closed.

## Elevation & Depth

Panels use borders and surface tint. The track header sticks inside its scroll region. Vertical scrolling continues on the page at the ends of the track list. The desktop editor scrolls its fields independently of the page. On phones the editor scrolls with the workspace. Its action bar stays visible in both layouts.

## Shapes

Controls have 6 px radii. Workspace panels have 10 px radii. Filter chips use a pill shape. Square artwork and the distinction between titles and artists help readers scan the table.

## Components

The cover opens the artwork at viewport scale. Edit track and Find match appear directly on desktop and in a row actions popover on phones. Edit track starts on that row, with Previous and Next available when the track is part of a multiple selection. Find match searches one track. Edit selected opens the group, and the Edit all checkbox enables bulk editing. Clicking a row, its title or its checkbox toggles selection. The selection bar reports items outside the current filter. Editor sections separate matches from manual tags. Metadata source icons accompany their names. Review move shows tracks needing approval, ready tracks and blockers before confirmation. History reports outcomes per file and exposes undo for the most recent retained operation.

## Do’s and Don’ts

Keep keyboard focus visible and surface the selection scope before applying changes. Distinguish simulated data and operations in the interface. Keep tagging work in the library, editor, preview and history without adding playback controls.
