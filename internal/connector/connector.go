// Package connector 定义 KubeSage 与各类可观测性数据源的统一抽象。
//
// 一个 Connector 代表一种证据来源（Kubernetes / Prometheus / Loki / ...）。
// RCA 编排器在分析时遍历所有已启用的 Connector，让它们各自去捞证据，
// 然后把证据汇总交给 LLM 做推理。这样做的目的是让 LLM 只负责「推理」，
// 而「取证」由确定性代码完成——这是 KubeSage「证据驱动」原则的落地。
//
// 骨架阶段所有 Connector 都返回空证据；v0.1 将填充真实实现。
package connector

import (
	"context"

	"github.com/HugoXH/kubesage/internal/evidence"
)

// Connector 是数据源连接器的统一接口。
type Connector interface {
	// Name 返回连接器的人类可读名称，例如 "kubernetes" / "prometheus"。
	Name() string

	// Enabled 返回该连接器是否启用。
	// 关闭的连接器在 RCA 流程中会被跳过，避免无谓的调用和报错。
	Enabled() bool

	// Collect 根据自然语言/结构化查询去捞取证据。
	// query 是 RCA 编排器解析出的关注点（如 "payment pod OOM"）。
	// 返回的每条 Evidence 应当带原始数据，供 LLM 引用。
	Collect(ctx context.Context, query string) ([]evidence.Evidence, error)
}

// Registry 是连接器注册表，负责收集并查询所有连接器。
type Registry struct {
	items []Connector
}

// NewRegistry 用给定连接器构造注册表。
func NewRegistry(cs ...Connector) *Registry {
	return &Registry{items: cs}
}

// All 返回全部已注册连接器（含未启用的）。
func (r *Registry) All() []Connector {
	return r.items
}

// Enabled 返回所有已启用的连接器。
func (r *Registry) Enabled() []Connector {
	out := make([]Connector, 0, len(r.items))
	for _, c := range r.items {
		if c.Enabled() {
			out = append(out, c)
		}
	}
	return out
}
