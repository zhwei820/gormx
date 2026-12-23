package gorm

import (
	"context"
	"reflect"

	"gorm.io/gorm/clause"
)

// Assoc works on the R records associated with one owner.
type Assoc[M, R any] struct {
	db *DB
	// owners is a *M, *[]M or *[]*M.
	owners   any
	name     string
	unscoped bool
}

// Of returns the association of owner, which must have its primary key set.
func (rel Relation[M, R]) Of(db *DB, owner *M) Assoc[M, R] {
	return Assoc[M, R]{db: db, owners: owner, name: rel.path}
}

// OfAll returns the association of several owners; Append and Replace pair the i-th value with the i-th owner.
func (rel Relation[M, R]) OfAll(db *DB, owners *[]M) Assoc[M, R] {
	return Assoc[M, R]{db: db, owners: owners, name: rel.path}
}

// OfAllPtr is OfAll for a slice of pointers.
func (rel Relation[M, R]) OfAllPtr(db *DB, owners *[]*M) Assoc[M, R] {
	return Assoc[M, R]{db: db, owners: owners, name: rel.path}
}

// Unscoped makes Delete, Replace and Clear delete associated records instead of unlinking them.
func (a Assoc[M, R]) Unscoped() Assoc[M, R] {
	a.unscoped = true
	return a
}

func (a Assoc[M, R]) association(ctx context.Context, conds ...Cond[R]) *assocMode {
	tx := a.db.Session(&Session{NewDB: true, Context: ctx}).model(a.owners)
	if a.unscoped {
		tx = tx.unscoped()
	}
	if es := exprs(resolver{db: tx, main: reflect.TypeFor[R]()}, conds); len(es) > 0 {
		tx = tx.where(clause.And(es...))
	}
	return tx.association(a.name)
}

func slicesToAny[R any](perOwner [][]*R) []any {
	out := make([]any, len(perOwner))
	for i, v := range perOwner {
		out[i] = v
	}
	return out
}

func ptrsToAny[R any](vals []*R) []any {
	out := make([]any, len(vals))
	for i, v := range vals {
		out[i] = v
	}
	return out
}

// Find loads the associated records matching conds.
func (a Assoc[M, R]) Find(ctx context.Context, conds ...Cond[R]) ([]R, error) {
	assoc := a.association(ctx)
	var out []R
	if assoc.Error != nil {
		return out, assoc.Error
	}
	r := resolver{db: assoc.DB, main: reflect.TypeFor[R]()}
	var args []any
	if es := exprs(r, conds); len(es) > 0 {
		args = []any{clause.And(es...)}
	}
	err := assoc.find(&out, args...)
	return out, err
}

// Append links vals to the owner, creating those without a primary key; their keys are filled in.
func (a Assoc[M, R]) Append(ctx context.Context, vals ...*R) error {
	return a.association(ctx).appendValues(ptrsToAny(vals)...)
}

// AppendEach is Append for owners from OfAll / OfAllPtr: perOwner[i] is appended to the i-th owner.
func (a Assoc[M, R]) AppendEach(ctx context.Context, perOwner ...[]*R) error {
	return a.association(ctx).appendValues(slicesToAny(perOwner)...)
}

// Replace makes vals the only associated records.
func (a Assoc[M, R]) Replace(ctx context.Context, vals ...*R) error {
	return a.association(ctx).replace(ptrsToAny(vals)...)
}

// ReplaceEach is Replace for owners from OfAll / OfAllPtr: perOwner[i] replaces the records of the i-th owner.
func (a Assoc[M, R]) ReplaceEach(ctx context.Context, perOwner ...[]*R) error {
	return a.association(ctx).replace(slicesToAny(perOwner)...)
}

// Delete unlinks vals from the owner, or deletes them when Unscoped.
func (a Assoc[M, R]) Delete(ctx context.Context, vals ...*R) error {
	return a.association(ctx).delete(ptrsToAny(vals)...)
}

// Clear unlinks every associated record.
func (a Assoc[M, R]) Clear(ctx context.Context) error {
	return a.association(ctx).clear()
}

// Count counts the associated records matching conds.
func (a Assoc[M, R]) Count(ctx context.Context, conds ...Cond[R]) (int64, error) {
	assoc := a.association(ctx, conds...)
	n := assoc.count()
	return n, assoc.Error
}

func (rel Relation[M, R]) op(build func(r resolver) clause.Association) Assign[M] {
	return Assign[M]{assoc: func(r resolver) clause.Association {
		a := build(resolver{db: r.db, main: reflect.TypeFor[R]()})
		a.Association = rel.path
		return a
	}}
}

// Create, passed to Set, creates one R from sets for every matched owner.
func (rel Relation[M, R]) Create(sets ...Assign[R]) Assign[M] {
	return rel.op(func(r resolver) clause.Association {
		assigns, _ := assignments(r, sets)
		return clause.Association{Type: clause.OpCreate, Set: assigns}
	})
}

// CreateValues, passed to Set, appends vals to every matched owner.
func (rel Relation[M, R]) CreateValues(vals ...R) Assign[M] {
	return rel.op(func(resolver) clause.Association {
		values := make([]any, len(vals))
		for i := range vals {
			v := vals[i]
			values[i] = &v
		}
		return clause.Association{Type: clause.OpCreate, Values: values}
	})
}

// Unlink, passed to Set, unlinks the associated records matching conds from every matched owner.
func (rel Relation[M, R]) Unlink(conds ...Cond[R]) Assign[M] {
	return rel.op(func(r resolver) clause.Association {
		return clause.Association{Type: clause.OpUnlink, Conditions: exprs(r, conds)}
	})
}

// Delete, passed to Set, deletes the associated records matching conds.
func (rel Relation[M, R]) Delete(conds ...Cond[R]) Assign[M] {
	return rel.op(func(r resolver) clause.Association {
		return clause.Association{Type: clause.OpDelete, Conditions: exprs(r, conds)}
	})
}

// Update, passed to Set, updates the associated records matching conds.
func (rel Relation[M, R]) Update(sets []Assign[R], conds ...Cond[R]) Assign[M] {
	return rel.op(func(r resolver) clause.Association {
		assigns, _ := assignments(r, sets)
		return clause.Association{Type: clause.OpUpdate, Set: assigns, Conditions: exprs(r, conds)}
	})
}

// SetupJoinTable makes the many2many relation rel use JT as its join table model.
func SetupJoinTable[M, R, JT any](db *DB, rel Relation[M, R]) error {
	return db.setupJoinTable(new(M), rel.path, new(JT))
}
