# willem prototype

A music library prototype for finding and editing metadata, reviewing proposed changes, and undoing simulated operations. It uses synthetic tracks and provider responses in the browser.

## Run locally

```sh
cd prototype
npm ci
npm run dev
```

Open http://127.0.0.1:1846 and enter the demo password **demo**. The build preview uses the same port. Stop the development server before starting it.

Open [the interactive theme preview](http://127.0.0.1:1846/theme-preview.html) to compare Studio, Hi-Fi, Canopy, Label, and On Air. For On Air, choose a palette and use **Accent placement** to control where color appears. The app's sun/moon control switches light and dark mode. The preview keeps its own demo data for the browser tab. See the [design and UX review](../docs/theme-review.md) for the differences and findings.

```sh
npm test
npm run build
npm run preview
```

## Try the workflow

1. Use **Edit track** in **Inbox** to open a track. The checkbox in the header covers all matching rows, including those further down the list. **Find matches**, **Edit selected**, **Review move** and **Clear selection** stay visible above the table. **Selected only** shows selected tracks that match the current filters. Group actions still use the entire selection.
2. In **Matches**, choose **Use this match** or **Reapply match** to restore the proposal. Willem asks before replacing manual tag or cover edits. Open **Review move** to compare tags, covers, filenames and exclusions. Select **Approve this track** for individual approval or **Approve proposals** for eligible matches. The bulk approval skips candidates with version warnings. Approval saves the draft.
3. Confirm with **Move to Music library**. In the demo, the simulated operation opens in **History**. Click a cover thumbnail to open the popup. It shows loading feedback and closes with **Close**, Escape or a click outside.
4. Open **Music library** to edit finalized tracks. The editor shows the cover **In file** and the **Proposed** cover. Use **Use current cover** when the file has artwork, or choose **Upload image**, **Paste image** or **Remove cover**. To rename a track, enter a filename in the changes preview.
5. Use **Save & next** to keep a draft and advance in the current Inbox view. Click a column heading, including **Format**, to sort. Use the separate column handle to resize. **Columns** changes the data column order and remembers it separately for Inbox and Music library. Open an editor to review an album or source folder and compare possible duplicates. Search for **Sunday Morning** in a fresh demo for a pair across Inbox and Music library.
6. Use **History** to view results, resume operations paused by a refresh or undo the latest retained operation. **Settings → Demo scenarios** includes partial failure, name conflict, expired undo and simulated external changes. Expand **Results per track** to open a failed file and correct it. **Review failed files** previews only the failed files using their current drafts.

`/?scale=100000` is a read-only test of the continuous table with generated rows and a bounded cache. The regular demo has 48 editable fixture tracks. Editing eligibility in the demo is MP3, FLAC and M4A.

State stays in this browser and origin. The 5 GB quota models undo retention with virtual byte counts in quota scenarios. Browser storage has its own lower limits, and a checkpoint failure pauses application. Open tabs do not synchronize. **Reset demo** clears its drafts and history after confirmation. The password is demonstrative. The prototype changes no real audio files and contacts no metadata providers.
