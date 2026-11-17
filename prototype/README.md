# willem — music library prototype

A working UI prototype with synthetic data. No real audio files or provider APIs are accessed. The login is demonstrative, not secure authentication.

## Run

Requires Node.js 22.23.1 or a compatible version supported by the installed Vite release.

```sh
cd prototype
npm ci
npm run dev
```

Open http://127.0.0.1:1846 and sign in with password **demo**.

```sh
npm test
npm run build
npm run preview
```

## Included

48 deterministic sample tracks, recursive incoming paths, flat processed paths, search and combined filters, 12-item pages, explicit cross-page selection, all-results selection, session/filter/selection restoration, reset/logout, and persistent light/dark mode. On first use, the theme follows the operating system.

Selections stay selected when filters change. “Select all results” adds the current matching files to the selection. The toolbar reports selected files outside the current page.

The sample data includes complete albums and the incomplete release Neon Routes (8 of 10 tracks), plus compilation tracks, bootlegs and files with missing tags.

Browser storage is local to this origin and browser. Blocked or full storage displays a warning; corrupt saved state falls back to a fresh demo. Passwords are never stored.

Changes are not synchronized between open tabs; the last saved tab can replace the previous demo state.

## Not included yet

Matching, tag editing, cover updates, applying changes, moving audio, undo, real login, Go/SQLite, Docker Compose and scale benchmarks. These belong to later tasks. Do not expose this demonstrative login as protection for a public service.
