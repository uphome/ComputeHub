import { guide, generateOrCopy, selectClient } from './mcp.js';
import { icon, time } from './charts.js';
import { servers, manage } from './servers.js';
import { overview } from './overview.js';
import { details } from './details.js';
import { myTasks, tasks } from './tasks.js';
import { serviceControls } from './management.js';
import { alertPage, changeAlerts, syncAlerts } from './alerts.js';

const $ = (id) => document.getElementById(id);
const pages = {
  overview: ['grid', '集群总览'],
  servers: ['server', '服务器'],
  tasks: ['task', '我的任务'],
  alerts: ['bell', '订阅通知'],
  settings: ['settings', '设置'],
};
const link = (id) =>
  `<a href="#${id}" title="${pages[id][1]}">${icon(pages[id][0])}${pages[id][1]}${id === 'tasks' ? '<em id="mine"></em>' : id === 'alerts' ? '<em id="unread" hidden></em>' : ''}</a>`;
$('nav').innerHTML =
  '<label>资源监控</label>' +
  link('overview') +
  link('servers') +
  link('tasks') +
  link('alerts') +
  '<label>系统</label>' +
  link('settings');
let history = [],
  paused = false,
  connected = false,
  source,
  windowSize = 60;
let cadence = Number(localStorage.getItem('view-seconds')) || 1;
const content = $('content');
const folded = new Set();

// Keep focus, scroll offsets and in-progress pointer events between samples.
function patch(el, next) {
  if (el.isEqualNode(next)) return;
  if (el.nodeName !== next.nodeName) {
    el.replaceWith(next);
    return;
  }
  if (el.nodeType === Node.TEXT_NODE) {
    el.data = next.data;
    return;
  }
  for (const a of [...el.attributes]) if (!next.hasAttribute(a.name)) el.removeAttribute(a.name);
  for (const a of next.attributes)
    if (el.getAttribute(a.name) !== a.value) el.setAttribute(a.name, a.value);
  while (el.childNodes.length > next.childNodes.length) el.lastChild.remove();
  [...next.childNodes].forEach((child, i) => {
    if (el.childNodes[i]) patch(el.childNodes[i], child);
    else el.append(child);
  });
}
function settings(s) {
  return `<section class="panel info"><h2>显示设置</h2>
 <div class="between"><label for="interval">页面更新间隔</label><select id="interval">${[1, 2, 5].map((n) => `<option value="${n}" ${cadence === n ? 'selected' : ''}>${n} 秒</option>`).join('')}</select></div>
 <div class="between">数据源<span>${s.mock ? 'Mock · 不连接真实服务器' : '本机 SSH · 只读'}</span></div>
 <div class="between">采集频率<span>${s.mock ? '每秒 1 次' : 'NVML 3 秒 / nvidia-smi 12 秒'}</span></div>
 <div class="between">历史缓存<span>最近 5 分钟 · 仅内存</span></div>
 <div class="between">只读接口<a class="link" href="/api/cluster" target="_blank" rel="noopener">查看当前 JSON 快照 ${icon('arrow')}</a></div>
 <div class="between">开源许可<a class="link" href="/licenses.txt" target="_blank" rel="noopener">MIT · Go ${icon('arrow')}</a></div></section>${guide(s.mock)}`;
}
function status() {
  if (!content.isConnected) return;
  $('status').textContent = paused ? '显示已暂停' : connected ? '服务已连接' : '正在重连';
  document.querySelector('.connection i').classList.toggle('off', paused || !connected);
  $('pause').innerHTML = paused ? icon('play') + '继续' : icon('pause') + '暂停';
  $('warning').hidden = connected || paused;
  $('warning').textContent = '数据流中断，当前为上次快照，正在重连…';
}
function render() {
  const s = history.at(-1);
  if (!s || !content.isConnected) return;
  syncAlerts(s, render);
  const [route, id] = location.hash.slice(1).split('/');
  const page = route === 'node' ? 'servers' : Object.hasOwn(pages, route) ? route : 'overview';
  const label = route === 'node' ? id : pages[page][1];
  $('service').disabled = false;
  $('mode').classList.toggle('live', !s.mock);
  $('mode').textContent = s.mock ? '模拟数据' : 'SSH 只读';
  // Show real history only while a valid cluster sample is available.
  const onlineHistory = s.mock
    ? history
    : history.slice(history.findLastIndex((f) => f.summary.cards === 0) + 1);
  const prompt =
    !s.mock && s.nodes.length > s.summary.online
      ? `<div class="panel connectNote">${icon('server')} ${s.nodes.length - s.summary.online} 台服务器未就绪 <a class="link" href="#servers">管理 SSH 连接 ${icon('arrow')}</a></div>`
      : '';
  $('title').textContent = label;
  document.title = label + ' · ComputeHub';
  $('clock').textContent = '更新于 ' + time(s.at);
  const mine = myTasks(s);
  $('mine').textContent = mine.count;
  for (const a of $('nav').querySelectorAll('a')) a.classList.toggle('active', a.hash === '#' + page);
  const view = document.createElement('div');
  view.id = 'content';
  view.innerHTML =
    page === 'alerts' ? alertPage(s) : route === 'node'
      ? details(history, id)
      : page === 'servers'
        ? servers(s)
        : page === 'tasks'
          ? tasks(mine, folded)
          : page === 'settings'
            ? settings(s)
            : !s.mock && !s.summary.online
              ? servers(s)
              : prompt + overview(onlineHistory.length ? onlineHistory : [s], windowSize);
  patch(content, view);
}
let generation = 0;
let refreshTimer;
async function load() {
  if (!content.isConnected) return;
  const request = ++generation;
  try {
    const r = await fetch('/api/history?limit=300');
    if (!r.ok) throw Error();
    const frames = await r.json();
    if (request !== generation) return;
    const end = frames.at(-1)?.at ?? 0;
    history = [...frames, ...history.filter((f) => f.at > end && f.mock === frames.at(-1)?.mock)].slice(
      -300,
    );
    render();
  } catch {
    if (request !== generation) return;
    connected = false;
    status();
  }
}
function connect() {
  source?.close();
  source = new EventSource('/api/events');
  source.onopen = () => {
    connected = true;
    status();
    load();
  };
  source.onerror = () => {
    connected = false;
    status();
    // A restarted backend rotates its local cookie. Reload the page only after
    // verifying the server is back and the previous session has expired.
    if (source.readyState === EventSource.CLOSED && !paused) {
      fetch('/api/cluster')
        .then((r) => {
          if (r.status === 403) location.reload();
        })
        .catch(() => {});
    }
  };
  source.onmessage = (e) => {
    const s = JSON.parse(e.data);
    if (history.length && history.at(-1).mock !== s.mock) {
      location.reload();
      return;
    }
    if (s.at <= (history.at(-1)?.at ?? 0)) return;
    history.push(s);
    if (history.length > 300) history.shift();
    if ((s.at / 1000) % cadence === 0) render();
  };
}
$('pause').onclick = () => {
  paused = !paused;
  if (paused) {
    source.close();
    generation++;
  } else connect();
  status();
};
$('refresh').onclick = async () => {
  $('refresh').classList.add('spin');
  await load();
  setTimeout(() => $('refresh')?.classList.remove('spin'), 550);
};
content.addEventListener('click', (e) => {
  const alert = e.target.closest('[data-alert]');
  if (alert) return changeAlerts(alert, history.at(-1), render);
  const toggle = e.target.closest('[data-task-group]');
  if (toggle) {
    const id = toggle.dataset.taskGroup;
    if (id) {
      if (folded.has(id)) folded.delete(id);
      else folded.add(id);
    } else {
      const ids = myTasks(history.at(-1)).groups.map((g) => g.node.id);
      if (ids.every((key) => folded.has(key))) folded.clear();
      else ids.forEach((key) => folded.add(key));
    }
    render();
    return;
  }
  if (e.target.closest('[data-mcp]')) return generateOrCopy(render);
  const button = e.target.closest('[data-cmd]');
  if (button) {
    manage(button, history.at(-1), () => {
      if (paused) {
        paused = false;
        connect();
        status();
      }
      if (location.hash !== '#servers') location.hash = '#servers';
      clearTimeout(refreshTimer);
      refreshTimer = setTimeout(load, 1100);
    });
    return;
  }
  const b = e.target.closest('[data-window]');
  if (b) {
    windowSize = Number(b.dataset.window);
    render();
  }
});
content.addEventListener('change', (e) => {
  if (e.target.id === 'heat') return changeAlerts(e.target, history.at(-1), render);
  if (e.target.id === 'mcpClient') return selectClient(e.target.value, render);
  if (e.target.id === 'interval') {
    cadence = Number(e.target.value);
    localStorage.setItem('view-seconds', String(cadence));
    render();
  }
});
window.addEventListener('hashchange', () => {
  window.scrollTo(0, 0);
  render();
});
serviceControls($('service'), () => {
  clearTimeout(refreshTimer);
  paused = true;
  generation++;
  source?.close();
  history = [];
});
connect();
