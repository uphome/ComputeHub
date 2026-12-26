import { esc, icon, time } from './charts.js';
import { unlock } from './management.js';

export const states = { free: '空闲', shared: '可共享', busy: '忙碌', unknown: '未知' };
let inbox = { cards: [], revision: 0, limit: 85 };
let loading = false, pending = false, failed = false, timer;

function notice(text) {
  const box = document.getElementById('notice');
  clearTimeout(timer);
  box.hidden = false;
  box.textContent = text;
  timer = setTimeout(() => (box.hidden = true), 3800);
}

// Only fetch the inbox on a revision change. A slower GET must not undo a POST.
export async function syncAlerts(s, render) {
  const badge = document.getElementById('unread');
  badge.hidden = !inbox.unread;
  badge.textContent = inbox.unread || '';
  if (loading || (inbox.revision && inbox.revision >= s.alertsVersion)) return;
  loading = true;
  try {
    const r = await fetch('/api/alerts');
    if (!r.ok) throw Error();
    const v = await r.json();
    if (v.revision >= inbox.revision) inbox = v;
    failed = false;
  } catch {
    failed = true;
  }
  try { render(); } finally { loading = false; }
}

export function watchProps(node, gpu) {
  const active = inbox.cards.some((c) => c.node === node && c.gpu === gpu);
  const action = active ? '取消订阅' : '订阅';
  const attrs = `data-alert="${active ? 'unwatch' : 'watch'}" data-node="${esc(node)}" data-gpu="${gpu}"
    aria-pressed="${active}" aria-label="${action} ${esc(node)} GPU ${gpu}"`;
  return { active, action, attrs };
}

export function watchButton(node, gpu) {
  const { active, action, attrs } = watchProps(node, gpu);
  return `<button class="watch" ${attrs} title="${action}">${icon('bell')}${active ? '已订阅' : '订阅'}</button>`;
}

export function temperature(g) {
  return g?.temperatureC ? g.temperatureC + ' °C' : '—';
}
export function isHot(g) {
  return g?.temperatureC >= inbox.limit;
}

function subscription({ node, gpu }, nodes) {
  const n = nodes.find((x) => x.id === node);
  const g = n?.online && n.gpus.find((x) => x.index === gpu);
  const label = !n?.online ? '未连接' : states[g?.state] || '未知';
  return `<div class="subscription">
    <a href="#node/${encodeURIComponent(node)}"><b>${esc(node)}</b> · GPU ${gpu}</a>
    <span class="chip ${g?.state || 'unknown'}">${label}</span>
    <span class="${isHot(g) ? 'hot' : ''}">${temperature(g)}</span>
    <button class="link" ${watchProps(node, gpu).attrs}>取消订阅</button></div>`;
}

function eventRow(e, i) {
  const date = new Date(e.at).toLocaleDateString('zh-CN', { month: 'numeric', day: 'numeric' });
  return `<div class="event ${e.kind} ${i < inbox.unread ? 'new' : ''}">
    <time>${date}　${time(e.at)}</time>
    ${e.node ? `<a href="#node/${encodeURIComponent(e.node)}">${esc(e.text)}</a>` : esc(e.text)}
    </div>`;
}

export function alertPage(s) {
  if (!inbox.revision) return failed ? '通知读取失败，请刷新页面。' : '正在读取订阅…';
  const { cards, desktop, available, events, limit, warning, unread } = inbox;
  const scope = s.mock ? '模拟模式只生成看板记录。' :
    !available ? '当前系统仅保留看板记录。' :
    desktop ? '关掉网页仍会提醒，请保持本机服务运行。' : '已关闭桌面通知，看板仍会记录事件。';
  const options = Array.from({ length: 61 }, (_, i) => i + 50)
    .map((v) => `<option value="${v}" ${v === limit ? 'selected' : ''}>${v} °C</option>`).join('');
  const sorted = [...cards].sort((a,b) => a.node.localeCompare(b.node) || a.gpu-b.gpu);
  return `${failed || warning ? `<div class="alert-warning">${failed ? '通知暂时无法更新' : esc(warning)}</div>` : ''}
  <div class="inbox">
    <div class="feed">
      <section class="panel">
        <div class="section"><h2>已订阅 <small>${cards.length} 张 GPU</small></h2>
          <a class="link" href="#overview">去总览选卡 ${icon('arrow')}</a></div>
        ${sorted.map((c) => subscription(c, s.nodes)).join('') ||
          '<p>在集群总览点击 GPU 编号，或在显卡详情点击「订阅」。</p>'}
      </section>
      <section class="panel">
        <div class="section"><h2>通知记录 <small>${unread ? unread + ' 条未读' : '最近 50 条'}</small></h2>
        <div class="row">${unread ? '<button class="link" data-alert="read">全部已读</button>' : ''}
        ${events.length ? '<button class="link" data-alert="clear">清空记录</button>' : ''}</div></div>
        ${events.map(eventRow).join('') || '<p>还没有通知。</p>'}
      </section>
    </div>
    <section class="panel rules">
      <div class="between"><h2>Windows 桌面通知</h2>
        ${available ? `<button class="switch" role="switch" aria-label="Windows 桌面通知" aria-checked="${desktop}" data-alert="desktop" data-value="${desktop ? 0 : 1}"></button>` : ''}</div>
      <p>${scope}</p>
      ${available || s.mock ? `<button class="btn" data-alert="test">${icon('bell')}${s.mock ? '模拟一条通知' : '发送测试通知'}</button>` : ''}
      <h2>提醒条件</h2>
      <h3>GPU 空闲</h3><p>从占用转为空闲，持续至少 10 秒。</p>
      <div class="between"><h3><label for="heat">GPU 高温</label></h3>
        <select id="heat">${options}</select></div>
      <p>温度达到阈值持续 30 秒。仅对支持测温的显卡生效。</p>
      <h3>GPU 异常</h3><p>新增不可纠正的 ECC 错误，或服务器在线时连续 30 秒读不到这张卡。</p>
      <h3>服务器断连</h3><p>订阅卡所在服务器意外断连 15 秒，每台只提醒一次。</p>
    </section>
  </div>`;
}

const problems = {
  invalid: '无效的订阅设置', unavailable: '显卡已不可用，请刷新后重试',
  save_failed: '订阅保存失败，请检查本地目录权限', limit: '最多可订阅 512 张卡',
  wait: '请间隔 5 秒再测试', denied: '未获授权，设置未更改',
};

export async function changeAlerts(button, s, render) {
  if (pending) {
    if (button.id === 'heat') button.value = inbox.limit;
    return;
  }
  const { alert, node, gpu, value } = button.dataset;
  const action = alert || 'limit';
  const data = new URLSearchParams({ action });
  if (node) { data.set('node', node); data.set('gpu', gpu); }
  if (action === 'limit' || action === 'desktop') data.set('value', value || button.value);
  if (action === 'clear' && !confirm('清空本次运行的通知记录？已订阅的 GPU 会保留。')) return;
  pending = true;
  try {
    if (!s.mock) {
      clearTimeout(timer);
      const hint = document.getElementById('notice');
      hint.hidden = false;
      await unlock(hint);
    }
    const r = await fetch('/manage/alerts', {
      method: 'POST', redirect: 'error', headers: { 'X-ComputeHub': 'manage' }, body: data,
    });
    const result = await r.json();
    if (!r.ok) throw Error(result.error);
    if (result.view.revision >= inbox.revision) inbox = result.view;
    failed = false;
    const messages = {
      watch: `已订阅 ${node} · GPU ${gpu}`, unwatch: `已取消订阅 ${node} · GPU ${gpu}`,
      desktop: inbox.desktop ? '已开启桌面通知' : '已关闭桌面通知',
      limit: '高温阈值已设为 ' + inbox.limit + ' °C', clear: '已清空记录',
      test: s.mock ? '已生成模拟通知' : '测试通知已加入发送队列', read: '通知已全部标为已读',
    };
    notice(messages[action]);
  } catch (err) {
    notice(problems[err.message] || '操作失败，请刷新页面后重试');
  } finally {
    pending = false;
    render();
    const heat = document.getElementById('heat');
    if (heat) heat.value = inbox.limit;
  }
}
