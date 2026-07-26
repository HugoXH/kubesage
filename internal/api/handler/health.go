// Package handler 实现 KubeSage 的 HTTP 处理器。
//
// 每个 HTTP 端点对应一个文件，处理器只做：
//   - 解析请求
//   - 调用下层服务（agent / rca / store）
//   - 序列化响应
//
// 不在这里写业务逻辑，便于后续替换为 Agent Runtime 调度。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Healthz 返回简单的存活探针响应。
// 用于 k8s liveness/readiness 或 LB 健康检查。
func Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
