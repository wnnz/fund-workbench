# 场外基金分析系统

一个面向可信局域网的多用户公募基金研究工具。系统使用 Go、Vue 3 和 PostgreSQL，支持场外基金搜索、自选、同类筛选、净值与回撤、季度持仓、四基金比较，以及经过时间序列验证的实验性 20 日上涨概率。

## 数据边界

- 默认直接读取东方财富公开页面与接口，TuShare Token 可作为可选数据源。
- “支付宝可买”由每位用户自行确认，系统不登录、逆向或抓取支付宝账户。
- 季度持仓存在披露滞后，模型概率仅在 AUC 和 Brier 同时通过门槛时展示。
- 所有结果只用于研究，不构成投资建议、买卖信号或收益保证。

## 环境要求

- Windows PowerShell 7
- Go 1.26+
- Node.js 22+ 与 pnpm 10+
- PostgreSQL 18，默认监听 `127.0.0.1:5432`

## 首次安装

```powershell
cd D:\Dev\基金分析系统
.\scripts\setup.ps1
```

`setup.ps1` 会安全提示输入 PostgreSQL 管理员密码和应用数据库密码，创建 `fund_app`、`fund_analysis` 及本地 `.env`。密码不会写入仓库。

启动系统后进入 `/register` 注册账号。数据库中的第一个注册用户会自动成为管理员，后续注册用户默认为普通成员。首用户判定在数据库事务中串行执行，不会因并发注册产生多个初始管理员。`scripts\create-admin.ps1` 仅用于无法通过网页完成初始化时的恢复操作。

开发模式：

```powershell
.\scripts\dev.ps1
```

前端为 `http://127.0.0.1:5173`，API 为 `http://127.0.0.1:8080`。

生产式本地运行：

```powershell
.\scripts\start.ps1
```

同机访问 `http://127.0.0.1:8080`。局域网设备使用主机 IPv4 地址和端口 `8080`；如 Windows 防火墙阻止访问，以管理员身份运行 `scripts\open-firewall.ps1`。

## 初始数据

管理员登录后进入“数据状态”，依次执行：

1. 同步基金全集
2. 同步基金排行
3. 在基金详情页按需刷新深度分析

系统会在每周日 09:00 同步基金全集、工作日 22:30 同步排行、22:45 更新所有用户自选基金。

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

## 验证

```powershell
.\scripts\test.ps1
$env:LIVE_DATA_TEST='1'; go test .\backend\internal\provider -run TestEastmoneyLiveContracts -v
```

在线契约测试会实际访问公开基金数据源，默认测试集不会访问网络。
