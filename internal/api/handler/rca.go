package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/HugoXH/kubesage/internal/evidence"
	"github.com/HugoXH/kubesage/internal/rca"
)

// RCARequest 是 /api/v1/rca 的请求体。
type RCARequest struct {
	Question string `json:"question" binding:"required"`
}

// RCAHandler 封装 RCA 端点的依赖。
type RCAHandler struct {
	orchestrator *rca.Orchestrator
}

// NewRCAHandler 构造 RCA 处理器。
func NewRCAHandler(o *rca.Orchestrator) *RCAHandler {
	return &RCAHandler{orchestrator: o}
}

// Handle 处理 POST /api/v1/rca。
//
// 接收用户自然语言问题，返回带证据链的 RCA 报告。
// 骨架阶段报告内容是占位的，但 JSON 结构与 v0.1 一致，
// 前端/SDK 可以提前据此对接。
func (h *RCAHandler) Handle(c *gin.Context) {
	var req RCARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	report, err := h.orchestrator.Analyze(c.Request.Context(), req.Question)
	if err != nil {
		// 区分空问题等客户端错误与服务端错误。
		if errors.Is(err, rca.ErrInvalidQuestion) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 统一空切片为 []，避免 JSON 序列化成 null。
	if report.Evidences == nil {
		report.Evidences = []evidence.Evidence{}
	}
	if report.Advice == nil {
		report.Advice = []string{}
	}
	c.JSON(http.StatusOK, report)
}
