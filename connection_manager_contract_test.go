package sqlx_locks

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSqlxConnectionManager_SharePoolContract(t *testing.T) {
	db := testSqlxDB(t)
	cm := NewSqlxConnectionManager(db)
	ctx := context.Background()

	first, err := cm.Take(ctx)
	require.NoError(t, err)
	require.NotNil(t, first)
	second, err := cm.Take(ctx)
	require.NoError(t, err)
	assert.Same(t, first, second, "Take 必须返回同一个共享池句柄")

	require.NoError(t, cm.Return(ctx, first))
	require.NoError(t, first.PingContext(ctx))
	require.NoError(t, cm.Shutdown(ctx))
	require.NoError(t, first.PingContext(ctx))
}

// nil *sqlx.DB 必须报错而不是把 nil 句柄交回上层。
func TestSqlxConnectionManager_NilDB(t *testing.T) {
	cm := NewSqlxConnectionManager(nil)
	got, err := cm.Take(context.Background())
	require.Error(t, err)
	assert.Nil(t, got)
}
