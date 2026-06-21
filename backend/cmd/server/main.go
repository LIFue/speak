// Command speak-backend 启动英文学习工具后端服务。
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/glm-impl/backend/internal/server"
)

func main() {
	addr := os.Getenv("SPEAK_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	dbPath := os.Getenv("SPEAK_DB")
	if dbPath == "" {
		dbPath = "data/speak.db"
	}
	frontDir := os.Getenv("SPEAK_FRONTEND")
	allowOrigin := os.Getenv("SPEAK_CORS_ORIGIN")

	// 确保 data 目录存在。
	if dbPath != "" {
		if dir := "data"; dbPath != "" {
			_ = os.MkdirAll(dir, 0o755)
		}
	}

	r, db, err := server.New(server.Deps{
		DBPath:      dbPath,
		FrontDir:    frontDir,
		AllowOrigin: allowOrigin,
	})
	if err != nil {
		log.Fatalf("初始化服务器失败: %v", err)
	}
	defer db.Close()

	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 优雅退出。
	go func() {
		log.Printf("英文学习工具后端已启动：http://localhost%s", addr)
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
