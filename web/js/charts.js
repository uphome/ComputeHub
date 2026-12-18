export const icon = (id) => `<svg class="icon" aria-hidden="true"><use href="/icons.svg#${id}"/></svg>`;
export const time = (ms) => new Date(ms).toLocaleTimeString('zh-CN', { hour12: false });
export const esc = (s) =>
  String(s)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;');
export const gib = (mib) => +(mib / 1024).toFixed(1);
export const duration = (s) =>
  s < 60
    ? s + ' 秒'
    : (s >= 3600 ? Math.floor(s / 3600) + ' 时 ' : '') + Math.floor((s % 3600) / 60) + ' 分';
export const bar = (v, color = 'var(--blue)') =>
  `<div class="bar"><b style="width:${v}%;background:${color}"></b></div>`;

function line(values, id, color, min, max, fill) {
  const points = values.map((v, i) => [
    (i * 600) / Math.max(1, values.length - 1),
    98 - (96 * (v - min)) / (max - min),
  ]);
  if (!points.length) return '';
  let path = 'M' + points[0];
  for (let i = 1; i < points.length; i++) {
    const [x, y] = points[i],
      [px, py] = points[i - 1],
      d = (x - px) / 3;
    path += ` C${px + d} ${py} ${x - d} ${y} ${x} ${y}`;
  }
  return `<defs><linearGradient id="${id}" x2="0" y2="1"><stop stop-color="${color}" stop-opacity="${fill}"/><stop offset="1" stop-color="${color}" stop-opacity=".01"/></linearGradient></defs>
 <path d="${path} V100 H0 Z" fill="url(#${id})"/>
 <path d="${path}" stroke="${color}" fill="none" stroke-width="2" vector-effect="non-scaling-stroke"/>`;
}
export function spark(values, id, color, scale = false) {
  const lower = scale ? Math.min(...values) - 1 : 0,
    upper = scale ? Math.max(...values) + 1 : 100;
  return `<svg class="spark" viewBox="0 0 600 100" preserveAspectRatio="none" aria-hidden="true">${line(values, id, color, lower, upper, 0.23)}</svg>`;
}
export function trends(history, windowSize) {
  const samples = history.slice(-windowSize);
  const times = Array.from({ length: 5 }, (_, i) =>
    time(samples[Math.round((i * (samples.length - 1)) / 4)].at),
  );
  const gpu = samples.map((f) => f.summary.util);
  const mem = samples.map((f) => (100 * f.summary.usedMiB) / (f.summary.totalMiB || 1));
  return `<section class="panel trend">
  <div class="section"><h2>集群趋势</h2><div class="seg">${[60, 300].map((n) => `<button data-window="${n}" aria-pressed="${n === windowSize}">${n / 60} 分钟</button>`).join('')}</div></div>
  <div class="series"><span>GPU 利用率 <b>${gpu.at(-1).toFixed(1)}%</b></span><span>显存占用 <b>${mem.at(-1).toFixed(1)}%</b></span></div>
  <div class="plot">${[100, 75, 50, 25, 0].map((v) => `<div style="top:${100 - v}%"><small>${v}%</small></div>`).join('')}
    <svg viewBox="0 0 600 100" preserveAspectRatio="none" role="img" aria-label="最近 ${windowSize / 60} 分钟的 GPU 利用率和显存占用">
      ${line(mem, 'memTrend', '#09ac8b', 0, 100, 0.13)}${line(gpu, 'utilTrend', '#356bfa', 0, 100, 0.2)}
    </svg>
  </div><div class="ticks">${times.map((v) => `<small>${v}</small>`).join('')}</div></section>`;
}
