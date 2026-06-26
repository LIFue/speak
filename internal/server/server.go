// Package server 组装依赖并暴露路由注册入口。
package server

import (
	"context"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/lifue/Speak/internal/handler"
	"github.com/lifue/Speak/internal/llm"
	"github.com/lifue/Speak/internal/migration"
	"github.com/lifue/Speak/internal/repository"
	"github.com/lifue/Speak/internal/service"
	"github.com/lifue/Speak/web"

	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

// Deps 装配服务器所需的全部依赖。
type Deps struct {
	DBPath      string
	FrontDir    string // 前端构建产物目录，可选；存在时覆盖内嵌资源（便于本地调试）
	AllowOrigin string // CORS 允许来源，默认 *
}

// New 构造 gin 引擎并完成依赖注入与路由注册。
func New(deps Deps) (*gin.Engine, *sql.DB, error) {
	if deps.DBPath == "" {
		deps.DBPath = "data/speak.db"
	}

	db, err := openDB(deps.DBPath)
	if err != nil {
		return nil, nil, err
	}

	if err := migration.Migrate(context.Background(), db); err != nil {
		return nil, nil, err
	}

	// repository
	configRepo := repository.NewModelConfigRepo(db)
	wordRepo := repository.NewWordStatRepo(db)
	historyRepo := repository.NewQueryHistoryRepo(db)

	// llm
	client := llm.New(&http.Client{Timeout: 0}) // 超时由 ctx 控制；保留默认 client

	// service
	configSvc := service.NewConfigService(configRepo, client)
	learnSvc := service.NewLearnService(historyRepo, wordRepo, configRepo, client)
	statsSvc := service.NewStatsService(wordRepo, historyRepo)

	api := handler.NewAPI(configSvc, learnSvc, statsSvc)

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())

	// CORS：本地工具，默认放行全部来源。
	allowOrigin := deps.AllowOrigin
	if allowOrigin == "" {
		allowOrigin = "*"
	}
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{allowOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		AllowCredentials: false,
	}))

	registerRoutes(r, api)

	// 静态资源：默认使用内嵌前端（go:embed）；若指定 FrontDir 且存在则改用磁盘目录。
	var staticFS http.FileSystem = http.FS(web.DistFS())
	if deps.FrontDir != "" {
		if _, err := os.Stat(deps.FrontDir); err == nil {
			staticFS = http.Dir(deps.FrontDir)
		}
	}
	registerStatic(r, staticFS)

	return r, db, nil
}

// openDB 打开 SQLite，启用外键并设置忙等待。
func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path+"?_fk=1&_busy_timeout=5000")
	if err != nil {
		return nil, err
	}
	// 验证连通。
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

// registerRoutes 注册 API 路由。
func registerRoutes(r *gin.Engine, api *handler.API) {
	apiGroup := r.Group("/api")
	{
		apiGroup.GET("/health", api.Health)

		// 模型配置
		cfg := apiGroup.Group("/model-configs")
		{
			cfg.GET("", api.ListConfigs)
			cfg.POST("", api.CreateConfig)
			cfg.PUT("/:id", api.UpdateConfig)
			cfg.DELETE("/:id", api.DeleteConfig)
			cfg.POST("/:id/default", api.SetDefaultConfig)
			cfg.POST("/:id/test", api.TestConfig)
		}

		// 学习
		learn := apiGroup.Group("/learn")
		{
			learn.POST("/en-to-zh", api.EnToZh)
			learn.POST("/zh-to-en", api.ZhToEn)
		}

		// 单词
		apiGroup.GET("/words", api.TopWords)
		apiGroup.GET("/words/:word", api.GetWordDetail)

		// 历史
		apiGroup.GET("/history", api.RecentHistory)
	}
}

// registerStatic 挂载前端 SPA 静态资源。
//
// 未命中 API 路由的 GET 请求按以下顺序处理：
//  1. 尝试从 fsys 读取请求路径；命中文件则直接返回。
//  2. 否则回退到 index.html（SPA 前端路由由客户端处理）。
//  3. 非 GET 或 /api 下的未命中请求返回 JSON 404。
func registerStatic(r *gin.Engine, fsys http.FileSystem) {
	fileServer := http.FileServer(fsys)
	r.NoRoute(func(c *gin.Context) {
		// /api 下的未命中请求返回 JSON，避免泄露前端文件。
		if len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api" {
			c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
			return
		}
		if c.Request.Method != http.MethodGet {
			c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
			return
		}

		// 命中具体文件（如 /assets/index-<hash>.js、/favicon.svg）直接返回。
		if f, err := fsys.Open(c.Request.URL.Path); err == nil {
			info, infoErr := f.Stat()
			_ = f.Close()
			if infoErr == nil && !info.IsDir() {
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
		}

		// SPA fallback：未命中的路径返回 index.html。
		indexReq := c.Request.Clone(c.Request.Context())
		indexReq.URL.Path = "/"
		fileServer.ServeHTTP(c.Writer, indexReq)
	})
}
