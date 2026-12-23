import { bar, duration, esc, gib, icon } from './charts.js';

// One row per process on a GPU. The same card can have several matching processes.
export function myTasks(snapshot) {
  const groups = [];
  let count = 0, cards = 0, offline = 0;
  for (const node of snapshot.nodes) {
    if (!node.online) {
      offline++;
      continue;
    }
    const owner = node.owner || snapshot.owner;
    if (!owner) continue;
    const rows = [];
    let used = 0;
    for (const gpu of node.gpus) {
      const processes = gpu.processes?.length ? gpu.processes : [gpu];
      const mine = processes.filter((p) => p.user === owner);
      if (!mine.length) continue;
      used++;
      for (const process of mine) rows.push({ gpu, process });
    }
    if (!rows.length) continue;
    count += rows.length;
    cards += used;
    groups.push({ node, rows, used });
  }
  return { groups, count, cards, offline };
}

function row({ gpu, process }, url) {
  const known = gpu.state !== 'unknown';
  return `<a class="task task-grid" href="${url}">
    <span class="task-gpu">GPU ${gpu.index}</span>
    <strong>${esc(process.task)}</strong>
    <span class="task-load"><small>整卡利用率</small>${known ? bar(gpu.util) + '<b>' + gpu.util + '%</b>' : '—'}</span>
    <span class="task-memory"><small>整卡显存</small>${known ? gib(gpu.usedMiB) + ' <span>/ ' + gib(gpu.totalMiB) + ' GiB</span>' : '—'}</span>
    <span class="task-time">${icon('clock')}${duration(process.seconds)}</span>
    ${icon('chevron')}
  </a>`;
}

function group({ node, used, rows }, closed, index) {
  const url = '#node/' + encodeURIComponent(node.id);
  const body = 'task-rows-' + index;
  return `<section class="panel task-group">
    <h2><button class="task-toggle" data-task-group="${esc(node.id)}" aria-expanded="${!closed}" aria-controls="${body}">
      <span class="task-host-icon">${icon('server')}</span>
      <span class="task-host"><b>${esc(node.id)}</b><small>${esc(node.model)}</small></span>
      <span class="task-usage">${used} 张 GPU <span>·</span> ${rows.length} 条记录</span>
      ${icon('chevron')}
    </button></h2>
    <div id="${body}" ${closed ? 'hidden' : ''}>
      <div class="task-grid task-labels">
        <span>设备</span><span>进程</span><span>整卡利用率</span><span>整卡显存 · 已用 / 总量</span><span>运行时长</span>
      </div>
      ${closed ? '' : rows.slice().sort((a, b) => a.gpu.index - b.gpu.index).map((r) => row(r, url)).join('')}
    </div>
  </section>`;
}

export function tasks({ groups, cards, count, offline }, folded) {
  const unavailable = offline ? `<a class="link" href="#servers">${offline} 台服务器未就绪，查看状态 ${icon('arrow')}</a>` : '';
  if (!groups.length) {
    return `<div class="panel task-empty">${icon('task')}<h2>暂未发现我的 GPU 进程</h2>${unavailable}</div>`;
  }
  const allClosed = groups.every(({ node }) => folded.has(node.id));
  return `<div class="task-summary">
    <span>${icon('server')}<b>${groups.length}</b> 台服务器</span>
    <span>${icon('gpu')}<b>${cards}</b> 张 GPU</span>
    <span>${icon('task')}<b>${count}</b> 条进程记录</span>
    <button data-task-group="" class="link" aria-expanded="${!allClosed}">${allClosed ? '全部展开' : '全部收起'}${icon('chevron')}</button>
  </div>
  <div class="task-groups">${groups.map((g, i) => group(g, folded.has(g.node.id), i)).join('')}</div>
  ${unavailable}`;
}
