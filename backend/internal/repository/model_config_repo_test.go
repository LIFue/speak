package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/glm-impl/backend/internal/model"
	"github.com/glm-impl/backend/internal/repository"
)

// TestModelConfigCRUD 覆盖新增、查询、更新、删除、API Key 掩码。
func TestModelConfigCRUD(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := repository.NewModelConfigRepo(db)

	// 初始为空。
	items, err := repo.List(ctx)
	require.NoError(t, err)
	require.Empty(t, items)

	// 新增。
	c, err := repo.Create(ctx, model.ModelConfig{
		Name:     "本地模型",
		Provider: model.ProviderOpenAICompatible,
		BaseURL:  "http://localhost:11434",
		Model:    "gpt-demo",
		APIKey:   "sk-abcdef1234567890",
	})
	require.NoError(t, err)
	require.NotZero(t, c.ID)

	// 掩码不返回明文。
	masked := c.MaskedAPIKey()
	require.NotContains(t, masked, "1234567890")
	require.NotEmpty(t, masked)

	// 查询包含明文 key（供后端内部使用）。
	got, err := repo.Get(ctx, c.ID)
	require.NoError(t, err)
	require.Equal(t, "sk-abcdef1234567890", got.APIKey)
	require.True(t, got.APIKeySet)

	// 更新（不改 key）。
	updated, err := repo.Update(ctx, c.ID, model.ModelConfig{
		Name:     "本地模型-改名",
		Provider: model.ProviderOpenAICompatible,
		BaseURL:  "http://localhost:11434",
		Model:    "gpt-demo2",
		APIKey:   "",
	}, false)
	require.NoError(t, err)
	require.Equal(t, "本地模型-改名", updated.Name)
	require.Equal(t, "gpt-demo2", updated.Model)
	// key 保留。
	require.Equal(t, "sk-abcdef1234567890", updated.APIKey)

	// 删除。
	require.NoError(t, repo.Delete(ctx, c.ID))
	_, err = repo.Get(ctx, c.ID)
	require.ErrorIs(t, err, repository.ErrNotFound)
}

// TestModelConfigDefault 验证默认配置切换：全表至多一个默认。
func TestModelConfigDefault(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := repository.NewModelConfigRepo(db)

	c1, err := repo.Create(ctx, model.ModelConfig{
		Name: "a", Provider: model.ProviderOpenAICompatible, BaseURL: "u1", Model: "m1", APIKey: "k1", IsDefault: true,
	})
	require.NoError(t, err)
	c2, err := repo.Create(ctx, model.ModelConfig{
		Name: "b", Provider: model.ProviderOpenAICompatible, BaseURL: "u2", Model: "m2", APIKey: "k2", IsDefault: true,
	})
	require.NoError(t, err)

	// 只有 c2 应为默认。
	def, err := repo.GetDefault(ctx)
	require.NoError(t, err)
	require.Equal(t, c2.ID, def.ID)

	// 切回 c1。
	require.NoError(t, repo.SetDefault(ctx, c1.ID))
	def, err = repo.GetDefault(ctx)
	require.NoError(t, err)
	require.Equal(t, c1.ID, def.ID)

	// c2 不再默认。
	c2got, err := repo.Get(ctx, c2.ID)
	require.NoError(t, err)
	require.False(t, c2got.IsDefault)

	// SetDefault 不存在的 id 报错。
	require.ErrorIs(t, repo.SetDefault(ctx, 9999), repository.ErrNotFound)
}

// TestMaskKey 覆盖不同长度的掩码逻辑。
func TestMaskKey(t *testing.T) {
	require.Equal(t, "", model.MaskKey(""))
	require.Equal(t, "****", model.MaskKey("ab"))
	require.Equal(t, "sk...ef", model.MaskKey("sk-ab-def"))       // len<=12: 前2...后2
	require.Equal(t, "sk-ab...7890", model.MaskKey("sk-abcdef1234567890")) // len>12: 前5...后4
	// 中文 rune 计数；"秘-密钥-密码" 为 8 个 rune（<=12）：前2...后2。
	require.Equal(t, "秘-...密码", model.MaskKey("秘-密钥-密码"))
}

// TestModelConfigNotFound 验证不存在时的错误。
func TestModelConfigNotFound(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := repository.NewModelConfigRepo(db)
	_, err := repo.Get(ctx, 123)
	require.True(t, errors.Is(err, repository.ErrNotFound))
}
