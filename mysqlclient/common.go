package mysqlclient

import (
	"gitlab.matrixport.com/base/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/internal/dbapi"
)

var ops = dbapi.Get[*gorm.DB]()

var (
	ErrLockNotInTransaction = errors.New("lock not in transaction")
	ErrUpdateModelIsNil     = errors.New("update model is nil")
)

// Conditions conditions
type Conditions interface {
	GormConditions() []clause.Expression
}

// NewConditioner new a conditioner
func NewConditioner() *Conditioner {
	return &Conditioner{}
}

// Conditioner conditioner
type Conditioner struct {
	gorm []clause.Expression
	// maybe other driver conditions
	// maybe add driver switch
}

// GormConditions return Gorm format query conditions
func (c *Conditioner) GormConditions() []clause.Expression {
	return c.gorm
}

// GormEq equal
func GormEq(column, value interface{}) clause.Expression {
	return clause.Eq{Column: column, Value: value}
}

// Eq equal
func (c *Conditioner) Eq(column, value interface{}) *Conditioner {
	c.gorm = append(c.gorm, GormEq(column, value))
	return c
}

// GormNeq not equal
func GormNeq(column, value interface{}) clause.Expression {
	return clause.Neq{Column: column, Value: value}
}

// Neq not equal
func (c *Conditioner) Neq(column, value interface{}) *Conditioner {
	c.gorm = append(c.gorm, GormNeq(column, value))
	return c
}

// GormLt less than
func GormLt(column, value interface{}) clause.Expression {
	return clause.Lt{Column: column, Value: value}
}

// Lt less than
func (c *Conditioner) Lt(column, value interface{}) *Conditioner {
	c.gorm = append(c.gorm, GormLt(column, value))
	return c
}

// GormLte less than or equal
func GormLte(column, value interface{}) clause.Expression {
	return clause.Lte{Column: column, Value: value}
}

// Lte less than or equal
func (c *Conditioner) Lte(column, value interface{}) *Conditioner {
	c.gorm = append(c.gorm, GormLte(column, value))
	return c
}

// GormGt greater than
func GormGt(column, value interface{}) clause.Expression {
	return clause.Gt{Column: column, Value: value}
}

// Gt greater than
func (c *Conditioner) Gt(column, value interface{}) *Conditioner {
	c.gorm = append(c.gorm, GormGt(column, value))
	return c
}

// GormGte greater than or equal
func GormGte(column, value interface{}) clause.Expression {
	return clause.Gte{Column: column, Value: value}
}

// Gte greater than or equal
func (c *Conditioner) Gte(column, value interface{}) *Conditioner {
	c.gorm = append(c.gorm, GormGte(column, value))
	return c
}

// GormLike like
func GormLike(column, value interface{}) clause.Expression {
	return clause.Like{Column: column, Value: value}
}

// Like like
func (c *Conditioner) Like(column, value interface{}) *Conditioner {
	c.gorm = append(c.gorm, GormLike(column, value))
	return c
}

// GormIn in
func GormIn(column interface{}, values ...interface{}) clause.Expression {
	return clause.IN{Column: column, Values: values}
}

// In in
func (c *Conditioner) In(column interface{}, values ...interface{}) *Conditioner {
	c.gorm = append(c.gorm, GormIn(column, values...))
	return c
}

// GormNotIn not in
func GormNotIn(column interface{}, values ...interface{}) clause.Expression {
	return clause.NotConditions{Exprs: []clause.Expression{GormIn(column, values...)}}
}

// NotIn not in
func (c *Conditioner) NotIn(column interface{}, values ...interface{}) *Conditioner {
	c.gorm = append(c.gorm, GormNotIn(column, values...))
	return c
}

// GormOr or
func GormOr(exprs ...clause.Expression) clause.Expression {
	return clause.Or(exprs...)
}

// Or or
func (c *Conditioner) Or(exprs ...clause.Expression) *Conditioner {
	c.gorm = append(c.gorm, GormOr(exprs...))
	return c
}

// GormAnd and
func GormAnd(exprs ...clause.Expression) clause.Expression {
	return clause.And(exprs...)
}

// And and
func (c *Conditioner) And(exprs ...clause.Expression) *Conditioner {
	c.gorm = append(c.gorm, GormAnd(exprs...))
	return c
}

// EqOrderID equal order id
func (c *Conditioner) EqOrderID(value interface{}) *Conditioner {
	return c.Eq("order_id", value)
}

// EqEntity equal entity
func (c *Conditioner) EqEntity(value interface{}) *Conditioner {
	return c.Eq("entity", value)
}

// EqBillID equal bill id
func (c *Conditioner) EqBillID(value interface{}) *Conditioner {
	return c.Eq("bill_id", value)
}

// EqUserID equal user id
func (c *Conditioner) EqUserID(value interface{}) *Conditioner {
	return c.Eq("user_id", value)
}

// EqOpType equal op type
func (c *Conditioner) EqOpType(value interface{}) *Conditioner {
	return c.Eq("op_type", value)
}

// EqType equal type
func (c *Conditioner) EqType(value interface{}) *Conditioner {
	return c.Eq("type", value)
}

// EqSerialNo equal serial no
func (c *Conditioner) EqSerialNo(value interface{}) *Conditioner {
	return c.Eq("serial_no", value)
}

// EqAccountID account_id
func (c *Conditioner) EqAccountID(value interface{}) *Conditioner {
	return c.Eq("account_id", value)
}

// EqAccountType account_type
func (c *Conditioner) EqAccountType(value interface{}) *Conditioner {
	return c.Eq("account_type", value)
}

// EqExchange exchange
func (c *Conditioner) EqExchange(value interface{}) *Conditioner {
	return c.Eq("exchange", value)
}

// EqStatus equal status
func (c *Conditioner) EqStatus(value interface{}) *Conditioner {
	return c.Eq("status", value)
}

// EqProcess equal process
func (c *Conditioner) EqProcess(value interface{}) *Conditioner {
	return c.Eq("process", value)
}

// EqID equal id
func (c *Conditioner) EqID(value interface{}) *Conditioner {
	return c.Eq("id", value)
}

// EqActive equal is active
func (c *Conditioner) EqActive(value interface{}) *Conditioner {
	return c.Eq("is_active", value)
}

// EqProductID equal product id
func (c *Conditioner) EqProductID(value interface{}) *Conditioner {
	return c.Eq("product_id", value)
}

// Pager pager
func (c *Conditioner) Pager(pager PagerImp) *Conditioner {
	cond := clause.Limit{Offset: pager.Offset}
	if pager.Limit > 0 {
		cond.Limit = &pager.Limit
	}
	c.gorm = append(c.gorm, cond)
	return c
}

// OrderByColumn order by column
func (c *Conditioner) OrderByColumn(column string, isDesc bool) *Conditioner {
	c.gorm = append(c.gorm, clause.OrderBy{Columns: []clause.OrderByColumn{{Column: clause.Column{Name: column}, Desc: isDesc}}})
	return c
}

// Locker locker
type Locker interface {
	// LockConditioner lock conditioner
	LockConditioner() *Conditioner
	// LockModel lock model
	LockModel() interface{}
}

// ExprOr or
func ExprOr(exprs ...clause.Expression) clause.Expression {
	return clause.Or(exprs...)
}

// ExprIsOrderID equal order id
func ExprIsOrderID(value interface{}) clause.Expression {
	return clause.Eq{Column: "order_id", Value: value}
}

// ExprIsEntity equal entity
func ExprIsEntity(value interface{}) clause.Expression {
	return clause.Eq{Column: "entity", Value: value}
}

// ExprIsBillID equal bill id
func ExprIsBillID(value interface{}) clause.Expression {
	return clause.Eq{Column: "bill_id", Value: value}
}

// ExprIsUserID equal user id
func ExprIsUserID(value interface{}) clause.Expression {
	return clause.Eq{Column: "user_id", Value: value}
}

// ExprIsOpType equal op type
func ExprIsOpType(value interface{}) clause.Expression {
	return clause.Eq{Column: "op_type", Value: value}
}

// ExprIsSerialNo equal serial no
func ExprIsSerialNo(value interface{}) clause.Expression {
	return clause.Eq{Column: "serial_no", Value: value}
}

// ExprIsStatus equal status
func ExprIsStatus(value interface{}) clause.Expression {
	return clause.Eq{Column: "status", Value: value}
}

// ExprStatusIn equal status
func ExprStatusIn(values ...interface{}) clause.Expression {
	return GormIn("status", values...)
}

// ExprIsProcess equal process
func ExprIsProcess(value interface{}) clause.Expression {
	return clause.Eq{Column: "process", Value: value}
}

// ExprProcessIn equal process
func ExprProcessIn(values ...interface{}) clause.Expression {
	return GormIn("process", values...)
}

// Pager pager
type Pager interface {
	GormPage(db *gorm.DB) *gorm.DB
}

// PagerImp pager
type PagerImp struct {
	Limit  int `json:"limit" form:"limit"`   // limit
	Offset int `json:"offset" form:"offset"` // offset
}

// GormPage gorm page
func (p PagerImp) GormPage(db *gorm.DB) *gorm.DB {
	if p.Limit == 0 {
		p.Limit = 10
	}
	return ops.Offset(db, p.Offset).Limit(p.Limit)
}
