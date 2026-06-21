package service_test

import (
	"database/sql"
	"testing"

	"github.com/glm-impl/backend/internal/migration"

	_ "github.com/mattn/go-sqlite3"
)

// newMemoryDB 返回一个共享内存 SQLite，单连接，完成迁移。
func newMemoryDB(t *testing.T) *sql.DB {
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
