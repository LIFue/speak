package handler_test

import (
	"database/sql"
	"testing"

	"github.com/glm-impl/backend/internal/migration"

	_ "github.com/mattn/go-sqlite3"
)

// openMemory 打开一个共享内存 SQLite，单连接，完成迁移。
func openMemory() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "file::memory:?cache=shared&_fk=1")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// memoryDB 返回迁移完成的内存库，并在测试结束后关闭。
func memoryDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := openMemory()
	if err != nil {
		t.Fatalf("打开内存库失败: %v", err)
	}
	if err := migration.Migrate(nil, db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
