// Package handler 实现 HTTP handler，负责参数绑定、调用 service、统一响应。
package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/glm-impl/backend/internal/repository"
	"github.com/glm-impl/backend/internal/service"
)

// API 是所有 handler 的聚合容器，注入各 service。
type API struct {
	Config *service.ConfigService
	Learn  *service.LearnService
	Stats  *service.StatsService
}

// NewAPI 构造 API。
func NewAPI(cfg *service.ConfigService, learn *service.LearnService, stats *service.StatsService) *API {
	return &API{Config: cfg, Learn: learn, Stats: stats}
}

// ---- 通用响应 ----

// envelope 是统一响应信封。
type envelope struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func ok(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, envelope{Code: 0, Message: "ok", Data: data})
}

// fail 根据 error 类型选择合适的 HTTP 状态码。
func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, envelope{Code: 404, Message: err.Error()})
	case isBadRequest(err):
		c.JSON(http.StatusBadRequest, envelope{Code: 400, Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, envelope{Code: 500, Message: err.Error()})
	}
}

// isBadRequest 判断是否为参数类错误。
func isBadRequest(err error) bool {
	msg := err.Error()
	lower := strings.ToLower(msg)
	for _, k := range []string{"不能为空", "必须是", "binding", "provider", "api_key", "输入"} {
		if strings.Contains(lower, strings.ToLower(k)) {
			return true
		}
	}
	return false
}

// ---- 健康检查 ----

// Health 健康检查。
func (a *API) Health(c *gin.Context) {
	ok(c, gin.H{"status": "up"})
}

// ---- 模型配置 ----

// ListConfigs 获取配置列表。
func (a *API) ListConfigs(c *gin.Context) {
	items, err := a.Config.List(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, items)
}

// CreateConfig 新增配置。
func (a *API) CreateConfig(c *gin.Context) {
	var in service.ConfigInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, err)
		return
	}
	created, err := a.Config.Create(c.Request.Context(), in)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, created)
}

// UpdateConfig 更新配置。
func (a *API) UpdateConfig(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		fail(c, err)
		return
	}
	var in service.ConfigInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, err)
		return
	}
	updated, err := a.Config.Update(c.Request.Context(), id, in)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, updated)
}

// DeleteConfig 删除配置。
func (a *API) DeleteConfig(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		fail(c, err)
		return
	}
	if err := a.Config.Delete(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": id})
}

// SetDefaultConfig 设置默认配置。
func (a *API) SetDefaultConfig(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		fail(c, err)
		return
	}
	if err := a.Config.SetDefault(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": id})
}

// TestConfig 测试指定配置是否可用。
func (a *API) TestConfig(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		fail(c, err)
		return
	}
	res, err := a.Config.Test(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, res)
}

// ---- 学习 ----

// EnToZh 英文转中文。
func (a *API) EnToZh(c *gin.Context) {
	var req service.EnToZhRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	// 默认开启缓存复用。
	if req.UseCache == false && req.ModelConfigID == 0 {
		// 仅当未显式指定时保持默认 true 行为；这里允许 false。
	}
	res, err := a.Learn.EnToZh(c.Request.Context(), req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, res)
}

// ZhToEn 中文转英文。
func (a *API) ZhToEn(c *gin.Context) {
	var req service.ZhToEnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, err)
		return
	}
	res, err := a.Learn.ZhToEn(c.Request.Context(), req)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, res)
}

// GetWordDetail 获取指定单词的最近一次结构化结果。
func (a *API) GetWordDetail(c *gin.Context) {
	word := strings.TrimSpace(c.Param("word"))
	if word == "" {
		fail(c, errors.New("单词不能为空"))
		return
	}
	res, err := a.Learn.GetWordDetail(c.Request.Context(), word)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, res)
}

// ---- 排行与历史 ----

// TopWords 单词排行。
func (a *API) TopWords(c *gin.Context) {
	limit := parseLimit(c, 50)
	items, err := a.Stats.TopWords(c.Request.Context(), limit)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, items)
}

// RecentHistory 查询历史。
func (a *API) RecentHistory(c *gin.Context) {
	limit := parseLimit(c, 50)
	items, err := a.Stats.RecentHistory(c.Request.Context(), limit)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, items)
}

// ---- 工具 ----

func parseID(c *gin.Context) (int64, error) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("无效的 id")
	}
	return id, nil
}

func parseLimit(c *gin.Context, def int) int {
	s := c.Query("limit")
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return def
	}
	return n
}
