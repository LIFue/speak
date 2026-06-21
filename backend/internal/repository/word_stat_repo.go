package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/glm-impl/backend/internal/model"
)

// WordStatRepo 负责单词查询统计的持久化。
type WordStatRepo struct {
	db *sql.DB
}

// NewWordStatRepo 构造一个 WordStatRepo。
func NewWordStatRepo(db *sql.DB) *WordStatRepo {
	return &WordStatRepo{db: db}
}

// Increment 对指定单词的查询次数 +1，并刷新最近查询时间。
// 不存在时插入新记录（UPSERT）。
func (r *WordStatRepo) Increment(ctx context.Context, word string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO word_stats (word, query_count, last_queried_at, created_at, updated_at)
		VALUES (?, 1, ?, ?, ?)
		ON CONFLICT(word) DO UPDATE SET
			query_count = query_count + 1,
			last_queried_at = excluded.last_queried_at,
			updated_at = excluded.updated_at
	`, word, now, now, now)
	if err != nil {
		return fmt.Errorf("累加单词查询次数失败: %w", err)
	}
	return nil
}

// Get 返回指定单词的统计记录。
func (r *WordStatRepo) Get(ctx context.Context, word string) (model.WordStat, error) {
	var ws model.WordStat
	err := r.db.QueryRowContext(ctx, `
		SELECT word, query_count, last_queried_at, created_at, updated_at
		FROM word_stats
		WHERE word = ?
	`, word).Scan(&ws.Word, &ws.QueryCount, &ws.LastQueriedAt, &ws.CreatedAt, &ws.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.WordStat{}, ErrNotFound
		}
		return model.WordStat{}, fmt.Errorf("查询单词统计失败: %w", err)
	}
	return ws, nil
}

// ListTop 按 query_count DESC, last_queried_at DESC 返回前 limit 条。
func (r *WordStatRepo) ListTop(ctx context.Context, limit int) ([]model.WordStat, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT word, query_count, last_queried_at, created_at, updated_at
		FROM word_stats
		ORDER BY query_count DESC, last_queried_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("查询单词排行失败: %w", err)
	}
	defer rows.Close()

	var items []model.WordStat
	for rows.Next() {
		var ws model.WordStat
		if err := rows.Scan(&ws.Word, &ws.QueryCount, &ws.LastQueriedAt, &ws.CreatedAt, &ws.UpdatedAt); err != nil {
			return nil, fmt.Errorf("扫描单词统计行失败: %w", err)
		}
		items = append(items, ws)
	}
	return items, rows.Err()
}
