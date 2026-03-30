# Exchange Symbol Tracker — 项目文档

## 项目概述

监控 5 大 CEX 的现货和合约新上币，发现新币自动推送 Telegram 通知。

- **语言**: Go 1.21+
- **数据库**: MySQL（本地）
- **通知**: Telegram Bot
- **运行方式**: systemd daemon，每 5 分钟轮询一次

---

## 支持的交易所

| 交易所 | 现货 | 合约 | API 版本 | 状态过滤 |
|--------|------|------|---------|---------|
| Binance | ✅ | ✅ | v3 / fapi v1 | `TRADING` |
| OKX | ✅ | ✅ (SWAP) | v5 | `live` |
| Gate.io | ✅ | ✅ (USDT) | v4 | `tradable` / `in_delisting` |
| Bybit | ✅ | ✅ (linear) | v5 | `Trading` |
| Bitget | ✅ | ✅ (USDT-FUTURES) | **v2** | `online` / `normal` |

---

## 架构

```
main.go
  ├── reader/       → 并发拉取各交易所 API
  ├── processor/    → 与 DB 对比，找出新币
  ├── writer/       → 写 DB (upsert) + 发 Telegram
  ├── exchanges/    → 各交易所实现（每个一个文件）
  ├── database/     → GORM + MySQL
  ├── models/       → Symbol struct
  └── config/       → 读 .env
```

**工作流程**：
1. 启动立即跑一次，之后每 5 分钟循环
2. 并发请求 5 交易所 × 2 接口 = 10 个 HTTP 请求（15s 超时）
3. 全量 API 结果 vs 数据库 combination 字段做 diff
4. 新币写库（`ON CONFLICT DO NOTHING`）+ 推 Telegram

---

## 数据模型

```go
type Symbol struct {
    ID          uint      // 主键
    Exchange    string    // binance / okx / gate / bybit / bitget
    Type        string    // spot / futures
    Symbol      string    // 交易对名称，如 BTCUSDT
    Combination string    // UNIQUE: exchange-type-symbol
    CreatedAt   time.Time // 我们发现它的时间（非交易所上线时间）
}
```

---

## 环境配置（.env）

```
TELEGRAM_BOT_TOKEN=<BotFather 提供>
TELEGRAM_CHAT_ID=<群组或私聊 ID，群组为负数>
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=tracker
MYSQL_PASSWORD=tracker_pass_2026
MYSQL_DATABASE=exchange_symbols
LOG_LEVEL=info
```

`.env` 已在 `.gitignore` 中排除，**不会被推送到 Git**。

---

## 部署

```bash
# 依赖
sudo snap install go --classic
sudo apt install mysql-server -y

# 数据库初始化
sudo mysql -e "CREATE DATABASE exchange_symbols CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
sudo mysql -e "CREATE USER 'tracker'@'localhost' IDENTIFIED BY 'tracker_pass_2026';"
sudo mysql -e "GRANT SELECT,INSERT,UPDATE,DELETE,CREATE,INDEX,ALTER ON exchange_symbols.* TO 'tracker'@'localhost';"

# 构建
go mod tidy
go build -o exchange_tracker .

# 安装 systemd 服务
sudo cp exchange_tracker.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now exchange_tracker
```

---

## 常用运维命令

```bash
# 查看实时日志
sudo journalctl -fu exchange_tracker

# 查看服务状态
sudo systemctl status exchange_tracker

# 重启
sudo systemctl restart exchange_tracker

# 统计数据库
./exchange_tracker -stats

# 手动跑一次（不启动 daemon）
./exchange_tracker

# 只跑某个交易所
./exchange_tracker -exchange binance

# API vs DB 校验
./exchange_tracker -verify
```

---

## 命令行参数

| 参数 | 说明 |
|------|------|
| `-daemon` | 守护进程模式，每 5 分钟轮询 |
| `-exchange <name>` | 只处理指定交易所（大小写均可） |
| `-stats` | 输出数据库统计 |
| `-verify` | 比对 API vs DB 差异 |
| `-help` | 帮助信息 |

---

## 已修复的问题（相对原始 clone）

| 问题 | 修复方式 |
|------|---------|
| Bitget API v1 已过时 | 升级到 v2 端点 |
| 无 HTTP 超时 | 所有交易所 client 设 15s timeout |
| 未过滤下架状态的币对 | 各交易所按 status 字段过滤 |
| OKX code 字段未校验 | 加 `code == "0"` 判断 |
| 重复写入会整批报错 | 改为 `ON CONFLICT DO NOTHING` |
| Telegram 消息超 4096 字符 | 按 3800 字符自动拆分发送 |
| Daemon 5 秒间隔太短 | 改为 5 分钟，启动时立即跑一次 |
| exchange 名字大小写报错 | `strings.ToLower` 处理 |
| 编译产物/service 文件被 git 跟踪 | 加入 `.gitignore` |

---

## 下一步计划

### 短期
- [ ] **Delist 提醒**：DB 有但 API 没有的币，推送 `⚠️ DELIST` 通知
- [ ] **Perp DEX 支持**
  - Hyperliquid（优先，API 最简单）
  - dYdX v4
  - Drift (Solana)

### 中期
- [ ] 新币发现后自动查 DEX 链上数据（TVL、持有者数、24h 成交量）
- [ ] 评分系统：过滤低质量新币
- [ ] 多 Telegram 频道分流（现货/合约/Perp DEX 分开推）

### 架构扩展原则
- 新增交易所只需在 `exchanges/` 新建一个文件，实现 `ExchangeInterface`
- `Type` 字段可扩展为 `perp-dex` / `dex-spot` 等，数据库无需改结构
