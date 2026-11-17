export function getWindow({ scrollTop, viewportHeight, rowHeight, count, overscan = 6 }) {
  const visible = Math.min(80, Math.ceil(viewportHeight / rowHeight) + overscan * 2);
  const start = Math.min(Math.max(0, count - visible), Math.max(0, Math.floor(scrollTop / rowHeight) - overscan));
  const end = Math.min(count, start + visible);
  return { start, end, paddingTop: start * rowHeight, paddingBottom: (count - end) * rowHeight };
}
