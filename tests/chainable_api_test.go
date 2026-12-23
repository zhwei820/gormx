package tests

import (
	"context"
	"reflect"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type chainUser struct {
	ID     int
	Name   string
	Age    int
	Status string
	Orders []chainOrder
}

type chainOrder struct {
	ID          int
	ChainUserID int
	State       string
}

// chainSpy is a gorm.G option that keeps the statement a typed query runs.
type chainSpy struct{ stmt *gorm.Statement }

func (s *chainSpy) ModifyStatement(stmt *gorm.Statement) { s.stmt = stmt }

func (s *chainSpy) Build(clause.Builder) {}

// newTestDB returns an in-memory DryRun DB, so typed queries build their statements without running them.
func newTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{DryRun: true})
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	return db
}

func TestChainableAPI(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	name := gorm.Col(func(u *chainUser) *string { return &u.Name })
	age := gorm.Col(func(u *chainUser) *int { return &u.Age })
	status := gorm.Col(func(u *chainUser) *string { return &u.Status })
	orders := gorm.RelMany(func(u *chainUser) *[]chainOrder { return &u.Orders })
	state := gorm.Col(func(o *chainOrder) *string { return &o.State })

	spy := &chainSpy{}
	q := gorm.G[chainUser](db, spy).
		Table("users").
		Distinct(name.Column, age.Column).
		Where(age.Eq(20)).
		Order(name.Desc()).
		Limit(10).Offset(5).
		JoinRaw("JOIN accounts ON accounts.user_id = users.id").
		Preload(orders.Preload(func(p gorm.PreloadQuery[chainOrder]) gorm.PreloadQuery[chainOrder] {
			return p.Where(state.Neq("cancelled"))
		})).
		Scopes(func(q gorm.Query[chainUser]) gorm.Query[chainUser] { return q.Where(status.Eq("ok")) }).
		Unscoped()
	q.Find(ctx)

	stmt := spy.stmt
	if stmt == nil {
		t.Fatalf("statement not captured")
	}

	// Model
	if reflect.TypeOf(stmt.Model) != reflect.TypeOf(&[]chainUser{}) {
		t.Fatalf("Model not set, got %T", stmt.Model)
	}

	// Table
	if stmt.Table != "users" {
		t.Fatalf("Table not set, got %v", stmt.Table)
	}
	if stmt.TableExpr == nil {
		t.Fatalf("TableExpr expected to be set")
	}

	// Distinct + Select
	if !stmt.Distinct {
		t.Fatalf("Distinct expected true")
	}
	if len(stmt.Selects) != 2 || stmt.Selects[0] != "name" {
		t.Fatalf("Selects expected [name age], got %v", stmt.Selects)
	}

	// Where
	c, ok := stmt.Clauses["WHERE"]
	if !ok {
		t.Fatalf("WHERE clause expected")
	}
	if where, ok := c.Expression.(clause.Where); !ok || len(where.Exprs) == 0 {
		t.Fatalf("WHERE expressions expected, got %v", c.Expression)
	}

	// Order
	if _, ok := stmt.Clauses["ORDER BY"]; !ok {
		t.Fatalf("ORDER BY clause expected")
	}

	// Limit / Offset
	if cl, ok := stmt.Clauses["LIMIT"]; !ok {
		t.Fatalf("LIMIT clause expected")
	} else {
		if limit, ok := cl.Expression.(clause.Limit); !ok || limit.Limit == nil || *limit.Limit != 10 || limit.Offset != 5 {
			t.Fatalf("LIMIT/Offset values unexpected: %v", cl.Expression)
		}
	}

	// Joins
	if len(stmt.Joins) == 0 {
		t.Fatalf("Joins expected")
	}
	if stmt.Joins[0].Name != "JOIN accounts ON accounts.user_id = users.id" {
		t.Fatalf("Join name mismatch: %v", stmt.Joins[0].Name)
	}

	// Preload: the typed conditions are passed as one func(*gorm.DB) *gorm.DB argument
	args, ok := stmt.Preloads["Orders"]
	if !ok || len(args) != 1 {
		t.Fatalf("Preload expected with args, got %v", stmt.Preloads)
	}
	if _, ok := args[0].(func(*gorm.DB) *gorm.DB); !ok {
		t.Fatalf("Preload arg expected to be a query func, got %T", args[0])
	}

	// Scopes: the scope's condition is added to WHERE
	if where := stmt.Clauses["WHERE"].Expression.(clause.Where); len(where.Exprs) != 2 {
		t.Fatalf("Scopes condition expected in WHERE, got %v", where.Exprs)
	}

	// Unscoped
	if !stmt.Unscoped {
		t.Fatalf("Unscoped expected to be true")
	}

	// Raw
	spy = &chainSpy{}
	gorm.G[chainUser](db, spy).Raw("SELECT ? as x", 1).Find(ctx)
	if spy.stmt == nil || spy.stmt.SQL.Len() == 0 {
		t.Fatalf("Raw SQL expected to be built")
	}
	if len(spy.stmt.Vars) != 1 || spy.stmt.Vars[0] != 1 {
		t.Fatalf("Raw Vars expected to contain 1, got %v", spy.stmt.Vars)
	}
}
