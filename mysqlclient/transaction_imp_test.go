package mysqlclient

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type txOrder struct {
	ID     uint64 `gorm:"primaryKey"`
	UserID string
	Status int
	Items  []txItem `gorm:"foreignKey:OrderID"`
}

type txItem struct {
	ID      uint64 `gorm:"primaryKey"`
	OrderID uint64
}

type txOrderLocker struct {
	id    uint64
	model txOrder
}

func (l *txOrderLocker) LockConditioner() *Conditioner { return NewConditioner().EqID(l.id) }
func (l *txOrderLocker) LockModel() interface{}        { return &l.model }

func newSqliteDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "tx.db")), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&txOrder{}, &txItem{}))
	return db
}

func Test_TxImpReadWrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tx := NewTxImp(newSqliteDB(t))

	require.NoError(t, tx.CreateOne(ctx, &txOrder{ID: 1, UserID: "a", Items: []txItem{{ID: 1}}}))
	require.NoError(t, tx.CreateOneOmitAssociations(ctx, &txOrder{ID: 2, UserID: "a", Items: []txItem{{ID: 2}}}))
	require.NoError(t, tx.CreateOne(ctx, &txOrder{ID: 3, UserID: "b"}))

	items, err := tx.Count(ctx, &txItem{}, NewConditioner())
	require.NoError(t, err)
	require.EqualValues(t, 1, items)

	orders, err := tx.Count(ctx, &txOrder{}, NewConditioner().EqUserID("a"))
	require.NoError(t, err)
	require.EqualValues(t, 2, orders)

	affected, err := tx.Update(ctx, &txOrder{}, NewConditioner().EqUserID("a").EqID(2), map[string]interface{}{"status": 7})
	require.NoError(t, err)
	require.EqualValues(t, 1, affected)

	var one txOrder
	require.NoError(t, tx.Take(ctx, &one, NewConditioner().EqStatus(7)))
	require.EqualValues(t, 2, one.ID)
	require.Error(t, tx.Take(ctx, &txOrder{}, NewConditioner().EqID(99)))

	var list []txOrder
	require.NoError(t, tx.Find(ctx, &list, NewConditioner().NotIn("id", 1).OrderByColumn("id", true).Pager(PagerImp{Limit: 1, Offset: 1})))
	require.Len(t, list, 1)
	require.EqualValues(t, 2, list[0].ID)

	_, err = tx.Update(ctx, &txOrder{}, NewConditioner(), map[string]interface{}{"status": 9})
	require.Error(t, err, "an update without conditions must be refused")
}

func Test_TxImpTransaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tx := NewTxImp(newSqliteDB(t))
	require.ErrorIs(t, tx.Lock(ctx, &txOrderLocker{id: 1}), ErrLockNotInTransaction)

	require.NoError(t, tx.Transaction(func(tx Tx) error {
		require.True(t, tx.IsInTransaction())
		return tx.CreateOne(ctx, &txOrder{ID: 1, UserID: "a"})
	}))

	require.Error(t, tx.Transaction(func(tx Tx) error {
		if err := tx.CreateOne(ctx, &txOrder{ID: 2}); err != nil {
			return err
		}
		return errors.New("roll back")
	}))

	count, err := tx.Count(ctx, &txOrder{}, NewConditioner())
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
}

func Test_TxImpLockSQL(t *testing.T) {
	t.Parallel()
	tx := newSqliteDB(t).Begin()
	defer tx.Rollback()
	var sql string
	require.NoError(t, tx.Callback().Query().After("gorm:query").Register("capture", func(db *gorm.DB) {
		sql = db.Statement.SQL.String()
	}))
	// sqlite has no FOR UPDATE, so only the generated conditions are checked
	require.Error(t, NewTxImp(tx).Lock(context.Background(), &txOrderLocker{id: 5}))
	require.Contains(t, sql, "`id` = ?")
}

func Test_Paging(t *testing.T) {
	t.Parallel()
	db := newSqliteDB(t)
	for i := range 5 {
		require.NoError(t, ops.Create(db, &txOrder{ID: uint64(i + 1)}).Error)
	}
	for _, scope := range []func(*gorm.DB) *gorm.DB{PagerImp{Limit: 2, Offset: 3}.GormPage, PaginationFunc(3, 2)} {
		var got []txOrder
		require.NoError(t, ops.Find(db.Scopes(scope), &got).Error)
		require.Len(t, got, 2)
		require.EqualValues(t, 4, got[0].ID)
	}
}

func Test_checkDBStructure(t *testing.T) {
	t.Parallel()
	db := newSqliteDB(t)
	checkDBStructure(db, &txOrder{})
	var count int64
	require.NoError(t, ops.Count(ops.Model(db, &txOrder{}), &count).Error)
	require.Zero(t, count, "the probe row must be rolled back")

	type missingTable struct{ ID uint64 }
	require.Panics(t, func() { checkDBStructure(db, &missingTable{}) })
}
