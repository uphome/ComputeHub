import { icon, esc, bar, gib, duration, spark, trends } from './charts.js';
import { powerCell } from './power.js';
export const states = { free: '空闲', shared: '可共享', busy: '忙碌', unknown: '未知' };
const legend = Object.entries({ ...states, unknown: '离线' })
  .map(([k, v]) => `<span class="legend ${k}">${v}</span>`)
  .join('');
const metric = (i, label, num, tail, style, extra) => `<div class="metric ${style}">
 <div class="row"><span>${icon(i)}</span>${label}</div><div class="measure"><strong>${num}</strong><small>${tail}</small></div>${extra}</div>`;
function metrics(history) {
  const { nodes, summary: s } = history.at(-1);
  const last = history.slice(-40).filter((_, i) => i % 2);
  return `<div class="metrics">
 ${metric(
   'server',
   '在线服务器',
   s.online,
   '/ ' + nodes.length,
   'blue',
   `<div class="miniNodes">${nodes
     .slice(0, 6)
     .map((n) => `<i class="${n.online ? '' : 'off'}"></i>`)
     .join('')}</div>`,
 )}
 ${metric('gpu', '空闲 GPU', s.free, '/ ' + s.cards, 'green', `<span class="chip shared">${s.shared} 可共享</span>`)}
 ${metric(
   'pulse',
   'GPU 平均利用率',
   s.util.toFixed(1),
   '%',
   'violet',
   spark(
     last.map((f) => f.summary.util),
     'utilMini',
     '#8359ee',
     true,
   ),
 )}
 ${metric(
   'memory',
   '显存占用',
   ((100 * s.usedMiB) / (s.totalMiB || 1)).toFixed(1),
   '%',
   'sky',
   spark(
     last.map((f) => f.summary.usedMiB / 1024),
     'memMini',
     '#168dde',
     true,
   ),
 )}
 </div>`;
}
function gauge(v) {
  return `<div class="gauge">${bar(v, v >= 80 ? '#eea039' : '#5789f9')}${v}%</div>`;
}
export function matrix(nodes, full = false, mock = false) {
  return `<section class="panel matrix">
 <div class="section"><h2>服务器概览</h2><div class="row key">${legend}</div>
 ${full ? '' : '<a href="#servers" class="link">全部服务器' + icon('arrow') + '</a>'}</div>
 <div class="scroll"><div class="table">
 <div class="serverRow labels"><span>服务器</span><span>GPU 型号</span><span>GPU 分布 <small>按编号</small></span><span>功率</span><span>CPU</span><span>内存</span><span></span></div>
 ${nodes
   .map(
     (n) => `<a class="serverRow ${n.online ? '' : 'offline'}" href="#node/${encodeURIComponent(n.id)}">
 <strong><i class="dot ${n.online ? '' : 'off'}"></i>${esc(n.id)}</strong>
 <span>${n.count ? esc(n.model) : '—'} <small>${n.count ? '× ' + n.count : ''}</small></span>
 <div class="tiles">${!n.online && !n.count ? '<small>未连接</small>' : ''}${Array.from(
   { length: n.count },
   (_, i) => {
     const g = n.gpus[i];
     const hint = g
       ? `GPU ${g.index} · ${states[g.state]} · ${g.util}% · 可用 ${gib(g.totalMiB - g.usedMiB)} GiB`
       : '离线';
     return `<span class="tile ${g?.state || 'unknown'}" title="${hint}">${g?.index ?? i}</span>`;
   },
 ).join('')}</div>
 ${powerCell(n, mock)}
 ${n.online ? gauge(n.cpu) + gauge(n.ram) : '<span>—</span><span>—</span>'}
 ${icon('chevron')}</a>`,
   )
   .join('')}
 </div></div></section>`;
}
function available(nodes) {
  const free = nodes
    .flatMap((n) => n.gpus.filter((g) => g.state === 'free').map((g) => ({ n, g })))
    .sort(
      (a, b) => b.g.totalMiB - b.g.usedMiB - (a.g.totalMiB - a.g.usedMiB) || b.g.seconds - a.g.seconds,
    );
  return `<section class="panel available"><div class="section"><h2>空闲 GPU</h2><small>按可用显存排序</small></div>
 ${
   free
     .slice(0, 4)
     .map(
       ({
         n,
         g,
       }) => `<a class="choice" href="#node/${encodeURIComponent(n.id)}"><span>${icon('gpu')}</span>
 <div><strong>${esc(n.id)} · GPU ${g.index}</strong><small>${esc(n.model)} · 空闲 ${duration(g.seconds)}</small></div>
 <b>${gib(g.totalMiB - g.usedMiB)} GiB</b>${icon('chevron')}</a>`,
     )
     .join('') || '<p>暂无空闲 GPU</p>'
 }</section>`;
}
export function overview(history, windowSize) {
  const { nodes } = history.at(-1);
  return (
    metrics(history) +
    matrix(nodes, false, history.at(-1).mock) +
    `<div class="power-summary">整机功率覆盖 ${history.at(-1).summary.metered} / ${nodes.length} 台 · ${history.at(-1).summary.systemWatts ? '整机合计 ' + history.at(-1).summary.systemWatts + ' W' : '数据不全，暂不汇总'} · GPU 功率单独显示</div>` +
    `<div class="bottom">${trends(history, windowSize)}${available(nodes)}</div>`
  );
}
