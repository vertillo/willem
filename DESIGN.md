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

<!-- impeccable:design-map -->
Name: willem
Colors: primary: accent #d2f648; secondary: secondary #42dba3; neutral: page #f2f2f5; neutral: surface #fcfcfe; neutral: rail #e9e9ee; neutral: selection color-mix(in srgb, #83bdad 23%, #fcfcfe)
Fonts: Avenir Next (display); system-ui (body)
Type sizes: display clamp(2rem, 4.5vw, 3.75rem), body 14px
Spacing: workspace 30px, desktop-split 24px, mobile-gutter 16px
Radius: control 12px, panel 17px, pill 100px
Components (8): Primary action, Track search, Active navigation, Selected only, Scan folders, Column heading, Match source filter, Cover loading
Full: .impeccable/design-full.md (read a section when you need its detail)
