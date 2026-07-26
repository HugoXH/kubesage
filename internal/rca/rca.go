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
	"strings"
	"time"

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
// 流程：
//  1. 校验问题非空。
//  2. 若有已启用 Connector：取证（v0.1 才会有真实证据）。
//  3. 若无证据：调用 LLM 做一次「无证据分析」，并在 root_cause 中
//     明确标注这只是 demo（KubeSage 不允许凭空下结论——见 evidence 包）。
//  4. 若有证据：组装带证据的 prompt，要求 LLM 只引用证据下结论。
func (o *Orchestrator) Analyze(ctx context.Context, question string) (evidence.Report, error) {
	if question == "" {
		return evidence.Report{}, ErrInvalidQuestion
	}
	report := evidence.Report{Question: question}

	// 取证：遍历已启用 Connector。v0.1 在此并行化。
	for _, c := range o.registry.Enabled() {
		evs, err := c.Collect(ctx, question)
		if err != nil {
			// Connector 未实现或失败不致命，记录后继续。
			o.log.Warn("rca: connector collect failed",
				"connector", c.Name(), "err", err)
			continue
		}
		report.Evidences = append(report.Evidences, evs...)
	}

	// 组装 Prompt。
	system := "你是 KubeSage 的 RCA 引擎。结论必须仅基于提供的证据。" +
		"如果缺乏证据，明确说明无法确定，并建议需要采集哪些数据。"
	user := question
	if len(report.Evidences) > 0 {
		user = "问题：" + question + "\n\n证据：\n" + formatEvidences(report.Evidences)
	}

	answer, err := o.llm.ChatCompletion(ctx, []llm.Message{
		{Role: llm.RoleSystem, Content: system},
		{Role: llm.RoleUser, Content: user},
	})
	if err != nil {
		o.log.Error("rca: llm call failed", "err", err)
		report.RootCause = "LLM 调用失败：" + err.Error()
		return report, nil
	}

	if len(report.Evidences) == 0 {
		// 无证据路径：LLM 回答仅作 demo 展示，不算正式根因。
		report.RootCause = "【无证据·仅 LLM 推测，不作为正式根因】\n" + answer
	} else {
		report.RootCause = answer
	}
	return report, nil
}

// formatEvidences 把证据列表格式化成 prompt 可读的文本。
func formatEvidences(evs []evidence.Evidence) string {
	var b strings.Builder
	for i, e := range evs {
		fmt.Fprintf(&b, "%d. [%s] %s (时间: %s)\n", i+1, e.Source, e.Title, e.Timestamp.Format(time.RFC3339))
	}
	return b.String()
}
