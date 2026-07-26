// Package llm 封装对 OpenAI 兼容 LLM 的访问。
//
// 设计原则：
//   - 只引标准库 net/http，不绑死第三方 SDK，方便对接任何 OpenAI 兼容服务
//     （OpenAI / DeepSeek / 通义千问 / Moonshot / 智谱 GLM 等）。
//   - 通过 Client 接口抽象，便于上层 mock 与测试。
//   - 未配置 APIKey 时回退到 noopClient，保证零配置可启动。
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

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
// v0.2 会在此接口基础上加入 Tool Calling。
type Client interface {
	ChatCompletion(ctx context.Context, messages []Message) (string, error)
}

// New 按配置构造 LLM 客户端。
//
//   - APIKey 非空：返回真实 HTTP 客户端，调用 OpenAI 兼容端点。
//   - APIKey 为空：返回 noopClient，零配置可启动（用于本地调试/CI）。
func New(cfg config.LLMConfig, log *slog.Logger) Client {
	if cfg.APIKey == "" {
		log.Warn("llm: API key not set, using noop client (no real LLM calls)")
		return &noopClient{model: cfg.Model}
	}
	return newHTTPClient(cfg, log)
}

// ---------- 真实 HTTP 客户端 ----------

// httpClient 用标准库 net/http 调用 OpenAI 兼容的 /chat/completions 端点。
type httpClient struct {
	baseURL string // 例如 https://open.bigmodel.cn/api/paas/v4
	apiKey  string
	model   string
	hc      *http.Client
	log     *slog.Logger
}

// newHTTPClient 构造真实 LLM 客户端。
// baseURL 末尾的 / 会被去掉，统一用 baseURL + "/chat/completions" 拼接。
func newHTTPClient(cfg config.LLMConfig, log *slog.Logger) *httpClient {
	return &httpClient{
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		apiKey:  cfg.APIKey,
		model:   cfg.Model,
		hc:      &http.Client{Timeout: 60 * time.Second},
		log:     log,
	}
}

// chatRequest 是发往 /chat/completions 的请求体（仅包含骨架需要的字段）。
type chatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// chatResponse 是 /chat/completions 的响应体（只解析关心的部分）。
type chatResponse struct {
	Choices []struct {
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Error *apiError `json:"error,omitempty"`
}

// apiError 是 OpenAI 兼容 API 的错误结构。
type apiError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

// ChatCompletion 实现 Client。
func (c *httpClient) ChatCompletion(ctx context.Context, messages []Message) (string, error) {
	body, err := json.Marshal(chatRequest{Model: c.model, Messages: messages})
	if err != nil {
		return "", fmt.Errorf("llm: marshal request: %w", err)
	}

	url := c.baseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("llm: new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	start := time.Now()
	resp, err := c.hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("llm: http request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("llm: read body: %w", err)
	}

	if resp.StatusCode >= 400 {
		// 尝试解析结构化错误，失败则返回原始字节（便于排查）。
		var cr chatResponse
		if json.Unmarshal(raw, &cr) == nil && cr.Error != nil {
			return "", fmt.Errorf("llm: api %d %s: %s",
				resp.StatusCode, cr.Error.Type, cr.Error.Message)
		}
		return "", fmt.Errorf("llm: api %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}

	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		return "", fmt.Errorf("llm: unmarshal response: %w", err)
	}
	if len(cr.Choices) == 0 {
		return "", errors.New("llm: empty choices in response")
	}

	c.log.Debug("llm chat completion done",
		"model", c.model, "status", resp.StatusCode,
		"latency_ms", time.Since(start).Milliseconds(),
		"finish_reason", cr.Choices[0].FinishReason,
	)
	return cr.Choices[0].Message.Content, nil
}

// truncate 截断字符串到 max 字节，超出加省略号（用于错误日志）。
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

// ---------- noop 占位客户端 ----------

// noopClient 是未配置 API Key 时的回退实现：不真正调 LLM，直接返回说明文本。
type noopClient struct {
	model string
}

// ChatCompletion 实现 Client。
func (c *noopClient) ChatCompletion(_ context.Context, _ []Message) (string, error) {
	return fmt.Sprintf("[llm noop] model=%s 未真正调用 LLM（未配置 API Key）", c.model), nil
}

// ErrNoAPIKey 保留用于上层判断（当前 New 会自动回退 noop，不直接返回此错误）。
var ErrNoAPIKey = errors.New("llm: API key not configured")
