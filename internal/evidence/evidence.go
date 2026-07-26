// Package evidence 定义 KubeSage 的核心数据结构：证据链（Evidence Chain）。
//
// 设计哲学：
// KubeSage 的核心原则是「禁止 AI 凭空猜测，每条结论必须有来源证据」。
// 因此 RCA 的输出不是一段自由文本，而是一个结构化的 Report：
//   - RootCause：根因结论
//   - Evidences：支撑该结论的证据列表（来自 K8s Event / Log / Metric / Trace）
//   - Advice：基于证据的建议
//
// 一条没有 Evidence 支撑的 RootCause 在 KubeSage 中视为非法。
package evidence

import "time"

// Source 标识证据的来源类型。
type Source string

const (
	// SourceKubernetes 来自 Kubernetes Event / Pod 状态 / Controller 状态等。
	SourceKubernetes Source = "kubernetes_event"
	// SourceLog 来自 Loki / ELK 等日志系统。
	SourceLog Source = "log"
	// SourceMetric 来自 Prometheus 等指标系统。
	SourceMetric Source = "metric"
	// SourceTrace 来自 Tempo / Jaeger 等链路追踪系统。
	SourceTrace Source = "trace"
)

// Evidence 是一条原子证据。
//
// Detail 用 any 而非具体类型，因为不同来源的原始数据形态各异
// （K8s Event 对象、PromQL 结果、Loki 行、Span 等）。
// 上层在序列化时按 Source 决定如何展示。
type Evidence struct {
	Source    Source    `json:"source"`              // 来源类型
	Title     string    `json:"title"`               // 一句话描述该证据说明了什么
	Detail    any       `json:"detail,omitempty"`    // 原始数据（event/log/metric/trace）
	Timestamp time.Time `json:"timestamp"`           // 该证据发生的时间
}

// Report 是一次 RCA 的完整产出。
type Report struct {
	// Question 是用户提出的原始问题。
	Question string `json:"question"`

	// RootCause 是根因结论。必须由 Evidences 支撑。
	RootCause string `json:"root_cause"`

	// Evidences 是支撑根因的证据链。
	// 约定：RootCause 非空时 Evidences 不得为空。
	Evidences []Evidence `json:"evidences"`

	// Advice 是基于证据的可执行建议。
	Advice []string `json:"advice,omitempty"`

	// Confidence 是模型给出的置信度，0~1。骨架阶段可为 0。
	Confidence float64 `json:"confidence"`
}

// HasEvidence 判断该 Report 是否有证据支撑。
func (r Report) HasEvidence() bool {
	return len(r.Evidences) > 0
}
