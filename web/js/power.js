// Power is optional. Keep the exact reading in details and the tile tooltip.
export function gpuPower(g, compact = false) {
  const w = g?.watts;
  if (!Number.isFinite(w) || w <= 0) return '—';
  if (!compact) return w + ' W';
  return w < 1 ? w + 'W' : Math.round(w) + 'W';
}
