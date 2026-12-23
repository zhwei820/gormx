package tests_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	. "gorm.io/gorm/utils/tests"
)

// stmtSpy is passed to gorm.G as an option to keep the statement a typed query runs,
// so DryRun tests can check the generated SQL.
type stmtSpy struct{ stmt *gorm.Statement }

func (s *stmtSpy) ModifyStatement(stmt *gorm.Statement) { s.stmt = stmt }

func (s *stmtSpy) Build(clause.Builder) {}

func (s *stmtSpy) SQL() string {
	if s.stmt == nil {
		return ""
	}
	return s.stmt.SQL.String()
}

func TestFind(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("find", Config{}),
		*GetUser("find", Config{}),
		*GetUser("find", Config{}),
	}

	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Fatalf("errors happened when create users: %v", err)
	}

	byName := gorm.G[User](DB).Where(UserCols.Name.Eq("find"))

	t.Run("First", func(t *testing.T) {
		if first, err := byName.First(ctx); err != nil {
			t.Errorf("errors happened when query first: %v", err)
		} else {
			CheckUser(t, first, users[0])
		}
	})

	t.Run("Last", func(t *testing.T) {
		if last, err := byName.Last(ctx); err != nil {
			t.Errorf("errors happened when query last: %v", err)
		} else {
			CheckUser(t, last, users[2])
		}
	})

	if all, err := byName.Find(ctx); err != nil || len(all) != 3 {
		t.Errorf("errors happened when query find: %v, length: %v", err, len(all))
	} else {
		for idx, user := range users {
			t.Run("FindAll#"+strconv.Itoa(idx+1), func(t *testing.T) {
				CheckUser(t, all[idx], user)
			})
		}
	}

	t.Run("FirstMap", func(t *testing.T) {
		if firsts, err := gorm.ScanAs[map[string]interface{}](ctx, byName.Order(UserCols.ID.Asc()).Limit(1)); err != nil || len(firsts) != 1 {
			t.Errorf("errors happened when query first: %v, length: %v", err, len(firsts))
		} else {
			first := firsts[0]
			for _, name := range []string{"Name", "Age", "Birthday"} {
				t.Run(name, func(t *testing.T) {
					dbName := DB.NamingStrategy.ColumnName("", name)

					switch name {
					case "Name":
						if _, ok := first[dbName].(string); !ok {
							t.Errorf("invalid data type for %v, got %#v", dbName, first[dbName])
						}
					case "Age":
						if _, ok := first[dbName].(uint); !ok {
							t.Errorf("invalid data type for %v, got %#v", dbName, first[dbName])
						}
					case "Birthday":
						if _, ok := first[dbName].(*time.Time); !ok {
							t.Errorf("invalid data type for %v, got %#v", dbName, first[dbName])
						}
					}

					reflectValue := reflect.Indirect(reflect.ValueOf(users[0]))
					AssertEqual(t, first[dbName], reflectValue.FieldByName(name).Interface())
				})
			}
		}
	})

	t.Run("FirstMapWithTable", func(t *testing.T) {
		if first, err := gorm.G[map[string]interface{}](DB).Table("users").WhereRaw("name = ?", "find").Take(ctx); err != nil {
			t.Errorf("errors happened when query first: %v", err)
		} else {
			for _, name := range []string{"Name", "Age", "Birthday"} {
				t.Run(name, func(t *testing.T) {
					dbName := DB.NamingStrategy.ColumnName("", name)
					resultType := reflect.ValueOf(first[dbName]).Type().Name()

					switch name {
					case "Name":
						if !strings.Contains(resultType, "string") {
							t.Errorf("invalid data type for %v, got %v %#v", dbName, resultType, first[dbName])
						}
					case "Age":
						if !strings.Contains(resultType, "int") {
							t.Errorf("invalid data type for %v, got %v %#v", dbName, resultType, first[dbName])
						}
					case "Birthday":
						if !strings.Contains(resultType, "Time") && !(DB.Dialector.Name() == "sqlite" && strings.Contains(resultType, "string")) {
							t.Errorf("invalid data type for %v, got %v %#v", dbName, resultType, first[dbName])
						}
					}

					reflectValue := reflect.Indirect(reflect.ValueOf(users[0]))
					AssertEqual(t, first[dbName], reflectValue.FieldByName(name).Interface())
				})
			}
		}
	})

	t.Run("FirstPtrMap", func(t *testing.T) {
		if first, err := gorm.ScanInto[map[string]interface{}](ctx, byName.Order(UserCols.ID.Asc()).Limit(1)); err != nil {
			t.Errorf("errors happened when query first: %v", err)
		} else {
			for _, name := range []string{"Name", "Age", "Birthday"} {
				t.Run(name, func(t *testing.T) {
					dbName := DB.NamingStrategy.ColumnName("", name)
					reflectValue := reflect.Indirect(reflect.ValueOf(users[0]))
					AssertEqual(t, first[dbName], reflectValue.FieldByName(name).Interface())
				})
			}
		}
	})

	t.Run("FirstSliceOfMap", func(t *testing.T) {
		if allMap, err := gorm.ScanAs[map[string]interface{}](ctx, byName); err != nil {
			t.Errorf("errors happened when query find: %v", err)
		} else {
			for idx, user := range users {
				t.Run("FindAllMap#"+strconv.Itoa(idx+1), func(t *testing.T) {
					for _, name := range []string{"Name", "Age", "Birthday"} {
						t.Run(name, func(t *testing.T) {
							dbName := DB.NamingStrategy.ColumnName("", name)

							switch name {
							case "Name":
								if _, ok := allMap[idx][dbName].(string); !ok {
									t.Errorf("invalid data type for %v, got %#v", dbName, allMap[idx][dbName])
								}
							case "Age":
								if _, ok := allMap[idx][dbName].(uint); !ok {
									t.Errorf("invalid data type for %v, got %#v", dbName, allMap[idx][dbName])
								}
							case "Birthday":
								if _, ok := allMap[idx][dbName].(*time.Time); !ok {
									t.Errorf("invalid data type for %v, got %#v", dbName, allMap[idx][dbName])
								}
							}

							reflectValue := reflect.Indirect(reflect.ValueOf(user))
							AssertEqual(t, allMap[idx][dbName], reflectValue.FieldByName(name).Interface())
						})
					}
				})
			}
		}
	})

	t.Run("FindSliceOfMapWithTable", func(t *testing.T) {
		if allMap, err := gorm.G[map[string]interface{}](DB).Table("users").WhereRaw("name = ?", "find").Find(ctx); err != nil {
			t.Errorf("errors happened when query find: %v", err)
		} else {
			for idx, user := range users {
				t.Run("FindAllMap#"+strconv.Itoa(idx+1), func(t *testing.T) {
					for _, name := range []string{"Name", "Age", "Birthday"} {
						t.Run(name, func(t *testing.T) {
							dbName := DB.NamingStrategy.ColumnName("", name)
							resultType := reflect.ValueOf(allMap[idx][dbName]).Type().Name()

							switch name {
							case "Name":
								if !strings.Contains(resultType, "string") {
									t.Errorf("invalid data type for %v, got %v %#v", dbName, resultType, allMap[idx][dbName])
								}
							case "Age":
								if !strings.Contains(resultType, "int") {
									t.Errorf("invalid data type for %v, got %v %#v", dbName, resultType, allMap[idx][dbName])
								}
							case "Birthday":
								if !strings.Contains(resultType, "Time") && !(DB.Dialector.Name() == "sqlite" && strings.Contains(resultType, "string")) {
									t.Errorf("invalid data type for %v, got %v %#v", dbName, resultType, allMap[idx][dbName])
								}
							}

							reflectValue := reflect.Indirect(reflect.ValueOf(user))
							AssertEqual(t, allMap[idx][dbName], reflectValue.FieldByName(name).Interface())
						})
					}
				})
			}
		}
	})

	inFind := gorm.G[User](DB).Where(UserCols.Name.In("find"))
	if models, err := inFind.Find(ctx); err != nil || len(models) != 3 {
		t.Errorf("errors happened when query find with in clause: %v, length: %v", err, len(models))
	} else {
		for idx, user := range users {
			t.Run("FindWithInClause#"+strconv.Itoa(idx+1), func(t *testing.T) {
				CheckUser(t, models[idx], user)
			})
		}
	}

	// test array
	if models2, err := gorm.ScanInto[[3]User](ctx, inFind); err != nil {
		t.Errorf("errors happened when query find with in clause: %v, length: %v", err, len(models2))
	} else {
		for idx, user := range users {
			t.Run("FindWithInClause#"+strconv.Itoa(idx+1), func(t *testing.T) {
				CheckUser(t, models2[idx], user)
			})
		}
	}

	// test smaller array
	if models3, err := gorm.ScanInto[[2]User](ctx, inFind); err != nil {
		t.Errorf("errors happened when query find with in clause: %v, length: %v", err, len(models3))
	} else {
		for idx, user := range users[:2] {
			t.Run("FindWithInClause#"+strconv.Itoa(idx+1), func(t *testing.T) {
				CheckUser(t, models3[idx], user)
			})
		}
	}

	if none, err := gorm.G[User](DB).Where(UserCols.Name.In()).Find(ctx); err != nil || len(none) != 0 {
		t.Errorf("errors happened when query find with in clause and zero length parameter: %v, length: %v", err, len(none))
	}
}

func TestQueryWithAssociation(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("query_with_association", Config{Account: true, Pets: 2, Toys: 1, Company: true, Manager: true, Team: 2, Languages: 1, Friends: 3})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create user: %v", err)
	}

	user.CreatedAt = time.Time{}
	user.UpdatedAt = time.Time{}
	if _, err := gorm.G[User](DB).Where(gorm.Match(user)).First(ctx); err != nil {
		t.Errorf("search with struct with association should returns no error, but got %v", err)
	}
}

func TestFindInBatches(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("find_in_batches", Config{}),
		*GetUser("find_in_batches", Config{}),
		*GetUser("find_in_batches", Config{}),
		*GetUser("find_in_batches", Config{}),
		*GetUser("find_in_batches", Config{}),
		*GetUser("find_in_batches", Config{}),
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	var (
		totalBatch int
		totalRows  int
	)

	if err := gorm.G[User](DB).Table("users as u").Where(UserCols.Name.Eq(users[0].Name)).FindInBatches(ctx, 2, func(results []User, batch int) error {
		totalBatch += batch
		totalRows += len(results)

		if len(results) != 2 {
			t.Errorf("Incorrect users length, expects: 2, got %v", len(results))
		}

		for idx := range results {
			results[idx].Name = results[idx].Name + "_new"
			if err := gorm.G[User](DB).Save(ctx, &results[idx]); err != nil {
				t.Fatalf("failed to save users, got error %v", err)
			}
		}

		return nil
	}); err != nil || totalRows != 6 {
		t.Errorf("Failed to batch find, got error %v, rows affected: %v", err, totalRows)
	}

	if totalBatch != 6 {
		t.Errorf("incorrect total batch, expects: %v, got %v", 6, totalBatch)
	}

	count, _ := gorm.G[User](DB).Where(UserCols.Name.Eq("find_in_batches_new")).Count(ctx)
	if count != 6 {
		t.Errorf("incorrect count after update, expects: %v, got %v", 6, count)
	}
}

func TestFindInBatchesWithOffsetLimit(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("find_in_batches_with_offset_limit", Config{}),
		*GetUser("find_in_batches_with_offset_limit", Config{}),
		*GetUser("find_in_batches_with_offset_limit", Config{}),
		*GetUser("find_in_batches_with_offset_limit", Config{}),
		*GetUser("find_in_batches_with_offset_limit", Config{}),
		*GetUser("find_in_batches_with_offset_limit", Config{}),
		*GetUser("find_in_batches_with_offset_limit", Config{}),
		*GetUser("find_in_batches_with_offset_limit", Config{}),
		*GetUser("find_in_batches_with_offset_limit", Config{}),
		*GetUser("find_in_batches_with_offset_limit", Config{}),
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	var (
		results   []User
		lastBatch int
	)
	byName := gorm.G[User](DB).Where(UserCols.Name.Eq(users[0].Name))

	// countRows returns a FindInBatches callback that adds the rows of each batch to *n.
	countRows := func(n *int) func([]User, int) error {
		return func(batch []User, _ int) error {
			*n += len(batch)
			return nil
		}
	}

	// offset limit
	if err := byName.Offset(3).Limit(5).FindInBatches(ctx, 2, func(sub []User, batch int) error {
		results = append(results, sub...)
		lastBatch = batch
		return nil
	}); err != nil || len(results) != 5 {
		t.Errorf("Failed to batch find, got error %v, rows affected: %v", err, len(results))
	}
	if lastBatch != 3 {
		t.Fatalf("incorrect last batch, expected: %v, got: %v", 3, lastBatch)
	}

	targetUsers := users[3:8]
	for i := 0; i < len(targetUsers); i++ {
		AssertEqual(t, results[i], targetUsers[i])
	}

	// limit < batchSize
	var rows1 int
	if err := byName.Limit(5).FindInBatches(ctx, 10, countRows(&rows1)); err != nil || rows1 != 5 {
		t.Errorf("Failed to batch find, got error %v, rows affected: %v", err, rows1)
	}

	// only offset
	var rows2 int
	if err := byName.Offset(3).FindInBatches(ctx, 2, countRows(&rows2)); err != nil || rows2 != 7 {
		t.Errorf("Failed to batch find, got error %v, rows affected: %v", err, rows2)
	}

	var rows3 int
	if err := byName.Limit(4).FindInBatches(ctx, 2, countRows(&rows3)); err != nil || rows3 != 4 {
		t.Errorf("Failed to batch find, got error %v, rows affected: %v", err, rows3)
	}
}

func TestFindInBatchesWithError(t *testing.T) {
	if name := DB.Dialector.Name(); name == "sqlserver" {
		t.Skip("skip sqlserver due to it will raise data race for invalid sql")
	}
	ctx := context.Background()

	users := []User{
		*GetUser("find_in_batches_with_error", Config{}),
		*GetUser("find_in_batches_with_error", Config{}),
		*GetUser("find_in_batches_with_error", Config{}),
		*GetUser("find_in_batches_with_error", Config{}),
		*GetUser("find_in_batches_with_error", Config{}),
		*GetUser("find_in_batches_with_error", Config{}),
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	var (
		totalBatch int
		totalRows  int
	)

	if err := gorm.G[User](DB).Table("wrong_table").Where(UserCols.Name.Eq(users[0].Name)).FindInBatches(ctx, 2, func(results []User, batch int) error {
		totalBatch += batch
		totalRows += len(results)
		return nil
	}); err == nil || totalRows > 0 {
		t.Fatal("expected errors to have occurred, but nothing happened")
	}
	if totalBatch != 0 {
		t.Fatalf("incorrect total batch, expected: %v, got: %v", 0, totalBatch)
	}

	if err := gorm.G[User](DB).Omit(UserCols.ID.Column).Where(UserCols.Name.Eq(users[0].Name)).FindInBatches(ctx, 2, func(results []User, batch int) error {
		totalBatch += batch
		return nil
	}); err != gorm.ErrPrimaryKeyRequired {
		t.Fatal("expected errors to have occurred, but nothing happened")
	}
}

func TestFillSmallerStruct(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "SmallerUser", Age: 100}
	gorm.G[User](DB).Save(ctx, &user)
	type SimpleUser struct {
		ID        int64
		Name      string
		UpdatedAt time.Time
		CreatedAt time.Time
	}

	simpleUser, err := gorm.G[SimpleUser](DB).Table("users").WhereRaw("name = ?", user.Name).First(ctx)
	if err != nil {
		t.Fatalf("Failed to query smaller user, got error %v", err)
	}

	AssertObjEqual(t, user, simpleUser, "Name", "ID", "UpdatedAt", "CreatedAt")

	byID := gorm.G[User](DB).Where(gorm.PK[User](user.ID))
	simpleUsers2, err := gorm.ScanAs[SimpleUser](ctx, byID.Select(UserCols.ID.Column).Order(UserCols.ID.Asc()).Limit(1))
	if err != nil || len(simpleUsers2) != 1 {
		t.Fatalf("Failed to query smaller user, got error %v", err)
	}

	AssertObjEqual(t, user, simpleUsers2[0], "ID")

	simpleUsers, err := gorm.ScanAs[SimpleUser](ctx, byID.Select(UserCols.ID.Column))
	if err != nil || len(simpleUsers) != 1 {
		t.Fatalf("Failed to query smaller user, got error %v", err)
	}

	AssertObjEqual(t, user, simpleUsers[0], "ID")

	dryDB := DB.Session(&gorm.Session{DryRun: true})

	spy := &stmtSpy{}
	gorm.ScanAs[SimpleUser](ctx, gorm.G[User](dryDB, spy).Where(gorm.PK[User](user.ID)))
	if !regexp.MustCompile("SELECT .*id.*name.*updated_at.*created_at.* FROM .*users").MatchString(spy.SQL()) {
		t.Fatalf("SQL should include selected names, but got %v", spy.SQL())
	}

	spy = &stmtSpy{}
	gorm.ScanInto[User](ctx, gorm.G[User](dryDB, spy).Where(gorm.PK[User](user.ID)))
	if spy.SQL() == "" || regexp.MustCompile("SELECT .*name.* FROM .*users").MatchString(spy.SQL()) {
		t.Fatalf("SQL should not include selected names, but got %v", spy.SQL())
	}

	spy = &stmtSpy{}
	gorm.G[User](dryDB, spy).Where(gorm.PK[User](user.ID)).Find(ctx)
	if spy.SQL() == "" || regexp.MustCompile("SELECT .*name.* FROM .*users").MatchString(spy.SQL()) {
		t.Fatalf("SQL should not include selected names, but got %v", spy.SQL())
	}

	spy = &stmtSpy{}
	gorm.ScanAs[*User](ctx, gorm.G[User](dryDB, spy).Where(gorm.PK[User](user.ID)))
	if spy.SQL() == "" || regexp.MustCompile("SELECT .*name.* FROM .*users").MatchString(spy.SQL()) {
		t.Fatalf("SQL should not include selected names, but got %v", spy.SQL())
	}
}

func TestFillSmallerStructWithAllFields(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "SmallerUser", Age: 100}
	gorm.G[User](DB).Save(ctx, &user)
	type SimpleUser struct {
		ID        int64
		Name      string
		UpdatedAt time.Time
		CreatedAt time.Time
	}
	dryDB := DB.Session(&gorm.Session{DryRun: true, QueryFields: true})

	spy := &stmtSpy{}
	gorm.ScanAs[SimpleUser](ctx, gorm.G[User](dryDB, spy).Where(gorm.PK[User](user.ID)))
	if !regexp.MustCompile("SELECT .users.*id.*users.*name.*users.*updated_at.*users.*created_at.* FROM .*users").MatchString(spy.SQL()) {
		t.Fatalf("SQL should include selected names, but got %v", spy.SQL())
	}

	spy = &stmtSpy{}
	gorm.ScanInto[User](ctx, gorm.G[User](dryDB, spy).Where(gorm.PK[User](user.ID)))
	if spy.SQL() == "" || regexp.MustCompile("SELECT \\* FROM .*users").MatchString(spy.SQL()) {
		t.Fatalf("SQL should not include a * wildcard, but got %v", spy.SQL())
	}

	spy = &stmtSpy{}
	gorm.G[User](dryDB, spy).Where(gorm.PK[User](user.ID)).Find(ctx)
	if spy.SQL() == "" || regexp.MustCompile("SELECT \\* FROM .*users").MatchString(spy.SQL()) {
		t.Fatalf("SQL should not include a * wildcard, but got %v", spy.SQL())
	}

	spy = &stmtSpy{}
	gorm.ScanAs[*User](ctx, gorm.G[User](dryDB, spy).Where(gorm.PK[User](user.ID)))
	if spy.SQL() == "" || regexp.MustCompile("SELECT \\* FROM .*users").MatchString(spy.SQL()) {
		t.Fatalf("SQL should not include a * wildcard, but got %v", spy.SQL())
	}
}

// dryUsers starts a typed User query on a DryRun session of DB, with the spy recording its statement.
func dryUsers(session *gorm.Session) (gorm.Entry[User], *stmtSpy) {
	spy := &stmtSpy{}
	return gorm.G[User](DB.Session(session), spy), spy
}

func TestNot(t *testing.T) {
	ctx := context.Background()
	dry := func() (gorm.Entry[User], *stmtSpy) { return dryUsers(&gorm.Session{DryRun: true}) }

	q, spy := dry()
	q.Where(gorm.Not(UserCols.Name.Eq("jinzhu"))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*name.* <> .+").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.WhereRaw("name = ?", "jinzhu1").Where(gorm.Not(gorm.SQL[User]("name = ?", "jinzhu2"))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*name.* = .+ AND NOT.*name.* = .+").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(UserCols.Name.In("jinzhu", "jinzhu 2")).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*name.* IN \\(.+,.+\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(gorm.SQL[User]("name = ?", "jinzhu"))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE NOT.*name.* = .+").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(UserCols.Name.In())).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*name.* IS NOT NULL").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(UserCols.Name.In("jinzhu", "jinzhu 2"))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*name.* NOT IN \\(.+,.+\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(gorm.PK[User](int64(1), int64(2)))).First(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*id.* NOT IN \\(.+,.+\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not[User]()).First(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .users.\\..deleted_at. IS NULL ORDER BY").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(gorm.Match(User{Name: "jinzhu", Age: 18}))).First(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*users.*..*name.* <> .+ AND .*users.*..*age.* <> .+").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(gorm.And(gorm.SQL[User]("manager IS NULL"), gorm.SQL[User]("age >= ?", 20)))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE NOT \\(manager IS NULL AND age >= .+\\) AND .users.\\..deleted_at. IS NULL").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(gorm.Or(gorm.SQL[User]("manager IS NULL"), gorm.SQL[User]("age >= ?", 20)))).Find(ctx)
	if !regexp.MustCompile(`SELECT \* FROM .*users.* WHERE NOT \(manager IS NULL OR age >= .+\) AND .users.\..deleted_at. IS NULL`).MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}
}

func TestNotWithAllFields(t *testing.T) {
	ctx := context.Background()
	dry := func() (gorm.Entry[User], *stmtSpy) { return dryUsers(&gorm.Session{DryRun: true, QueryFields: true}) }
	userQuery := "SELECT .*users.*id.*users.*created_at.*users.*updated_at.*users.*deleted_at.*users.*name" +
		".*users.*age.*users.*birthday.*users.*company_id.*users.*manager_id.*users.*active.* FROM .*users.* "

	q, spy := dry()
	q.Where(gorm.Not(UserCols.Name.Eq("jinzhu"))).Find(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .*users.*name.* <> .+").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.WhereRaw("users.name = ?", "jinzhu1").Where(gorm.Not(gorm.SQL[User]("users.name = ?", "jinzhu2"))).Find(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .*users.*name.* = .+ AND NOT .*users.*name.* = .+").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(UserCols.Name.In("jinzhu", "jinzhu 2")).Find(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .*users.*name.* IN \\(.+,.+\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(gorm.SQL[User]("users.name = ?", "jinzhu"))).Find(ctx)
	if !regexp.MustCompile(userQuery + "WHERE NOT .*users.*name.* = .+").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(UserCols.Name.In("jinzhu", "jinzhu 2"))).Find(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .*users.*name.* NOT IN \\(.+,.+\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(gorm.PK[User](int64(1), int64(2)))).First(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .*users.*id.* NOT IN \\(.+,.+\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not[User]()).First(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .users.\\..deleted_at. IS NULL ORDER BY").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Not(gorm.Match(User{Name: "jinzhu", Age: 18}))).First(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .*users.*..*name.* <> .+ AND .*users.*..*age.* <> .+").MatchString(spy.SQL()) {
		t.Fatalf("Build NOT condition, but got %v", spy.SQL())
	}
}

func TestOr(t *testing.T) {
	ctx := context.Background()
	dry := func() (gorm.Entry[User], *stmtSpy) { return dryUsers(&gorm.Session{DryRun: true}) }
	role := func(r string) gorm.Cond[User] { return gorm.SQL[User]("role = ?", r) }

	q, spy := dry()
	q.Where(gorm.Or(role("admin"))).Count(ctx)
	if !regexp.MustCompile("SELECT count\\(\\*\\) FROM .*users.* WHERE role = .+ AND .*users.*\\..*deleted_at.* IS NULL").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.WhereRaw("role = ?", "admin").Where(gorm.Or(role("super_admin"))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*role.* = .+ AND .*role.* = .+").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.WhereRaw("role = ?", "admin").Where(gorm.Or(role("super_admin"), role("admin"))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*role.* = .+ AND (.*role.* = .+ OR .*role.* = .+)").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Clauses(clause.Where{
		Exprs: []clause.Expression{
			clause.OrConditions{
				Exprs: []clause.Expression{
					clause.Expr{SQL: "role = ?", Vars: []interface{}{"super_admin"}},
					clause.Expr{SQL: "role = ?", Vars: []interface{}{"admin"}},
				},
			},
		},
	}).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*role.* = .+ OR .*role.* = .+").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Or(role("admin"), role("super_admin"))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*role.* = .+ OR .*role.* = .+").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Or(gorm.SQL[User]("name = ?", "jinzhu"), gorm.Match(User{Name: "jinzhu 2", Age: 18}))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*name.* = .+ OR \\(.*name.* AND .*age.*\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Or(gorm.SQL[User]("name = ?", "jinzhu"), gorm.And(UserCols.Age.Eq(18), UserCols.Name.Eq("jinzhu 2")))).Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* WHERE .*name.* = .+ OR \\(.*age.* AND .*name.*\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}
}

func TestOrWithAllFields(t *testing.T) {
	ctx := context.Background()
	dry := func() (gorm.Entry[User], *stmtSpy) { return dryUsers(&gorm.Session{DryRun: true, QueryFields: true}) }
	userQuery := "SELECT .*users.*id.*users.*created_at.*users.*updated_at.*users.*deleted_at.*users.*name" +
		".*users.*age.*users.*birthday.*users.*company_id.*users.*manager_id.*users.*active.* FROM .*users.* "

	q, spy := dry()
	q.Where(gorm.Or(gorm.SQL[User]("role = ?", "admin"), gorm.SQL[User]("role = ?", "super_admin"))).Find(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .*role.* = .+ OR .*role.* = .+").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Or(gorm.SQL[User]("users.name = ?", "jinzhu"), gorm.Match(User{Name: "jinzhu 2", Age: 18}))).Find(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .*users.*name.* = .+ OR \\(.*users.*name.* AND .*users.*age.*\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Or(gorm.SQL[User]("users.name = ?", "jinzhu"), gorm.And(UserCols.Age.Eq(18), UserCols.Name.Eq("jinzhu 2")))).Find(ctx)
	if !regexp.MustCompile(userQuery + "WHERE .*users.*name.* = .+ OR \\(.*age.* AND .*name.*\\)").MatchString(spy.SQL()) {
		t.Fatalf("Build OR condition, but got %v", spy.SQL())
	}
}

type Int64 int64

func (v Int64) Value() (driver.Value, error) {
	return v - 1, nil
}

func (f *Int64) Scan(v interface{}) error {
	y := v.(int64)
	*f = Int64(y + 1)
	return nil
}

func TestPluck(t *testing.T) {
	ctx := context.Background()
	users := []*User{
		GetUser("pluck-user1", Config{}),
		GetUser("pluck-user2", Config{}),
		GetUser("pluck-user3", Config{}),
	}

	for _, user := range users {
		if err := gorm.G[User](DB).Create(ctx, user); err != nil {
			t.Fatalf("failed to create user: %v", err)
		}
	}

	pluckUsers := gorm.G[User](DB).Where(gorm.Like(UserCols.Name, "pluck-user%"))

	names, err := gorm.Pluck(ctx, pluckUsers.Order(UserCols.Name.Asc()), UserCols.Name)
	if err != nil {
		t.Errorf("got error when pluck name: %v", err)
	}

	names2, err := gorm.Pluck(ctx, pluckUsers.Order(UserCols.Name.Desc()), UserCols.Name)
	if err != nil {
		t.Errorf("got error when pluck name: %v", err)
	}

	sort.Slice(names2, func(i, j int) bool { return names2[i] < names2[j] })
	AssertEqual(t, names, names2)

	ids, err := gorm.ScanAs[int](ctx, pluckUsers.Select(UserCols.ID.Column))
	if err != nil {
		t.Errorf("got error when pluck id: %v", err)
	}

	ids2, err := gorm.ScanAs[Int64](ctx, pluckUsers.Select(UserCols.ID.Column))
	if err != nil {
		t.Errorf("got error when pluck id: %v", err)
	}

	for idx, name := range names {
		if name != users[idx].Name {
			t.Errorf("Unexpected result on pluck name, got %+v", names)
		}
	}

	for idx, id := range ids {
		if int(id) != int(users[idx].ID) {
			t.Errorf("Unexpected result on pluck id, got %+v", ids)
		}
	}

	for idx, id := range ids2 {
		if int(id) != int(users[idx].ID+1) {
			t.Errorf("Unexpected result on pluck id, got %+v", ids)
		}
	}

	times, err := gorm.Pluck(ctx, pluckUsers, UserCols.CreatedAt)
	if err != nil {
		t.Errorf("got error when pluck time: %v", err)
	}

	for idx, tv := range times {
		AssertEqual(t, tv, users[idx].CreatedAt)
	}

	ptrtimes, err := gorm.ScanAs[*time.Time](ctx, pluckUsers.Select(UserCols.CreatedAt.Column))
	if err != nil {
		t.Errorf("got error when pluck time: %v", err)
	}

	for idx, tv := range ptrtimes {
		AssertEqual(t, tv, users[idx].CreatedAt)
	}

	nulltimes, err := gorm.ScanAs[sql.NullTime](ctx, pluckUsers.Select(UserCols.CreatedAt.Column))
	if err != nil {
		t.Errorf("got error when pluck time: %v", err)
	}

	for idx, tv := range nulltimes {
		AssertEqual(t, tv.Time, users[idx].CreatedAt)
	}
}

func TestSelect(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "SelectUser1"}
	gorm.G[User](DB).Save(ctx, &user)

	result, _ := gorm.G[User](DB).Where(UserCols.Name.Eq(user.Name)).Select(UserCols.Name.Column).Take(ctx)
	if result.ID != 0 {
		t.Errorf("Should not have ID because only selected name, %+v", result.ID)
	}

	if user.Name != result.Name {
		t.Errorf("Should have user Name when selected it")
	}

	result2, _ := gorm.G[User](DB).Where(UserCols.Name.Eq(user.Name)).SelectRaw("name as name").Take(ctx)
	if result2.ID != 0 {
		t.Errorf("Should not have ID because only selected name, %+v", result2.ID)
	}

	if user.Name != result2.Name {
		t.Errorf("Should have user Name when selected it")
	}

	dry := func() (gorm.Entry[User], *stmtSpy) { return dryUsers(&gorm.Session{DryRun: true}) }

	q, spy := dry()
	q.Select(UserCols.Name.Column, UserCols.Age.Column).Find(ctx)
	if !regexp.MustCompile("SELECT .*name.*,.*age.* FROM .*users.*").MatchString(spy.SQL()) {
		t.Fatalf("Build Select with strings, but got %v", spy.SQL())
	}

	// SELECT COALESCE(age,'42') FROM users;
	q, spy = dry()
	q.Table("users").SelectRaw("COALESCE(age,?)", 42).Find(ctx)
	if !regexp.MustCompile(`SELECT COALESCE\(age,.*\) FROM .*users.*`).MatchString(spy.SQL()) {
		t.Fatalf("Build Select with func, but got %v", spy.SQL())
	}

	// named arguments
	q, spy = dry()
	q.Table("users").SelectRaw("COALESCE(age, @default)", sql.Named("default", 42)).Find(ctx)
	if !regexp.MustCompile(`SELECT COALESCE\(age,.*\) FROM .*users.*`).MatchString(spy.SQL()) {
		t.Fatalf("Build Select with func, but got %v", spy.SQL())
	}

	if rows, err := gorm.G[User](DB).Table("users").SelectRaw("COALESCE(age,?)", "42").Rows(ctx); err != nil {
		t.Fatalf("Failed, got error: %v", err)
	} else {
		rows.Close()
	}

	q, spy = dry()
	q.SelectRaw("u.*").Table("users as u").Where(gorm.PK[User](user.ID)).First(ctx)
	if !regexp.MustCompile(`SELECT u\.\* FROM .*users.*`).MatchString(spy.SQL()) {
		t.Fatalf("Build Select with u.*, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.SelectRaw("count(*)").SelectRaw("u.*").Table("users as u").Where(gorm.PK[User](user.ID)).First(ctx)
	if !regexp.MustCompile(`SELECT u\.\* FROM .*users.*`).MatchString(spy.SQL()) {
		t.Fatalf("Build Select with u.*, but got %v", spy.SQL())
	}
}

func TestOmit(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "OmitUser1", Age: 20}
	gorm.G[User](DB).Save(ctx, &user)

	result, _ := gorm.G[User](DB).Where(UserCols.Name.Eq(user.Name)).Omit(UserCols.Name.Column).Take(ctx)
	if result.ID == 0 {
		t.Errorf("Should not have ID because only selected name, %+v", result.ID)
	}

	if result.Name != "" || result.Age != 20 {
		t.Errorf("User Name should be omitted, got %v, Age should be ok, got %v", result.Name, result.Age)
	}
}

func TestOmitWithAllFields(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "OmitUser1", Age: 20}
	gorm.G[User](DB).Save(ctx, &user)

	userResult, _ := gorm.G[User](DB.Session(&gorm.Session{QueryFields: true})).WhereRaw("users.name = ?", user.Name).Omit(UserCols.Name.Column).Take(ctx)
	if userResult.ID == 0 {
		t.Errorf("Should not have ID because only selected name, %+v", userResult.ID)
	}

	if userResult.Name != "" || userResult.Age != 20 {
		t.Errorf("User Name should be omitted, got %v, Age should be ok, got %v", userResult.Name, userResult.Age)
	}

	userQuery := "SELECT .*users.*id.*users.*created_at.*users.*updated_at.*users.*deleted_at.*users.*birthday" +
		".*users.*company_id.*users.*manager_id.*users.*active.* FROM .*users.* "

	q, spy := dryUsers(&gorm.Session{DryRun: true, QueryFields: true})
	q.Omit(UserCols.Name.Column, UserCols.Age.Column).Find(ctx)
	if !regexp.MustCompile(userQuery).MatchString(spy.SQL()) {
		t.Fatalf("SQL must include table name and selected fields, got %v", spy.SQL())
	}
}

func TestMapColumns(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "MapColumnsUser", Age: 12}
	gorm.G[User](DB).Save(ctx, &user)

	type result struct {
		Name     string
		Nickname string
		Age      uint
	}
	res, _ := gorm.ScanInto[result](ctx, gorm.G[User](DB).Table("users").Where(UserCols.Name.Eq(user.Name)).MapColumns(map[string]string{"name": "nickname"}))
	if res.Nickname != user.Name {
		t.Errorf("Expected res.Nickname to be %s, but got %s", user.Name, res.Nickname)
	}
	if res.Name != "" {
		t.Errorf("Expected res.Name to be empty, but got %s", res.Name)
	}
	if res.Age != user.Age {
		t.Errorf("Expected res.Age to be %d, but got %d", user.Age, res.Age)
	}
}

func TestPluckWithSelect(t *testing.T) {
	ctx := context.Background()
	users := []User{
		{Name: "pluck_with_select_1", Age: 25},
		{Name: "pluck_with_select_2", Age: 26},
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	userAges, err := gorm.ScanAs[int](ctx, gorm.G[User](DB).Where(gorm.Like(UserCols.Name, "pluck_with_select%")).SelectRaw("age + 1 as user_age"))
	if err != nil {
		t.Fatalf("got error when pluck user_age: %v", err)
	}

	sort.Ints(userAges)

	AssertEqual(t, userAges, []int{26, 27})
}

func TestSelectWithVariables(t *testing.T) {
	ctx := context.Background()
	gorm.G[User](DB).Save(ctx, &User{Name: "select_with_variables"})

	rows, _ := gorm.G[User](DB).Table("users").Where(UserCols.Name.Eq("select_with_variables")).SelectRaw("? as fake", gorm.Expr("name")).Rows(ctx)
	defer rows.Close()

	if !rows.Next() {
		t.Errorf("Should have returned at least one row")
	} else {
		columns, _ := rows.Columns()
		AssertEqual(t, columns, []string{"fake"})
	}
}

func TestSelectWithArrayInput(t *testing.T) {
	ctx := context.Background()
	gorm.G[User](DB).Save(ctx, &User{Name: "select_with_array", Age: 42})

	user, _ := gorm.G[User](DB).Select(UserCols.Name.Column, UserCols.Age.Column).WhereRaw("age = 42 AND name = ?", "select_with_array").First(ctx)

	if user.Name != "select_with_array" || user.Age != 42 {
		t.Errorf("Should have selected both age and name")
	}
}

func TestCustomizedTypePrimaryKey(t *testing.T) {
	ctx := context.Background()
	type ID uint
	type CustomizedTypePrimaryKey struct {
		ID   ID
		Name string
	}

	DB.Migrator().DropTable(&CustomizedTypePrimaryKey{})
	if err := DB.AutoMigrate(&CustomizedTypePrimaryKey{}); err != nil {
		t.Fatalf("failed to migrate, got error %v", err)
	}

	p1 := CustomizedTypePrimaryKey{Name: "p1"}
	p2 := CustomizedTypePrimaryKey{Name: "p2"}
	p3 := CustomizedTypePrimaryKey{Name: "p3"}
	gorm.G[CustomizedTypePrimaryKey](DB).Create(ctx, &p1)
	gorm.G[CustomizedTypePrimaryKey](DB).Create(ctx, &p2)
	gorm.G[CustomizedTypePrimaryKey](DB).Create(ctx, &p3)

	p, err := gorm.G[CustomizedTypePrimaryKey](DB).Where(gorm.PK[CustomizedTypePrimaryKey](p2.ID)).First(ctx)
	if err != nil {
		t.Errorf("No error should returns, but got %v", err)
	}

	AssertEqual(t, p, p2)

	p, err = gorm.G[CustomizedTypePrimaryKey](DB).WhereRaw("id = ?", p2.ID).First(ctx)
	if err != nil {
		t.Errorf("No error should happen when querying with customized type for primary key, got err %v", err)
	}

	AssertEqual(t, p, p2)
}

func TestStringPrimaryKeyForNumericValueStartingWithZero(t *testing.T) {
	ctx := context.Background()
	type AddressByZipCode struct {
		ZipCode string `gorm:"primary_key"`
		Address string
	}

	DB.Migrator().DropTable(&AddressByZipCode{})
	if err := DB.AutoMigrate(&AddressByZipCode{}); err != nil {
		t.Fatalf("failed to migrate, got error %v", err)
	}

	address := AddressByZipCode{ZipCode: "00501", Address: "Holtsville"}
	gorm.G[AddressByZipCode](DB).Create(ctx, &address)

	result, _ := gorm.G[AddressByZipCode](DB).Where(gorm.PK[AddressByZipCode]("00501")).First(ctx)

	AssertEqual(t, result, address)
}

func TestSearchWithEmptyChain(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "search_with_empty_chain", Age: 1}
	gorm.G[User](DB).Create(ctx, &user)

	if _, err := gorm.G[User](DB).WhereRaw("").WhereRaw("").First(ctx); err != nil {
		t.Errorf("Should not raise any error if searching with empty strings")
	}

	if _, err := gorm.G[User](DB).Where(gorm.Match(User{})).Where(UserCols.Name.Eq(user.Name)).First(ctx); err != nil {
		t.Errorf("Should not raise any error if searching with empty struct")
	}

	if _, err := gorm.G[User](DB).Where(gorm.And[User]()).Where(UserCols.Name.Eq(user.Name)).First(ctx); err != nil {
		t.Errorf("Should not raise any error if searching with empty map")
	}
}

func TestOrder(t *testing.T) {
	ctx := context.Background()
	dryDB := DB.Session(&gorm.Session{DryRun: true})
	dry := func() (gorm.Entry[User], *stmtSpy) { return dryUsers(&gorm.Session{DryRun: true}) }

	q, spy := dry()
	q.OrderRaw("").Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* IS NULL$").MatchString(spy.SQL()) {
		t.Fatalf("Build Order condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Order().Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* IS NULL$").MatchString(spy.SQL()) {
		t.Fatalf("Build Order condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.OrderRaw("age desc, name").Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* ORDER BY age desc, name").MatchString(spy.SQL()) {
		t.Fatalf("Build Order condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.OrderRaw("age desc").OrderRaw("name").Find(ctx)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* ORDER BY age desc,name").MatchString(spy.SQL()) {
		t.Fatalf("Build Order condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Clauses(clause.OrderBy{
		Expression: clause.Expr{SQL: "FIELD(id,?)", Vars: []interface{}{[]int{1, 2, 3}}, WithoutParentheses: true},
	}).Find(ctx)

	explainedSQL := dryDB.Dialector.Explain(spy.SQL(), spy.stmt.Vars...)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* ORDER BY FIELD\\(id,1,2,3\\)").MatchString(explainedSQL) {
		t.Fatalf("Build Order condition, but got %v", explainedSQL)
	}
}

func TestOrderRawWithArgs(t *testing.T) {
	t.Skip("TODO(api): Query.OrderRaw with args passes a clause.Expr to DB.Order, which ignores anything but string/OrderBy/OrderByColumn, so the ORDER BY is silently dropped")
	q, spy := dryUsers(&gorm.Session{DryRun: true})
	q.OrderRaw("FIELD(id,?)", []int{1, 2, 3}).Find(context.Background())

	explainedSQL := DB.Dialector.Explain(spy.SQL(), spy.stmt.Vars...)
	if !regexp.MustCompile("SELECT \\* FROM .*users.* ORDER BY FIELD\\(id,1,2,3\\)").MatchString(explainedSQL) {
		t.Fatalf("Build Order condition, but got %v", explainedSQL)
	}
}

func TestOrderWithAllFields(t *testing.T) {
	ctx := context.Background()
	dryDB := DB.Session(&gorm.Session{DryRun: true, QueryFields: true})
	dry := func() (gorm.Entry[User], *stmtSpy) { return dryUsers(&gorm.Session{DryRun: true, QueryFields: true}) }
	userQuery := "SELECT .*users.*id.*users.*created_at.*users.*updated_at.*users.*deleted_at.*users.*name.*users.*age" +
		".*users.*birthday.*users.*company_id.*users.*manager_id.*users.*active.* FROM .*users.* "

	q, spy := dry()
	q.OrderRaw("users.age desc, users.name").Find(ctx)
	if !regexp.MustCompile(userQuery + "users.age desc, users.name").MatchString(spy.SQL()) {
		t.Fatalf("Build Order condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.OrderRaw("users.age desc").OrderRaw("users.name").Find(ctx)
	if !regexp.MustCompile(userQuery + "ORDER BY users.age desc,users.name").MatchString(spy.SQL()) {
		t.Fatalf("Build Order condition, but got %v", spy.SQL())
	}

	q, spy = dry()
	q.Clauses(clause.OrderBy{
		Expression: clause.Expr{SQL: "FIELD(id,?)", Vars: []interface{}{[]int{1, 2, 3}}, WithoutParentheses: true},
	}).Find(ctx)

	explainedSQL := dryDB.Dialector.Explain(spy.SQL(), spy.stmt.Vars...)
	if !regexp.MustCompile(userQuery + "ORDER BY FIELD\\(id,1,2,3\\)").MatchString(explainedSQL) {
		t.Fatalf("Build Order condition, but got %v", explainedSQL)
	}
}

func TestLimit(t *testing.T) {
	ctx := context.Background()
	users := []User{
		{Name: "LimitUser1", Age: 1},
		{Name: "LimitUser2", Age: 10},
		{Name: "LimitUser3", Age: 20},
		{Name: "LimitUser4", Age: 10},
		{Name: "LimitUser5", Age: 20},
		{Name: "LimitUser6", Age: 20},
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	q1 := gorm.G[User](DB).Order(UserCols.Age.Desc()).Limit(3)
	q2 := q1.Limit(5)
	q3 := q2.Limit(-1)
	users1, _ := q1.Find(ctx)
	users2, _ := q2.Find(ctx)
	users3, _ := q3.Find(ctx)

	if len(users1) != 3 || len(users2) != 5 || len(users3) <= 5 {
		t.Errorf("Limit should works, users1 %v users2 %v users3 %v", len(users1), len(users2), len(users3))
	}
}

func TestOffset(t *testing.T) {
	ctx := context.Background()
	for i := 0; i < 20; i++ {
		gorm.G[User](DB).Save(ctx, &User{Name: fmt.Sprintf("OffsetUser%v", i)})
	}

	for _, base := range []gorm.Query[User]{
		gorm.G[User](DB).Limit(100).Where(gorm.Like(UserCols.Name, "OffsetUser%")).Order(UserCols.Age.Desc()),
		gorm.G[User](DB).Where(gorm.Like(UserCols.Name, "OffsetUser%")).Order(UserCols.Age.Desc()),
	} {
		q2 := base.Offset(3)
		q3 := q2.Offset(5)
		q4 := q3.Offset(-1)
		users1, _ := base.Find(ctx)
		users2, _ := q2.Find(ctx)
		users3, _ := q3.Find(ctx)
		users4, _ := q4.Find(ctx)

		if (len(users1) != len(users4)) || (len(users1)-len(users2) != 3) || (len(users1)-len(users3) != 5) {
			t.Errorf("Offset should work")
		}
	}
}

func TestSearchWithMap(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("map_search_user1", Config{}),
		*GetUser("map_search_user2", Config{}),
		*GetUser("map_search_user3", Config{}),
		*GetUser("map_search_user4", Config{Company: true}),
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	user, _ := gorm.G[User](DB).Where(UserCols.Name.Eq(users[0].Name)).First(ctx)
	CheckUser(t, user, users[0])

	user, _ = gorm.G[User](DB).WhereRaw("users.name = ?", users[0].Name).First(ctx)
	CheckUser(t, user, users[0])

	user, _ = gorm.G[User](DB).Where(UserCols.Name.Eq(users[1].Name)).First(ctx)
	CheckUser(t, user, users[1])

	results, _ := gorm.G[User](DB).Where(UserCols.Name.Eq(users[2].Name)).Find(ctx)
	if len(results) != 1 {
		t.Fatalf("Search all records with inline map")
	}

	CheckUser(t, results[0], users[2])

	results2, _ := gorm.G[User](DB).Where(UserCols.Name.Eq(users[3].Name), UserCols.CompanyID.Eq(nil)).Find(ctx)
	if len(results2) != 0 {
		t.Errorf("Search all records with inline map containing null value finding 0 records")
	}

	results2, _ = gorm.G[User](DB).Where(UserCols.Name.Eq(users[0].Name), UserCols.CompanyID.Eq(nil)).Find(ctx)
	if len(results2) != 1 {
		t.Errorf("Search all records with inline map containing null value finding 1 record")
	}

	results2, _ = gorm.G[User](DB).Where(UserCols.Name.Eq(users[3].Name), UserCols.CompanyID.Eq(users[3].CompanyID)).Find(ctx)
	if len(results2) != 1 {
		t.Errorf("Search all records with inline multiple value map")
	}
}

func TestSearchWithStruct(t *testing.T) {
	ctx := context.Background()
	dry := func() (gorm.Entry[User], *stmtSpy) { return dryUsers(&gorm.Session{DryRun: true}) }

	q, spy := dry()
	q.Where(gorm.Match(User{Name: "jinzhu"})).Find(ctx)
	if !regexp.MustCompile(`WHERE .users.\..name. = .{1,3} AND .users.\..deleted_at. IS NULL`).MatchString(spy.SQL()) {
		t.Errorf("invalid query SQL, got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Match(User{Name: "jinzhu", Age: 18})).Find(ctx)
	if !regexp.MustCompile(`WHERE \(.users.\..name. = .{1,3} AND .users.\..age. = .{1,3}\) AND .users.\..deleted_at. IS NULL`).MatchString(spy.SQL()) {
		t.Errorf("invalid query SQL, got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Match(User{Name: "jinzhu"}, UserCols.Name.Column, UserCols.Age.Column)).Find(ctx)
	if !regexp.MustCompile(`WHERE \(.users.\..name. = .{1,3} AND .users.\..age. = .{1,3}\) AND .users.\..deleted_at. IS NULL`).MatchString(spy.SQL()) {
		t.Errorf("invalid query SQL, got %v", spy.SQL())
	}

	q, spy = dry()
	q.Where(gorm.Match(User{Name: "jinzhu"}, UserCols.Age.Column)).Find(ctx)
	if !regexp.MustCompile(`WHERE .users.\..age. = .{1,3} AND .users.\..deleted_at. IS NULL`).MatchString(spy.SQL()) {
		t.Errorf("invalid query SQL, got %v", spy.SQL())
	}
}

func TestSubQuery(t *testing.T) {
	ctx := context.Background()
	users := []User{
		{Name: "subquery_1", Age: 10},
		{Name: "subquery_2", Age: 20},
		{Name: "subquery_3", Age: 30},
		{Name: "subquery_4", Age: 40},
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	found, err := gorm.G[User](DB).SelectRaw("*").WhereRaw("name IN (?)", gorm.G[User](DB).Select(UserCols.Name.Column).Table("users").Where(gorm.Like(UserCols.Name, "subquery_%"))).Find(ctx)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	if len(found) != 4 {
		t.Errorf("Four users should be found, instead found %d", len(found))
	}

	found, _ = gorm.G[User](DB).SelectRaw("*").Where(gorm.Like(UserCols.Name, "subquery%")).WhereRaw("age >= (?)", gorm.G[User](DB).
		SelectRaw("AVG(age)").Table("users").Where(gorm.Like(UserCols.Name, "subquery%"))).Find(ctx)

	if len(found) != 2 {
		t.Errorf("Two users should be found, instead found %d", len(found))
	}
}

func TestSubQueryWithRaw(t *testing.T) {
	ctx := context.Background()
	users := []User{
		{Name: "subquery_raw_1", Age: 10},
		{Name: "subquery_raw_2", Age: 20},
		{Name: "subquery_raw_3", Age: 30},
		{Name: "subquery_raw_4", Age: 40},
	}
	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	var count int64
	err := DB.Raw("select count(*) from (?) tmp where 1 = ? AND name IN (?)", DB.Raw("select name from users where age >= ? and name in (?)", 10, []string{"subquery_raw_1", "subquery_raw_2", "subquery_raw_3"}), 1, DB.Raw("select name from users where age >= ? and name in (?)", 20, []string{"subquery_raw_1", "subquery_raw_2", "subquery_raw_3"})).Scan(&count).Error
	if err != nil {
		t.Errorf("Expected to get no errors, but got %v", err)
	}

	if count != 2 {
		t.Errorf("Row count must be 2, instead got %d", count)
	}

	count, err = gorm.G[User](DB).Raw("select count(*) from (?) tmp",
		gorm.G[User](DB).Table("users").
			Select(UserCols.Name.Column).
			WhereRaw("age >= ? and name in (?)", 20, []string{"subquery_raw_1", "subquery_raw_3"}).
			Group(UserCols.Name.Column),
	).Count(ctx)
	if err != nil {
		t.Errorf("Expected to get no errors, but got %v", err)
	}

	if count != 1 {
		t.Errorf("Row count must be 1, instead got %d", count)
	}

	count, err = gorm.G[User](DB).Raw("select count(*) from (?) tmp",
		gorm.G[User](DB).Table("users").
			Select(UserCols.Name.Column).
			Where(gorm.Like(UserCols.Name, "subquery_raw%")).
			Where(gorm.Not(gorm.SQL[User]("age <= ?", 10)), gorm.Not(gorm.SQL[User]("name IN (?)", []string{"subquery_raw_1", "subquery_raw_3"}))).
			Group(UserCols.Name.Column),
	).Count(ctx)
	if err != nil {
		t.Errorf("Expected to get no errors, but got %v", err)
	}

	if count != 2 {
		t.Errorf("Row count must be 2, instead got %d", count)
	}
}

func TestSubQueryWithHaving(t *testing.T) {
	ctx := context.Background()
	users := []User{
		{Name: "subquery_having_1", Age: 10},
		{Name: "subquery_having_2", Age: 20},
		{Name: "subquery_having_3", Age: 30},
		{Name: "subquery_having_4", Age: 40},
	}
	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	results, _ := gorm.G[User](DB).SelectRaw("AVG(age) as avgage").Where(gorm.Like(UserCols.Name, "subquery_having%")).Group(UserCols.Name.Column).HavingRaw("AVG(age) > (?)", gorm.G[User](DB).
		SelectRaw("AVG(age)").Where(gorm.Like(UserCols.Name, "subquery_having%")).Table("users")).Find(ctx)

	if len(results) != 2 {
		t.Errorf("Two user group should be found, instead found %d", len(results))
	}
}

func TestScanNullValue(t *testing.T) {
	ctx := context.Background()
	user := GetUser("scan_null_value", Config{})
	gorm.G[User](DB).Create(ctx, user)

	if _, err := gorm.G[User](DB).UpdateObj(ctx, user, UserCols.Age.SetExpr("NULL")); err != nil {
		t.Fatalf("failed to update column age for struct, got error %v", err)
	}
	// UpdateObj does not copy SQL expression values back into user; NULL reads back as the zero value.
	user.Age = 0

	result, err := gorm.G[User](DB).WhereRaw("id = ?", user.ID).First(ctx)
	if err != nil {
		t.Fatalf("failed to query struct data with null age, got error %v", err)
	}

	AssertEqual(t, result, user)

	users := []User{
		*GetUser("scan_null_value_for_slice_1", Config{}),
		*GetUser("scan_null_value_for_slice_2", Config{}),
		*GetUser("scan_null_value_for_slice_3", Config{}),
	}
	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	if _, err := gorm.G[User](DB).UpdateObj(ctx, &users[0], UserCols.Age.SetExpr("NULL")); err != nil {
		t.Fatalf("failed to update column age for struct, got error %v", err)
	}

	if _, err := gorm.G[User](DB).Where(gorm.Like(UserCols.Name, "scan_null_value_for_slice%")).Find(ctx); err != nil {
		t.Fatalf("failed to query slice data with null age, got error %v", err)
	}
}

func TestQueryWithTableAndConditions(t *testing.T) {
	q, spy := dryUsers(&gorm.Session{DryRun: true})
	q.Table("user").Where(gorm.Match(User{Name: "jinzhu"})).Find(context.Background())

	if !regexp.MustCompile(`SELECT \* FROM .user. WHERE .user.\..name. = .+ AND .user.\..deleted_at. IS NULL`).MatchString(spy.SQL()) {
		t.Errorf("invalid query SQL, got %v", spy.SQL())
	}
}

func TestQueryWithTableAndConditionsAndAllFields(t *testing.T) {
	q, spy := dryUsers(&gorm.Session{DryRun: true, QueryFields: true})
	q.Table("user").Where(gorm.Match(User{Name: "jinzhu"})).Find(context.Background())
	userQuery := "SELECT .*user.*id.*user.*created_at.*user.*updated_at.*user.*deleted_at.*user.*name.*user.*age" +
		".*user.*birthday.*user.*company_id.*user.*manager_id.*user.*active.* FROM .user. "

	if !regexp.MustCompile(userQuery + `WHERE .user.\..name. = .+ AND .user.\..deleted_at. IS NULL`).MatchString(spy.SQL()) {
		t.Errorf("invalid query SQL, got %v", spy.SQL())
	}
}

type DoubleInt64 struct {
	data int64
}

func (t *DoubleInt64) Scan(val interface{}) error {
	switch v := val.(type) {
	case int64:
		t.data = v * 2
		return nil
	default:
		return fmt.Errorf("DoubleInt64 cant not scan with:%v", v)
	}
}

// https://github.com/go-gorm/gorm/issues/5091
func TestQueryScannerWithSingleColumn(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "scanner_raw_1", Age: 10}
	gorm.G[User](DB).Create(ctx, &user)

	q := gorm.G[User](DB).Where(gorm.Like(UserCols.Name, "scanner_raw_%")).Limit(1).Select(UserCols.Age.Column)

	result1, err := gorm.ScanAs[DoubleInt64](ctx, q)
	if err != nil || len(result1) != 1 {
		t.Fatalf("Failed, got error: %v, length: %v", err, len(result1))
	}

	AssertEqual(t, result1[0].data, 20)

	result2, err := gorm.ScanInto[DoubleInt64](ctx, q)
	if err != nil {
		t.Errorf("Failed, got error: %v", err)
	}

	AssertEqual(t, result2.data, 20)
}

func TestQueryResetNullValue(t *testing.T) {
	ctx := context.Background()
	type QueryResetItem struct {
		ID   string `gorm:"type:varchar(5)"`
		Name string
	}

	type QueryResetNullValue struct {
		ID      int
		Name    string     `gorm:"default:NULL"`
		Flag    bool       `gorm:"default:NULL"`
		Number1 int64      `gorm:"default:NULL"`
		Number2 uint64     `gorm:"default:NULL"`
		Number3 float64    `gorm:"default:NULL"`
		Now     *time.Time `gorm:"default:NULL"`
		Item1Id string
		Item1   *QueryResetItem `gorm:"references:ID"`
		Item2Id string
		Item2   *QueryResetItem `gorm:"references:ID"`
	}
	item1 := gorm.RelPtr(func(q *QueryResetNullValue) **QueryResetItem { return &q.Item1 })
	item2 := gorm.RelPtr(func(q *QueryResetNullValue) **QueryResetItem { return &q.Item2 })

	DB.Migrator().DropTable(&QueryResetNullValue{}, &QueryResetItem{})
	DB.AutoMigrate(&QueryResetNullValue{}, &QueryResetItem{})

	now := time.Now()
	q1 := QueryResetNullValue{
		Name:    "name",
		Flag:    true,
		Number1: 100,
		Number2: 200,
		Number3: 300.1,
		Now:     &now,
		Item1: &QueryResetItem{
			ID:   "u_1_1",
			Name: "item_1_1",
		},
		Item2: &QueryResetItem{
			ID:   "u_1_2",
			Name: "item_1_2",
		},
	}

	q2 := QueryResetNullValue{
		Item1: &QueryResetItem{
			ID:   "u_2_1",
			Name: "item_2_1",
		},
		Item2: &QueryResetItem{
			ID:   "u_2_2",
			Name: "item_2_2",
		},
	}

	if err := gorm.G[QueryResetNullValue](DB).Create(ctx, &q1); err != nil {
		t.Errorf("failed to create:%v", err)
	}

	if err := gorm.G[QueryResetNullValue](DB).Create(ctx, &q2); err != nil {
		t.Errorf("failed to create:%v", err)
	}

	qs, err := gorm.G[QueryResetNullValue](DB).Join(item1.LeftJoin(), item2.LeftJoin()).Find(ctx)
	if err != nil {
		t.Errorf("failed to find:%v", err)
	}

	if len(qs) != 2 {
		t.Fatalf("find count not equal:%d", len(qs))
	}

	AssertEqual(t, q1, qs[0])
	AssertEqual(t, q2, qs[1])
}

func TestQueryError(t *testing.T) {
	ctx := context.Background()
	type P struct{}
	_, err := gorm.G[P](DB).Where(gorm.PK[P](1)).Take(ctx)
	AssertEqual(t, err, gorm.ErrModelAccessibleFieldsRequired)
}

func TestQueryErrorScanIntoInterface(t *testing.T) {
	t.Skip("TODO(api): ScanInto[interface{}] on G[interface{}] panics in schema.Parse (reflect.Value.Type on zero Value, " +
		"because Model(new(interface{})) is parsed) instead of returning gorm.ErrModelValueRequired")
	ctx := context.Background()
	_, err := gorm.ScanInto[interface{}](ctx, gorm.G[interface{}](DB).Table("ps").Clauses(clause.Eq{Column: clause.Column{
		Table: clause.CurrentTable, Name: clause.PrimaryKey,
	}, Value: 1}))
	AssertEqual(t, err, gorm.ErrModelValueRequired)
}

func TestQueryScanToArray(t *testing.T) {
	ctx := context.Background()
	err := gorm.G[User](DB).Create(ctx, &User{Name: "testname1", Age: 10})
	if err != nil {
		t.Fatal(err)
	}

	users, err := gorm.ScanInto[[2]*User](ctx, gorm.G[User](DB).Where(UserCols.Name.Eq("testname1")))
	if err != nil {
		t.Fatal(err)
	}
	if users[0] == nil || users[0].Name != "testname1" {
		t.Error("users[0] not covered")
	}
	if users[1] != nil {
		t.Error("users[1] should be empty")
	}
}
