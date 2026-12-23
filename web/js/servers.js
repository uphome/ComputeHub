import { esc, icon, time } from './charts.js';
import { matrix } from './overview.js';
import { unlock } from './management.js';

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
  credential_missing: '密码已过期或不存在。请先忘记密码，再重新连接。',
  vault_failed: '无法操作 Windows 凭据，请检查凭据管理器后重试。',
  cleanup_failed: '保存失败，请在 Windows 凭据管理器中检查残留的 ComputeHub/SSH 条目。',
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
const hasPassword = (n) => n.login === 'local' || n.login === 'session';
function loginInfo(n) {
  const info = [];
  if (hasPassword(n)) info.push(n.login === 'local' ? '本机已记住密码' : 'Windows 登录期间记住');
  if (n.autoConnect) info.push('启动时自动连接');
  if (n.noRetry) info.push('断线不重连');
  return info.length ? `<small>${info.join(' · ')}</small>` : '';
}

export function servers(s) {
  if (s.mock) return matrix(s.nodes, true, true);
  return `<section class="panel manage">
 <div class="section"><h2>SSH 连接 <small>${s.summary.online} / ${s.nodes.length} 在线</small></h2>
 <div class="row">${s.nodes.some(hasPassword) ? action('forget_all', '清除全部密码') : ''}${action('discover', '导入 SSH 配置')}${action('add', '＋ 添加服务器', '', 'primary')}</div></div>
 ${
   s.nodes
     .map((n) => {
       const retrying = ['retry_wait', 'reconnecting'].includes(n.status);
       const running = retrying || ['online', 'connecting', 'stale'].includes(n.status);
       return `<div class="hostRow">
 <span class="device ${n.online ? 'up' : ''}">${icon('server')}</span>
 <div class="identity"><strong>${esc(n.id)}</strong><small>${esc(n.owner)}@${esc(n.host)} · ${n.port}</small>${loginInfo(n)}</div>
 <div class="state"><i class="dot ${n.online ? '' : 'off'}"></i>${n.online ? esc(n.model) : reason(n)}
 ${n.online ? `<small>${n.source === 'nvml' ? 'NVML · 3 秒' : 'nvidia-smi · 12 秒'} · 采样于 ${time(n.sampledAt)}</small>` : ''}${connectionHistory(n, s.at)}${measurement(n)}
 ${n.loginError ? `<small class="err">${labels[n.loginError] || labels.save_failed}</small>` : ''}</div>
 <div class="row">${running ? action('disconnect', retrying ? '停止重连' : '断开', n.id) : action('connect', '连接', n.id, 'primary')}
 ${hasPassword(n) ? action('forget', '忘记密码', n.id) : ''}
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
    forget: '忘记此服务器的密码？',
    forget_all: '清除全部已保存的密码？',
    disconnect: '断开连接',
    remove: '移除服务器',
  };
  const submitText = {
    add: '保存',
    connect: '连接',
    discover: '导入所选',
    forget: '忘记并断开',
    forget_all: '清除并断开',
    disconnect: '断开',
    remove: '移除',
  };
  const host = n ? `<p class="endpoint">${esc(id)} · ${esc(n.host)}:${n.port}</p>` : '';
  let body = '';
  if (cmd === 'connect') {
    const auth = hasPassword(n)
      ? `<input type="hidden" name="method" value="saved"><p>使用 ${esc(n.owner)} 的已保存密码。${n.login === 'session' ? '注销 Windows 后失效。' : ''}如需更换账号或密码，请先选择「忘记密码」。</p>`
      : field('SSH 用户名', 'user', n.owner) +
        `<label>认证方式<select name="method"><option value="password">账号密码</option><option value="key" ${n.login === 'key' ? 'selected' : ''}>本机 OpenSSH 密钥 / 代理</option></select></label>
        <label>密码<input name="password" type="password" autocomplete="off" required maxlength="4096"></label>
        ${n.canSave ? `<label>记住密码<select name="save">
          <option value="">仅本次连接（内存）</option>
          <option value="session">直到注销 Windows</option>
          <option value="local">在此电脑上（Windows 凭据管理器）</option>
        </select></label>` : ''}`;
    body = host + auth +
      `<div class="login-options">
        <label><input type="checkbox" name="auto" ${n.autoConnect ? 'checked' : ''}>启动 ComputeHub 时自动连接</label>
        <label><input type="checkbox" name="retry" ${n.noRetry ? '' : 'checked'}>断线后自动重连</label>
      </div><small class="login-note"></small>`;
  } else if (cmd === 'forget' || cmd === 'forget_all') {
    body = host + (cmd === 'forget'
      ? '删除此服务器的已保存密码，停止监控并取消启动自动连接。'
      : '删除当前服务器列表中由 ComputeHub 保存的所有密码，断开相关监控并取消其启动自动连接。密钥连接和仅内存连接不受影响。') +
      '服务器列表和远程任务不受影响。';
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
        ? '移除本机记录和对应的已保存密码，并断开连接。不修改 SSH 配置和远程主机。'
        : `停止本次采集和重连，释放内存中的密码。${hasPassword(n) ? '已保存的密码会保留。' : ''}${n.autoConnect ? '下次启动仍会自动连接。' : ''}`);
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
  const check = document.createElement('p');
  form.querySelector('.fields').hidden = true;
  form.querySelector('.fields').before(check);
  submit.disabled = true;
  try {
    await unlock(check);
    if (!form.isConnected) return;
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
    const { method, password, save, auto } = form.elements;
    const note = form.querySelector('.login-note');
    const update = () => {
      const entering = method.value === 'password';
      for (const input of [password, save]) {
        if (!input) continue;
        input.disabled = !entering;
        input.parentElement.hidden = !entering;
      }
      auto.disabled = entering && !save?.value;
      if (auto.disabled) auto.checked = false;
      note.textContent = auto.disabled
        ? '断开或退出后需重新输入密码。记住密码或使用密钥后可开启自动连接。'
        : method.value === 'key'
          ? '使用本机 OpenSSH 配置。自动连接需要可用的密钥或代理。'
          : '首次采样成功后保存设置。同一 Windows 账户下的其他程序也可能读取已保存的密码。';
    };
    if (password) method.onchange = () => {
      password.value = '';
      if (save) save.value = '';
      update();
    };
    if (save) save.onchange = update;
    update();
    if (password && !password.disabled) password.focus();
  }
  form.onsubmit = async (e) => {
    e.preventDefault();
    if (busy || submit.disabled) return;
    const fields = new FormData(form);
    fields.set('action', cmd === 'discover' ? 'import' : cmd);
    if (id) fields.set('id', id);
    if (cmd === 'connect') {
      if (form.elements.password) form.elements.password.value = '';
      if (!form.elements.retry.checked) fields.set('retry', 'off');
    }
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
