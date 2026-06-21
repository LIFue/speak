// Package migration 负责数据库 schema 的初始化与版本演进。
package migration

import (
	"context"
	"database/sql"
	"fmt"
)

// Migrate 在首次启动时自动建表；后续启动则跳过已存在的表。
//
// 使用 IF NOT EXISTS 使迁移可重复执行，保持幂等。
// ctx 为 nil 时使用 context.Background()，避免调用方误传 nil 导致 panic。
func Migrate(ctx context.Context, db *sql.DB) error {
	if ctx == nil {
		ctx = context.Background()
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS model_configs (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			name       TEXT    NOT NULL,
			provider   TEXT    NOT NULL,
			base_url   TEXT    NOT NULL,
			model      TEXT    NOT NULL,
			api_key    TEXT    NOT NULL DEFAULT '',
			is_default INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS word_stats (
			word            TEXT PRIMARY KEY,
			query_count     INTEGER NOT NULL DEFAULT 0,
			last_queried_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS query_history (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			input_text      TEXT NOT NULL,
			input_type      TEXT NOT NULL,
			direction       TEXT NOT NULL,
			result_json     TEXT NOT NULL DEFAULT '',
			model_config_id INTEGER NOT NULL DEFAULT 0,
			created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE INDEX IF NOT EXISTS idx_query_history_created_at ON query_history(created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_word_stats_query_count ON word_stats(query_count DESC, last_queried_at DESC);`,
	}

	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("执行迁移语句失败: %w", err)
		}
	}
	return nil
}
