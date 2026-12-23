import { icon } from './charts.js';

export async function unlock(hint) {
  const code = String(100000 + crypto.getRandomValues(new Uint32Array(1))[0] % 900000);
  hint.textContent = '若出现系统确认框，请核对编号 ' + code + ' 并在两分钟内允许管理。';
  const response = await fetch('/manage/unlock', {
    method: 'POST', redirect: 'error', body: new URLSearchParams(),
    headers: { 'X-ComputeHub': 'manage', 'X-Confirmation': code },
  });
  if (!response.ok) throw Error('denied');
}

const actions = { restart: '重启服务', stop: '关闭服务' };
const choice = (action, symbol, note) =>
  `<button class="service-choice" data-action="${action}">${icon(symbol)}
    <span><b>${actions[action]}</b><small>${note}</small></span>${icon('chevron')}</button>`;

export function serviceControls(trigger, disconnect) {
  const dialog = document.createElement('dialog');
  dialog.className = 'login service-dialog';
  dialog.setAttribute('aria-labelledby', 'service-title');
  document.body.append(dialog);
  let busy = false;
  const channel = 'BroadcastChannel' in window ? new BroadcastChannel('computehub-service') : null;
  if (channel) channel.onmessage = ({ data }) => {
    if (data?.action === 'restart' || data?.action === 'stop') finish(data);
  };

  function finish({ action, instance }) {
    disconnect();
    channel?.close();
    dialog.close();
    showResult(action, instance);
  }

  trigger.onclick = () => {
    dialog.innerHTML = `<h2 id="service-title">服务管理</h2>
      <p class="service-note">关闭标签页后，本机服务仍会继续运行。</p>
      ${choice('restart', 'refresh', '重新启动本机服务，自动刷新当前页面')}
      ${choice('stop', 'power', '退出本机服务，下次需手动启动')}
      <footer><button class="btn" data-close autofocus>取消</button></footer>`;
    dialog.showModal();
  };

  dialog.oncancel = (e) => { if (busy) e.preventDefault(); };
  dialog.onclick = async (event) => {
    const button = event.target.closest('button');
    if (busy || !button) return;
    if (button.hasAttribute('data-close')) return dialog.close();
    const { action, confirm } = button.dataset;
    if (action) {
      dialog.innerHTML = `<h2 id="service-title">确认${actions[action]}？</h2>
        <p class="service-note">正在核对当前连接…</p><p role="status"></p>
        <footer><button class="btn" data-close>取消</button>
        <button class="btn ${action === 'stop' ? 'stop' : 'primary'}" data-confirm="${action}" disabled>${actions[action]}</button></footer>`;
      dialog.querySelector('[data-close]').focus();
      const note = dialog.querySelector('.service-note');
      const submit = dialog.querySelector('[data-confirm]');
      try {
        const res = await fetch('/api/cluster', { redirect: 'error', signal: AbortSignal.timeout(5000) });
        if (!res.ok) throw Error();
        const s = await res.json();
        const count = s.nodes.filter((n) => ['online', 'connecting', 'stale', 'retry_wait', 'reconnecting'].includes(n.status)).length;
        note.textContent = s.mock
          ? '仅影响当前模拟看板，不会中断真实服务器的监控。'
          : `将结束 ${count} 个监控会话，清空临时密码和历史数据。服务器列表和已保存的密码会保留。下次启动将自动连接已勾选的服务器，其余需手动连接。远程任务不受影响。`;
        submit.disabled = false;
      } catch {
        note.textContent = '无法读取当前连接，请刷新页面后重试。';
      }
      return;
    }
    if (!confirm) return;
    const hint = dialog.querySelector('[role=status]');
    busy = true;
    for (const b of dialog.querySelectorAll('button')) b.disabled = true;
    try {
      await unlock(hint);
      hint.textContent = '正在提交…';
      const res = await fetch('/manage/service', {
        method: 'POST', redirect: 'error', headers: { 'X-ComputeHub': 'manage' },
        body: new URLSearchParams({ action: confirm }),
      });
      if (res.status !== 202) throw Error('failed');
      const message = { action: confirm, instance: res.headers.get('X-ComputeHub-Instance') };
      channel?.postMessage(message);
      finish(message);
    } catch (e) {
      hint.textContent = e.message === 'denied' ? '未获得本机授权，操作已取消。' : '未确认操作结果，请检查本机服务。';
      for (const b of dialog.querySelectorAll('button')) b.disabled = false;
    } finally {
      busy = false;
    }
  };
}

// A successful HEAD alone might still be the old process finishing its response.
async function showResult(action, instance) {
  const restart = action === 'restart';
  document.body.innerHTML = `<section class="panel service-end" role="status">
    ${icon(restart ? 'refresh' : 'power')}<h2></h2><p></p>
    <button class="btn" hidden>重新载入</button></section>`;
  const box = document.querySelector('.service-end');
  const title = box.querySelector('h2');
  const note = box.querySelector('p');
  const retry = box.querySelector('button');
  retry.onclick = () => location.reload();
  document.title = title.textContent = restart ? '正在重启 ComputeHub…' : '正在关闭 ComputeHub…';
  for (let i = 0; i < 24; i++) {
    await new Promise((resolve) => setTimeout(resolve, 450));
    try {
      const res = await fetch('/', { method: 'HEAD', cache: 'no-store', redirect: 'error', signal: AbortSignal.timeout(1000) });
      const id = res.headers.get('X-ComputeHub-Instance');
      if (res.ok && id && id !== instance) return location.reload();
    } catch {
      if (!restart) {
        document.title = title.textContent = 'ComputeHub 已关闭';
        note.textContent = '可以关闭此标签页。下次使用时，请从本机重新启动 ComputeHub。';
        return;
      }
    }
  }
  document.title = title.textContent = '暂时无法确认服务状态';
  note.textContent = '请检查 ComputeHub 是否正在运行，再重新载入页面。';
  retry.hidden = false;
}
