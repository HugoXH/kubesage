// Package config 负责从环境变量加载 KubeSage 的运行配置。
//
// 设计原则：
//   - 单一来源：所有配置只来自环境变量（12-factor），不读配置文件。
//   - 合理默认：所有项都有默认值，.env.example 只是模板，不参与运行。
//   - 布尔宽松：boolEnv 接受 true/false/1/0/yes/no（大小写不敏感）。
package config

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// LoadDotEnv 读取当前目录下的 .env 文件，把其中尚未在环境中设置的变量
// 注入到进程环境（已存在的环境变量优先，不覆盖）。
//
// 设计为最小实现：不引第三方库（如 godotenv），只做 KEY=VALUE 解析，
// 支持 # 注释和空行，不支持复杂转义。对骨架阶段足够。
// 文件不存在时静默返回（零配置可启动）。
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // .env 非必需
		}
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 只处理形如 KEY=VALUE 的行。
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		// 去掉可选的成对引号。
		if len(val) >= 2 && (val[0] == '"' && val[len(val)-1] == '"' ||
			val[0] == '\'' && val[len(val)-1] == '\'') {
			val = val[1 : len(val)-1]
		}
		// 已存在的环境变量优先，不覆盖。
		if _, ok := os.LookupEnv(key); !ok {
			_ = os.Setenv(key, val)
		}
	}
	return sc.Err()
}

// Config 是 KubeSage 的全部运行配置。
type Config struct {
	Env      string // dev / prod
	HTTPAddr string // HTTP 监听地址
	LogLevel string // debug / info / warn / error

	LLM LLMConfig

	Kubernetes KubernetesConfig
	Prometheus PrometheusConfig
	Loki       LokiConfig

	Postgres PostgresConfig
	Redis    RedisConfig
}

// LLMConfig 描述 OpenAI 兼容的 LLM 接入参数。
// 任意符合 OpenAI Chat Completions API 的服务商均可填入 BaseURL。
type LLMConfig struct {
	BaseURL string // 例如 https://api.openai.com/v1
	APIKey  string
	Model   string // 例如 gpt-4o-mini / deepseek-chat
}

// KubernetesConfig 是 Kubernetes Connector 的配置。
type KubernetesConfig struct {
	Enabled   bool
	Kubeconfig string // 留空则使用 in-cluster 或 ~/.kube/config
}

// PrometheusConfig 是 Prometheus Connector 的配置。
type PrometheusConfig struct {
	Enabled bool
	Addr    string // 例如 http://localhost:9090
}

// LokiConfig 是 Loki Connector 的配置。
type LokiConfig struct {
	Enabled bool
	Addr    string // 例如 http://localhost:3100
}

// PostgresConfig 是 PostgreSQL 连接配置（留空表示不启用）。
type PostgresConfig struct {
	DSN string
}

// RedisConfig 是 Redis 连接配置（留空表示不启用）。
type RedisConfig struct {
	Addr string
}

// Load 从环境变量读取配置，缺项使用默认值。
func Load() (Config, error) {
	cfg := Config{
		Env:      getenv("KUBESAGE_ENV", "dev"),
		HTTPAddr: getenv("KUBESAGE_HTTP_ADDR", ":8080"),
		LogLevel: strings.ToLower(getenv("KUBESAGE_LOG_LEVEL", "info")),

		LLM: LLMConfig{
			BaseURL: getenv("KUBESAGE_LLM_BASE_URL", "https://api.openai.com/v1"),
			APIKey:  getenv("KUBESAGE_LLM_API_KEY", ""),
			Model:   getenv("KUBESAGE_LLM_MODEL", "gpt-4o-mini"),
		},

		Kubernetes: KubernetesConfig{
			Enabled:   boolEnv("KUBESAGE_K8S_ENABLED", false),
			Kubeconfig: getenv("KUBESAGE_K8S_KUBECONFIG", ""),
		},
		Prometheus: PrometheusConfig{
			Enabled: boolEnv("KUBESAGE_PROM_ENABLED", false),
			Addr:    getenv("KUBESAGE_PROM_ADDR", "http://localhost:9090"),
		},
		Loki: LokiConfig{
			Enabled: boolEnv("KUBESAGE_LOKI_ENABLED", false),
			Addr:    getenv("KUBESAGE_LOKI_ADDR", "http://localhost:3100"),
		},

		Postgres: PostgresConfig{DSN: getenv("KUBESAGE_PG_DSN", "")},
		Redis:    RedisConfig{Addr: getenv("KUBESAGE_REDIS_ADDR", "")},
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// validate 做最低限度的合法性检查。骨架阶段很宽松：只校验非空和取值范围。
func (c Config) validate() error {
	switch c.Env {
	case "dev", "prod", "test":
	default:
		return fmt.Errorf("invalid KUBESAGE_ENV %q (want dev/prod/test)", c.Env)
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid KUBESAGE_LOG_LEVEL %q", c.LogLevel)
	}
	if c.HTTPAddr == "" {
		return fmt.Errorf("KUBESAGE_HTTP_ADDR must not be empty")
	}
	return nil
}

// SLogLevel 把配置中的日志级别字符串转换为 slog.Level。
func (c Config) SLogLevel() slog.Level {
	switch c.LogLevel {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// getenv 读取环境变量，缺省时返回 def。
func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// boolEnv 宽松地解析布尔环境变量。
// 接受：true/false/1/0/yes/no/on/off（大小写不敏感）。其余视为默认值。
func boolEnv(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return def
	}
}
