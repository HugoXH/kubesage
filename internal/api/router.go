package api

import (
	"github.com/gin-gonic/gin"

	"github.com/HugoXH/kubesage/internal/api/handler"
)

// register 把所有路由挂到给定的 gin Engine。
//
// 路由分组约定：
//   - /healthz, /version            平台级端点，不进业务前缀
//   - /api/v1/*                     业务 API，版本化
func register(r *gin.Engine, rca *handler.RCAHandler, query *handler.QueryHandler) {
	r.GET("/healthz", handler.Healthz)
	r.GET("/version", handler.Version)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/rca", rca.Handle)
		v1.POST("/query", query.Handle)
	}
}
