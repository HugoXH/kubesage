package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// QueryRequest 是 /api/v1/query 的请求体（自然语言查询）。
type QueryRequest struct {
	Question string `json:"question" binding:"required"`
}

// QueryHandler 处理自然语言查询。
//
// v0.1 将把自然语言翻译为 PromQL / LogQL，
// 直接返回数据而非 RCA。例如：
//   - 「过去30分钟 CPU 最高的是谁？」→ PromQL topk
//   - 「哪些 Pod 重启最多？」→ PromQL / K8s API
//
// 骨架阶段返回 501 Not Implemented，但接口契约已定型。
type QueryHandler struct{}

// NewQueryHandler 构造查询处理器。
func NewQueryHandler() *QueryHandler { return &QueryHandler{} }

// Handle 处理 POST /api/v1/query。
func (h *QueryHandler) Handle(c *gin.Context) {
	var req QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":    "nl query not implemented yet (v0.1)",
		"question": req.Question,
	})
}
