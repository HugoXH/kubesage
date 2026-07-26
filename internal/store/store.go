// Package store 抽象 KubeSage 的持久化层。
//
// 骨架阶段：只定义接口，不连真实 PG/Redis。
// 这样上层（agent / rca）可以面向 Store 接口编程，
// 后续填入 pgx / go-redis 实现即可，无需改动业务代码。
//
// v0.3 计划用 Store 沉淀：
//   - Incident History（历史事故）
//   - Episodic / Semantic / Long-term Memory
package store

import (
	"context"
	"errors"

	"github.com/HugoXH/kubesage/internal/evidence"
)

// Store 是持久化层的统一接口。
//
// 本接口刻意保持最小集合；v0.3 引入 Memory / Incident 时再扩展方法。
type Store interface {
	// SaveReport 持久化一次 RCA 报告。
	SaveReport(ctx context.Context, r evidence.Report) error
	// GetReport 按 ID 取回报告。
	GetReport(ctx context.Context, id string) (evidence.Report, error)
}

// noopStore 是骨架阶段的占位实现：不落盘，所有写操作返回 nil。
type noopStore struct{}

// New 返回一个 Store 实现。
//
// 骨架阶段无论配置如何都返回 noopStore。
// v0.3 将在配置了 PG DSN 时返回真实实现。
func New() Store {
	return noopStore{}
}

func (noopStore) SaveReport(_ context.Context, _ evidence.Report) error { return nil }

func (noopStore) GetReport(_ context.Context, _ string) (evidence.Report, error) {
	return evidence.Report{}, ErrNotFound
}

// ErrNotFound 表示未找到。
var ErrNotFound = errors.New("store: not found")
