// Package kubernetes 实现 Kubernetes Connector。
//
// 骨架阶段：Enabled() 只读配置开关，Collect() 返回空切片。
// v0.1 将用 client-go 真实拉取 Pod / Event / Deployment / Node 状态，
// 把异常项（OOMKilled / CrashLoopBackOff / 频繁重启等）转换为证据。
package kubernetes

import (
	"context"
	"fmt"

	"github.com/HugoXH/kubesage/internal/config"
	"github.com/HugoXH/kubesage/internal/evidence"
)

// Connector 是 Kubernetes 数据源连接器。
type Connector struct {
	enabled bool
	// TODO(v0.1): clientset clientset.Interface
}

// New 按配置构造 Kubernetes 连接器。
// 骨架阶段不创建 clientset，仅记录开关。
func New(cfg config.KubernetesConfig) (*Connector, error) {
	return &Connector{enabled: cfg.Enabled}, nil
}

// Name 实现 connector.Connector。
func (c *Connector) Name() string { return "kubernetes" }

// Enabled 实现 connector.Connector。
func (c *Connector) Enabled() bool { return c.enabled }

// Collect 实现 connector.Connector。
//
// 骨架阶段返回空切片。v0.1 实现流程：
//  1. 从 query 解析出 namespace / workload / pod 关注点
//  2. 列出相关 Pod、Event、Deployment
//  3. 过滤异常状态（OOMKilled、CrashLoopBackOff、重启次数高等）
//  4. 转换为 evidence.Evidence{Source: SourceKubernetes, ...}
func (c *Connector) Collect(ctx context.Context, query string) ([]evidence.Evidence, error) {
	_ = ctx
	_ = query
	// 占位：未实现，明确告知而非返回伪造证据。
	return nil, fmt.Errorf("kubernetes connector not implemented yet (v0.1)")
}
