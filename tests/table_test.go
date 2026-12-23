package tests_test

import (
	"context"
	"regexp"
	"sync"
	"testing"

	"gorm.io/driver/gaussdb"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"gorm.io/gorm/utils/tests"
	. "gorm.io/gorm/utils/tests"
)

type UserWithTable struct {
	gorm.Model
	Name string
}

func (UserWithTable) TableName() string {
	return "gorm.user"
}

type captureStatementKey struct{}

var captureRegistered sync.Map

// dryRunStatement runs fn on a dry-run session of db and returns the statement built by its last query or create.
func dryRunStatement(t *testing.T, db *gorm.DB, fn func(ctx context.Context, tx *gorm.DB)) *gorm.Statement {
	t.Helper()
	if _, loaded := captureRegistered.LoadOrStore(db.Callback(), true); !loaded {
		capture := func(d *gorm.DB) {
			if p, ok := d.Statement.Context.Value(captureStatementKey{}).(**gorm.Statement); ok {
				*p = d.Statement
			}
		}
		db.Callback().Query().After("gorm:query").Register("tests:capture_statement", capture)
		db.Callback().Create().After("gorm:create").Register("tests:capture_statement", capture)
	}
	var captured *gorm.Statement
	ctx := context.WithValue(context.Background(), captureStatementKey{}, &captured)
	// dry-run queries keep the session's context rather than the finisher's
	fn(ctx, db.Session(&gorm.Session{DryRun: true, Context: ctx}))
	if captured == nil {
		t.Fatalf("no statement captured")
	}
	return captured
}

func TestTable(t *testing.T) {
	dryDB := DB.Session(&gorm.Session{DryRun: true})

	r := dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) { gorm.G[User](tx).Table("`user`").Find(ctx) })
	if !regexp.MustCompile("SELECT \\* FROM `user`").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).Table("user as u").Select(UserCols.Name.Column).Find(ctx)
	})
	if !regexp.MustCompile("SELECT .name. FROM user as u WHERE .u.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) { gorm.G[User](tx).Table("`people`").Table("`user`").Find(ctx) })
	if !regexp.MustCompile("SELECT \\* FROM `user`").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).Table("people as p").Table("user as u").Find(ctx)
	})
	if !regexp.MustCompile("SELECT \\* FROM user as u WHERE .u.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) { gorm.G[User](tx).Table("people as p").Table("user").Find(ctx) })
	if !regexp.MustCompile("SELECT \\* FROM .user. WHERE .user.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) { gorm.G[User](tx).Table("gorm.people").Table("user").Find(ctx) })
	if !regexp.MustCompile("SELECT \\* FROM .user. WHERE .user.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).Table("gorm.user").Select(UserCols.Name.Column).Find(ctx)
	})
	if !regexp.MustCompile("SELECT .name. FROM .gorm.\\..user. WHERE .user.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) { gorm.G[UserWithTable](tx).SelectRaw("name").Find(ctx) })
	if !regexp.MustCompile("SELECT .name. FROM .gorm.\\..user. WHERE .user.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) { gorm.G[UserWithTable](tx).Create(ctx, &UserWithTable{}) })
	if DB.Dialector.Name() != "sqlite" {
		if !regexp.MustCompile(`INSERT INTO .gorm.\..user. (.*name.*) VALUES (.*)`).MatchString(r.SQL.String()) {
			t.Errorf("Table with escape character, got %v", r.SQL.String())
		}
	} else {
		if !regexp.MustCompile(`INSERT INTO .user. (.*name.*) VALUES (.*)`).MatchString(r.SQL.String()) {
			t.Errorf("Table with escape character, got %v", r.SQL.String())
		}
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).TableExpr("(?) as u", gorm.G[User](DB).Select(UserCols.Name.Column).Query).Find(ctx)
	})
	if !regexp.MustCompile("SELECT \\* FROM \\(SELECT .name. FROM .users. WHERE .users.\\..deleted_at. IS NULL\\) as u WHERE .u.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).TableExpr("(?) as u, (?) as p", gorm.G[User](DB).Select(UserCols.Name.Column).Query, gorm.G[Pet](DB).Select(PetCols.Name.Column).Query).Find(ctx)
	})
	if !regexp.MustCompile("SELECT \\* FROM \\(SELECT .name. FROM .users. WHERE .users.\\..deleted_at. IS NULL\\) as u, \\(SELECT .name. FROM .pets. WHERE .pets.\\..deleted_at. IS NULL\\) as p WHERE .u.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).WhereRaw("name = ?", 1).TableExpr("(?) as u, (?) as p", gorm.G[User](DB).Select(UserCols.Name.Column).WhereRaw("name = ?", 2), gorm.G[Pet](DB).WhereRaw("name = ?", 4).Select(PetCols.Name.Column)).WhereRaw("name = ?", 3).Find(ctx)
	})
	if !regexp.MustCompile("SELECT \\* FROM \\(SELECT .name. FROM .users. WHERE name = .+ AND .users.\\..deleted_at. IS NULL\\) as u, \\(SELECT .name. FROM .pets. WHERE name = .+ AND .pets.\\..deleted_at. IS NULL\\) as p WHERE name = .+ AND name = .+ AND .u.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	AssertEqual(t, r.Vars, []interface{}{2, 4, 1, 3})
}

func TestTableWithAllFields(t *testing.T) {
	dryDB := DB.Session(&gorm.Session{DryRun: true, QueryFields: true})
	userQuery := "SELECT .*user.*id.*user.*created_at.*user.*updated_at.*user.*deleted_at.*user.*name.*user.*age" +
		".*user.*birthday.*user.*company_id.*user.*manager_id.*user.*active.* "

	r := dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) { gorm.G[User](tx).Table("`user`").Find(ctx) })
	if !regexp.MustCompile(userQuery + "FROM `user`").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).Table("user as u").Select(UserCols.Name.Column).Find(ctx)
	})
	if !regexp.MustCompile("SELECT .name. FROM user as u WHERE .u.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).Table("gorm.user").Select(UserCols.Name.Column).Find(ctx)
	})
	if !regexp.MustCompile("SELECT .name. FROM .gorm.\\..user. WHERE .user.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) { gorm.G[UserWithTable](tx).SelectRaw("name").Find(ctx) })
	if !regexp.MustCompile("SELECT .name. FROM .gorm.\\..user. WHERE .user.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) { gorm.G[UserWithTable](tx).Create(ctx, &UserWithTable{}) })
	if DB.Dialector.Name() != "sqlite" {
		if !regexp.MustCompile(`INSERT INTO .gorm.\..user. (.*name.*) VALUES (.*)`).MatchString(r.SQL.String()) {
			t.Errorf("Table with escape character, got %v", r.SQL.String())
		}
	} else {
		if !regexp.MustCompile(`INSERT INTO .user. (.*name.*) VALUES (.*)`).MatchString(r.SQL.String()) {
			t.Errorf("Table with escape character, got %v", r.SQL.String())
		}
	}

	userQueryCharacter := "SELECT .*u.*id.*u.*created_at.*u.*updated_at.*u.*deleted_at.*u.*name.*u.*age.*u.*birthday" +
		".*u.*company_id.*u.*manager_id.*u.*active.* "

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).TableExpr("(?) as u", gorm.G[User](DB).Select(UserCols.Name.Column).Query).Find(ctx)
	})
	if !regexp.MustCompile(userQueryCharacter + "FROM \\(SELECT .name. FROM .users. WHERE .users.\\..deleted_at. IS NULL\\) as u WHERE .u.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).TableExpr("(?) as u, (?) as p", gorm.G[User](DB).Select(UserCols.Name.Column).Query, gorm.G[Pet](DB).Select(PetCols.Name.Column).Query).Find(ctx)
	})
	if !regexp.MustCompile(userQueryCharacter + "FROM \\(SELECT .name. FROM .users. WHERE .users.\\..deleted_at. IS NULL\\) as u, \\(SELECT .name. FROM .pets. WHERE .pets.\\..deleted_at. IS NULL\\) as p WHERE .u.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	r = dryRunStatement(t, dryDB, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[User](tx).WhereRaw("name = ?", 1).TableExpr("(?) as u, (?) as p", gorm.G[User](DB).Select(UserCols.Name.Column).WhereRaw("name = ?", 2), gorm.G[Pet](DB).WhereRaw("name = ?", 4).Select(PetCols.Name.Column)).WhereRaw("name = ?", 3).Find(ctx)
	})
	if !regexp.MustCompile(userQueryCharacter + "FROM \\(SELECT .name. FROM .users. WHERE name = .+ AND .users.\\..deleted_at. IS NULL\\) as u, \\(SELECT .name. FROM .pets. WHERE name = .+ AND .pets.\\..deleted_at. IS NULL\\) as p WHERE name = .+ AND name = .+ AND .u.\\..deleted_at. IS NULL").MatchString(r.SQL.String()) {
		t.Errorf("Table with escape character, got %v", r.SQL.String())
	}

	AssertEqual(t, r.Vars, []interface{}{2, 4, 1, 3})
}

type UserWithTableNamer struct {
	gorm.Model
	Name string
}

func (UserWithTableNamer) TableName(namer schema.Namer) string {
	return namer.TableName("user")
}

func TestTableWithNamer(t *testing.T) {
	db, _ := gorm.Open(tests.DummyDialector{}, &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix: "t_",
		},
	})

	sql := dryRunStatement(t, db, func(ctx context.Context, tx *gorm.DB) {
		gorm.G[UserWithTableNamer](tx).Find(ctx)
	}).SQL.String()

	if !regexp.MustCompile("SELECT \\* FROM `t_users`").MatchString(sql) {
		t.Errorf("Table with namer, got %v", sql)
	}
}

func TestPostgresTableWithIdentifierLength(t *testing.T) {
	if DB.Dialector.Name() != "postgres" {
		return
	}

	type LongString struct {
		ThisIsAVeryVeryVeryVeryVeryVeryVeryVeryVeryLongString string `gorm:"unique"`
	}

	t.Run("default", func(t *testing.T) {
		db, _ := gorm.Open(postgres.Open(postgresDSN), &gorm.Config{})
		user, err := schema.Parse(&LongString{}, &schema.Cache{}, db.Config.NamingStrategy)
		if err != nil {
			t.Fatalf("failed to parse user unique, got error %v", err)
		}

		constraints := user.ParseUniqueConstraints()
		if len(constraints) != 1 {
			t.Fatalf("failed to find unique constraint, got %v", constraints)
		}

		for key := range constraints {
			if len(key) != 63 {
				t.Errorf("failed to find unique constraint, got %v", constraints)
			}
		}
	})

	t.Run("naming strategy", func(t *testing.T) {
		db, _ := gorm.Open(postgres.Open(postgresDSN), &gorm.Config{
			NamingStrategy: schema.NamingStrategy{},
		})

		user, err := schema.Parse(&LongString{}, &schema.Cache{}, db.Config.NamingStrategy)
		if err != nil {
			t.Fatalf("failed to parse user unique, got error %v", err)
		}

		constraints := user.ParseUniqueConstraints()
		if len(constraints) != 1 {
			t.Fatalf("failed to find unique constraint, got %v", constraints)
		}

		for key := range constraints {
			if len(key) != 63 {
				t.Errorf("failed to find unique constraint, got %v", constraints)
			}
		}
	})

	t.Run("namer", func(t *testing.T) {
		uname := "custom_unique_name"
		db, _ := gorm.Open(postgres.Open(postgresDSN), &gorm.Config{
			NamingStrategy: mockUniqueNamingStrategy{
				UName: uname,
			},
		})

		user, err := schema.Parse(&LongString{}, &schema.Cache{}, db.Config.NamingStrategy)
		if err != nil {
			t.Fatalf("failed to parse user unique, got error %v", err)
		}

		constraints := user.ParseUniqueConstraints()
		if len(constraints) != 1 {
			t.Fatalf("failed to find unique constraint, got %v", constraints)
		}

		for key := range constraints {
			if key != uname {
				t.Errorf("failed to find unique constraint, got %v", constraints)
			}
		}
	})
}

func TestGaussDBTableWithIdentifierLength(t *testing.T) {
	if DB.Dialector.Name() != "gaussdb" {
		return
	}

	type LongString struct {
		ThisIsAVeryVeryVeryVeryVeryVeryVeryVeryVeryLongString string `gorm:"unique"`
	}

	t.Run("default", func(t *testing.T) {
		db, _ := gorm.Open(gaussdb.Open(gaussdbDSN), &gorm.Config{})
		user, err := schema.Parse(&LongString{}, &schema.Cache{}, db.Config.NamingStrategy)
		if err != nil {
			t.Fatalf("failed to parse user unique, got error %v", err)
		}

		constraints := user.ParseUniqueConstraints()
		if len(constraints) != 1 {
			t.Fatalf("failed to find unique constraint, got %v", constraints)
		}

		for key := range constraints {
			if len(key) != 63 {
				t.Errorf("failed to find unique constraint, got %v", constraints)
			}
		}
	})

	t.Run("naming strategy", func(t *testing.T) {
		db, _ := gorm.Open(gaussdb.Open(gaussdbDSN), &gorm.Config{
			NamingStrategy: schema.NamingStrategy{},
		})

		user, err := schema.Parse(&LongString{}, &schema.Cache{}, db.Config.NamingStrategy)
		if err != nil {
			t.Fatalf("failed to parse user unique, got error %v", err)
		}

		constraints := user.ParseUniqueConstraints()
		if len(constraints) != 1 {
			t.Fatalf("failed to find unique constraint, got %v", constraints)
		}

		for key := range constraints {
			if len(key) != 63 {
				t.Errorf("failed to find unique constraint, got %v", constraints)
			}
		}
	})

	t.Run("namer", func(t *testing.T) {
		uname := "custom_unique_name"
		db, _ := gorm.Open(gaussdb.Open(gaussdbDSN), &gorm.Config{
			NamingStrategy: mockUniqueNamingStrategy{
				UName: uname,
			},
		})

		user, err := schema.Parse(&LongString{}, &schema.Cache{}, db.Config.NamingStrategy)
		if err != nil {
			t.Fatalf("failed to parse user unique, got error %v", err)
		}

		constraints := user.ParseUniqueConstraints()
		if len(constraints) != 1 {
			t.Fatalf("failed to find unique constraint, got %v", constraints)
		}

		for key := range constraints {
			if key != uname {
				t.Errorf("failed to find unique constraint, got %v", constraints)
			}
		}
	})
}

type mockUniqueNamingStrategy struct {
	UName string
	schema.NamingStrategy
}

func (a mockUniqueNamingStrategy) UniqueName(table, column string) string {
	return a.UName
}
