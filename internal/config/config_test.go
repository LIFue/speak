package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lifue/Speak/internal/config"
)

// writeYAML 向临时目录写入给定内容并返回其完整路径。
func writeYAML(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

// TestLoadDefaults 验证无配置文件、无环境变量时仅返回内置默认值。
func TestLoadDefaults(t *testing.T) {
	// 清掉可能存在的同名环境变量，确保读取到纯净的默认值。
	for _, k := range []string{"SPEAK_ADDR", "SPEAK_DB", "SPEAK_CORS_ORIGIN", "SPEAK_FRONTEND", "GIN_MODE"} {
		t.Setenv(k, "")
	}

	cfg, err := config.Load("")
	require.NoError(t, err)
	require.Equal(t, ":8080", cfg.Server.Addr)
	require.Equal(t, "data/speak.db", cfg.Server.DB)
	require.Equal(t, "*", cfg.Server.CORSOrigin)
	require.Empty(t, cfg.Server.FrontendDir)
	require.Empty(t, cfg.GinMode)
}

// TestLoadFromFile 验证配置文件能覆盖默认值。
func TestLoadFromFile(t *testing.T) {
	for _, k := range []string{"SPEAK_ADDR", "SPEAK_DB", "SPEAK_CORS_ORIGIN", "SPEAK_FRONTEND", "GIN_MODE"} {
		t.Setenv(k, "")
	}

	path := writeYAML(t, "config.yaml", `
server:
  addr: ":9999"
  db: "/var/lib/speak/test.db"
  cors_origin: "https://speak.example.com"
  frontend_dir: "./web/dist"
gin_mode: debug
`)
	cfg, err := config.Load(path)
	require.NoError(t, err)
	require.Equal(t, ":9999", cfg.Server.Addr)
	require.Equal(t, "/var/lib/speak/test.db", cfg.Server.DB)
	require.Equal(t, "https://speak.example.com", cfg.Server.CORSOrigin)
	require.Equal(t, "./web/dist", cfg.Server.FrontendDir)
	require.Equal(t, "debug", cfg.GinMode)
}

// TestLoadPartialFile 验证文件中仅指定部分字段时，其余字段保留默认值。
func TestLoadPartialFile(t *testing.T) {
	for _, k := range []string{"SPEAK_ADDR", "SPEAK_DB", "SPEAK_CORS_ORIGIN", "SPEAK_FRONTEND", "GIN_MODE"} {
		t.Setenv(k, "")
	}

	path := writeYAML(t, "config.yaml", `
server:
  addr: ":7777"
`)
	cfg, err := config.Load(path)
	require.NoError(t, err)
	require.Equal(t, ":7777", cfg.Server.Addr)
	// 未指定的字段保留默认值。
	require.Equal(t, "data/speak.db", cfg.Server.DB)
	require.Equal(t, "*", cfg.Server.CORSOrigin)
}

// TestLoadEnvOverridesFile 验证环境变量优先级高于配置文件。
func TestLoadEnvOverridesFile(t *testing.T) {
	path := writeYAML(t, "config.yaml", `
server:
  addr: ":9999"
  db: "from-file.db"
  cors_origin: "https://file.example.com"
  frontend_dir: "./from-file"
gin_mode: debug
`)
	t.Setenv("SPEAK_ADDR", ":11111")
	t.Setenv("SPEAK_DB", "from-env.db")
	t.Setenv("SPEAK_CORS_ORIGIN", "https://env.example.com")
	t.Setenv("SPEAK_FRONTEND", "./from-env")
	t.Setenv("GIN_MODE", "release")

	cfg, err := config.Load(path)
	require.NoError(t, err)
	require.Equal(t, ":11111", cfg.Server.Addr)
	require.Equal(t, "from-env.db", cfg.Server.DB)
	require.Equal(t, "https://env.example.com", cfg.Server.CORSOrigin)
	require.Equal(t, "./from-env", cfg.Server.FrontendDir)
	require.Equal(t, "release", cfg.GinMode)
}

// TestLoadEnvOverridesDefaults 验证无文件时环境变量仍能覆盖默认值。
func TestLoadEnvOverridesDefaults(t *testing.T) {
	for _, k := range []string{"SPEAK_ADDR", "SPEAK_DB", "SPEAK_CORS_ORIGIN", "SPEAK_FRONTEND", "GIN_MODE"} {
		t.Setenv(k, "")
	}
	t.Setenv("SPEAK_ADDR", ":3000")

	cfg, err := config.Load("")
	require.NoError(t, err)
	require.Equal(t, ":3000", cfg.Server.Addr)
	// 未设置的环境变量保留默认值。
	require.Equal(t, "data/speak.db", cfg.Server.DB)
}

// TestLoadEmptyEnvDoesNotOverride 验证环境变量设为空字符串时不覆盖文件值。
func TestLoadEmptyEnvDoesNotOverride(t *testing.T) {
	path := writeYAML(t, "config.yaml", `
server:
  addr: ":9999"
`)
	// 空字符串环境变量不应覆盖文件配置。
	t.Setenv("SPEAK_ADDR", "")

	cfg, err := config.Load(path)
	require.NoError(t, err)
	require.Equal(t, ":9999", cfg.Server.Addr)
}

// TestLoadMissingFileErrors 验证显式指定不存在的路径时报错。
func TestLoadMissingFileErrors(t *testing.T) {
	_, err := config.Load(filepath.Join(t.TempDir(), "nope.yaml"))
	require.Error(t, err)
}

// TestLoadInvalidYAMLErrors 验证 YAML 语法错误时报错。
func TestLoadInvalidYAMLErrors(t *testing.T) {
	path := writeYAML(t, "config.yaml", `
server:
  addr: ":8080"
   bad-indent: oops
`)
	_, err := config.Load(path)
	require.Error(t, err)
}
