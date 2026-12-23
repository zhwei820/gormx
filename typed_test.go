package gorm_test

import (
	"context"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

type TypedEmbedded struct {
	Code  string
	Score int
}

type typedModel struct {
	ID    uint
	Name  string
	Age   int
	Inner TypedEmbedded `gorm:"embedded;embeddedPrefix:inner_"`
	TypedEmbedded
	Tags  []string `gorm:"serializer:json"`
	Owner *string
}

func TestColResolvesFields(t *testing.T) {
	cases := []struct {
		got, want string
	}{
		{gorm.Col(func(m *typedModel) *uint { return &m.ID }).Name(), "ID"},
		{gorm.Col(func(m *typedModel) *string { return &m.Name }).Name(), "Name"},
		{gorm.Col(func(m *typedModel) *int { return &m.Inner.Score }).Name(), "Inner.Score"},
		{gorm.Col(func(m *typedModel) *string { return &m.Code }).Name(), "TypedEmbedded.Code"},
		{gorm.Col(func(m *typedModel) *TypedEmbedded { return &m.Inner }).Name(), "Inner"},
		{gorm.Col(func(m *typedModel) *[]string { return &m.Tags }).Name(), "Tags"},
		{gorm.Col(func(m *typedModel) **string { return &m.Owner }).Name(), "Owner"},
		{gorm.Col(func(u *User) *uint { return &u.ID }).Name(), "Model.ID"},
		{gorm.ColNamed[typedModel, int]("Inner.Score").Name(), "Inner.Score"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func TestColPanicsOnInvalidSelector(t *testing.T) {
	for name, f := range map[string]func(){
		"outside":   func() { s := "x"; gorm.Col(func(*typedModel) *string { return &s }) },
		"nil":       func() { gorm.Col(func(*typedModel) *string { return nil }) },
		"wrongName": func() { gorm.ColNamed[typedModel, int]("Missing") },
		"wrongType": func() { gorm.ColNamed[typedModel, string]("Age") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: want panic", name)
				}
			}()
			f()
		}()
	}
}

func dryRunDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestTypedQuerySQL(t *testing.T) {
	db := dryRunDB(t)
	ctx := context.Background()
	u := UserCols
	age := gorm.Col(func(m *typedModel) *int { return &m.Age })
	name := gorm.Col(func(m *typedModel) *string { return &m.Name })
	score := gorm.Col(func(m *typedModel) *int { return &m.Inner.Score })
	code := gorm.Col(func(m *typedModel) *string { return &m.Code })

	cases := []struct {
		name string
		run  func(tx *gorm.DB)
		sql  string
		vars int
	}{
		{"eq", func(tx *gorm.DB) { gorm.G[User](tx).Where(u.Name.Eq("a")).Find(ctx) },
			"SELECT * FROM `users` WHERE `users`.`name` = ? AND `users`.`deleted_at` IS NULL", 1},
		{"and-or-not", func(tx *gorm.DB) {
			gorm.G[User](tx).Where(gorm.Or(u.Name.Eq("a"), gorm.And(u.Age.Gt(1), u.Age.Lte(9))), gorm.Not(u.Active.Eq(true))).Find(ctx)
		}, "SELECT * FROM `users` WHERE (`users`.`name` = ? OR (`users`.`age` > ? AND `users`.`age` <= ?)) AND `users`.`active` <> ? AND `users`.`deleted_at` IS NULL", 4},
		{"in-null-like", func(tx *gorm.DB) {
			gorm.G[User](tx).Where(u.Age.In(1, 2), u.Age.NotIn(3), u.Birthday.IsNull(), u.ManagerID.IsNotNull(), gorm.Like(u.Name, "a%")).Find(ctx)
		}, "SELECT * FROM `users` WHERE `users`.`age` IN (?,?) AND `users`.`age` <> ? AND `users`.`birthday` IS NULL AND `users`.`manager_id` IS NOT NULL AND `users`.`name` LIKE ? AND `users`.`deleted_at` IS NULL", 4},
		{"between-col", func(tx *gorm.DB) {
			gorm.G[User](tx).Where(u.Age.Between(1, 5), gorm.EqCol(u.CreatedAt, u.UpdatedAt)).Find(ctx)
		}, "SELECT * FROM `users` WHERE (`users`.`age` BETWEEN ? AND ?) AND `users`.`created_at` = `users`.`updated_at` AND `users`.`deleted_at` IS NULL", 2},
		{"order-limit", func(tx *gorm.DB) {
			gorm.G[User](tx).Order(u.Age.Desc(), u.Name.Asc()).Limit(3).Offset(1).Find(ctx)
		}, "SELECT * FROM `users` WHERE `users`.`deleted_at` IS NULL ORDER BY `users`.`age` DESC,`users`.`name` LIMIT 3 OFFSET 1", 0},
		{"select-group-having", func(tx *gorm.DB) {
			gorm.G[User](tx).Select(u.Name.Column, u.Age.Column).Group(u.Name.Column).Having(u.Age.Gt(3)).Find(ctx)
		}, "SELECT `name`,`age` FROM `users` WHERE `users`.`deleted_at` IS NULL GROUP BY `users`.`name` HAVING `users`.`age` > ?", 1},
		{"embedded", func(tx *gorm.DB) {
			gorm.G[typedModel](tx).Where(score.Eq(1), code.Eq("c"), name.Neq("n"), age.Gte(2)).Find(ctx)
		}, "SELECT * FROM `typed_models` WHERE `typed_models`.`inner_score` = ? AND `typed_models`.`code` = ? AND `typed_models`.`name` <> ? AND `typed_models`.`age` >= ?", 4},
		{"raw-and-match", func(tx *gorm.DB) {
			gorm.G[User](tx).WhereRaw("name = ?", "a").Where(gorm.Match(User{Name: "b"}), gorm.SQL[User]("age > ?", 2), gorm.PK[User](1, 2)).Find(ctx)
		}, "SELECT * FROM `users` WHERE name = ? AND `users`.`name` = ? AND age > ? AND `users`.`id` IN (?,?) AND `users`.`deleted_at` IS NULL", 5},
		{"update", func(tx *gorm.DB) {
			gorm.G[User](tx).Where(u.ID.Eq(1)).Update(ctx, u.Name.Set("x"), u.Age.SetExpr("age + ?", 1))
		}, "UPDATE `users` SET `age`=age + ?,`name`=?,`updated_at`=? WHERE `users`.`id` = ? AND `users`.`deleted_at` IS NULL", 4},
		{"delete", func(tx *gorm.DB) { gorm.G[User](tx).Where(u.Age.Lt(1)).Delete(ctx) },
			"UPDATE `users` SET `deleted_at`=? WHERE `users`.`age` < ? AND `users`.`deleted_at` IS NULL", 2},
		{"count-col", func(tx *gorm.DB) { gorm.G[User](tx).Distinct(u.Name.Column).CountCol(ctx, u.Name.Column) },
			"SELECT COUNT(DISTINCT(`name`)) FROM `users` WHERE `users`.`deleted_at` IS NULL", 0},
		{"join-relation", func(tx *gorm.DB) {
			gorm.G[User](tx).Join(u.CompanyRel.InnerJoin(func(j gorm.JoinQuery[Company]) gorm.JoinQuery[Company] {
				return j.Where(CompanyCols.Name.Eq("c"))
			})).Find(ctx)
		}, "INNER JOIN `companies` `Company` ON `users`.`company_id` = `Company`.`id` AND `Company`.`name` = ?", 1},
		{"join-on", func(tx *gorm.DB) {
			gorm.G[User](tx).Join(gorm.On(u.Name, PetCols.Name).As("p").Where(PetCols.ID.Gt(1)).Left()).Find(ctx)
		}, "LEFT JOIN `pets` `p` ON (`users`.`name` = `p`.`name` AND `p`.`id` > ?)", 1},
	}

	for _, c := range cases {
		var captured *gorm.Statement
		tx := db.Session(&gorm.Session{DryRun: true, NewDB: true})
		tx.Callback().Query().After("gorm:query").Register("capture:"+c.name, func(d *gorm.DB) { captured = d.Statement })
		tx.Callback().Update().After("gorm:update").Register("capture:"+c.name, func(d *gorm.DB) { captured = d.Statement })
		tx.Callback().Delete().After("gorm:delete").Register("capture:"+c.name, func(d *gorm.DB) { captured = d.Statement })
		c.run(tx)
		tx.Callback().Query().Remove("capture:" + c.name)
		tx.Callback().Update().Remove("capture:" + c.name)
		tx.Callback().Delete().Remove("capture:" + c.name)
		if captured == nil {
			t.Errorf("%s: no statement", c.name)
			continue
		}
		sql := captured.SQL.String()
		if !strings.Contains(sql, c.sql) {
			t.Errorf("%s:\n got %s\nwant %s", c.name, sql, c.sql)
		}
		if len(captured.Vars) != c.vars {
			t.Errorf("%s: got %d vars %v, want %d", c.name, len(captured.Vars), captured.Vars, c.vars)
		}
	}
}

func TestTypedFieldErrors(t *testing.T) {
	db := dryRunDB(t)
	missing := gorm.ColNamed[typedModel, []string]("Tags")
	_, err := gorm.G[typedModel](db).Where(missing.IsNull()).Find(context.Background())
	if err != nil {
		t.Fatalf("serializer field has a column: %v", err)
	}
}
