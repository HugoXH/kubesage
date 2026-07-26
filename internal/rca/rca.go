// Package rca 实现 Root Cause Analysis 的编排逻辑。
//
// 它是「证据驱动」原则的执行者，串起整个流程：
//
//	用户问题
//	    ↓
//	① 遍历已启用 Connector → 并行取证
//	    ↓
//	② 汇总证据 → 组装 Prompt → 调 LLM 推理
//	    ↓
//	③ 解析模型输出 → 生成 Report（含证据链）
//	    ↓
//	④ 任何没有证据支撑的结论都视为非法，被拒绝
//
// 骨架阶段：所有 Connector 未启用，无法取证，
// 因此 Analyze 返回一个「无证据」的占位报告，由 API 层向调用者说明现状。
// v0.1 将填充 ①②③ 的真实实现。
package rca

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/HugoXH/kubesage/internal/connector"
	"github.com/HugoXH/kubesage/internal/evidence"
	"github.com/HugoXH/kubesage/internal/llm"
)

// ErrInvalidQuestion 表示入参问题为空，属于客户端错误（4xx）。
var ErrInvalidQuestion = errors.New("rca: question must not be empty")

// Orchestrator 编排一次 RCA。
type Orchestrator struct {
	log       *slog.Logger
	registry  *connector.Registry
	llm       llm.Client
}

// New 构造 RCA 编排器。
func New(log *slog.Logger, registry *connector.Registry, llmClient llm.Client) *Orchestrator {
	return &Orchestrator{
		log:      log,
		registry: registry,
		llm:      llmClient,
	}
}

// Analyze 对用户问题做一次 RCA。
//
// 骨架行为：
//   - 若有已启用 Connector：尝试取证（v0.1 才会有真实证据）。
//   - 若无任何已启用 Connector：返回占位报告，明确告知证据为空。
func (o *Orchestrator) Analyze(ctx context.Context, question string) (evidence.Report, error) {
	if question == "" {
		return evidence.Report{}, ErrInvalidQuestion
	}
	report := evidence.Report{Question: question}

	enabled := o.registry.Enabled()
	if len(enabled) == 0 {
		o.log.Warn("rca: no connector enabled, returning placeholder report")
		report.RootCause = "（骨架占位）所有 Connector 未启用，无法取证；请在 .env 中开启对应 Connector 后重试。"
		// Evidences 故意留空，符合「无证据则不下结论」的约定。
		return report, nil
	}

	// 取证：遍历已启用 Connector。v0.1 在此并行化。
	for _, c := range enabled {
		evs, err := c.Collect(ctx, question)
		if err != nil {
			// Connector 未实现或失败不致命，记录后继续。
			o.log.Warn("rca: connector collect failed",
				"connector", c.Name(), "err", err)
			continue
		}
		report.Evidences = append(report.Evidences, evs...)
	}

	// 无证据则提前返回，避免向 LLM 喂空。
	if len(report.Evidences) == 0 {
		report.RootCause = fmt.Sprintf(
			"已启用 %d 个 Connector，但未收集到任何证据。原因可能是 Connector 尚未实现（v0.1）。",
			len(enabled),
		)
		return report, nil
	}

	// ③ v0.1 在此组装 prompt 调 LLM，要求模型只引用已有证据下结论。
	// 骨架阶段仅作占位：
	_, _ = o.llm.ChatCompletion(ctx, []llm.Message{
		{Role: llm.RoleSystem, Content: "你是 KubeSage 的 RCA 引擎。结论必须仅基于提供的证据。"},
		{Role: llm.RoleUser, Content: question},
	})
	report.RootCause = "（骨架占位）LLM 推理将在 v0.1 落地。"
	return report, nil
}
