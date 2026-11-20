export function getWindow({ scrollTop, viewportHeight, rowHeight, count, overscan = 6 }) {
  const visible = Math.min(80, Math.ceil(viewportHeight / rowHeight) + overscan * 2);
  const start = Math.min(Math.max(0, count - visible), Math.max(0, Math.floor(scrollTop / rowHeight) - overscan));
  const end = Math.min(count, start + visible);
  return { start, end, paddingTop: start * rowHeight, paddingBottom: (count - end) * rowHeight };
}

export function planRowRange({ start, end }, total, offset = 0, length = 0) {
  const limit = 100;
  const margin = Math.min(20, Math.floor((limit - (end - start) - 1) / 2));
  const cacheEnd = offset + length;
  if (length && offset <= start && end <= cacheEnd &&
      (offset === 0 || start - offset >= margin) &&
      (cacheEnd >= total || cacheEnd - end >= margin)) return null;
  const next = Math.min(Math.max(0, start - margin * 2), Math.max(0, total - limit));
  return next === offset && length ? null : { offset: next, limit };
}
