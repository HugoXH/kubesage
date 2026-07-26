# KubeSage 架构设计（Go 版）

本文档说明 KubeSage 的整体架构、数据流、模块边界与演进路径。
原始产品愿景见 README；本文聚焦「Go 实现」落地。

## 1. 整体架构

```
                    ┌─────────────┐
                    │   Client    │  (curl / SDK / 前端，后续)
                    └──────┬──────┘
                           │ HTTP
                    ┌──────▼──────┐
                    │  api.Server │  Gin + 优雅启停 + slog
                    └──────┬──────┘
                           │
                    ┌──────▼──────┐
                    │   rca.      │  RCA 编排器
                    │ Orchestrator│  取证 → LLM → 生成 Report
                    └───┬───┬─────┘
            ┌──────────┘   └──────────┐
     ┌──────▼──────┐           ┌──────▼──────┐
     │ connector.  │           │    llm.     │  OpenAI 兼容
     │  Registry   │           │   Client    │  (noop 占位)
     └──┬───┬──┬───┘           └─────────────┘
        │   │  │
   ┌────┘   │  └────┐
┌──▼──┐ ┌───▼───┐ ┌──▼──┐
│ k8s │ │  prom │ │ loki│   各 Connector（v0.1 真实实现）
└──┬──┘ └───┬───┘ └──┬──┘
   │        │        │
 K8s API  PromQL   LogQL
```

骨架阶段实线部分全部为占位，虚线（真实数据源）尚未接入。

## 2. 核心契约：证据链

`internal/evidence.Report` 是整个系统的「输出协议」，对内对外都稳定。

约定：

1. **RootCause 非空时 Evidences 不得为空**——没有证据的结论即猜测，在 KubeSage 中非法。
2. `Evidence.Detail` 用 `any`，由 `Source` 决定结构（K8s Event 对象 / PromQL 结果 / Loki 行）。
3. 上层（agent / rca / api）只产出/消费 `Report`，不直接吐自由文本。

这让 v0.2 的 Agent Runtime、v0.3 的 Memory、v0.4 的 Workflow 都能围绕同一份契约演进，
不必反复改接口。

## 3. 模块边界

| 包                | 职责                                   | 演进方向                       |
|-------------------|----------------------------------------|--------------------------------|
| `evidence`        | 证据链数据结构                         | 随 v0.2 Tool Calling 扩展     |
| `connector`       | 数据源统一抽象 + 注册表                | v0.1 实现真实取证              |
| `llm`             | OpenAI 兼容客户端                      | v0.1 HTTP 实现 + v0.2 Tool     |
| `rca`             | 编排：取证 → LLM → 报告                | v0.1 模板化 Prompt             |
| `agent`           | Agent Runtime 接口                     | v0.2 主战场：自主 Tool Calling |
| `store`           | 持久化抽象                             | v0.3 PG/Redis + Incident       |
| `api`             | HTTP 入口                              | 随端点增长                     |
| `config`          | 环境变量配置                           | 稳定                           |

依赖方向：`api → rca → {connector, llm}`；`evidence` 被几乎所有包引用，但自身零依赖。

## 4. 数据流（v0.1 目标）

```
用户：为什么 payment 一直 Crash？
  │
  ▼ POST /api/v1/rca  {question}
api → rca.Analyze(question)
  │
  ├─ ① connector.Registry.Enabled() 并行 Collect
  │     k8s  → OOMKilled Event, Restart Count
  │     prom → Memory 95%
  │     loki → "OutOfMemoryError" 日志行
  │     → 聚合为 []evidence.Evidence
  │
  ├─ ② 组装 Prompt（系统：只引用证据下结论；用户：问题 + 证据清单）
  │     → llm.ChatCompletion(...)
  │
  └─ ③ 解析输出 → evidence.Report{RootCause, Evidences, Advice}
        → 返回 JSON
```

骨架阶段：第 ① 步返回空（Connector 未实现），第 ②③ 步走 noop，
返回结构正确但内容为占位的 Report。

## 5. 配置与可观测

- **配置**：纯环境变量（12-factor），`.env.example` 仅作模板。
- **日志**：`log/slog` JSON 输出到 stderr，便于容器采集；后续可接 Loki。
- **健康检查**：`/healthz` 可作 k8s liveness/readiness。

## 6. 版本演进与代码量预估

| 版本 | 内容                                   | 预估代码量 |
|------|----------------------------------------|-----------|
| v0.1 | 3 Connector + AI RCA                   | ~3000 行  |
| v0.2 | Agent Runtime + Tool Calling           | ~7000 行  |
| v0.3 | Memory + Timeline + Incident History   | ~12000 行 |
| v0.4 | Workflow + Slack + Jira                | ~18000 行 |
| v1.0 | 多集群 + 多租户 + MCP + SDK + 插件     | ~25000 行 |

## 7. 设计取舍

- **为什么用 Go 而非文档里的 Java/Python**：遵循工作区 `AGENTS.md` 指令；
  Go 在云原生生态（client-go / Prometheus / Loki）原生支持最好，单二进制部署省心。
- **为什么 LLM 不引第三方 SDK**：OpenAI 兼容协议足够简单，标准库 `net/http` 自封装
  可同时对接 OpenAI / DeepSeek / 通义 / Moonshot，不被单一 SDK 绑定。
- **为什么骨架就定义这么多接口**：核心契约（evidence / connector / llm）一旦稳定，
  后续版本只填实现不改接口，避免大范围重构。
