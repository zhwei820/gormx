package gorm

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"

	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// colRef names a struct field of a model by its gorm bind name, e.g. "Name" or "Embedded.Name".
type colRef struct {
	model reflect.Type
	bind  string
}

// Column is a column of model M whose Go type has been erased; Select, Group, Omit and Distinct take it.
type Column[M any] struct {
	ref colRef
}

// Name is the column's Go field path, e.g. "Name" or "Embedded.Name".
func (c Column[M]) Name() string { return c.ref.bind }

// Field is a column of model M holding Go values of type V.
type Field[M, V any] struct {
	Column[M]
}

// Col returns the column of the field that sel points at, e.g. Col(func(u *User) *string { return &u.Name }).
// It panics when sel does not return a field of M; call it when declaring package-level columns.
// sel is called on a zero M, so fields reached through an embedded pointer need ColNamed.
func Col[M, V any](sel func(*M) *V) Field[M, V] {
	return Field[M, V]{Column[M]{ref: colRef{model: reflect.TypeFor[M](), bind: selectorPath(sel, false)}}}
}

// ColNamed returns the column of the field at path, a Go field name or a dotted path through embedded structs.
// It panics when the field does not exist or is not of type V.
func ColNamed[M, V any](path string) Field[M, V] {
	t := reflect.TypeFor[M]()
	for _, name := range strings.Split(path, ".") {
		for t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		f, ok := t.FieldByName(name)
		if !ok {
			panic(fmt.Sprintf("gorm: %s has no field %s", reflect.TypeFor[M](), path))
		}
		t = f.Type
	}
	if t != reflect.TypeFor[V]() {
		panic(fmt.Sprintf("gorm: field %s of %s is %s, not %s", path, reflect.TypeFor[M](), t, reflect.TypeFor[V]()))
	}
	return Field[M, V]{Column[M]{ref: colRef{model: reflect.TypeFor[M](), bind: path}}}
}

// selectorPath finds the field sel points at by its offset and type, and returns its dotted Go path.
func selectorPath[M, V any](sel func(*M) *V, relation bool) string {
	m := new(M)
	p := sel(m)
	base, target := uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(p))
	if p == nil || target < base || target >= base+unsafe.Sizeof(*m) {
		panic(fmt.Sprintf("gorm: selector for %s must return the address of one of its fields", reflect.TypeFor[M]()))
	}
	fields, ok := fieldAt(reflect.TypeFor[M](), target-base, reflect.TypeFor[V]())
	if !ok {
		panic(fmt.Sprintf("gorm: selector for %s does not return a field of type %s", reflect.TypeFor[M](), reflect.TypeFor[V]()))
	}
	names := make([]string, 0, len(fields))
	for i, f := range fields {
		// bind names include anonymous embedded structs; relation names are promoted past them
		if relation && f.Anonymous && i < len(fields)-1 {
			continue
		}
		names = append(names, f.Name)
	}
	return strings.Join(names, ".")
}

func fieldAt(t reflect.Type, offset uintptr, want reflect.Type) ([]reflect.StructField, bool) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if offset < f.Offset || offset >= f.Offset+f.Type.Size() {
			continue
		}
		if offset == f.Offset && f.Type == want {
			return []reflect.StructField{f}, true
		}
		if f.Type.Kind() == reflect.Struct {
			if sub, ok := fieldAt(f.Type, offset-f.Offset, want); ok {
				return append([]reflect.StructField{f}, sub...), true
			}
		}
	}
	return nil, false
}

// resolver turns column references into SQL columns for one statement.
type resolver struct {
	db *DB
	// main is the statement's model; its columns are qualified with the current table.
	main reflect.Type
	// aliases qualifies the columns of joined models.
	aliases map[reflect.Type]string
}

func (db *DB) schemaOf(model reflect.Type) (*schema.Schema, error) {
	return schema.Parse(reflect.New(model).Interface(), &db.cacheStore.schemas, db.NamingStrategy)
}

// value is v as bound to c's column: a field with a serializer binds its serialized form, as a struct value would.
func (r resolver) value(c colRef, v any) any {
	f := r.field(c)
	if f == nil || f.Serializer == nil {
		return v
	}
	if rv := reflect.ValueOf(v); !rv.IsValid() || (rv.Kind() == reflect.Pointer && rv.IsNil()) {
		return v
	}
	ctx := r.db.Statement.Context
	model := reflect.New(c.model).Elem()
	if err := f.Set(ctx, model, v); err != nil {
		r.db.AddError(err)
		return v
	}
	sv, _ := f.ValueOf(ctx, model)
	return sv
}

func (r resolver) field(c colRef) *schema.Field {
	s, err := r.db.schemaOf(c.model)
	if err != nil {
		r.db.AddError(err)
		return nil
	}
	f := s.FieldsByBindName[c.bind]
	if f == nil || f.DBName == "" {
		r.db.AddError(fmt.Errorf("%w: %s.%s has no column", ErrInvalidField, s.Name, c.bind))
		return nil
	}
	return f
}

// column returns the table-qualified column, for conditions and ordering.
func (r resolver) column(c colRef) clause.Column {
	f := r.field(c)
	if f == nil {
		return clause.Column{Name: c.bind}
	}
	table := clause.CurrentTable
	if alias, ok := r.aliases[c.model]; ok {
		table = alias
	} else if c.model != r.main {
		table = f.Schema.Table
	}
	return clause.Column{Table: table, Name: f.DBName}
}

// name returns the bare column name, for assignments and select lists.
func (r resolver) name(c colRef) string {
	if f := r.field(c); f != nil {
		return f.DBName
	}
	return c.bind
}

func (r resolver) with(model reflect.Type, alias string) resolver {
	aliases := make(map[reflect.Type]string, len(r.aliases)+1)
	for k, v := range r.aliases {
		aliases[k] = v
	}
	aliases[model] = alias
	return resolver{db: r.db, main: r.main, aliases: aliases}
}

// Cond is a condition on model M.
type Cond[M any] struct {
	build func(resolver) clause.Expression
}

func (c Cond[M]) expr(r resolver) clause.Expression { return c.build(r) }

func exprs[M any](r resolver, conds []Cond[M]) []clause.Expression {
	out := make([]clause.Expression, 0, len(conds))
	for _, c := range conds {
		if e := c.build(r); e != nil {
			out = append(out, e)
		}
	}
	return out
}

func (f Field[M, V]) cond(build func(col clause.Column, val func(V) any) clause.Expression) Cond[M] {
	return Cond[M]{build: func(r resolver) clause.Expression {
		return build(r.column(f.ref), func(v V) any { return r.value(f.ref, v) })
	}}
}

// Eq is `f = v`; a nil v is `f IS NULL`.
func (f Field[M, V]) Eq(v V) Cond[M] {
	return f.cond(func(col clause.Column, val func(V) any) clause.Expression {
		return clause.Eq{Column: col, Value: val(v)}
	})
}

// Neq is `f <> v`; a nil v is `f IS NOT NULL`.
func (f Field[M, V]) Neq(v V) Cond[M] {
	return f.cond(func(col clause.Column, val func(V) any) clause.Expression {
		return clause.Neq{Column: col, Value: val(v)}
	})
}

func (f Field[M, V]) Gt(v V) Cond[M] {
	return f.cond(func(col clause.Column, val func(V) any) clause.Expression {
		return clause.Gt{Column: col, Value: val(v)}
	})
}

func (f Field[M, V]) Gte(v V) Cond[M] {
	return f.cond(func(col clause.Column, val func(V) any) clause.Expression {
		return clause.Gte{Column: col, Value: val(v)}
	})
}

func (f Field[M, V]) Lt(v V) Cond[M] {
	return f.cond(func(col clause.Column, val func(V) any) clause.Expression {
		return clause.Lt{Column: col, Value: val(v)}
	})
}

func (f Field[M, V]) Lte(v V) Cond[M] {
	return f.cond(func(col clause.Column, val func(V) any) clause.Expression {
		return clause.Lte{Column: col, Value: val(v)}
	})
}

func (f Field[M, V]) Between(lo, hi V) Cond[M] {
	return f.cond(func(col clause.Column, val func(V) any) clause.Expression {
		return clause.Expr{SQL: "? BETWEEN ? AND ?", Vars: []any{col, val(lo), val(hi)}}
	})
}

// In is `f IN (vs...)`; with no values it matches nothing.
func (f Field[M, V]) In(vs ...V) Cond[M] {
	return f.cond(func(col clause.Column, val func(V) any) clause.Expression {
		return clause.IN{Column: col, Values: mapAny(vs, val)}
	})
}

func (f Field[M, V]) NotIn(vs ...V) Cond[M] {
	return f.cond(func(col clause.Column, val func(V) any) clause.Expression {
		return clause.Not(clause.IN{Column: col, Values: mapAny(vs, val)})
	})
}

func (f Field[M, V]) IsNull() Cond[M] {
	return f.cond(func(col clause.Column, _ func(V) any) clause.Expression { return clause.Eq{Column: col, Value: nil} })
}

func (f Field[M, V]) IsNotNull() Cond[M] {
	return f.cond(func(col clause.Column, _ func(V) any) clause.Expression { return clause.Neq{Column: col, Value: nil} })
}

func mapAny[V any](vs []V, f func(V) any) []any {
	out := make([]any, len(vs))
	for i, v := range vs {
		out[i] = f(v)
	}
	return out
}

func toAny[V any](vs []V) []any {
	out := make([]any, len(vs))
	for i, v := range vs {
		out[i] = v
	}
	return out
}

// Like is `f LIKE pattern`.
func Like[M any, V ~string](f Field[M, V], pattern V) Cond[M] {
	return f.cond(func(col clause.Column, _ func(V) any) clause.Expression {
		return clause.Like{Column: col, Value: pattern}
	})
}

// NotLike is `f NOT LIKE pattern`.
func NotLike[M any, V ~string](f Field[M, V], pattern V) Cond[M] {
	return f.cond(func(col clause.Column, _ func(V) any) clause.Expression {
		return clause.Not(clause.Like{Column: col, Value: pattern})
	})
}

func colCond[M, V any](a, b Field[M, V], build func(col clause.Column, other clause.Column) clause.Expression) Cond[M] {
	return Cond[M]{build: func(r resolver) clause.Expression { return build(r.column(a.ref), r.column(b.ref)) }}
}

// EqCol is `a = b` for two columns of the same Go type.
func EqCol[M, V any](a, b Field[M, V]) Cond[M] {
	return colCond(a, b, func(x, y clause.Column) clause.Expression { return clause.Eq{Column: x, Value: y} })
}

// NeqCol is `a <> b`.
func NeqCol[M, V any](a, b Field[M, V]) Cond[M] {
	return colCond(a, b, func(x, y clause.Column) clause.Expression { return clause.Neq{Column: x, Value: y} })
}

// GtCol is `a > b`.
func GtCol[M, V any](a, b Field[M, V]) Cond[M] {
	return colCond(a, b, func(x, y clause.Column) clause.Expression { return clause.Gt{Column: x, Value: y} })
}

// LtCol is `a < b`.
func LtCol[M, V any](a, b Field[M, V]) Cond[M] {
	return colCond(a, b, func(x, y clause.Column) clause.Expression { return clause.Lt{Column: x, Value: y} })
}

// And joins conditions with AND.
func And[M any](conds ...Cond[M]) Cond[M] {
	return Cond[M]{build: func(r resolver) clause.Expression { return clause.And(exprs(r, conds)...) }}
}

// Or joins conditions with OR; Or(c) is c.
func Or[M any](conds ...Cond[M]) Cond[M] {
	return Cond[M]{build: func(r resolver) clause.Expression {
		es := exprs(r, conds)
		if len(es) == 1 {
			return es[0]
		}
		return clause.Or(es...)
	}}
}

// Not negates the conjunction of conds: Not(a, b) is NOT (a AND b).
func Not[M any](conds ...Cond[M]) Cond[M] {
	return Cond[M]{build: func(r resolver) clause.Expression {
		e := clause.And(exprs(r, conds)...)
		if and, ok := e.(clause.AndConditions); ok && len(and.Exprs) > 1 {
			// clause.Not would negate each condition separately
			return clause.NotConditions{Exprs: []clause.Expression{and}}
		}
		if e == nil {
			return nil
		}
		return clause.Not(e)
	}}
}

// SQL is a raw SQL condition with the same placeholders, named arguments and subqueries as WhereRaw.
func SQL[M any](sql string, args ...any) Cond[M] {
	return Cond[M]{build: func(r resolver) clause.Expression {
		return clause.And(r.db.Statement.BuildCondition(sql, args...)...)
	}}
}

// Match matches the non-zero fields of obj, or with columns given, exactly those columns.
func Match[M any](obj M, columns ...Column[M]) Cond[M] {
	return Cond[M]{build: func(r resolver) clause.Expression {
		args := make([]any, 0, len(columns))
		for _, c := range columns {
			args = append(args, c.ref.bind)
		}
		return clause.And(r.db.Statement.BuildCondition(&obj, args...)...)
	}}
}

// PK matches rows whose primary key is one of values.
func PK[M any](values ...any) Cond[M] {
	return Cond[M]{build: func(resolver) clause.Expression {
		if len(values) == 1 {
			return clause.Eq{Column: clause.PrimaryColumn, Value: values[0]}
		}
		return clause.IN{Column: clause.PrimaryColumn, Values: values}
	}}
}

// Order is an ORDER BY item of model M.
type Order[M any] struct {
	build func(resolver) clause.OrderByColumn
}

func (f Field[M, V]) Asc() Order[M] {
	return Order[M]{build: func(r resolver) clause.OrderByColumn { return clause.OrderByColumn{Column: r.column(f.ref)} }}
}

func (f Field[M, V]) Desc() Order[M] {
	return Order[M]{build: func(r resolver) clause.OrderByColumn {
		return clause.OrderByColumn{Column: r.column(f.ref), Desc: true}
	}}
}

// Assign is a SET item of model M, or an operation on one of its associations.
type Assign[M any] struct {
	set   func(resolver) clause.Assignment
	assoc func(resolver) clause.Association
}

// Set assigns v to f.
func (f Field[M, V]) Set(v V) Assign[M] {
	return Assign[M]{set: func(r resolver) clause.Assignment {
		return clause.Assignment{Column: clause.Column{Name: r.name(f.ref)}, Value: r.value(f.ref, v)}
	}}
}

// SetExpr assigns a SQL expression to f, e.g. f.SetExpr("? + 1", col).
func (f Field[M, V]) SetExpr(sql string, args ...any) Assign[M] {
	return Assign[M]{set: func(r resolver) clause.Assignment {
		return clause.Assignment{Column: clause.Column{Name: r.name(f.ref)}, Value: Expr(sql, args...)}
	}}
}

func assignments[M any](r resolver, sets []Assign[M]) (assigns []clause.Assignment, assocOps []clause.Association) {
	for _, s := range sets {
		if s.assoc != nil {
			assocOps = append(assocOps, s.assoc(r))
		} else if s.set != nil {
			assigns = append(assigns, s.set(r))
		}
	}
	return assigns, assocOps
}

func assignMap(assigns []clause.Assignment) map[string]any {
	m := make(map[string]any, len(assigns))
	for _, a := range assigns {
		m[a.Column.Name] = a.Value
	}
	return m
}

// Relation is the association field of M that holds R values.
type Relation[M, R any] struct {
	path string
}

// Rel is the relation stored in a struct field of type R.
func Rel[M, R any](sel func(*M) *R) Relation[M, R] {
	return Relation[M, R]{path: selectorPath(sel, true)}
}

// RelPtr is the relation stored in a field of type *R.
func RelPtr[M, R any](sel func(*M) **R) Relation[M, R] {
	return Relation[M, R]{path: selectorPath(sel, true)}
}

// RelMany is the relation stored in a field of type []R.
func RelMany[M, R any](sel func(*M) *[]R) Relation[M, R] {
	return Relation[M, R]{path: selectorPath(sel, true)}
}

// RelManyPtr is the relation stored in a field of type []*R.
func RelManyPtr[M, R any](sel func(*M) *[]*R) Relation[M, R] {
	return Relation[M, R]{path: selectorPath(sel, true)}
}

// RelNamed is the relation named by field, for fields Rel cannot reach.
func RelNamed[M, R any](field string) Relation[M, R] {
	return Relation[M, R]{path: field}
}

// Then is the nested relation from M through R to S, e.g. Then(UserManager, UserCompany) is "Manager.Company".
func Then[M, R, S any](first Relation[M, R], next Relation[R, S]) Relation[M, S] {
	return Relation[M, S]{path: first.path + "." + next.path}
}

// Name is the association path, as used by the callbacks and Statement.Joins.
func (rel Relation[M, R]) Name() string { return rel.path }
