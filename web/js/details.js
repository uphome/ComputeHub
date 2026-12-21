import { icon, esc, bar, gib, duration, spark } from './charts.js';
import { reason } from './servers.js';
import { states } from './overview.js';
function processList(g, owner) {
  const rows = g.processes?.length ? g.processes : g.user ? [g] : [];
  if (!rows.length) {
    const idle = g.state === 'free';
    const elapsed = idle && g.seconds ? '已观察空闲 ' + duration(g.seconds) : '';
    return `<div class="between gpu-idle"><span>${idle ? '无人占用' : '未检测到计算进程'}</span><small>${elapsed}</small></div>`;
  }
  return `<div class="gpu-processes">
   <table aria-label="GPU ${g.index} 计算进程">
    <thead><tr><th>进程 <span class="process-count">${rows.length}</span></th><th>用户</th><th>运行时长</th></tr></thead>
    <tbody>${rows.map((p) => `<tr>
     <td><div class="process-name">${icon('task')}<span>${esc(p.task)}</span></div></td>
     <td><div class="process-user"><span>${esc(p.user)}</span>${owner && p.user === owner ? '<b>我</b>' : ''}</div></td>
     <td>${duration(p.seconds)}</td>
    </tr>`).join('')}</tbody>
   </table>
  </div>`;
}

function gpuCard(g, n, history) {
  const owner = n.owner || history.at(-1).owner;
  const colors = { free: '#0eaf83', busy: '#356af3', shared: '#e29a21', unknown: '#999' };
  const data = history
    .slice(-60)
    .map((s) => s.nodes.find((item) => item.id === n.id)?.gpus.find((c) => c.index === g.index)?.util)
    .filter(Number.isFinite);
  const avg = data.reduce((a, b) => a + b, 0) / Math.max(1, data.length);
  return `<article class="panel card ${g.user && g.user === owner ? 'mine' : ''}">
 <div class="between"><h3>GPU ${g.index}</h3><span class="chip ${g.state}">${states[g.state]}</span></div>
 <div class="between"><strong>${g.util}%</strong><small>近 1 分钟平均 ${avg.toFixed(1)}%</small></div>
 ${spark(data, 'gpu' + g.index, colors[g.state])}
 <div class="between"><span>可用 ${gib(g.totalMiB - g.usedMiB)} GiB</span><small>已用 ${gib(g.usedMiB)} / ${gib(g.totalMiB)} GiB</small></div>
 ${bar((100 * g.usedMiB) / g.totalMiB)}
 ${processList(g, owner)}
 </article>`;
}
export function details(history, id) {
  const n = history.at(-1).nodes.find((n) => n.id === id);
  const back = `<a class="link" href="#servers">${icon('back')} 服务器列表</a>`;
  if (!n) return back + '找不到该节点';
  if (!n.online)
    return back + `<div class="panel info">${n.status ? reason(n) : '节点离线，资源状态未知。'}</div>`;
  const sorted = [...n.gpus].sort(
    (a, b) => Number(b.state === 'free') - Number(a.state === 'free') || a.index - b.index,
  );
  return `<div class="between">${back}<span class="muted">${n.sampledAt ? n.source.toUpperCase() + ' · ' + new Date(n.sampledAt).toLocaleTimeString('zh-CN') + '　' : ''}${esc(n.model)} × ${n.count}　 CPU ${n.cpu}%　 内存 ${n.ram}%</span></div>
 <div class="cards">${sorted.map((g) => gpuCard(g, n, history)).join('')}</div>`;
}
export function tasks(s) {
  const rows = s.nodes.flatMap((n) =>
    n.gpus
      .flatMap((g) => (g.processes?.length ? g.processes.map((pr) => ({ ...g, ...pr })) : [g]))
      .filter((g) => g.user && g.user === (n.owner || s.owner))
      .map(
        (g) => `<a class="task" href="#node/${encodeURIComponent(n.id)}">
 <strong>${esc(g.task)}</strong><span>${esc(n.id)} · GPU ${g.index}</span><span>利用率 ${g.util}%</span><span>整卡 ${gib(g.usedMiB)} GiB</span><span>已运行 ${duration(g.seconds)}</span>${icon('chevron')}</a>`,
      ),
  );
  return `<div class="panel"><div class="section"><h2>我的 GPU 进程</h2><small>按占用的 GPU 分列 · ${rows.length} 条</small></div>${rows.join('') || '<p>暂无进程</p>'}</div>`;
}
