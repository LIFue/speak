package repository_test

import (
	"database/sql"
	"testing"

	"github.com/glm-impl/backend/internal/migration"

	_ "github.com/mattn/go-sqlite3"
)

// newTestDB 返回一个内存中的 SQLite 并完成迁移。
//
// ?cache=shared 让 :memory: 在多连接下仍可共享同一个内存库；
// 配合 SetMaxOpenConns(1) 避免写锁竞争。
func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", "file::memory:?cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("打开内存库失败: %v", err)
	}
	db.SetMaxOpenConns(1)
	if err := migration.Migrate(nil, db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
