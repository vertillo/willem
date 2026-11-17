# willem prototype

A music library prototype for finding and editing metadata, reviewing proposed changes, and undoing simulated operations. It uses synthetic tracks and provider responses in the browser.

## Run locally

```sh
cd prototype
npm ci
npm run dev
```

Open http://127.0.0.1:1846 and enter the demo password **demo**. The build preview uses the same port. Stop the development server before starting it.

```sh
npm test
npm run build
npm run preview
```

## Try the workflow

1. Open a title in **Music library** to edit one track, or use the checkboxes and **Edit tags** or **Find matches** to work with a selection.
2. Try the Warehouse Edit of **City Lights**. Set a custom title, find matches, and choose another version. The manual title stays in place. The match list shows its simulated source, similarity and duration.
3. Compare the current and proposed cover, try uploading a PNG, JPEG or WebP, and choose **Preview changes**. Review tags, exclusions, the proposed filename, and the path before confirming.
4. Confirm to apply the simulated changes. **History** shows the results and lets you undo the latest retained operation. A refresh pauses work in progress. Resume it from History.
5. In **Settings → Demo scenarios**, try no match, unavailable source, list loading failure, partial application, name conflict, quota, expired undo or an external edit. **Review failed files** prepares a new preview for the failed items.

`/?scale=100000` is a read-only test of the continuous table with generated rows and a bounded cache. The regular demo has 48 editable fixture tracks. Editing eligibility in the demo is MP3, FLAC and M4A.

State stays in this browser and origin. The 5 GB quota models undo retention with virtual byte counts in quota scenarios. Browser storage has its own lower limits, and a checkpoint failure pauses application. Open tabs do not synchronize. **Reset demo** clears its drafts and history after confirmation. The password is demonstrative. The prototype changes no real audio files and contacts no metadata providers.
