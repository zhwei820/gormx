package mysqlclient

import (
	"context"

	"gitlab.matrixport.com/base/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// TxImp implements the Tx interface for database transactions.
type TxImp struct {
	gorm *gorm.DB
}

// NewTxImp new a transaction
func NewTxImp(db *gorm.DB) Tx {
	return &TxImp{gorm: db}
}

// Begin begin a transaction
func (txDB *TxImp) Begin() Tx {
	return &TxImp{gorm: txDB.gorm.Begin()}
}

// Rollback rollback a transaction
func (txDB *TxImp) Rollback() Tx {
	if txDB.gorm.Error != nil {
		return txDB
	}
	return &TxImp{gorm: txDB.gorm.Rollback()}
}

// Commit commit a transaction
func (txDB *TxImp) Commit() Tx {
	if txDB.gorm.Error != nil {
		return txDB
	}
	return &TxImp{gorm: txDB.gorm.Commit()}
}

// Error get error
func (txDB *TxImp) Error() error {
	return errors.V2MysqlErr(txDB.gorm.Error)
}

// WithContext set context
func (txDB *TxImp) WithContext(ctx context.Context) Tx {
	if ctx == nil {
		ctx = context.Background()
	}
	return &TxImp{gorm: txDB.gorm.WithContext(ctx)}
}

// Value get value from context
func (txDB *TxImp) Value(key interface{}) interface{} {
	return txDB.gorm.Statement.Context.Value(key)
}

func (txDB *TxImp) Gorm() *gorm.DB {
	return txDB.gorm
}

// CreateOne create a record
func (txDB *TxImp) CreateOne(ctx context.Context, record interface{}) error {
	err := ops.Create(txDB.gorm.WithContext(ctx), record).Error
	return errors.Annotate(errors.V2MysqlErr(err), "")
}

// CreateOneOmitAssociations create a record omit associations
func (txDB *TxImp) CreateOneOmitAssociations(ctx context.Context, record interface{}) error {
	err := ops.Create(ops.Omit(txDB.gorm.WithContext(ctx), clause.Associations), record).Error
	return errors.Annotate(errors.V2MysqlErr(err), "")
}

// Count count records
func (txDB *TxImp) Count(ctx context.Context, model interface{}, conditions Conditions) (int64, error) {
	var count int64
	err := ops.Count(ops.Model(txDB.gorm.WithContext(ctx), model).Clauses(conditions.GormConditions()...), &count).Error
	if err != nil {
		return 0, errors.Annotate(errors.V2MysqlErr(err), "")
	}
	return count, nil
}

// Take take one record
func (txDB *TxImp) Take(ctx context.Context, model interface{}, conditions Conditions) error {
	err := ops.Take(txDB.gorm.WithContext(ctx).Clauses(conditions.GormConditions()...), model).Error
	return errors.Annotate(errors.V2MysqlErr(err), "")
}

// Find find records
func (txDB *TxImp) Find(ctx context.Context, slice interface{}, conditions Conditions) error {
	err := ops.Find(txDB.gorm.WithContext(ctx).Clauses(conditions.GormConditions()...), slice).Error
	return errors.Annotate(errors.V2MysqlErr(err), "")
}

// IsInTransaction check if in transaction, gorm.DB.Transaction's form of judgment
func (txDB *TxImp) IsInTransaction() bool {
	if commiter, ok := txDB.gorm.Statement.ConnPool.(gorm.TxCommitter); !ok || commiter == nil {
		return false
	}
	return true
}

// Lock lock a record
func (txDB *TxImp) Lock(ctx context.Context, locker Locker) error {
	if commiter, ok := txDB.gorm.Statement.ConnPool.(gorm.TxCommitter); !ok || commiter == nil {
		return errors.Annotate(ErrLockNotInTransaction, "")
	}

	query := txDB.gorm.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Clauses(locker.LockConditioner().GormConditions()...)
	err := ops.Take(query, locker.LockModel()).Error
	return errors.Annotate(errors.V2MysqlErr(err), "")
}

// Update update a record with conditions
func (txDB *TxImp) Update(ctx context.Context, model interface{}, conditions Conditions,
	updates map[string]interface{},
) (rowsAffected int64, err error) {
	if model == nil {
		return 0, errors.Annotate(ErrUpdateModelIsNil, "")
	}
	query := ops.Omit(ops.Model(txDB.gorm.WithContext(ctx), model), clause.Associations).Clauses(conditions.GormConditions()...)
	result := ops.Updates(query, updates)
	return result.RowsAffected, errors.Annotate(errors.V2MysqlErr(result.Error), "")
}

// Transaction transaction a function
func (txDB *TxImp) Transaction(fn func(Tx) error) (err error) {
	panicked := true
	thisTx := txDB.Begin()
	defer func() {
		if panicked || err != nil {
			thisTx.Rollback()
		}
	}()
	if err = thisTx.Error(); err == nil {
		err = fn(thisTx)
	}

	if err == nil {
		err = thisTx.Commit().Error()
	}
	panicked = false
	return errors.Annotate(err, "")
}
