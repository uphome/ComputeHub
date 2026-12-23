import { time } from './charts.js';

const reasons = {
  probing: '正在探测',
  permission: '传感器权限不足',
  no_device: '未发现 IPMI 设备',
  no_tool: '未找到 ipmitool',
  inactive: 'DCMI 读数不可用',
  ambiguous: '多个电表待核对',
  failed: '读取失败',
  stale: '读数已过期',
};
const watts = (v) => Number.isFinite(v) && v > 0 ? v + ' W' : '—';
const reason = (p) => reasons[p?.reason] || '无整机读数';
const key = (n, mock) => 'power-limit:' + (mock ? 'demo:' : 'live:') + n.id;
function limitFor(n, mock) {
  const v = Number(localStorage.getItem(key(n, mock)));
  return v > 0 && v < 65535 ? v : 0;
}
export function changeLimit(n, mock, input) {
  if (!input.reportValidity()) return;
  if (!input.value) localStorage.removeItem(key(n, mock));
  else localStorage.setItem(key(n, mock), input.value);
}

export function powerCell(n, mock) {
  if (!n.online) return '<span>—</span>';
  const p = n.power;
  const limit = limitFor(n, mock);
  const system = p?.source === 'dcmi';
  const high = system && limit && p.watts >= limit;
  return `<span class="power-cell ${high ? 'power-high' : ''}">
    ${system ? `<b>整机 ${watts(p.watts)}</b>` : `<small>${reason(p)}</small>`}
    <small>${high ? '达到设定值 · ' + watts(limit) : 'GPU ' + watts(n.gpuWatts)}</small>
  </span>`;
}

export function powerPanel(n, history) {
  const s = history.at(-1);
  const p = n.power;
  const system = p?.source === 'dcmi';
  const limit = limitFor(n, s.mock);
  const high = system && limit && p.watts >= limit;
  const readings = [];
  if (system) {
    for (let i = history.length - 1; i >= 0; i--) {
      const prev = history[i].nodes.find((v) => v.id === n.id);
      if (!prev?.online || prev.power?.source !== 'dcmi' || s.at - prev.power.measuredAt > 300000) break;
      readings.push(prev.power.watts);
    }
  }
  const meter = p?.source && !system
    ? `${p.source === 'acpi' ? 'ACPI' : 'hwmon'} 电表 ${watts(p.watts)} · 测量范围未确认`
    : 'GPU 合计仅包含显卡，不能用来判断整机功率。';
  return `<section class="panel power-panel ${high ? 'power-high' : ''}">
    <div><small>整机功率${system ? ' · DCMI' : ''}</small><b>${system ? watts(p.watts) : reason(p)}</b></div>
    <div><small>GPU 合计</small><b>${watts(n.gpuWatts)}</b></div>
    ${system ? `<div><small>近 5 分钟采样峰值</small><b>${watts(Math.max(...readings))}</b></div>
      <label>整机提醒值（W）<input type="number" min="1" max="65534" step="1" placeholder="未设置"
        data-power-limit value="${limit || ''}" title="仅当前浏览器显示，清空可取消"></label>` : ''}
    <small class="power-note">${system
      ? (high ? '已达到提醒值 · ' : '') + time(p.measuredAt) + ' 采样 · 提醒仅在当前浏览器显示，无法捕获所有瞬时尖峰。'
      : meter}</small>
  </section>`;
}
