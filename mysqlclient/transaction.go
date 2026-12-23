package mysqlclient

import (
	"context"

	"gorm.io/gorm"
)

// Tx the database transaction interface
type Tx interface {
	// Begin begin a transaction
	Begin() Tx
	// Rollback rollback a transaction
	Rollback() Tx
	// Commit commit a transaction
	Commit() Tx
	// Gorm get gorm.DB
	Gorm() *gorm.DB
	// Error get error
	Error() error
	// WithContext set context
	WithContext(ctx context.Context) Tx
	// Value get value from context
	Value(key interface{}) interface{}
	// Transaction transaction a function
	Transaction(func(Tx) error) error
	// CreateOne create a record
	CreateOne(ctx context.Context, record interface{}) error
	// CreateOneOmitAssociations create a record omit associations
	CreateOneOmitAssociations(ctx context.Context, record interface{}) error
	// Count count records
	Count(ctx context.Context, model interface{}, conditions Conditions) (int64, error)
	// IsInTransaction check if in transaction
	IsInTransaction() bool
	// Take take one record
	Take(ctx context.Context, model interface{}, conditions Conditions) error
	// Find find records
	Find(ctx context.Context, slice interface{}, conditions Conditions) error
	// Lock for update
	Lock(ctx context.Context, locker Locker) error
	// Update update a record with conditions
	Update(ctx context.Context, model interface{}, conditions Conditions, updates map[string]interface{}) (rowsAffected int64, err error)
}
