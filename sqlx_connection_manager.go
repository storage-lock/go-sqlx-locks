package sqlx_locks

import (
	"context"
	"fmt"
	"database/sql"
	"github.com/jmoiron/sqlx"
	"github.com/storage-lock/go-storage"
)

// SqlxConnectionManager 从sqlx（https://github.com/jmoiron/sqlx）中复用数据库连接，如果当前项目是引入的sqlx的话则可以与其复用数据库连接资源
//
// 单测见 sqlx_coverage_test.go（构造函数/Take/Return/Shutdown、nil DB 翻空与端到端加解锁）。
type SqlxConnectionManager struct {
	db *sqlx.DB
}

var _ storage.ConnectionManager[*sql.DB] = &SqlxConnectionManager{}

func NewSqlxConnectionManager(db *sqlx.DB) *SqlxConnectionManager {
	return &SqlxConnectionManager{
		db: db,
	}
}

const SqlxConnectionManagerName = "sqlx-connection-manager"

func (x *SqlxConnectionManager) Name() string {
	return SqlxConnectionManagerName
}

func (x *SqlxConnectionManager) Take(ctx context.Context) (*sql.DB, error) {
	// nil 守卫：nil sqlx.DB 在这里只取字段不会 panic，但会交回 nil *sql.DB，
	// 上层 QueryContext 直接段错误。这里提前报错。
	if x.db == nil {
		return nil, fmt.Errorf("sqlx connection manager: sqlx.DB is nil")
	}
	return x.db.DB, nil
}

func (x *SqlxConnectionManager) Return(ctx context.Context, db *sql.DB) error {
	return nil
}

// Shutdown 不关闭 sqlx 的连接池：sqlx.DB 由调用方创建并持有（应用自己的数据库句柄），
// 连接管理器只是借用者。在此 Close 会连累应用里其它复用同一个 sqlx.DB 的代码，
// 而本仓的 Storage 已经先于它关闭（StorageLockFactory.Shutdown 先关 Storage 再关管理器）。
// 与 gorm/xorm 连接管理器保持同一语义：借用不释放。
func (x *SqlxConnectionManager) Shutdown(ctx context.Context) error {
	return nil
}
