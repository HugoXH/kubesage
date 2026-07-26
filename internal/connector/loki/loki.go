// Package loki 实现 Loki Connector。
//
// 骨架阶段：Enabled() 只读配置开关，Collect() 返回空。
// v0.1 将用 Loki HTTP API 真实查询日志，
// 提取 ERROR / 异常堆栈等关键行作为证据。
package loki

import (
	"context"
	"fmt"

	"github.com/HugoXH/kubesage/internal/config"
	"github.com/HugoXH/kubesage/internal/evidence"
)

// Connector 是 Loki 数据源连接器。
type Connector struct {
	enabled bool
	addr    string
	// TODO(v0.1): http client + query endpoint
}

// New 按配置构造 Loki 连接器。
func New(cfg config.LokiConfig) (*Connector, error) {
	return &Connector{enabled: cfg.Enabled, addr: cfg.Addr}, nil
}

// Name 实现 connector.Connector。
func (c *Connector) Name() string { return "loki" }

// Enabled 实现 connector.Connector。
func (c *Connector) Enabled() bool { return c.enabled }

// Collect 实现 connector.Connector。
//
// v0.1 流程：
//  1. 从 query 构造 LogQL selector（namespace/pod/container）
//  2. 调 Loki /loki/api/v1/query_range
//  3. 过滤关键字（OOM、OutOfMemoryError、panic 等）
//  4. 转换为 evidence.Evidence{Source: SourceLog, ...}
func (c *Connector) Collect(ctx context.Context, query string) ([]evidence.Evidence, error) {
	_ = ctx
	_ = query
	return nil, fmt.Errorf("loki connector not implemented yet (v0.1)")
}
