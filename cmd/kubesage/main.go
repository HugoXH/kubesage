// Command kubesage 是 KubeSage 的服务端入口。
//
// 启动流程：
//
//	加载配置 → 初始化 slog → 组装 Connector/LLM/Store/RCA → 启动 HTTP 服务
//
// 骨架阶段所有外部依赖都未启用，可零配置直接启动。
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HugoXH/kubesage/internal/api"
	"github.com/HugoXH/kubesage/internal/config"
	"github.com/HugoXH/kubesage/internal/connector"
	"github.com/HugoXH/kubesage/internal/connector/kubernetes"
	"github.com/HugoXH/kubesage/internal/connector/loki"
	"github.com/HugoXH/kubesage/internal/connector/prometheus"
	"github.com/HugoXH/kubesage/internal/llm"
	"github.com/HugoXH/kubesage/internal/rca"
	"github.com/HugoXH/kubesage/internal/store"
	"github.com/HugoXH/kubesage/pkg/version"
)

func main() {
	// 先加载 .env（存在则注入未设置的环境变量），再读取配置。
	if err := config.LoadDotEnv(".env"); err != nil {
		fmt.Fprintln(os.Stderr, "load .env:", err)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load config:", err)
		os.Exit(1)
	}

	log := newLogger(cfg)
	log.Info("starting kubesage",
		"version", version.Version,
		"go", version.GoVersion(),
		"env", cfg.Env,
	)

	// 组装连接器。骨架阶段各自只是配置占位，构造不会失败。
	k8sConn, err := kubernetes.New(cfg.Kubernetes)
	mustNil(log, "k8s connector", err)
	promConn, err := prometheus.New(cfg.Prometheus)
	mustNil(log, "prom connector", err)
	lokiConn, err := loki.New(cfg.Loki)
	mustNil(log, "loki connector", err)

	registry := connector.NewRegistry(k8sConn, promConn, lokiConn)
	for _, c := range registry.All() {
		log.Info("connector registered", "name", c.Name(), "enabled", c.Enabled())
	}

	llmClient := llm.New(cfg.LLM, log)
	_ = store.New() // 持久化留空，目前只注入到 RCA 后续 v0.3 用

	orchestrator := rca.New(log, registry, llmClient)
	srv := api.New(cfg, log, orchestrator)

	// 信号监听：收到中断/终止时优雅关闭。
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Start() }()

	select {
	case <-ctx.Done():
		log.Info("interrupt received")
	case err := <-errCh:
		log.Error("server exited unexpectedly", "err", err)
		os.Exit(1)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Stop(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "err", err)
		os.Exit(1)
	}
	log.Info("bye")
}

// newLogger 按 cfg.LogLevel 构造一个 slog 的 JSON handler logger。
// 写 stderr，便于容器环境集中收集。
func newLogger(cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.SLogLevel()}
	handler := slog.NewJSONHandler(os.Stderr, opts)
	return slog.New(handler)
}

// mustNil 在 err 非 nil 时记录并退出。
func mustNil(log *slog.Logger, what string, err error) {
	if err != nil {
		log.Error("init failed", "what", what, "err", err)
		os.Exit(1)
	}
}
