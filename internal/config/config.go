// Package config 负责加载运行时服务配置。
//
// 配置来源优先级（高 → 低）：
//  1. 环境变量：SPEAK_ADDR / SPEAK_DB / SPEAK_CORS_ORIGIN / SPEAK_FRONTEND / GIN_MODE
//  2. 配置文件（默认 config.yaml，可通过 -config 覆盖）
//  3. 内置默认值
//
// 注意：本包仅处理进程启动参数（监听地址、DB 路径等）。用户在 UI 中配置的
// LLM 供应商信息（API Key、模型名等）属于业务数据，存储在 SQLite 中，
// 由 internal/service 与 internal/repository 负责，与本包无关。
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// DefaultConfigPath 是未显式指定 -config 时的默认配置文件路径。
const DefaultConfigPath = "config.yaml"

// Config 是完整的运行时服务配置。
type Config struct {
	Server  ServerConfig `yaml:"server"`
	GinMode string       `yaml:"gin_mode"` // 空 → server 层回退为 release
}

// ServerConfig 承载服务器相关的启动参数。
type ServerConfig struct {
	Addr        string `yaml:"addr"`         // HTTP 监听地址
	DB          string `yaml:"db"`           // SQLite 数据库路径
	CORSOrigin  string `yaml:"cors_origin"`  // CORS 允许来源
	FrontendDir string `yaml:"frontend_dir"` // 前端磁盘目录（覆盖内嵌资源，本地调试用）
}

// defaultConfig 返回内置默认值，作为配置加载的底。
func defaultConfig() Config {
	return Config{
		Server: ServerConfig{
			Addr:       ":8080",
			DB:         "data/speak.db",
			CORSOrigin: "*",
		},
	}
}

// Load 按优先级合并配置并返回结果。
//
// path 为空时不读取文件，仅用默认值 + 环境变量；path 非空但文件不存在视为
// 错误（避免静默忽略用户在 -config 中笔误的路径）。
func Load(path string) (Config, error) {
	cfg := defaultConfig()

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				return Config{}, fmt.Errorf("配置文件不存在: %s", path)
			}
			return Config{}, fmt.Errorf("读取配置文件失败: %w", err)
		}
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("解析配置文件失败: %w", err)
		}
	}

	applyEnvOverrides(&cfg)
	return cfg, nil
}

// applyEnvOverrides 用环境变量覆盖配置（仅当变量存在且非空时）。
func applyEnvOverrides(cfg *Config) {
	if v, ok := os.LookupEnv("SPEAK_ADDR"); ok && v != "" {
		cfg.Server.Addr = v
	}
	if v, ok := os.LookupEnv("SPEAK_DB"); ok && v != "" {
		cfg.Server.DB = v
	}
	if v, ok := os.LookupEnv("SPEAK_CORS_ORIGIN"); ok && v != "" {
		cfg.Server.CORSOrigin = v
	}
	if v, ok := os.LookupEnv("SPEAK_FRONTEND"); ok && v != "" {
		cfg.Server.FrontendDir = v
	}
	if v, ok := os.LookupEnv("GIN_MODE"); ok && v != "" {
		cfg.GinMode = v
	}
}
