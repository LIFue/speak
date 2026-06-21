// Package server 组装依赖并暴露路由注册入口。
package server

import (
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/glm-impl/backend/internal/handler"
	"github.com/glm-impl/backend/internal/llm"
	"github.com/glm-impl/backend/internal/migration"
	"github.com/glm-impl/backend/internal/repository"
	"github.com/glm-impl/backend/internal/service"

	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

// Deps 装配服务器所需的全部依赖。
type Deps struct {
	DBPath    string
	FrontDir  string // 前端构建产物目录，可选；存在时挂载静态资源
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

	if err := migration.Migrate(nil, db); err != nil {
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

	// 可选：挂载前端静态资源（生产构建后使用）。
	if deps.FrontDir != "" {
		if _, err := os.Stat(deps.FrontDir); err == nil {
			registerStatic(r, deps.FrontDir)
		}
	}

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
func registerStatic(r *gin.Engine, dir string) {
	r.Use(func(c *gin.Context) {
		// API 路径不走静态。
		if len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api" {
			c.Next()
			return
		}
		c.Next()
	})
	r.Static("/assets", dir+"/assets")
	r.StaticFile("/favicon.ico", dir+"/favicon.ico")
	// SPA fallback：未匹配的 GET 返回 index.html。
	r.NoRoute(func(c *gin.Context) {
		if c.Request.Method != http.MethodGet {
			c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
			return
		}
		c.File(dir + "/index.html")
	})
}
