package sqlx_locks

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/jmoiron/sqlx"
	sqldb_storage "github.com/storage-lock/go-sqldb-storage"
	"github.com/storage-lock/go-storage"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
)

type SqlxLockFactory struct {
	db *sqlx.DB
	*storage_lock_factory.StorageLockFactory[*sql.DB]
}

func NewSqlxLockFactory(db *sqlx.DB) (*SqlxLockFactory, error) {
	return NewSqlxLockFactoryWithOptions(context.Background(), db, nil)
}

// NewSqlxLockFactoryWithOptions 与 NewSqlxLockFactory 相同，额外透传底层 Storage
// 的可选参数。
//
// T4 底座审查：本包装结构体只有 *sqlx.DB，没有地方放 TimeProvider，于是经由
// sqldb_storage 建出来的 Storage 只能用数据库服务端时钟。需要换 NTP
// （多机/容器时钟漂移）或想统一时间口径时用本入口。
// storageOptions 可为 nil（等价于 NewSqlxLockFactory）。
func NewSqlxLockFactoryWithOptions(ctx context.Context, db *sqlx.DB, storageOptions *sqldb_storage.SqlDbStorageOptions) (*SqlxLockFactory, error) {
	if db == nil {
		return nil, fmt.Errorf("db can not nil")
	}

	connectionManager := NewSqlxConnectionManager(db)

	s, err := CreateStorageForSqlxDbWithOptions(ctx, db, connectionManager, storageOptions)
	if err != nil {
		return nil, err
	}

	factory := storage_lock_factory.NewStorageLockFactory[*sql.DB](s, connectionManager)

	return &SqlxLockFactory{
		db:                 db,
		StorageLockFactory: factory,
	}, nil
}

// CreateStorageForSqlxDb 尝试从sqlx创建Storage
func CreateStorageForSqlxDb(db *sqlx.DB, connectionManager storage.ConnectionManager[*sql.DB]) (storage.Storage, error) {
	return CreateStorageForSqlxDbWithOptions(context.Background(), db, connectionManager, nil)
}

// CreateStorageForSqlxDbWithOptions 同 CreateStorageForSqlxDb，可透传 Storage 可选参数。
func CreateStorageForSqlxDbWithOptions(ctx context.Context, db *sqlx.DB, connectionManager storage.ConnectionManager[*sql.DB], storageOptions *sqldb_storage.SqlDbStorageOptions) (storage.Storage, error) {
	// 导出入口：调用方可能直接传 nil（本函数会用 db.Name()/db.DB 等字段，nil 时 panic）
	if db == nil {
		return nil, fmt.Errorf("db can not nil")
	}

	// 先尝试根据驱动名称创建
	s, err := sqldb_storage.NewStorageByDriverNameWithOptions(ctx, db.DriverName(), connectionManager, storageOptions)
	if s != nil && err == nil {
		return s, nil
	}

	// 再然后根据识别出来的名称创建
	return sqldb_storage.NewStorageBySqlDbWithOptions(ctx, db.DB, connectionManager, storageOptions)
}
