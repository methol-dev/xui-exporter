# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

xui-exporter 是一个 Prometheus exporter，抓取 4 类来源的流量用量和到期数据：`xui`（x-ui/3x-ui 订阅页）、`flux`（flux-panel API）、`kiwivm`（搬瓦工 KiwiVM）、`vnstat_ssh`（受限 SSH 读 vnStat）。监听 `:9100`，默认每 60 秒刷新一次（`refresh_interval_seconds`）。

配置字段、远端 vnStat 的准备步骤和指标清单见 [README.md](README.md)。

## 构建与运行

```bash
go build -o xui-exporter ./cmd/xui-exporter

# 必须有 JSON 配置文件；不带 -config 时读 /etc/xui-exporter/config.json
cp config.example.json config.json
./xui-exporter -config ./config.json
```

镜像由 CI 构建并推到 `ghcr.io/methol-dev/xui-exporter`，不在本机构建。只出 amd64；先跑测试再构建。推 `main` 时如果只改了文档、看板、示例配置或 compose 文件，不会触发构建，需要时在 Actions 页面手动运行。现网跑在 CT131（端口 5161），见 homelab 仓库 `home/wh-lan.md`。

## 测试

```bash
# 提交前
gofmt -w . && go vet ./... && go test -race ./...

# 单个包 / 单个测试
go test -v ./internal/parse
go test -v ./internal/parse -run TestParseSubscription_Success
```

测试用进程内的 SSH 服务端，不连外网。

## 架构

数据按顺序流经以下内部包：

1. **config** - 读取并校验 JSON 配置，补默认值
2. **fetch** - 按来源取原始数据（HTTP、KiwiVM API、SSH）
3. **parse** - 各来源的数据统一转成 `ParsedSubscription`
4. **compute** - 计算派生指标（剩余字节、使用率、每日预算）
5. **store** - 使用 `sync.RWMutex` 的线程安全内存快照
6. **metrics** - 自定义 Prometheus `Collector`，从 store 读取数据

主循环（`cmd/xui-exporter/main.go`）并发抓取所有目标（最多 4 个并行），然后原子替换快照。

新增来源要改：`internal/config` 的校验、`internal/fetch`、`internal/parse`、`main.go` 里的 `switch target.Type`、`config.example.json`、README。

## 关键约定

- 使用 `golang.org/x/net/html` 解析 HTML（禁用正则）
- Prometheus 指标命名规范：`xui_subscription_<name>_<unit>`
- 错误包装：`fmt.Errorf("上下文: %w", err)`

## 容易踩的坑

- 3x-ui 新版订阅页的数据在 `window.__SUB_PAGE_DATA__`，旧版在 `template#subscription-data`，两种都要支持。
- 刷新失败时 `up=0` 并保留上次的有效值；配额为 0 算失败；`vnstat_ssh` 同一计费周期内用量变小会被拒绝。
- KiwiVM 的 API key 能重启、重装 VPS，只放本地 `config.json`，不要提交或打印。
- module 路径是 `github.com/methol/xui-exporter`，仓库在 `methol-dev`，import 不要跟着改。
- 看板 `grafana-dashboard.json` 的出口和自用分组由隐藏变量 `egress` 决定，加出口机器只改它的 `query`。看板不会自动发布，要手工同步到 CT131。
- `requirements.md` 是初版需求（还在写已移除的 `XUI_EXPORTER_TARGETS`），已过时，以 README 和代码为准。
