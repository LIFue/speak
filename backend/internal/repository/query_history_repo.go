package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/glm-impl/backend/internal/model"
)

// QueryHistoryRepo 负责查询历史的持久化。
type QueryHistoryRepo struct {
	db *sql.DB
}

// NewQueryHistoryRepo 构造一个 QueryHistoryRepo。
func NewQueryHistoryRepo(db *sql.DB) *QueryHistoryRepo {
	return &QueryHistoryRepo{db: db}
}

// Create 写入一条查询历史记录，返回带主键的记录。
func (r *QueryHistoryRepo) Create(ctx context.Context, h model.QueryHistory) (model.QueryHistory, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO query_history (input_text, input_type, direction, result_json, model_config_id, created_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, h.InputText, string(h.InputType), string(h.Direction), h.ResultJSON, h.ModelConfigID)
	if err != nil {
		return model.QueryHistory{}, fmt.Errorf("写入查询历史失败: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.QueryHistory{}, fmt.Errorf("获取历史 id 失败: %w", err)
	}
	h.ID = id
	return h, nil
}

// FindLatestWordResult 返回指定单词最近一次结构化结果 JSON。
// 用于"同词再查时复用最近一次结果"。
//
// 排序以 id DESC 为主（自增主键天然反映写入顺序），避免 created_at
// 在同秒写入时因秒级精度导致顺序不确定。
func (r *QueryHistoryRepo) FindLatestWordResult(ctx context.Context, word string) (model.QueryHistory, error) {
	var h model.QueryHistory
	err := r.db.QueryRowContext(ctx, `
		SELECT id, input_text, input_type, direction, result_json, model_config_id, created_at
		FROM query_history
		WHERE input_type = ? AND input_text = ?
		ORDER BY id DESC
		LIMIT 1
	`, string(model.InputTypeWord), word).Scan(&h.ID, &h.InputText, &h.InputType, &h.Direction, &h.ResultJSON, &h.ModelConfigID, &h.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.QueryHistory{}, ErrNotFound
		}
		return model.QueryHistory{}, fmt.Errorf("查询单词最近结果失败: %w", err)
	}
	return h, nil
}

// List 返回最近的 limit 条历史，按 id DESC 排序（自增 id 反映写入顺序，
// 避免 created_at 秒级精度在同秒写入时的顺序不确定）。
func (r *QueryHistoryRepo) List(ctx context.Context, limit int) ([]model.QueryHistory, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, input_text, input_type, direction, result_json, model_config_id, created_at
		FROM query_history
		ORDER BY id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("查询历史列表失败: %w", err)
	}
	defer rows.Close()

	var items []model.QueryHistory
	for rows.Next() {
		var h model.QueryHistory
		if err := rows.Scan(&h.ID, &h.InputText, &h.InputType, &h.Direction, &h.ResultJSON, &h.ModelConfigID, &h.CreatedAt); err != nil {
			return nil, fmt.Errorf("扫描历史行失败: %w", err)
		}
		items = append(items, h)
	}
	return items, rows.Err()
}
