// Command speak-backend 启动英文学习工具后端服务。
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/lifue/Speak/internal/config"
	"github.com/lifue/Speak/internal/server"
)

// version 由构建脚本通过 -ldflags "-X main.version=..." 注入。
var version = "dev"

func main() {
	configPath := flag.String("config", config.DefaultConfigPath, "配置文件路径")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 确保 SQLite 数据库所在目录存在（基于配置中的 DB 路径推导父目录）。
	if dir := filepath.Dir(cfg.Server.DB); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}

	r, db, err := server.New(server.Deps{
		DBPath:      cfg.Server.DB,
		FrontDir:    cfg.Server.FrontendDir,
		AllowOrigin: cfg.Server.CORSOrigin,
	})
	if err != nil {
		log.Fatalf("初始化服务器失败: %v", err)
	}
	defer db.Close()

	srv := &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 优雅退出。
	go func() {
		log.Printf("英文学习工具后端已启动：http://localhost%s", cfg.Server.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务器退出: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("正在关闭服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("强制关闭: %v", err)
	}
	log.Println("服务器已退出")
}
