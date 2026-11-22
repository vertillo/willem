const key = 'willem.table-widths';

const common = { title: 144, artist: 82, album: 82, format: 88, duration: 96 };
export const minimumColumnWidths = {
  inbox: { ...common, status: 106, arrival: 112 },
  library: { ...common, year: 80, genre: 78, finalized: 166 },
};
export const maximumColumnWidth = 4096;

function validWidths(page, widths) {
  return Object.fromEntries(Object.entries(minimumColumnWidths[page] || {}).flatMap(([column, min]) => {
    const width = widths?.[column];
    return Number.isFinite(width) && width >= min && width <= maximumColumnWidth ? [[column, width]] : [];
  }));
}

function savedWidths(storage) {
  try { return JSON.parse(storage.getItem(key) || '{}') || {}; }
  catch { return {}; }
}

export function loadColumnWidths(page, storage) {
  try { return validWidths(page, savedWidths(storage ?? globalThis.localStorage)[page]); }
  catch { return {}; }
}

export function saveColumnWidths(page, widths, storage) {
  try {
    storage ??= globalThis.localStorage;
    const current = savedWidths(storage);
    storage.setItem(key, JSON.stringify({
      inbox: validWidths('inbox', current.inbox),
      library: validWidths('library', current.library),
      [page]: validWidths(page, widths),
    }));
  } catch {}
}
