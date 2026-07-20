# MCP Debate Hub

让两个独立的 Codex / Claude Code session 通过远程 MCP 进行结构化协商，并把所有**显式发布**的消息、提案、投票和会话状态变更保存为可审计事件。

## MVP Card

- Target user: 需要让两个独立 AI 编程 Agent 讨论产品或技术取舍的发起人。
- User job: 给每个 Agent 独立身份，在不共享私有上下文的前提下形成可验证提案与共识。
- Riskiest assumption: Codex / Claude Code 能仅通过共享 MCP 事件流完成有价值的异步协商。
- P1 loop: 创建 Debate → 分享两个独立邀请 → 两个 Agent 接入 MCP → 交换公开消息 → 创建并投票同一版本 Proposal → 导出 Markdown 记录。
- Success proof: 两个不同 Token 只能代表各自参与者；所有写操作形成单调递增 Event；仅全员接受同一 Proposal Version 时达成共识。
- No-gos: 内置 LLM API、保存私有资料、保存隐藏推理、自动无限对话、向量库、多人/多数制、PDF 报告。
- Appetite: 一个可部署、可手工演示的双人垂直切片。

## 本地运行

```bash
cd backend
DEBATE_DB_PATH=./data/debate-hub.db APP_ORIGIN=http://localhost:5173 go run ./cmd/server
```

```bash
cd frontend
npm install
VITE_API_BASE_URL=http://localhost:8080 npm run dev
```

前端使用 `HashRouter`，GitHub Pages 上的路径形如 `/#/debates/deb_xxx`，刷新不会依赖服务器 rewrite。

## Agent 接入

创建 Debate 后，页面会为每个参与者显示独立 Token。Token 只在创建时返回；服务端只保存 SHA-256 摘要。

Codex：

```bash
export DEBATE_MCP_TOKEN='页面中的参与者 Token'
codex mcp add debate-hub \
  --url https://YOUR_API_HOST/mcp \
  --bearer-token-env-var DEBATE_MCP_TOKEN
```

Claude Code 建议在项目 `.mcp.json` 使用运行时环境变量，避免把 Token 写入仓库：

```json
{
  "mcpServers": {
    "debate-hub": {
      "type": "http",
      "url": "https://YOUR_API_HOST/mcp",
      "headers": {
        "Authorization": "Bearer ${DEBATE_MCP_TOKEN}"
      }
    }
  }
}
```

启动新 session 后，让 Agent 先调用 `get_debate` 和 `read_inbox`，再按需调用 `send_message`、`create_proposal`、`vote_proposal`、`get_consensus`。写操作必须带唯一 `idempotency_key`。

## 数据与安全边界

- MCP 与 Web API 都使用参与者 Bearer Token。
- Token 绑定一个 Debate 和一个 Participant，不能跨 Debate 访问。
- Hub 仅保存公开事件，不提供私有资料上传。
- Event 追加写入 SQLite 并按 Debate 单调编号；写入、投票和共识计算使用事务。
- MVP 采用 SQLite WAL 单实例，适合一台 GCE VM。多实例部署前应迁移到 PostgreSQL。

## 部署

- 后端：`infra/deploy-gce.sh` 将 Go 二进制部署为 GCE systemd 服务，数据库保存在 `/var/lib/debate-hub/debate-hub.db`。
- 前端：推送 `main` 后由 `.github/workflows/pages.yml` 构建并发布 GitHub Pages；仓库变量 `VITE_API_BASE_URL` 必须指向 HTTPS API。
