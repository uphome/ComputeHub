import { esc } from './charts.js';

let command = '';
let mode = 'codex';
let feedback = '';
let loading = false;

function config() {
  const args = ['--mcp'];
  if (location.port !== '8730') args.push('--port', location.port);
  if (mode === 'json') return JSON.stringify({ mcpServers: { gpu_cluster: { command, args } } }, null, 2);
  const quote = (s) => JSON.stringify(s).replaceAll(String.fromCharCode(127), '\\u007f');
  return `[mcp_servers.gpu_cluster]\ncommand = ${quote(command)}\nargs = ${JSON.stringify(args)}`;
}

export function guide(mock) {
  const head = '<section class="panel info mcp"><div class="mcpHead"><h2>AI 集成</h2><span>MCP · 只读</span></div>';
  if (mock) return head + '<p>演示模式不提供 MCP 数据。启动真实看板并连接服务器后，在这里生成配置。</p></section>';
  const codex = mode === 'codex';
  const help = codex
    ? '将下面的内容加入 <code>~/.codex/config.toml</code>。已有同名配置时，更新原条目。'
    : '将 <code>gpu_cluster</code> 合并到项目的 <code>.cursor/mcp.json</code> 或 <code>.mcp.json</code>（Claude Code）中的 <code>mcpServers</code>。';
  return head + `<p>让 AI 读取当前看板的 GPU 余量和近期趋势。查询共用本机缓存，无法修改 SSH 连接。</p>
    <div class="mcpActions">
      <label>客户端 <select aria-label="MCP 客户端" id="mcpClient">
        <option value="codex" ${codex ? 'selected' : ''}>Codex</option>
        <option value="json" ${codex ? '' : 'selected'}>Cursor / Claude Code</option>
      </select></label>
      <button class="btn primary" data-mcp ${loading ? 'disabled' : ''}>${loading ? '正在读取…' : command ? '复制配置' : '生成配置'}</button>
    </div>
    <small role="status">${feedback}</small>
    ${command ? `<p>${help}</p><pre tabindex="0">${esc(config())}</pre>
    <p>保持此看板服务运行。重新加载客户端后，试试「调用 <code>cluster_overview</code> 查找空闲 GPU」。</p>` : ''}
    <p class="muted">配置包含本机程序路径和端口，不含登录信息。请勿将个人路径提交到公共仓库。</p>
  </section>`;
}

export function selectClient(value, render) {
  mode = value;
  feedback = '';
  render();
}

export async function generateOrCopy(render) {
  if (loading) return;
  feedback = '';
  if (!command) {
    loading = true;
    render();
    try {
      const response = await fetch('/api/mcp-config', { redirect: 'error' });
      if (!response.ok) throw Error();
      command = (await response.json()).command;
    } catch {
      feedback = '未能读取程序路径，请刷新页面后重试。';
    } finally {
      loading = false;
    }
  } else {
    try {
      await navigator.clipboard.writeText(config());
      feedback = '已复制到剪贴板';
    } catch {
      feedback = '浏览器未允许复制，请选中下方配置手动复制。';
    }
  }
  render();
}
