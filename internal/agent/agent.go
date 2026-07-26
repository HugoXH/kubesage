// Package agent 预留 Agent Runtime 的接口位置。
//
// Agent Runtime 是 v0.2 的主战场：用 LLM Tool Calling 让模型自主决定
// 调哪个 Connector、问什么、要不要继续追问。
//
// 骨架阶段只定义 Agent 接口和一个占位实现，让 API 层有依赖可注入。
package agent

import (
	"context"
	"errors"

	"github.com/HugoXH/kubesage/internal/evidence"
	"github.com/HugoXH/kubesage/internal/llm"
)

// Agent 是 Agent Runtime 的抽象。
//
// Analyze 接收用户问题，返回带证据链的 RCA 报告。
// 实现方负责调度 Connector 与 LLM。
type Agent interface {
	Analyze(ctx context.Context, question string) (evidence.Report, error)
}

// noopAgent 是骨架阶段的占位实现：不真正分析，
// 直接返回一个空证据的报告，让上层链路可以跑通。
type noopAgent struct {
	llm llm.Client
}

// New 构造一个 Agent。
// 骨架阶段忽略 connector/llm 的真实能力，返回 noopAgent。
// v0.2 将返回真实的 tool-calling Agent。
func New(_ llm.Client) Agent {
	return noopAgent{}
}

// Analyze 实现 Agent。
//
// 占位：返回 RootCause 为「未实现」、Evidences 为空的报告。
// 注意这违反了「根因必须有证据」的约定——因为这只是占位，
// API 层会标注 connector 未启用，不会把这种报告当成真实结论。
func (noopAgent) Analyze(_ context.Context, question string) (evidence.Report, error) {
	if question == "" {
		return evidence.Report{}, errors.New("agent: question is empty")
	}
	return evidence.Report{
		Question:  question,
		RootCause: "（骨架占位：Agent Runtime 尚未实现，将在 v0.2 落地 Tool Calling）",
		Evidences: nil,
	}, nil
}
