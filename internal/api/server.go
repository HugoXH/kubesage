// Package api 组装 KubeSage 的 HTTP 服务。
//
// Server 负责：创建 gin Engine、注册路由、启动监听、处理优雅停机。
// 业务依赖（rca / handler）通过构造函数注入，便于测试与替换。
package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/HugoXH/kubesage/internal/api/handler"
	"github.com/HugoXH/kubesage/internal/config"
	"github.com/HugoXH/kubesage/internal/rca"
	"github.com/HugoXH/kubesage/internal/web"
)

// Server 是 KubeSage 的 HTTP 服务。
type Server struct {
	log    *slog.Logger
	server *http.Server
}

// New 构造 HTTP 服务（不启动）。
func New(cfg config.Config, log *slog.Logger, orchestrator *rca.Orchestrator) *Server {
	if cfg.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	// 骨架阶段用最小中间件：recovery 防崩溃，外加 slog 请求日志。
	r.Use(gin.Recovery(), ginLogger(log))

	register(r, handler.NewRCAHandler(orchestrator), handler.NewQueryHandler())

	// Web UI：首页 + 静态资源，全部由 embed 内嵌，单二进制即可提供完整界面。
	// 路由放在 /api/* 之后，避免与 API 冲突。
	r.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", web.IndexHTML())
	})
	r.StaticFS("/static", http.FS(web.AssetsFS()))

	return &Server{
		log: log,
		server: &http.Server{
			Addr:    cfg.HTTPAddr,
			Handler: r,
		},
	}
}

// Start 启动 HTTP 监听，阻塞直到 Stop 被调用。
func (s *Server) Start() error {
	s.log.Info("http server listening", "addr", s.server.Addr)
	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Stop 优雅关闭，等待已有请求处理完成。
func (s *Server) Stop(ctx context.Context) error {
	s.log.Info("http server shutting down")
	return s.server.Shutdown(ctx)
}

// ginLogger 把 gin 的请求日志重定向到 slog。
//
// 默认 gin.Logger 输出到 stdout 且格式不可控；
// 这里换成一行 INFO，方便统一日志聚合（v0.3+ 接 Loki）。
func ginLogger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
			"bytes", c.Writer.Size(),
		)
	}
}
