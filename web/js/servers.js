import { esc, icon, time } from './charts.js';
import { matrix } from './overview.js';

const labels = {
  disconnected: '未连接',
  connecting: '正在连接…',
  online: '已连接',
  stale: '数据已过期，等待新样本',
  retry_wait: '等待自动重连',
  reconnecting: '正在重连…',
  auth_required: '需要认证，请检查账号、密码或密钥',
  host_key: '主机密钥未通过验证，请在终端核对',
  unreachable: 'SSH 连接失败，请检查网络、端口或 VPN',
  timeout: '采集超时',
  probe_failed: '采集失败，请检查 Linux、Python 3 和 NVIDIA 驱动',
  invalid_data: '采样不完整，已排除该节点',
  ssh_missing: '未找到本机 OpenSSH',
  invalid: '请检查名称、地址、用户名、端口和登录方式',
  config: '无法读取本机 SSH 配置',
  duplicate: '名称或服务器地址已存在',
  busy: '已有连接，请先断开',
  limit: '最多 128 台服务器',
  save_failed: '本机配置未能保存',
  missing: '服务器已被移除',
  denied: '尚未授权。请重试，并在本机核对编号后允许管理。',
  offline: '本机服务不可用，请刷新页面',
};
export const reason = (n) => labels[n.status] || '尚未获取状态';
const action = (cmd, title, id = '', cls = '') =>
  `<button class="btn ${cls}" data-cmd="${cmd}" data-id="${esc(id)}">${title}</button>`;
function connectionHistory(n, now) {
  const r = n.reconnect;
  const last = n.lastSample;
  let text = '';
  if (r) {
    const cause = r.reason === 'timeout' ? '采集超时' : '网络中断';
    let state = '已停止重连';
    if (r.recoveredAt) state = time(r.recoveredAt) + ' 已恢复';
    else if (r.nextAt) state = Math.max(0, Math.ceil((r.nextAt - now) / 1000)) + ' 秒后重试';
    else if (n.status === 'reconnecting') state = '连接中';
    text = `<small>${time(r.lostAt)} ${cause} · 重连 ${r.attempts} 次 · ${state}</small>`;
  }
  if (last) {
    const peak = Math.max(...last.gpuUtil);
    text += `<small>已过期 · ${time(last.sampledAt)} · CPU ${last.cpu}% · 内存 ${last.ram}% · 最高 GPU 利用率 ${peak}%</small>`;
  }
  return text;
}
function measurement(n) {
  if (!n.online || !n.probe) return '';
  const p = n.probe;
  return `<small title="单核平均 CPU 含已结束的子进程。峰值内存仅含探针。数据量不含 SSH 封装。">探针 · ${p.done ? '测量完成' : '测量中'} ${p.seconds} 秒 · CPU ${p.cpuPct}% · 峰值 ${(p.peakKiB / 1024).toFixed(1)} MiB<br>平均采集 ${p.meanMs} ms · ${p.bytesPerSec} B/s · ${p.samples} 次</small>`;
}
export function servers(s) {
  if (s.mock) return matrix(s.nodes, true);
  return `<section class="panel manage">
 <div class="section"><h2>SSH 连接 <small>${s.summary.online} / ${s.nodes.length} 在线</small></h2>
 <div class="row">${action('discover', '导入 SSH 配置')}${action('add', '＋ 添加服务器', '', 'primary')}</div></div>
 ${
   s.nodes
     .map((n) => {
       const retrying = ['retry_wait', 'reconnecting'].includes(n.status);
       const running = retrying || ['online', 'connecting', 'stale'].includes(n.status);
       return `<div class="hostRow">
 <span class="device ${n.online ? 'up' : ''}">${icon('server')}</span>
 <div class="identity"><strong>${esc(n.id)}</strong><small>${esc(n.owner)}@${esc(n.host)} · ${n.port}</small></div>
 <div class="state"><i class="dot ${n.online ? '' : 'off'}"></i>${n.online ? esc(n.model) : reason(n)}
 ${n.online ? `<small>${n.source === 'nvml' ? 'NVML · 3 秒' : 'nvidia-smi · 12 秒'} · 采样于 ${time(n.sampledAt)}</small>` : ''}${connectionHistory(n, s.at)}${measurement(n)}</div>
 <div class="row">${running ? action('disconnect', retrying ? '停止重连' : '断开', n.id) : action('connect', '连接', n.id, 'primary')}
 ${n.online ? `<a class="btn" href="#node/${encodeURIComponent(n.id)}">详情</a>` : action('remove', '移除', n.id)}</div></div>`;
     })
     .join('') || '<p class="empty">导入本机 SSH 配置，或手动添加 Linux 服务器。</p>'
 }
 </section><p class="muted">导入仅保存地址、端口和用户名。连接后复用一条 SSH 会话，关闭网页不会断开连接。</p>
 ${
   s.summary.online
     ? matrix(
         s.nodes.filter((n) => n.online),
         true,
       )
     : ''
 }`;
}

async function request(fields) {
  const r = await fetch('/manage/servers', {
    method: 'POST',
    headers: { 'X-ComputeHub': 'manage' },
    body: new URLSearchParams(fields),
    redirect: 'error',
  });
  if (r.status === 403) throw Error('denied');
  const json = await r.json();
  if (!r.ok || json.error) throw Error(json.error || 'offline');
  return json.options;
}
const dialog = document.createElement('dialog');
dialog.className = 'login';
document.body.append(dialog);
let busy = false;
dialog.addEventListener('cancel', (e) => {
  if (busy) e.preventDefault();
});
dialog.addEventListener('close', () => dialog.replaceChildren());
const field = (label, key, value = '', attrs = '') =>
  `<label>${label}<input name="${key}" value="${esc(value)}" required maxlength="128" ${attrs}></label>`;
export async function manage(button, s, done) {
  if (s.mock || dialog.open) return;
  const { cmd, id } = button.dataset;
  const n = s.nodes.find((n) => n.id === id);
  const titles = {
    add: '添加服务器',
    connect: '连接服务器',
    discover: '导入 SSH 配置',
    disconnect: '断开连接',
    remove: '移除服务器',
  };
  const submitText = {
    add: '保存',
    connect: '连接',
    discover: '导入所选',
    disconnect: '断开',
    remove: '移除',
  };
  const host = n ? `<p class="endpoint">${esc(id)} · ${esc(n.host)}:${n.port}</p>` : '';
  let body = '';
  if (cmd === 'connect') {
    body =
      host +
      field('SSH 用户名', 'user', n.owner) +
      `<label>认证方式<select name="method"><option value="password">账号密码</option><option value="key">本机 OpenSSH 密钥 / 代理</option></select></label>
  <label>密码<input name="password" type="password" autocomplete="off" required maxlength="4096"></label>
  <small>首次采样成功后断网会自动重连。密码仅保留在本机服务内存中，断开或退出服务后需重新输入。</small>`;
  } else if (cmd === 'add') {
    body =
      field('显示名称（英文、数字、点或短横线）', 'id') +
      field('主机名或 IP 地址', 'host') +
      field('SSH 端口', 'port', '22', 'type="number" min="1" max="65535"') +
      field('用户名', 'user') +
      '<small>保存后点击连接，选择密码或密钥。仅支持直连。</small>';
  } else if (cmd === 'discover') {
    body = '<small>正在读取本机 ~/.ssh/config …</small>';
  } else {
    body =
      host +
      (cmd === 'remove'
        ? '只移除本机记录并断开连接，不修改 SSH 配置和远程主机。'
        : '停止采集和自动重连，并释放本次会话的密码。');
  }
  dialog.innerHTML = `<form autocomplete="off" method="dialog">
  <h2>${titles[cmd]}</h2><div class="fields">${body}</div>
  <p class="err" role="alert"></p>
  <footer> <button class="btn" type="button">取消</button><button class="btn primary" type="submit">${submitText[cmd]}</button></footer></form>`;
  const form = dialog.querySelector('form'),
    submit = form.querySelector('[type=submit]'),
    cancel = form.querySelector('[type=button]');
  const error = (e) => {
    form.querySelector('.err').textContent = labels[e.message] || labels.offline;
  };
  cancel.onclick = () => dialog.close();
  dialog.showModal();
  // Approve the browser before requesting credentials or reading local aliases.
  const code = String(100000 + crypto.getRandomValues(new Uint32Array(1))[0] % 900000);
  const check = document.createElement('p');
  check.textContent = '若出现系统确认框，请核对编号 ' + code + ' 并在两分钟内允许管理。';
  form.querySelector('.fields').hidden = true;
  form.querySelector('.fields').before(check);
  submit.disabled = true;
  try {
    const response = await fetch('/manage/unlock', {
      method: 'POST', redirect: 'error', body: new URLSearchParams(),
      headers: { 'X-ComputeHub': 'manage', 'X-Confirmation': code },
    });
    if (!form.isConnected) return;
    if (!response.ok) throw Error('denied');
  } catch (e) {
    if (form.isConnected) { check.remove(); error(e); }
    return;
  }
  check.remove();
  form.querySelector('.fields').hidden = false;
  submit.disabled = false;
  if (cmd === 'discover') {
    submit.disabled = true;
    try {
      const options = await request({ action: 'discover' });
      if (!form.isConnected) return;
      const fields = form.querySelector('.fields');
      fields.innerHTML =
        '<small>识别到以下直连配置。导入时不会发起 SSH 登录。</small>' +
        options
          .map((p) => {
            const exists = s.nodes.some(
              (n) =>
                n.id.toLowerCase() === p.id.toLowerCase() || (n.host === p.host && n.port === p.port),
            );
            return `<label class="candidate"><input type="checkbox" name="selected" value="${esc(p.id)}" ${exists ? 'disabled' : ''}><span>${esc(p.id)} <small>${esc(p.user)}@${esc(p.host)}:${p.port}</small></span>${exists ? '<small>已导入</small>' : ''}</label>`;
          })
          .join('') +
        (options.length ? '' : '<p>没有找到直连配置。可手动添加服务器。</p>');
      fields.onchange = () => {
        submit.disabled = !fields.querySelector(':checked');
      };
    } catch (e) {
      error(e);
    }
  }
  if (cmd === 'connect') {
    const { method, password } = form.elements;
    method.onchange = () => {
      password.value = '';
      password.disabled = method.value === 'key';
      password.parentElement.hidden = password.disabled;
    };
    password.focus();
  }
  form.onsubmit = async (e) => {
    e.preventDefault();
    if (busy || submit.disabled) return;
    const fields = new FormData(form);
    fields.set('action', cmd === 'discover' ? 'import' : cmd);
    if (id) fields.set('id', id);
    if (cmd === 'connect') form.elements.password.value = '';
    busy = submit.disabled = cancel.disabled = true;
    try {
      await request(fields);
      dialog.close();
      done();
    } catch (e) {
      error(e);
    } finally {
      busy = submit.disabled = cancel.disabled = false;
    }
  };
}
