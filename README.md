# KubeSage

> **Evidence-Driven AI for Cloud Native**
> Ask your infrastructure. Get evidence, not guesses.

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Status](https://img.shields.io/badge/status-alpha-orange)](#现状)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

KubeSage 是一个面向 Kubernetes 的 AI 可观测性平台。它通过 Logs / Metrics / Events / Traces
自动完成 Root Cause Analysis（RCA），帮助开发者在几秒内定位线上问题。

**核心原则：每一句结论都必须有证据，禁止 AI 凭空猜测。**

## 现状

本仓库当前处于 **v0.1 骨架阶段**：目录结构、配置体系、HTTP 服务、核心接口已就位，
所有外部依赖（K8s / Prometheus / Loki / PG / Redis / LLM）以接口占位，
**可零配置直接启动**。真实功能将在 v0.1+ 逐步填充。

```
make run
```

启动后：

- 🌐 **浏览器打开 http://localhost:8080** → 对话式 RCA 界面（ChatGPT 风格 + 证据链侧栏）
- 💻 或用 curl 直接调 API：

```
curl localhost:8080/healthz   # {"status":"ok"}
curl localhost:8080/version
curl -X POST localhost:8080/api/v1/rca -d '{"question":"test"}'
```

> 配置 LLM key 后，UI/Curl 都能拿到真实根因分析；不配则返回占位文本（零配置可启动）。
> 配置方法见下方 [配置](#配置) 章节。

## 快速开始

需要 Go 1.22+。

```bash
cp .env.example .env           # 复制配置模板，填入 LLM key 等按需修改
make run                       # 等同 go run ./cmd/kubesage
# 浏览器打开 http://localhost:8080
```

常用命令：

```bash
make build      # 编译到 bin/kubesage
make test       # 跑测试（带 -race -cover）
make fmt vet    # 格式化 + 静态检查
make tidy       # go mod tidy
```

## 目录结构

```
cmd/kubesage/            服务入口（main.go）
internal/
├── api/                 HTTP 层（Gin server / router / handler）
├── rca/                 RCA 编排器：取证 → LLM 推理 → 生成报告
├── connector/           数据源连接器抽象 + 实现（k8s/prom/loki）
├── llm/                 OpenAI 兼容 LLM 客户端抽象
├── evidence/            证据链数据结构（项目核心）
├── web/                 内嵌 Web UI（//go:embed，单二进制）
├── agent/               Agent Runtime 接口（v0.2 主战场）
├── store/               持久化接口（PG/Redis，v0.3+）
└── config/              环境变量配置
pkg/version/             构建版本信息
docs/                    架构文档
```

## 核心数据结构：证据链

`evidence.Report` 是 KubeSage RCA 的统一产出。它强制：
**RootCause 必须由 Evidences 支撑**，否则视为非法结论。

```jsonc
{
  "question":   "为什么 payment 服务一直 Crash？",
  "root_cause": "Java Heap OOM",
  "evidences":  [
    {"source": "kubernetes_event", "title": "OOMKilled",     "timestamp": "..."},
    {"source": "metric",           "title": "Memory 95%",    "timestamp": "..."},
    {"source": "log",              "title": "OutOfMemoryError", "timestamp": "..."}
  ],
  "advice":     ["调整 JVM Heap", "增加 Memory Limit", "检查缓存泄漏"],
  "confidence": 0.92
}
```

## HTTP API

| Method | Path           | 说明                                   |
|--------|----------------|----------------------------------------|
| GET    | `/healthz`     | 存活探针                               |
| GET    | `/version`     | 构建版本                               |
| POST   | `/api/v1/rca`  | 根因分析，返回带证据链的 Report        |
| POST   | `/api/v1/query`| 自然语言查询（v0.1，骨架返回 501）     |

## 配置

所有配置走环境变量（前缀 `KUBESAGE_`），见 `.env.example`。
关键项：

- `KUBESAGE_LLM_*`：OpenAI 兼容 LLM 接入（base_url / api_key / model）
- `KUBESAGE_K8S_ENABLED` / `KUBESAGE_PROM_ENABLED` / `KUBESAGE_LOKI_ENABLED`：各 Connector 开关
- `KUBESAGE_PG_DSN` / `KUBESAGE_REDIS_ADDR`：持久化（留空跳过）

## Roadmap

- **v0.1（当前骨架）** Kubernetes / Prometheus / Loki Connector + AI RCA
- **v0.2** Agent Runtime + Tool Calling
- **v0.3** Memory（Long-term / Episodic / Semantic）+ Incident History
- **v0.4** Workflow（Slack / Jira / 自动修复 YAML）
- **v1.0** 多集群、多租户、MCP Server、SDK、插件市场

详见 `docs/architecture.md`。

## 贡献

欢迎贡献！请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md)。参与本项目即代表同意遵守
[行为准则](CODE_OF_CONDUCT.md)。

## 许可证

KubeSage 基于 [Apache License 2.0](LICENSE) 开源。

```
Copyright 2026 Hugo (HugoXH)

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
```
