<script>
  let { name, size = 20 } = $props();
  const paths = {
    settings: 'M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8M9 3h6l1 3 3 1 2 5-2 5-3 1-1 3H9l-1-3-3-1-2-5 2-5 3-1 1-3',
    audio: 'M4 10v4m5-8v12m6-15v18m5-11v4',
    bell: 'M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9M10 21h4',
    search: 'M21 21l-4.4-4.4M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0',
    more: 'M5 12h1m5 0h1m5 0h1',
    sun: 'M12 3V1m0 22v-2M3 12H1m22 0h-2M5.6 5.6 4.2 4.2m15.6 15.6-1.4-1.4M5.6 18.4l-1.4 1.4M19.8 4.2l-1.4 1.4M16.5 12a4.5 4.5 0 1 1-9 0 4.5 4.5 0 0 1 9 0',
    moon: 'M20.9 13A9 9 0 0 1 11 3.1 9 9 0 1 0 20.9 13',
    user: 'M20 21v-2a6 6 0 0 0-6-6h-4a6 6 0 0 0-6 6v2M16 6a4 4 0 1 1-8 0 4 4 0 0 1 8 0',
    up: 'm7 14 5-5 5 5',
    down: 'm7 10 5 5 5-5',
    left: 'm14 6-6 6 6 6',
    right: 'm10 6 6 6-6 6',
    close: 'm6 6 12 12M6 18 18 6',
    check: 'm5 12 4 4L19 6',
    warning: 'M10.3 4.2 2.9 17.1A1.9 1.9 0 0 0 4.6 20h14.8a1.9 1.9 0 0 0 1.7-2.9L13.7 4.2a2 2 0 0 0-3.4 0ZM12 9v4m0 3v.1',
    edit: 'm13.5 6.5 4 4M4 20l4.8-1.1 11-11a2.8 2.8 0 0 0-4-4l-11 11L4 20Z',
    grip: 'M9 5h.01M15 5h.01M9 12h.01M15 12h.01M9 19h.01M15 19h.01',
    Bandcamp: 'M8 6h13l-5 12H3z',
    Spotify: 'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0ZM6 9c4-1.2 8.3-.8 12 1.1M7 12.3c3.2-.9 6.7-.6 9.8 1M8 15.4c2.6-.6 5-.3 7.5.8',
    Deezer: 'M3 8v3m3-5v9m3-8v11m3-8v11m3-14v11m3-12v9m3-7v3',
    Discogs: 'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0Zm-7 0a3 3 0 1 1-6 0 3 3 0 0 1 6 0ZM12 5a7 7 0 0 0-7 7m7 7a7 7 0 0 0 7-7',
    MusicBrainz: 'm12 2 9 5v10l-9 5-9-5V7l9-5Zm0 0v20M6 14v-4l3 2v-2m6 4v-4l2 1.2-2 1.2 2 1.2-2 1.2',
    upload: 'M12 16V3m-5 5 5-5 5 5M4 15v5h16v-5',
    inbox: 'M3 12l3-7h12l3 7v6a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1v-6Zm0 0h5l2 3h4l2-3h5',
    folder: 'M3 7h6l2-3h8a2 2 0 0 1 2 2v13a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V7Zm0 0V5a1 1 0 0 1 1-1h5',
    reset: 'M3 10a9 9 0 1 1 1.6 7M3 3v7h7',
    info: 'M12 11v6m0-10v.01M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0',
    arrow: 'M4 12h16m-6-6 6 6-6 6',
    logout: 'M9 4H4v16h5m5-13 5 5-5 5m-7-5h12'
  };
</script>

<svg data-icon={name} width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  <path d={paths[name] ?? paths.audio} />
</svg>
