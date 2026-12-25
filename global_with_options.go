package sqlx_locks

import (
	"context"

	sqldb_storage "github.com/storage-lock/go-sqldb-storage"

	"github.com/jmoiron/sqlx"
	storage_lock "github.com/storage-lock/go-storage-lock"
)

// 本包是"内嵌工厂"式封装：NewSqlxLockFactory 直接返回 *SqlxLockFactory，
// 调用方拿到工厂后可以自行 CreateLock / CreateLockWithOptions，能力本身可达。
// 缺的只是与其它 18 个 locks 仓对齐的包级便捷入口——这里补上，语义与
// NewSqlxLockFactory 完全一致（每次调用建一套 Storage + 连接管理器，不做全局缓存，
// 由调用方自己决定是否复用工厂，例如用 InitGlobalSqlxLockFactory）。

// NewSqlxLock 基于已有 *sqlx.DB 创建分布式锁（默认锁选项）。
func NewSqlxLock(ctx context.Context, db *sqlx.DB, lockId string) (*storage_lock.StorageLock, error) {
	factory, err := NewSqlxLockFactory(db)
	if err != nil {
		return nil, err
	}
	return factory.CreateLock(lockId)
}

// NewSqlxLockWithOptions 基于已有 *sqlx.DB 和锁选项创建分布式锁。
// options 可为 nil（等价于默认选项）；可用于注入 TimeProvider、修改租约等。
func NewSqlxLockWithOptions(ctx context.Context, db *sqlx.DB, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := NewSqlxLockFactory(db)
	if err != nil {
		return nil, err
	}
	return factory.CreateLockWithOptions(options)
}

// NewSqlxLockWithStorageOptions 在创建锁的同时指定底层 Storage 的可选参数。
//
// 与 NewSqlxLockWithOptions 的区别：StorageLockOptions 的 TimeProvider 只作用于
// StorageLock 自身与租约判定；Sweep/SweepStale 用的是 storage.GetTime
// （见 go-storage-lock/sweep.go），要覆盖全部时间口径必须注入到 Storage 一层。
func NewSqlxLockWithStorageOptions(ctx context.Context, db *sqlx.DB, lockId string, storageOptions *sqldb_storage.SqlDbStorageOptions, lockOptions *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := NewSqlxLockFactoryWithOptions(ctx, db, storageOptions)
	if err != nil {
		return nil, err
	}
	if lockOptions == nil {
		return factory.CreateLock(lockId)
	}
	if lockOptions.LockId == "" {
		lockOptions.LockId = lockId
	}
	return factory.CreateLockWithOptions(lockOptions)
}
