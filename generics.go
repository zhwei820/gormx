package gorm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type result struct {
	Result       sql.Result
	RowsAffected int64
	Error        error
}

func (info *result) ModifyStatement(stmt *Statement) {
	info.Result = nil
	info.RowsAffected = 0
	info.Error = nil
	stmt.Result = info
}

// Build implements clause.Expression interface
func (result) Build(clause.Builder) {
}

func WithResult() *result {
	return &result{}
}

type op func(*DB) *DB

// G starts a typed query on model M. opts are added as clauses, e.g. clause.OnConflict or WithResult().
func G[M any](db *DB, opts ...clause.Expression) Entry[M] {
	q := Query[M]{db: db, ops: make([]op, 0, 5)}
	if len(opts) > 0 {
		q.ops = append(q.ops, func(db *DB) *DB {
			return db.Clauses(opts...)
		})
	}
	return Entry[M]{q}
}

// Query is a typed, immutable query on model M; every chain method returns a new Query.
type Query[M any] struct {
	db  *DB
	ops []op
}

// Entry is the Query returned by G, which can also create rows and run raw SQL.
type Entry[M any] struct {
	Query[M]
}

func (q Query[M]) with(o op) Query[M] {
	return Query[M]{db: q.db, ops: append(slices.Clip(q.ops), o)}
}

func (q Query[M]) withResolver(f func(db *DB, r resolver) *DB) Query[M] {
	return q.with(func(db *DB) *DB { return f(db, resolver{db: db, main: reflect.TypeFor[M]()}) })
}

func (q Query[M]) apply(ctx context.Context) *DB {
	return q.applyOn(ctx, q.db.DryRun)
}

// applyOn builds the statement on a copy of q.db, keeping what was set on it (Table, Clauses, Limit, Set ...).
// shared builds on q.db's own statement instead, so that ToSQL can read it back.
func (q Query[M]) applyOn(ctx context.Context, shared bool) *DB {
	db := q.db
	if shared {
		db = db.getInstance()
		db.Statement.Context = ctx
	} else {
		// clone == 1: db starts new statements; its own may be a running one, e.g. in hooks
		db = db.Session(&Session{Context: ctx, NewDB: db.clone == 1}).getInstance()
	}

	for _, op := range q.ops {
		db = op(db)
	}
	if db.Statement.SQL.Len() > 0 && len(db.Statement.Clauses) > 0 {
		db.AddError(errors.New("gorm: clauses added to a Raw query are ignored; write them into its SQL"))
	}
	return db
}

// getInstance builds q as a subquery, never on a shared statement.
func (q Query[M]) getInstance() *DB {
	return q.applyOn(context.Background(), false).model(new(M)).getInstance()
}

func columnNames[M any](r resolver, cols []Column[M]) []string {
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = r.name(c.ref)
	}
	return names
}

// Raw runs sql as the query; conditions, ordering and limits added after Raw are an error, as they would be ignored.
func (e Entry[M]) Raw(sql string, values ...any) Query[M] {
	return e.with(func(db *DB) *DB {
		return db.model(new(M)).Raw(sql, values...)
	})
}

// SkipHooks skips model hooks and automatic time tracking, e.g. for Create.
func (e Entry[M]) SkipHooks() Entry[M] {
	return Entry[M]{e.Query.SkipHooks()}
}

// Exec executes raw sql.
func (e Entry[M]) Exec(ctx context.Context, sql string, values ...any) error {
	return e.apply(ctx).model(new(M)).Exec(sql, values...).Error
}

func (e Entry[M]) Table(name string) Entry[M] {
	return Entry[M]{e.Query.Table(name)}
}

// Select limits the columns read, or the columns written by Create.
func (e Entry[M]) Select(cols ...Column[M]) Entry[M] {
	return Entry[M]{e.Query.Select(cols...)}
}

// Omit excludes columns from reads and writes.
func (e Entry[M]) Omit(cols ...Column[M]) Entry[M] {
	return Entry[M]{e.Query.Omit(cols...)}
}

// OmitRaw excludes columns or associations by name, e.g. clause.Associations.
func (e Entry[M]) OmitRaw(names ...string) Entry[M] {
	return Entry[M]{e.Query.OmitRaw(names...)}
}

// SelectRaw selects by name or SQL, e.g. clause.Associations for Create.
func (e Entry[M]) SelectRaw(query string, args ...any) Entry[M] {
	return Entry[M]{e.Query.SelectRaw(query, args...)}
}

// Unscoped includes soft-deleted rows; Save and Delete then ignore deleted_at.
func (e Entry[M]) Unscoped() Entry[M] {
	return Entry[M]{e.Query.Unscoped()}
}

// Set prepares a Create or Update from assignments and association operations.
func (e Entry[M]) Set(sets ...Assign[M]) SetCreateOrUpdate[M] {
	return SetCreateOrUpdate[M]{q: e.Query, sets: sets}
}

func (e Entry[M]) Create(ctx context.Context, r *M) error {
	return e.apply(ctx).create(r).Error
}

// CreateInBatches creates *r batchSize rows per INSERT; WithResult gets the total rows affected.
func (e Entry[M]) CreateInBatches(ctx context.Context, r *[]M, batchSize int) error {
	if len(*r) == 0 {
		return ErrEmptySlice
	}
	return syncResult(e.apply(ctx).createInBatches(r, batchSize)).Error
}

// syncResult copies the final RowsAffected of an operation made of several statements into WithResult.
func syncResult(db *DB) *DB {
	if db.Statement.Result != nil && db.Error == nil {
		db.Statement.Result.RowsAffected = db.RowsAffected
	}
	return db
}

// Save updates every field of r by primary key, or creates r when it has none.
func (e Entry[M]) Save(ctx context.Context, r *M) error {
	return e.apply(ctx).save(r).Error
}

// Table queries the named table instead of the model's.
func (q Query[M]) Table(name string) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.Table(name)
	})
}

// TableExpr queries a table expression such as a subquery, e.g. TableExpr("(?) AS u", sub).
func (q Query[M]) TableExpr(sql string, args ...any) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.table(sql, args...)
	})
}

// Scopes applies reusable query fragments in order.
func (q Query[M]) Scopes(scopes ...func(Query[M]) Query[M]) Query[M] {
	for _, scope := range scopes {
		q = scope(q)
	}
	return q
}

// Clauses adds clauses such as clause.Locking or hints.
func (q Query[M]) Clauses(exprs ...clause.Expression) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.Clauses(exprs...)
	})
}

// Where adds conditions joined with AND.
func (q Query[M]) Where(conds ...Cond[M]) Query[M] {
	return q.withResolver(func(db *DB, r resolver) *DB {
		if es := exprs(r, conds); len(es) > 0 {
			return db.Clauses(clause.Where{Exprs: es})
		}
		return db
	})
}

// WhereRaw adds a raw SQL condition; args bind to ? or @name placeholders and may be subqueries.
func (q Query[M]) WhereRaw(sql string, args ...any) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.where(sql, args...)
	})
}

func (q Query[M]) Limit(limit int) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.Limit(limit)
	})
}

func (q Query[M]) Offset(offset int) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.offset(offset)
	})
}

func (q Query[M]) Order(orders ...Order[M]) Query[M] {
	return q.withResolver(func(db *DB, r resolver) *DB {
		for _, o := range orders {
			db = db.order(o.build(r))
		}
		return db
	})
}

// OrderRaw orders by raw SQL, e.g. OrderRaw("FIELD(id, ?)", ids).
func (q Query[M]) OrderRaw(sql string, args ...any) Query[M] {
	return q.with(func(db *DB) *DB {
		if len(args) == 0 {
			return db.order(sql)
		}
		return db.Clauses(clause.OrderBy{Expression: clause.Expr{SQL: sql, Vars: args, WithoutParentheses: true}})
	})
}

func (q Query[M]) Select(cols ...Column[M]) Query[M] {
	return q.withResolver(func(db *DB, r resolver) *DB {
		return db.selectFields(columnNames(r, cols))
	})
}

// SelectRaw selects raw SQL expressions, e.g. SelectRaw("name, sum(age) AS total").
func (q Query[M]) SelectRaw(query string, args ...any) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.selectFields(query, args...)
	})
}

func (q Query[M]) Omit(cols ...Column[M]) Query[M] {
	return q.withResolver(func(db *DB, r resolver) *DB {
		return db.omit(columnNames(r, cols)...)
	})
}

// OmitRaw omits by name, including association names and clause.Associations.
func (q Query[M]) OmitRaw(names ...string) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.omit(names...)
	})
}

func (q Query[M]) MapColumns(m map[string]string) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.mapColumns(m)
	})
}

// Distinct selects distinct values of cols, or distinct rows when cols is empty.
func (q Query[M]) Distinct(cols ...Column[M]) Query[M] {
	return q.withResolver(func(db *DB, r resolver) *DB {
		if len(cols) == 0 {
			return db.distinct()
		}
		return db.distinct(columnNames(r, cols))
	})
}

// DistinctRaw selects distinct raw SQL expressions.
func (q Query[M]) DistinctRaw(query string, args ...any) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.distinct(append([]any{query}, args...)...)
	})
}

func (q Query[M]) Group(cols ...Column[M]) Query[M] {
	return q.withResolver(func(db *DB, r resolver) *DB {
		columns := make([]clause.Column, len(cols))
		for i, c := range cols {
			columns[i] = r.column(c.ref)
		}
		return db.Clauses(clause.GroupBy{Columns: columns})
	})
}

// GroupRaw groups by a raw SQL expression.
func (q Query[M]) GroupRaw(expr string) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.group(expr)
	})
}

func (q Query[M]) Having(conds ...Cond[M]) Query[M] {
	return q.withResolver(func(db *DB, r resolver) *DB {
		return db.Clauses(clause.GroupBy{Having: exprs(r, conds)})
	})
}

// HavingRaw adds a raw HAVING condition.
func (q Query[M]) HavingRaw(sql string, args ...any) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.having(sql, args...)
	})
}

// Unscoped includes soft-deleted rows, and makes Delete remove rows permanently.
func (q Query[M]) Unscoped() Query[M] {
	return q.with(func(db *DB) *DB {
		return db.unscoped()
	})
}

// SkipHooks skips model hooks and automatic update time tracking.
func (q Query[M]) SkipHooks() Query[M] {
	return q.with(func(db *DB) *DB {
		db = db.getInstance()
		db.Statement.SkipHooks = true
		return db
	})
}

// JoinRaw adds a raw JOIN, e.g. JoinRaw("JOIN emails ON emails.user_id = users.id AND emails.email = ?", email).
func (q Query[M]) JoinRaw(sql string, args ...any) Query[M] {
	return q.with(func(db *DB) *DB {
		return db.joins(sql, args...)
	})
}

// Join adds joins built with Relation.InnerJoin, Relation.LeftJoin or On.
func (q Query[M]) Join(joins ...Joiner[M]) Query[M] {
	return q.withResolver(func(db *DB, r resolver) *DB {
		db = db.getInstance()
		for _, j := range joins {
			db = j.apply(db, r)
		}
		return db
	})
}

// Preload loads associations built with Relation.Preload after the main query.
func (q Query[M]) Preload(preloads ...Preloader[M]) Query[M] {
	return q.with(func(db *DB) *DB {
		for _, p := range preloads {
			db = p.apply(db)
		}
		return db
	})
}

// PreloadAll loads every direct association of M.
func (q Query[M]) PreloadAll() Query[M] {
	return q.with(func(db *DB) *DB {
		return db.preload(clause.Associations)
	})
}

func (q Query[M]) Delete(ctx context.Context) (rowsAffected int, err error) {
	res := q.apply(ctx).delete(new(M))
	return int(res.RowsAffected), res.Error
}

// DeleteReturning deletes matching rows and returns them, on databases that support RETURNING.
// Pass clause.Returning{Columns: ...} to G or Clauses to return only some columns.
func (q Query[M]) DeleteReturning(ctx context.Context) ([]M, error) {
	var out []M
	err := withReturning(q.apply(ctx).model(new(M))).delete(&out).Error
	return out, err
}

// UpdateReturning sets columns on matching rows and returns the updated rows, on databases that support RETURNING.
func (q Query[M]) UpdateReturning(ctx context.Context, sets ...Assign[M]) ([]M, error) {
	var out []M
	db := q.apply(ctx)
	assigns, assocOps := assignments(resolver{db: db, main: reflect.TypeFor[M]()}, sets)
	if len(assocOps) > 0 {
		return nil, errors.New("gorm: UpdateReturning does not take association operations")
	}
	if db.Error != nil {
		return nil, db.Error
	}
	err := withReturning(db.model(&out)).updates(assignMap(assigns)).Error
	return out, err
}

func withReturning(db *DB) *DB {
	if _, ok := db.Statement.Clauses["RETURNING"]; ok {
		return db
	}
	return db.Clauses(clause.Returning{})
}

// Update sets columns on matching rows, runs update hooks on a zero M and tracks update time.
func (q Query[M]) Update(ctx context.Context, sets ...Assign[M]) (rowsAffected int, err error) {
	return q.Set(sets...).Update(ctx)
}

// Updates updates the non-zero fields of t on matching rows.
func (q Query[M]) Updates(ctx context.Context, t M) (rowsAffected int, err error) {
	res := q.apply(ctx).model(new(M)).updates(t)
	return int(res.RowsAffected), res.Error
}

// UpdateObj updates obj by its primary key and refreshes obj; hooks receive obj.
// With no sets it updates obj's non-zero fields.
func (q Query[M]) UpdateObj(ctx context.Context, obj *M, sets ...Assign[M]) (rowsAffected int, err error) {
	db := q.apply(ctx)
	r := resolver{db: db, main: reflect.TypeFor[M]()}
	assigns, assocOps := assignments(r, sets)
	if len(assocOps) > 0 {
		return 0, errors.New("gorm: UpdateObj does not take association operations")
	}
	if db.Error != nil {
		return 0, db.Error
	}
	var res *DB
	if len(sets) == 0 {
		res = db.model(obj).updates(obj)
	} else {
		res = db.model(obj).updates(assignMap(assigns))
	}
	return int(res.RowsAffected), res.Error
}

// DeleteObj deletes obj by its primary key; hooks receive obj.
func (q Query[M]) DeleteObj(ctx context.Context, obj *M) (rowsAffected int, err error) {
	res := q.apply(ctx).delete(obj)
	return int(res.RowsAffected), res.Error
}

// Count counts matching rows.
func (q Query[M]) Count(ctx context.Context) (result int64, err error) {
	err = q.apply(ctx).model(new(M)).count(&result).Error
	return
}

// CountCol counts the non-null values of col, or distinct values after Distinct.
func (q Query[M]) CountCol(ctx context.Context, col Column[M]) (result int64, err error) {
	db := q.apply(ctx)
	r := resolver{db: db, main: reflect.TypeFor[M]()}
	err = db.model(new(M)).selectFields(r.name(col.ref)).count(&result).Error
	return
}

// Set prepares an Update from assignments and association operations.
func (q Query[M]) Set(sets ...Assign[M]) SetUpdate[M] {
	return SetUpdate[M]{q: q, sets: sets}
}

// FirstOrInit returns the first match, or a new M built from the equality conditions and attrs.
// assigns are applied in both cases; nothing is written, so association operations are refused.
func (q Query[M]) FirstOrInit(ctx context.Context, attrs, assigns []Assign[M]) (M, error) {
	var out M
	db := q.apply(ctx)
	db, assocOps := firstOr(db, attrs, assigns)
	if len(assocOps) > 0 {
		return out, errors.New("gorm: FirstOrInit does not take association operations")
	}
	err := db.firstOrInit(&out).Error
	return out, err
}

// FirstOrCreate returns the first match, or creates one from the equality conditions and attrs.
// assigns are saved to the record in both cases, association operations included.
// WithResult gets the rows created or updated: 0 when a match needed no change.
func (q Query[M]) FirstOrCreate(ctx context.Context, attrs, assigns []Assign[M]) (M, error) {
	var out M
	db := q.apply(ctx)
	db, assocOps := firstOr(db, attrs, assigns)
	if err := syncResult(db.firstOrCreate(&out)).Error; err != nil || len(assocOps) == 0 {
		return out, err
	}
	owner := Query[M]{db: q.db}.with(func(tx *DB) *DB { return tx.model(&out).where(primaryKeyConds(tx, &out)) })
	for _, op := range assocOps {
		if err := runAssociationOp(ctx, owner, op); err != nil {
			return out, err
		}
	}
	return out, nil
}

func firstOr[M any](db *DB, attrs, assigns []Assign[M]) (*DB, []clause.Association) {
	r := resolver{db: db, main: reflect.TypeFor[M]()}
	a, attrOps := assignments(r, attrs)
	if len(a) > 0 {
		db = db.attrs(assignMap(a))
	}
	a, assignOps := assignments(r, assigns)
	if len(a) > 0 {
		db = db.assign(assignMap(a))
	}
	return db, append(attrOps, assignOps...)
}

// primaryKeyConds matches obj by its primary key.
func primaryKeyConds[M any](db *DB, obj *M) clause.Expression {
	sch, err := db.schemaOf(reflect.TypeFor[M]())
	if err != nil {
		db.AddError(err)
		return clause.And()
	}
	rv := reflect.ValueOf(obj).Elem()
	exprs := make([]clause.Expression, 0, len(sch.PrimaryFields))
	for _, f := range sch.PrimaryFields {
		v, _ := f.ValueOf(db.Statement.Context, rv)
		exprs = append(exprs, clause.Eq{Column: clause.Column{Table: clause.CurrentTable, Name: f.DBName}, Value: v})
	}
	return clause.And(exprs...)
}

func (q Query[M]) Build(builder clause.Builder) {
	subdb := q.getInstance()
	subdb.Logger = logger.Discard
	subdb.DryRun = true

	if stmt, ok := builder.(*Statement); ok {
		if subdb.Statement.SQL.Len() > 0 {
			var (
				vars = subdb.Statement.Vars
				sql  = subdb.Statement.SQL.String()
			)

			subdb.Statement.Vars = make([]any, 0, len(vars))
			for _, vv := range vars {
				subdb.Statement.Vars = append(subdb.Statement.Vars, vv)
				bindvar := strings.Builder{}
				subdb.BindVarTo(&bindvar, subdb.Statement, vv)
				sql = strings.Replace(sql, bindvar.String(), "?", 1)
			}

			subdb.Statement.SQL.Reset()
			subdb.Statement.Vars = stmt.Vars
			if strings.Contains(sql, "@") {
				clause.NamedExpr{SQL: sql, Vars: vars}.Build(subdb.Statement)
			} else {
				clause.Expr{SQL: sql, Vars: vars}.Build(subdb.Statement)
			}
		} else {
			subdb.Statement.Vars = append(stmt.Vars, subdb.Statement.Vars...)
			subdb.callbacks.Query().Execute(subdb)
		}

		builder.WriteString(subdb.Statement.SQL.String())
		stmt.Vars = subdb.Statement.Vars
	}
}

func (q Query[M]) First(ctx context.Context) (M, error) {
	var r M
	err := q.apply(ctx).first(&r).Error
	return r, err
}

func (q Query[M]) Last(ctx context.Context) (M, error) {
	var r M
	err := q.apply(ctx).last(&r).Error
	return r, err
}

func (q Query[M]) Take(ctx context.Context) (M, error) {
	var r M
	err := q.apply(ctx).take(&r).Error
	return r, err
}

func (q Query[M]) Find(ctx context.Context) ([]M, error) {
	var r []M
	err := q.apply(ctx).find(&r).Error
	return r, err
}

func (q Query[M]) FindInBatches(ctx context.Context, batchSize int, fc func(data []M, batch int) error) error {
	var data []M
	return q.apply(ctx).findInBatches(&data, batchSize, func(tx *DB, batch int) error {
		return fc(data, batch)
	}).Error
}

func (q Query[M]) Row(ctx context.Context) *sql.Row {
	return q.apply(ctx).model(new(M)).Row()
}

func (q Query[M]) Rows(ctx context.Context) (*sql.Rows, error) {
	return q.apply(ctx).model(new(M)).Rows()
}

// ScanAs runs q and scans every row into R, e.g. a struct holding selected or aggregated columns.
func ScanAs[R, M any](ctx context.Context, q Query[M]) ([]R, error) {
	var out []R
	err := q.apply(ctx).model(new(M)).find(&out).Error
	return out, err
}

// ScanInto runs q and scans the first row into R without failing when there is none.
func ScanInto[R, M any](ctx context.Context, q Query[M]) (R, error) {
	var out R
	err := q.apply(ctx).model(new(M)).Scan(&out).Error
	return out, err
}

// Pluck reads one column of every matching row.
func Pluck[M, V any](ctx context.Context, q Query[M], f Field[M, V]) ([]V, error) {
	var out []V
	db := q.apply(ctx)
	r := resolver{db: db, main: reflect.TypeFor[M]()}
	err := db.model(new(M)).pluck(r.name(f.ref), &out).Error
	return out, err
}

// SetUpdate is the result of Query.Set; only Update is allowed.
type SetUpdate[M any] struct {
	q    Query[M]
	sets []Assign[M]
}

// SetCreateOrUpdate is the result of Entry.Set; Create inserts one row from the assignments.
type SetCreateOrUpdate[M any] struct {
	q    Query[M]
	sets []Assign[M]
}

func (s SetUpdate[M]) Update(ctx context.Context) (rowsAffected int, err error) {
	return setUpdate(ctx, s.q, s.sets)
}

func (s SetCreateOrUpdate[M]) Update(ctx context.Context) (rowsAffected int, err error) {
	return setUpdate(ctx, s.q, s.sets)
}

func setUpdate[M any](ctx context.Context, q Query[M], sets []Assign[M]) (int, error) {
	db := q.apply(ctx)
	assigns, assocOps := assignments(resolver{db: db, main: reflect.TypeFor[M]()}, sets)
	if db.Error != nil {
		return 0, db.Error
	}
	for _, op := range assocOps {
		if err := runAssociationOp[M](ctx, q, op); err != nil {
			return 0, err
		}
	}
	if len(assigns) > 0 {
		res := db.model(new(M)).updates(assignMap(assigns))
		return int(res.RowsAffected), res.Error
	}
	return 0, nil
}

func (s SetCreateOrUpdate[M]) Create(ctx context.Context) error {
	db := s.q.apply(ctx)
	assigns, assocOps := assignments(resolver{db: db, main: reflect.TypeFor[M]()}, s.sets)
	if db.Error != nil {
		return db.Error
	}
	for _, op := range assocOps {
		if err := runAssociationOp[M](ctx, s.q, op); err != nil {
			return err
		}
	}
	if len(assigns) > 0 {
		return db.model(new(M)).create(assignMap(assigns)).Error
	}
	if len(assocOps) == 0 {
		return ErrEmptySlice
	}
	return nil
}

func runAssociationOp[M any](ctx context.Context, q Query[M], op clause.Association) error {
	base := q.apply(ctx).model(new(M))

	switch op.Type {
	case clause.OpCreate:
		var owners []M
		if err := base.find(&owners).Error; err != nil {
			return err
		}
		for i := range owners {
			assoc := base.Session(&Session{NewDB: true, Context: ctx}).model(&owners[i]).association(op.Association)
			if assoc.Error != nil {
				return assoc.Error
			}
			var err error
			if len(op.Set) > 0 {
				err = assoc.appendValues(assignMap(op.Set))
			} else {
				err = assoc.appendValues(op.Values...)
			}
			if err != nil {
				return err
			}
		}
		return nil
	case clause.OpUnlink, clause.OpDelete, clause.OpUpdate:
		return bulkAssociation(ctx, q.db, base, op)
	default:
		return fmt.Errorf("unknown association operation type: %v", op.Type)
	}
}

// Joiner is a join on model M, built by Relation.InnerJoin, Relation.LeftJoin or On.
type Joiner[M any] struct {
	apply func(db *DB, r resolver) *DB
}

// JoinQuery configures an association join to R.
type JoinQuery[R any] struct {
	alias   string
	conds   []Cond[R]
	selects []Column[R]
	omits   []Column[R]
	from    *Query[R]
}

// Where adds conditions to the join's ON clause.
func (j JoinQuery[R]) Where(conds ...Cond[R]) JoinQuery[R] {
	j.conds = append(slices.Clip(j.conds), conds...)
	return j
}

// Select limits the joined columns loaded into the association.
func (j JoinQuery[R]) Select(cols ...Column[R]) JoinQuery[R] {
	j.selects = append(slices.Clip(j.selects), cols...)
	return j
}

func (j JoinQuery[R]) Omit(cols ...Column[R]) JoinQuery[R] {
	j.omits = append(slices.Clip(j.omits), cols...)
	return j
}

// As names the joined table.
func (j JoinQuery[R]) As(alias string) JoinQuery[R] {
	j.alias = alias
	return j
}

// From joins a subquery instead of R's table.
func (j JoinQuery[R]) From(sub Query[R]) JoinQuery[R] {
	j.from = &sub
	return j
}

// InnerJoin joins the association and loads it into M.
func (rel Relation[M, R]) InnerJoin(opts ...func(JoinQuery[R]) JoinQuery[R]) Joiner[M] {
	return rel.join(clause.InnerJoin, opts)
}

// LeftJoin left-joins the association and loads it into M.
func (rel Relation[M, R]) LeftJoin(opts ...func(JoinQuery[R]) JoinQuery[R]) Joiner[M] {
	return rel.join(clause.LeftJoin, opts)
}

func (rel Relation[M, R]) join(joinType clause.JoinType, opts []func(JoinQuery[R]) JoinQuery[R]) Joiner[M] {
	var jq JoinQuery[R]
	for _, o := range opts {
		jq = o(jq)
	}
	return Joiner[M]{apply: func(db *DB, r resolver) *DB {
		alias := jq.alias
		if alias == "" {
			alias = clause.JoinTable(strings.Split(rel.path, ".")...).Name
		}
		jr := resolver{db: db, main: reflect.TypeFor[R](), aliases: map[reflect.Type]string{reflect.TypeFor[R](): alias}}

		j := join{
			Name:     rel.path,
			Alias:    alias,
			Selects:  columnNames(jr, jq.selects),
			Omits:    columnNames(jr, jq.omits),
			JoinType: joinType,
		}
		if es := exprs(jr, jq.conds); len(es) > 0 {
			j.On = &clause.Where{Exprs: es}
		}

		if jq.from != nil {
			stmt := jq.from.getInstance().Statement
			if len(j.Selects) == 0 {
				j.Selects = stmt.Selects
			}
			if len(j.Omits) == 0 {
				j.Omits = stmt.Omits
			}

			expr := clause.NamedExpr{SQL: fmt.Sprintf("%s JOIN (?) AS ?", joinType), Vars: []any{*jq.from, clause.Table{Name: j.Alias}}}
			if j.On != nil {
				expr.SQL += " ON ?"
				expr.Vars = append(expr.Vars, clause.AndConditions{Exprs: j.On.Exprs})
			}
			j.Expression = expr
		}

		db.Statement.Joins = append(db.Statement.Joins, j)
		sort.Slice(db.Statement.Joins, func(i, j int) bool {
			return db.Statement.Joins[i].Name < db.Statement.Joins[j].Name
		})
		return db
	}}
}

// JoinOn is a join of model J onto model M by columns, without loading J.
type JoinOn[M, J any] struct {
	on    func(r resolver) clause.Expression
	conds []Cond[J]
	alias string
}

// On joins J where a equals b.
func On[M, J, V any](a Field[M, V], b Field[J, V]) JoinOn[M, J] {
	return JoinOn[M, J]{on: func(r resolver) clause.Expression {
		return clause.Eq{Column: r.column(a.ref), Value: r.column(b.ref)}
	}}
}

// Where adds conditions on J to the ON clause.
func (j JoinOn[M, J]) Where(conds ...Cond[J]) JoinOn[M, J] {
	j.conds = append(slices.Clip(j.conds), conds...)
	return j
}

// As names the joined table.
func (j JoinOn[M, J]) As(alias string) JoinOn[M, J] {
	j.alias = alias
	return j
}

func (j JoinOn[M, J]) Inner() Joiner[M] { return j.joiner(clause.InnerJoin) }

func (j JoinOn[M, J]) Left() Joiner[M] { return j.joiner(clause.LeftJoin) }

func (j JoinOn[M, J]) joiner(joinType clause.JoinType) Joiner[M] {
	return Joiner[M]{apply: func(db *DB, r resolver) *DB {
		s, err := db.schemaOf(reflect.TypeFor[J]())
		if err != nil {
			db.AddError(err)
			return db
		}
		table := clause.Table{Name: s.Table}
		alias := s.Table
		if j.alias != "" {
			table.Alias = j.alias
			alias = j.alias
		}
		jr := r.with(reflect.TypeFor[J](), alias)
		on := append([]clause.Expression{j.on(jr)}, exprs(jr, j.conds)...)
		db.Statement.Joins = append(db.Statement.Joins, join{
			Name:     string(joinType) + " JOIN ? ON ?",
			Conds:    []any{table, clause.AndConditions{Exprs: on}},
			JoinType: joinType,
		})
		return db
	}}
}

// Preloader loads an association of M, built by Relation.Preload.
type Preloader[M any] struct {
	apply func(db *DB) *DB
}

// PreloadQuery configures the query that loads an association of type R.
type PreloadQuery[R any] struct {
	ops            []func(db *DB, r resolver) *DB
	limitPerRecord int
}

func (p PreloadQuery[R]) with(f func(db *DB, r resolver) *DB) PreloadQuery[R] {
	p.ops = append(slices.Clip(p.ops), f)
	return p
}

func (p PreloadQuery[R]) Where(conds ...Cond[R]) PreloadQuery[R] {
	return p.with(func(db *DB, r resolver) *DB {
		if es := exprs(r, conds); len(es) > 0 {
			return db.Clauses(clause.Where{Exprs: es})
		}
		return db
	})
}

func (p PreloadQuery[R]) WhereRaw(sql string, args ...any) PreloadQuery[R] {
	return p.with(func(db *DB, _ resolver) *DB { return db.where(sql, args...) })
}

func (p PreloadQuery[R]) Select(cols ...Column[R]) PreloadQuery[R] {
	return p.with(func(db *DB, r resolver) *DB { return db.selectFields(columnNames(r, cols)) })
}

func (p PreloadQuery[R]) Omit(cols ...Column[R]) PreloadQuery[R] {
	return p.with(func(db *DB, r resolver) *DB { return db.omit(columnNames(r, cols)...) })
}

func (p PreloadQuery[R]) Order(orders ...Order[R]) PreloadQuery[R] {
	return p.with(func(db *DB, r resolver) *DB {
		for _, o := range orders {
			db = db.order(o.build(r))
		}
		return db
	})
}

func (p PreloadQuery[R]) OrderRaw(sql string) PreloadQuery[R] {
	return p.with(func(db *DB, _ resolver) *DB { return db.order(sql) })
}

func (p PreloadQuery[R]) Limit(limit int) PreloadQuery[R] {
	return p.with(func(db *DB, _ resolver) *DB { return db.Limit(limit) })
}

func (p PreloadQuery[R]) Offset(offset int) PreloadQuery[R] {
	return p.with(func(db *DB, _ resolver) *DB { return db.offset(offset) })
}

// Table loads from the named table or alias, e.g. Table("accounts AS a").
func (p PreloadQuery[R]) Table(name string) PreloadQuery[R] {
	return p.with(func(db *DB, _ resolver) *DB { return db.Table(name) })
}

// SelectRaw selects by SQL, e.g. SelectRaw("a.*").
func (p PreloadQuery[R]) SelectRaw(query string, args ...any) PreloadQuery[R] {
	return p.with(func(db *DB, _ resolver) *DB { return db.selectFields(query, args...) })
}

func (p PreloadQuery[R]) Unscoped() PreloadQuery[R] {
	return p.with(func(db *DB, _ resolver) *DB { return db.unscoped() })
}

// LimitPerRecord loads at most num associated records per owner; many2many relations do not support it.
func (p PreloadQuery[R]) LimitPerRecord(num int) PreloadQuery[R] {
	p.limitPerRecord = num
	return p
}

// Preload loads the association, optionally filtered and ordered by opts.
func (rel Relation[M, R]) Preload(opts ...func(PreloadQuery[R]) PreloadQuery[R]) Preloader[M] {
	association := rel.path
	return Preloader[M]{apply: func(db *DB) *DB {
		if len(opts) == 0 {
			return db.preload(association)
		}
		var pq PreloadQuery[R]
		for _, o := range opts {
			pq = o(pq)
		}
		return db.preload(association, func(tx *DB) *DB {
			r := resolver{db: tx, main: reflect.TypeFor[R]()}
			for _, f := range pq.ops {
				tx = f(tx, r)
			}
			return limitPerRecord(db, tx, association, pq.limitPerRecord)
		})
	}}
}

func limitPerRecord(db, tx *DB, association string, limit int) *DB {
	if limit <= 0 {
		return tx
	}
	relation, ok := db.Statement.Schema.Relationships.Relations[association]
	if !ok {
		if preloadFields := strings.Split(association, "."); len(preloadFields) > 1 {
			relationships := &db.Statement.Schema.Relationships
			for _, field := range preloadFields {
				var ok bool
				relation, ok = relationships.Relations[field]
				if ok {
					relationships = &relation.FieldSchema.Relationships
				} else {
					db.AddError(fmt.Errorf("relation %s not found", association))
					return nil
				}
			}
		} else {
			db.AddError(fmt.Errorf("relation %s not found", association))
			return nil
		}
	}

	if relation.JoinTable != nil {
		tx.AddError(fmt.Errorf("many2many relation %s don't support LimitPerRecord", association))
		return tx
	}

	refColumns := []clause.Column{}
	for _, rel := range relation.References {
		if rel.OwnPrimaryKey {
			refColumns = append(refColumns, clause.Column{Name: rel.ForeignKey.DBName})
		}
	}

	if len(refColumns) != 0 {
		selectExpr := clause.CommaExpression{}
		for _, column := range tx.Statement.Selects {
			selectExpr.Exprs = append(selectExpr.Exprs, clause.Expr{SQL: "?", Vars: []any{clause.Column{Name: column}}})
		}

		if len(selectExpr.Exprs) == 0 {
			selectExpr.Exprs = []clause.Expression{clause.Expr{SQL: "*", Vars: []any{}}}
		}

		partitionBy := clause.CommaExpression{}
		for _, column := range refColumns {
			partitionBy.Exprs = append(partitionBy.Exprs, clause.Expr{SQL: "?", Vars: []any{clause.Column{Name: column.Name}}})
		}

		rnnColumn := clause.Column{Name: "gorm_preload_rnn"}
		sql := "ROW_NUMBER() OVER (PARTITION BY ? ?)"
		vars := []any{partitionBy}
		if orderBy, ok := tx.Statement.Clauses["ORDER BY"]; ok {
			vars = append(vars, orderBy)
		} else {
			vars = append(vars, clause.Clause{Name: "ORDER BY", Expression: clause.OrderBy{
				Columns: []clause.OrderByColumn{{Column: clause.PrimaryColumn, Desc: true}},
			}})
		}
		vars = append(vars, rnnColumn)

		selectExpr.Exprs = append(selectExpr.Exprs, clause.Expr{SQL: sql + " AS ?", Vars: vars})

		tx.Clauses(clause.Select{Expression: selectExpr})

		return tx.Session(&Session{NewDB: true}).unscoped().table("(?) t", tx).where("? <= ?", rnnColumn, limit)
	}

	return tx
}

func bulkAssociation(ctx context.Context, root *DB, base *DB, op clause.Association) error {
	assoc := base.association(op.Association)
	if assoc.Error != nil {
		return assoc.Error
	}

	var (
		rel            = assoc.Relationship
		assocModel     = reflect.New(rel.FieldSchema.ModelType).Interface()
		fkNil          = map[string]any{}
		setMap         = make(map[string]any, len(op.Set))
		ownerPKNames   []string
		ownerFKNames   []string
		primaryColumns []any
		foreignColumns []any
	)

	for _, a := range op.Set {
		setMap[a.Column.Name] = a.Value
	}

	for _, ref := range rel.References {
		fkNil[ref.ForeignKey.DBName] = nil

		if ref.OwnPrimaryKey && ref.PrimaryKey != nil {
			ownerPKNames = append(ownerPKNames, ref.PrimaryKey.DBName)
			primaryColumns = append(primaryColumns, clause.Column{Name: ref.PrimaryKey.DBName})
			foreignColumns = append(foreignColumns, clause.Column{Name: ref.ForeignKey.DBName})
		} else if !ref.OwnPrimaryKey && ref.PrimaryKey != nil {
			ownerFKNames = append(ownerFKNames, ref.ForeignKey.DBName)
			primaryColumns = append(primaryColumns, clause.Column{Name: ref.PrimaryKey.DBName})
		}
	}

	assocDB := root.Session(&Session{NewDB: true, Context: ctx}).model(assocModel).where(op.Conditions)

	switch rel.Type {
	case schema.HasOne, schema.HasMany:
		assocDB = assocDB.where("? IN (?)", foreignColumns, base.selectFields(ownerPKNames))
		switch op.Type {
		case clause.OpUnlink:
			return assocDB.updates(fkNil).Error
		case clause.OpDelete:
			return assocDB.delete(assocModel).Error
		case clause.OpUpdate:
			return assocDB.updates(setMap).Error
		}
	case schema.BelongsTo:
		switch op.Type {
		case clause.OpDelete:
			return base.Transaction(func(tx *DB) error {
				assocDB.Statement.ConnPool = tx.Statement.ConnPool
				base.Statement.ConnPool = tx.Statement.ConnPool

				if err := assocDB.where("? IN (?)", primaryColumns, base.selectFields(ownerFKNames)).delete(assocModel).Error; err != nil {
					return err
				}
				return base.updates(fkNil).Error
			})
		case clause.OpUnlink:
			return base.updates(fkNil).Error
		case clause.OpUpdate:
			return assocDB.where("? IN (?)", primaryColumns, base.selectFields(ownerFKNames)).updates(setMap).Error
		}
	case schema.Many2Many:
		joinModel := reflect.New(rel.JoinTable.ModelType).Interface()
		joinDB := base.Session(&Session{NewDB: true, Context: ctx}).model(joinModel)

		// EXISTS owners: the owners matched by base, correlated on owners.pk = join.owner_fk
		ownersExists := base.Session(&Session{Context: ctx}).selectFields("1")
		for _, ref := range rel.References {
			if ref.OwnPrimaryKey && ref.PrimaryKey != nil {
				ownersExists = ownersExists.where(clause.Eq{
					Column: clause.Column{Table: rel.Schema.Table, Name: ref.PrimaryKey.DBName},
					Value:  clause.Column{Table: rel.JoinTable.Table, Name: ref.ForeignKey.DBName},
				})
			}
		}

		// EXISTS related: related.pk = join.rel_fk for all related refs, plus optional conditions
		relatedExists := base.Session(&Session{NewDB: true, Context: ctx}).Table(rel.FieldSchema.Table).selectFields("1")
		for _, ref := range rel.References {
			if !ref.OwnPrimaryKey && ref.PrimaryKey != nil {
				relatedExists = relatedExists.where(clause.Eq{
					Column: clause.Column{Table: rel.FieldSchema.Table, Name: ref.PrimaryKey.DBName},
					Value:  clause.Column{Table: rel.JoinTable.Table, Name: ref.ForeignKey.DBName},
				})
			}
		}
		relatedExists = relatedExists.where(op.Conditions)

		switch op.Type {
		case clause.OpUnlink, clause.OpDelete:
			joinDB = joinDB.where("EXISTS (?)", ownersExists)
			if len(op.Conditions) > 0 {
				joinDB = joinDB.where("EXISTS (?)", relatedExists)
			}
			return joinDB.delete(nil).Error
		case clause.OpUpdate:
			// Update related table rows that have join rows matching owners
			relatedDB := base.Session(&Session{NewDB: true, Context: ctx}).Table(rel.FieldSchema.Table).where(op.Conditions)

			// correlated join subquery: join.rel_fk = related.pk AND EXISTS owners
			joinSub := base.Session(&Session{NewDB: true, Context: ctx}).Table(rel.JoinTable.Table).selectFields("1")
			for _, ref := range rel.References {
				if !ref.OwnPrimaryKey && ref.PrimaryKey != nil {
					joinSub = joinSub.where(clause.Eq{
						Column: clause.Column{Table: rel.JoinTable.Table, Name: ref.ForeignKey.DBName},
						Value:  clause.Column{Table: rel.FieldSchema.Table, Name: ref.PrimaryKey.DBName},
					})
				}
			}
			joinSub = joinSub.where("EXISTS (?)", ownersExists)
			return relatedDB.where("EXISTS (?)", joinSub).updates(setMap).Error
		}
	}
	return errors.New("unsupported relationship")
}
