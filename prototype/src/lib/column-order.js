const key = 'willem.table-order';

export const defaultColumnOrder = {
  inbox: ['title', 'artist', 'album', 'format', 'duration', 'status', 'arrival'],
  library: ['title', 'artist', 'album', 'year', 'genre', 'format', 'duration', 'finalized'],
};

function validOrder(page, order) {
  const defaults = defaultColumnOrder[page];
  const saved = Array.isArray(order) ? order.filter(column => defaults.includes(column)) : [];
  return [...new Set([...saved, ...defaults])];
}

function read(storage) {
  try { return JSON.parse(storage.getItem(key) || '{}') || {}; }
  catch { return {}; }
}

export function loadColumnOrder(page, storage) {
  try { return validOrder(page, read(storage ?? globalThis.localStorage)[page]); }
  catch { return [...defaultColumnOrder[page]]; }
}

export function saveColumnOrder(page, order, storage) {
  try {
    storage ??= globalThis.localStorage;
    const current = read(storage);
    storage.setItem(key, JSON.stringify({
      inbox: validOrder('inbox', current.inbox),
      library: validOrder('library', current.library),
      [page]: validOrder(page, order),
    }));
  } catch {}
}

export function moveColumn(order, column, delta) {
  const index = order.indexOf(column);
  const target = index + delta;
  if (index === -1 || target < 0 || target >= order.length) return order;
  const next = [...order];
  [next[index], next[target]] = [next[target], next[index]];
  return next;
}

export function insertColumn(order, column, target, after) {
  const from = order.indexOf(column);
  const anchor = order.indexOf(target);
  if (from === -1 || anchor === -1 || from === anchor) return order;
  const to = anchor + Number(after) - Number(from < anchor);
  if (from === to) return order;
  const next = [...order];
  next.splice(from, 1);
  next.splice(to, 0, column);
  return next;
}
