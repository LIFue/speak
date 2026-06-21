// Package repository 封装 SQLite 数据访问。
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/glm-impl/backend/internal/model"
)

// ErrNotFound 表示按主键或唯一约束查询时未命中。
var ErrNotFound = errors.New("记录不存在")

// ModelConfigRepo 负责模型配置的持久化。
type ModelConfigRepo struct {
	db *sql.DB
}

// NewModelConfigRepo 构造一个 ModelConfigRepo。
func NewModelConfigRepo(db *sql.DB) *ModelConfigRepo {
	return &ModelConfigRepo{db: db}
}

// List 返回全部模型配置，默认配置排在最前。
func (r *ModelConfigRepo) List(ctx context.Context) ([]model.ModelConfig, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, provider, base_url, model, api_key, is_default, created_at, updated_at
		FROM model_configs
		ORDER BY is_default DESC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("查询模型配置列表失败: %w", err)
	}
	defer rows.Close()

	var items []model.ModelConfig
	for rows.Next() {
		var c model.ModelConfig
		var isDefault int
		if err := rows.Scan(&c.ID, &c.Name, &c.Provider, &c.BaseURL, &c.Model, &c.APIKey, &isDefault, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("扫描模型配置行失败: %w", err)
		}
		c.IsDefault = isDefault != 0
		c.APIKeySet = c.APIKey != ""
		items = append(items, c)
	}
	return items, rows.Err()
}

// Get 按主键返回单个模型配置（包含 API Key 明文，仅供后端内部使用）。
func (r *ModelConfigRepo) Get(ctx context.Context, id int64) (model.ModelConfig, error) {
	var c model.ModelConfig
	var isDefault int
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, provider, base_url, model, api_key, is_default, created_at, updated_at
		FROM model_configs
		WHERE id = ?
	`, id).Scan(&c.ID, &c.Name, &c.Provider, &c.BaseURL, &c.Model, &c.APIKey, &isDefault, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ModelConfig{}, ErrNotFound
	}
	if err != nil {
		return model.ModelConfig{}, fmt.Errorf("查询模型配置失败: %w", err)
	}
	c.IsDefault = isDefault != 0
	c.APIKeySet = c.APIKey != ""
	return c, nil
}

// GetDefault 返回当前的默认配置；不存在时返回 ErrNotFound。
func (r *ModelConfigRepo) GetDefault(ctx context.Context) (model.ModelConfig, error) {
	var c model.ModelConfig
	var isDefault int
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, provider, base_url, model, api_key, is_default, created_at, updated_at
		FROM model_configs
		WHERE is_default = 1
		LIMIT 1
	`).Scan(&c.ID, &c.Name, &c.Provider, &c.BaseURL, &c.Model, &c.APIKey, &isDefault, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ModelConfig{}, ErrNotFound
	}
	if err != nil {
		return model.ModelConfig{}, fmt.Errorf("查询默认模型配置失败: %w", err)
	}
	c.IsDefault = isDefault != 0
	c.APIKeySet = c.APIKey != ""
	return c, nil
}

// Create 新增一条模型配置。
//
// 如果 isDefault 为 true，则同时把其它配置置为非默认，保证全表至多一个默认。
func (r *ModelConfigRepo) Create(ctx context.Context, c model.ModelConfig) (model.ModelConfig, error) {
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO model_configs (name, provider, base_url, model, api_key, is_default, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, c.Name, string(c.Provider), c.BaseURL, c.Model, c.APIKey, boolToInt(c.IsDefault), now, now)
	if err != nil {
		return model.ModelConfig{}, fmt.Errorf("新增模型配置失败: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.ModelConfig{}, fmt.Errorf("获取新增 id 失败: %w", err)
	}
	c.ID = id
	c.CreatedAt = now
	c.UpdatedAt = now
	c.APIKeySet = c.APIKey != ""

	if c.IsDefault {
		if err := r.resetOthersDefault(ctx, id); err != nil {
			return model.ModelConfig{}, err
		}
	}
	return c, nil
}

// Update 更新一条模型配置。
//
// 若 updateAPIKey 为 false，则保留数据库中已有的 API Key（编辑时常用）。
func (r *ModelConfigRepo) Update(ctx context.Context, id int64, c model.ModelConfig, updateAPIKey bool) (model.ModelConfig, error) {
	now := time.Now().UTC()
	var (
		res sql.Result
		err error
	)
	if updateAPIKey {
		res, err = r.db.ExecContext(ctx, `
			UPDATE model_configs
			SET name = ?, provider = ?, base_url = ?, model = ?, api_key = ?, updated_at = ?
			WHERE id = ?
		`, c.Name, string(c.Provider), c.BaseURL, c.Model, c.APIKey, now, id)
	} else {
		res, err = r.db.ExecContext(ctx, `
			UPDATE model_configs
			SET name = ?, provider = ?, base_url = ?, model = ?, updated_at = ?
			WHERE id = ?
		`, c.Name, string(c.Provider), c.BaseURL, c.Model, now, id)
	}
	if err != nil {
		return model.ModelConfig{}, fmt.Errorf("更新模型配置失败: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return model.ModelConfig{}, ErrNotFound
	}
	return r.Get(ctx, id)
}

// Delete 删除一条模型配置。
func (r *ModelConfigRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM model_configs WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("删除模型配置失败: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

// SetDefault 把指定配置置为默认，并把其余配置全部置为非默认。
func (r *ModelConfigRepo) SetDefault(ctx context.Context, id int64) error {
	if _, err := r.Get(ctx, id); err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `UPDATE model_configs SET is_default = 0, updated_at = ?`, time.Now().UTC()); err != nil {
		return fmt.Errorf("重置默认配置失败: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE model_configs SET is_default = 1, updated_at = ? WHERE id = ?`, time.Now().UTC(), id); err != nil {
		return fmt.Errorf("设置默认配置失败: %w", err)
	}
	return tx.Commit()
}

func (r *ModelConfigRepo) resetOthersDefault(ctx context.Context, keepID int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE model_configs SET is_default = 0 WHERE id <> ?`, keepID)
	if err != nil {
		return fmt.Errorf("重置其它默认配置失败: %w", err)
	}
	return nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
