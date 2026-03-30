# Session 状态快照 — exchange_tracker

> 最后更新：2026-03-30

## 当前状态

- ✅ 服务运行中：`sudo systemctl status exchange_tracker`
- ✅ 代码已推到：https://github.com/frankkeepgoing/all_exchange_symbol
- ✅ MySQL 在 localhost，库名 `exchange_symbols`，用户 `tracker`
- ✅ Telegram Bot 已配置并正常推送

## 服务器信息

- 机器：`ubuntu@ip-172-31-5-37`（AWS ap-northeast-1）
- 代码路径：`/home/ubuntu/all_exchange_symbol`
- 同机还有另一个项目 `/home/ubuntu/cex-dex-arb`，**不要动它**

## 本次 Session 做了什么

1. 分析了朋友的原始项目，找出 10 个坑
2. 修复了所有高/中优先级问题（Bitget v2 API、HTTP 超时、状态过滤、upsert、Telegram 截断、Daemon 间隔从 5s → 5min）
3. 安装了 Go 1.26.1、MySQL、创建了数据库和专用用户
4. 配置 systemd 服务，开机自启
5. 推到自己的 GitHub：frankkeepgoing/all_exchange_symbol

## 待做事项（优先级排序）

1. **Delist 提醒**（最简单，改动在 `processor` + `writer`）
   - 逻辑：API 里消失但 DB 里还有的 → 推送 `⚠️ DELIST: XXX 在 binance 下架`
   - 可选：在 DB 加 `delisted_at` 字段，或直接不做软删除只发通知

2. **Hyperliquid Perp DEX**（最值得做的 Perp DEX）
   - 接口：`https://api.hyperliquid.xyz/info`，POST `{"type":"meta"}`
   - 新建 `exchanges/hyperliquid.go`，实现 `ExchangeInterface`
   - `Type` = `"futures"`，`Exchange` = `"hyperliquid"`

3. **dYdX v4 / Drift** — 后续

## 关键文件速览

| 文件 | 作用 |
|------|------|
| `main.go` | 入口，daemon 每 5 分钟调 `performSynchronization` |
| `exchanges/*.go` | 各交易所 API 拉取逻辑，新增交易所只加文件 |
| `processor/processor.go` | DB diff 逻辑，`ProcessSymbols` 是核心 |
| `writer/writer.go` | 写 DB（upsert）+ 推 Telegram |
| `.env` | 配置（不在 git 里） |
| `CLAUDE.md` | 完整项目文档 |

## 快速验证健康状态

```bash
sudo journalctl -u exchange_tracker -n 20 --no-pager
sudo mysql exchange_symbols -e "SELECT COUNT(*) FROM symbols;"
```
