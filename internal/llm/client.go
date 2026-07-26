// Package llm 封装对 OpenAI 兼容 LLM 的访问。
//
// 设计原则：
//   - 只引标准库 net/http，不绑死第三方 SDK，方便对接任何 OpenAI 兼容服务
//     （OpenAI / DeepSeek / 通义千问 / Moonshot 等）。
//   - 通过 Client 接口抽象，便于上层 mock 与测试。
//   - 骨架阶段返回占位文本，v0.1 填充真实 HTTP 调用。
package llm

import (
	"context"
	"errors"
	"fmt"

	"github.com/HugoXH/kubesage/internal/config"
)

// Role 标识消息角色，对齐 OpenAI Chat Completions。
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message 是一条聊天消息。
type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

// Client 是 LLM 客户端抽象。
//
// ChatCompletion 接收完整对话上下文，返回模型生成的文本。
// v0.1 还会加入 Function/Tool Calling 支持（v0.2 主力）。
type Client interface {
	ChatCompletion(ctx context.Context, messages []Message) (string, error)
}

// noopClient 是骨架阶段的占位实现：不真正调 LLM，直接返回说明文本。
// 这样服务可以在没配 API Key 的情况下启动和调试流程。
type noopClient struct {
	model string
}

// New 按配置构造 LLM 客户端。
//
// 骨架阶段：无论是否配置 APIKey，都返回 noopClient。
// v0.1 将在 APIKey 非空时返回真实 HTTP 客户端。
func New(cfg config.LLMConfig) Client {
	// TODO(v0.1): cfg.APIKey != "" 时返回 &httpClient{...}
	return &noopClient{model: cfg.Model}
}

// ChatCompletion 实现 Client。
func (c *noopClient) ChatCompletion(_ context.Context, _ []Message) (string, error) {
	return fmt.Sprintf("[llm noop] model=%s 未真正调用 LLM（v0.1 实现）", c.model), nil
}

// ErrNoAPIKey 在 v0.1 真实调用但缺少 API Key 时返回。
var ErrNoAPIKey = errors.New("llm: API key not configured")
