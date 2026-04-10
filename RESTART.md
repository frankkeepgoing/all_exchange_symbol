# 服务器重启指南 — exchange_tracker

> 适用于 AWS EC2 重启、SSH 断开、或进入新 Session 时快速恢复上下文

---

## 一、服务器信息

| 项目 | 值 |
|------|------|
| 机器 | AWS EC2 ap-northeast-1 |
| 用户 | `ubuntu` |
| 代码路径 | `/home/ubuntu/all_exchange_symbol` |
| 语言 | Go 1.26.1 |
| 数据库 | MySQL，库名 `exchange_symbols`，用户 `tracker` |
| 服务管理 | systemd `exchange_tracker` |
| GitHub | https://github.com/frankkeepgoing/all_exchange_symbol |
| **同机项目** | `/home/ubuntu/cex-dex-arb`（Rust 套利引擎，**不要动**） |

---

## 二、快速健康检查（30秒）

```bash
# 1. 检查服务状态
sudo systemctl status exchange_tracker

# 2. 看最近日志
sudo journalctl -u exchange_tracker -n 30 --no-pager

# 3. 检查数据库
sudo mysql exchange_symbols -e "SELECT COUNT(*) as total_symbols FROM symbols;"
sudo mysql exchange_symbols -e "SELECT exchange, type, COUNT(*) as cnt FROM symbols GROUP BY exchange, type ORDER BY exchange, type;"

# 4. 检查进程
ps aux | grep exchange_tracker
```

---

## 三、如果服务挂了

### 重启服务

```bash
sudo systemctl restart exchange_tracker
sudo systemctl status exchange_tracker
```

### 如果 systemd 报错

```bash
# 查看完整错误日志
sudo journalctl -u exchange_tracker -n 50 --no-pager

# 手动运行测试
cd /home/ubuntu/all_exchange_symbol
source .env
go run main.go
```

### 如果 MySQL 挂了

```bash
sudo systemctl restart mysql
sudo systemctl status mysql
```

---

## 四、如果需要重新编译部署

```bash
cd /home/ubuntu/all_exchange_symbol

# 拉最新代码
git pull origin main

# 编译
go build -o exchange_tracker .

# 重启服务
sudo systemctl restart exchange_tracker
sudo journalctl -u exchange_tracker -n 20 --no-pager
```

---

## 五、配置文件

### .env（不在 git 中）

```bash
# 查看当前配置（敏感信息）
cat /home/ubuntu/all_exchange_symbol/.env
```

需要的环境变量：
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`
- `TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID`

### systemd 服务配置

```bash
# 查看/编辑服务文件
sudo cat /etc/systemd/system/exchange_tracker.service

# 修改后需要 reload
sudo systemctl daemon-reload
sudo systemctl restart exchange_tracker
```

---

## 六、关键文件速览

| 文件 | 作用 |
|------|------|
| `main.go` | 入口，daemon 每 5 分钟调 `performSynchronization` |
| `exchanges/*.go` | 各交易所 API 拉取逻辑，新增交易所只加文件 |
| `processor/processor.go` | DB diff 逻辑，`ProcessSymbols` 是核心 |
| `writer/writer.go` | 写 DB（upsert）+ 推 Telegram |
| `.env` | 配置（不在 git 里） |
| `CLAUDE.md` | 完整项目文档 |
| `SESSION.md` | 上次 Session 状态快照 |

---

## 七、支持的交易所

| 交易所 | 现货 | 期货 |
|--------|------|------|
| Binance | ✅ | ✅ |
| OKX | ✅ | ✅ |
| Gate.io | ✅ | ✅ |
| Bitget | ✅ | ✅ |
| Bybit | ✅ | ✅ |

---

## 八、待做事项

1. **Delist 提醒** — API 里消失但 DB 里还有的 symbol → Telegram 通知
2. **Hyperliquid Perp DEX** — `exchanges/hyperliquid.go`
3. **dYdX v4 / Drift** — 后续

---

## 九、注意事项

- ⚠️ `/home/ubuntu/cex-dex-arb` 是另一个独立项目（Rust 套利引擎），不要改动
- ⚠️ `.env` 包含敏感信息，不要推到 git
- ⚠️ 私人文档（`WANG_YANPING_*.md`、`王家命理分析.md`、`浦东小升初*.md`）已在 `.gitignore` 中排除

---

*最后更新：2026-04-10*
