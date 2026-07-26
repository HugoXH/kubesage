// Package prometheus 实现 Prometheus Connector。
//
// 骨架阶段：Enabled() 只读配置开关，Collect() 返回空。
// v0.1 将用 prometheus client 真实查询指标（CPU/Memory/Network 等），
// 把越界/异常指标转换为证据。
package prometheus

import (
	"context"
	"fmt"

	"github.com/HugoXH/kubesage/internal/config"
	"github.com/HugoXH/kubesage/internal/evidence"
)

// Connector 是 Prometheus 数据源连接器。
type Connector struct {
	enabled bool
	addr    string
	// TODO(v0.1): client *api.Client
}

// New 按配置构造 Prometheus 连接器。
func New(cfg config.PrometheusConfig) (*Connector, error) {
	return &Connector{enabled: cfg.Enabled, addr: cfg.Addr}, nil
}

// Name 实现 connector.Connector。
func (c *Connector) Name() string { return "prometheus" }

// Enabled 实现 connector.Connector。
func (c *Connector) Enabled() bool { return c.enabled }

// Collect 实现 connector.Connector。
//
// v0.1 流程：
//  1. 从 query 推导关注指标（如 memory → container_memory_working_set_bytes）
//  2. 用 LLM 或规则翻译成 PromQL
//  3. 查询 range/instant，判断是否越界
//  4. 转换为 evidence.Evidence{Source: SourceMetric, ...}
func (c *Connector) Collect(ctx context.Context, query string) ([]evidence.Evidence, error) {
	_ = ctx
	_ = query
	return nil, fmt.Errorf("prometheus connector not implemented yet (v0.1)")
}
