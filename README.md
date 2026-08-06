# 场外基金分析系统

一个面向可信局域网的多用户公募基金研究工具。系统使用 Go、Vue 3 和 PostgreSQL，支持场外基金搜索、自选、同类筛选、净值与回撤、季度持仓、四基金比较，以及经过时间序列验证的实验性 20 日上涨概率。

## 数据边界

- 默认直接读取东方财富公开页面与接口，TuShare Token 可作为可选数据源。
- “支付宝可买”由每位用户自行确认，系统不登录、逆向或抓取支付宝账户。
- 季度持仓存在披露滞后，模型概率仅在 AUC 和 Brier 同时通过门槛时展示。
- 所有结果只用于研究，不构成投资建议、买卖信号或收益保证。

## 环境要求

- Windows PowerShell 7
- Docker Desktop
- 开发模式另需 Go 1.26+、Node.js 22+ 与 pnpm 10+

## 首次安装

```powershell
cd D:\Dev\基金分析系统
.\scripts\setup.ps1
```

`setup.ps1` 会生成本地 `.env`、公共 PostgreSQL 管理员配置，然后启动公共数据库和 FundWorkbench 应用。密码不会写入仓库。

启动系统后进入 `/register` 注册账号。数据库中的第一个注册用户会自动成为管理员，后续注册用户默认为普通成员。首用户判定在数据库事务中串行执行，不会因并发注册产生多个初始管理员。`scripts\create-admin.ps1` 仅用于无法通过网页完成初始化时的恢复操作。

开发模式：

```powershell
.\scripts\dev.ps1
```

前端为 `http://127.0.0.1:5173`，API 为 `http://127.0.0.1:50007`。

Docker 运行：

```powershell
.\scripts\start.ps1
```

`start.ps1` 会先启动独立的 `shared-postgres`，幂等创建应用账号和数据库，再构建并启动 FundWorkbench 应用。公共 PostgreSQL 使用 `pgvector` PostgreSQL 18，可同时承载普通数据库和向量数据库。所有容器均使用 `restart: unless-stopped`，Docker Desktop 启动后会自动恢复运行。同机访问 `http://127.0.0.1:50007`。

需要局域网访问时，将 `.env` 中的 `APP_BIND_ADDRESS` 改为 `0.0.0.0`，然后重新运行 `scripts\start.ps1`；如 Windows 防火墙阻止访问，以管理员身份运行 `scripts\open-firewall.ps1`。公共 PostgreSQL 数据保存在命名卷 `shared-postgres-data` 中，各应用仍使用独立数据库和账号。

## 初始数据

管理员登录后进入“数据状态”，依次执行：

1. 同步基金全集
2. 同步全市场数据
3. 在基金详情页按需刷新深度分析

系统会在每周日 09:00 同步基金全集、工作日 22:30 同步数据源可覆盖基金的净值与排行、22:45 更新所有已分析基金和全部用户自选基金。

本地浏览器验收可写入固定演示数据：

```powershell
go run .\backend\cmd\fundctl seed-demo
pnpm --dir frontend e2e
```

演示管理员为 `admin`，默认密码 `FundDemo!2026`。演示数据只用于本地测试，不应与真实分析混用。

## TuShare

在 `.env` 中配置：

```dotenv
DATA_PROVIDER=tushare
TUSHARE_TOKEN=your-token
```

TuShare 权限不足或单个接口失败时会回退到东方财富数据，并在任务状态中记录失败信息。

## AI 数据助手

管理员可以在“AI 管理”中维护 OpenAI Chat Completions、OpenAI Responses 或 Claude Messages 配置，并指定唯一默认 AI。业务页面右下角的数据助手可以解释所点指标、表格单元格和图表数据点；绑定模拟组合后，它只解释投资助手生成的确定性规则结果，不会自行修改目标仓位、金额、否决条件或“证据不足”结论，也不会创建真实订单。

AI API Key 使用 AES-256-GCM 加密。首次启用前，在 `.env` 中配置一个随机的 32 字节 Base64 密钥：

```powershell
$bytes = [byte[]]::new(32)
[Security.Cryptography.RandomNumberGenerator]::Fill($bytes)
$key = [Convert]::ToBase64String($bytes)
"AI_CONFIG_ENCRYPTION_KEY=$key"
```

将输出行写入 `.env` 后重启应用。该变量缺失或无效时，基金研究功能仍会正常启动，但 AI 配置写入、连接测试和聊天会明确显示不可用。必须妥善备份并保持此密钥不变；更换后，已保存的 API Key 无法解密，需要管理员重新填写。

“基础 URL”必须是无用户信息、查询串和片段的绝对 `http/https` 地址。系统会根据协议分别追加 `/v1/chat/completions`、`/v1/responses` 或 `/v1/messages`，并拒绝携带 API Key 跟随跨主机重定向。系统不会在供应商之间自动故障转移，也不会启用工具、联网搜索。连接测试会发起一次极小生成请求，可能产生少量供应商费用。

每段聊天会固定创建时的 AI、模型、模拟组合和风险档位；切换默认 AI 只影响新会话。完整历史会一直保留到用户主动删除，但发送给模型的历史只取最近 20 条并受上下文长度限制。

## 验证

```powershell
.\scripts\test.ps1
$env:LIVE_DATA_TEST='1'; go test .\backend\internal\provider -run TestEastmoneyLiveContracts -v
```

在线契约测试会实际访问公开基金数据源，默认测试集不会访问网络。
