package tests_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func NameIn1And2(q gorm.Query[User]) gorm.Query[User] {
	return q.Where(UserCols.Name.In("ScopeUser1", "ScopeUser2"))
}

func NameIn2And3(q gorm.Query[User]) gorm.Query[User] {
	return q.Where(UserCols.Name.In("ScopeUser2", "ScopeUser3"))
}

func NameIn(names []string) func(q gorm.Query[User]) gorm.Query[User] {
	return func(q gorm.Query[User]) gorm.Query[User] {
		return q.Where(UserCols.Name.In(names...))
	}
}

func TestScopes(t *testing.T) {
	ctx := context.Background()
	users := []*User{
		GetUser("ScopeUser1", Config{}),
		GetUser("ScopeUser2", Config{}),
		GetUser("ScopeUser3", Config{}),
	}

	for _, u := range users {
		gorm.G[User](DB).Create(ctx, u)
	}

	users1, _ := gorm.G[User](DB).Scopes(NameIn1And2).Find(ctx)
	if len(users1) != 2 {
		t.Errorf("Should found two users's name in 1, 2, but got %v", len(users1))
	}

	users2, _ := gorm.G[User](DB).Scopes(NameIn1And2, NameIn2And3).Find(ctx)
	if len(users2) != 1 {
		t.Errorf("Should found one user's name is 2, but got %v", len(users2))
	}

	users3, _ := gorm.G[User](DB).Scopes(NameIn([]string{users[0].Name, users[2].Name})).Find(ctx)
	if len(users3) != 2 {
		t.Errorf("Should found two users's name in 1, 3, but got %v", len(users3))
	}

	db := DB.Scopes(func(tx *gorm.DB) *gorm.DB {
		return tx.Table("custom_table")
	}).Session(&gorm.Session{})

	db.AutoMigrate(&User{})
	sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		gorm.G[User](tx).Find(ctx)
		return tx
	})
	if !regexp.MustCompile("FROM .custom_table.").MatchString(sql) {
		t.Errorf("failed to call Scopes, got %v", sql)
	}

	customTable := func(q gorm.Query[User]) gorm.Query[User] { return q.Table("custom_table") }
	sql = DB.ToSQL(func(tx *gorm.DB) *gorm.DB {
		gorm.G[User](tx).Scopes(customTable).Find(ctx)
		return tx
	})
	if !regexp.MustCompile("FROM .custom_table.").MatchString(sql) {
		t.Errorf("failed to call typed Scopes, got %v", sql)
	}

	result := gorm.WithResult()
	users1, _ = gorm.G[User](DB, result).Scopes(NameIn1And2, func(q gorm.Query[User]) gorm.Query[User] {
		return q
	}).Find(ctx)

	if result.RowsAffected != 2 || len(users1) != 2 {
		t.Errorf("Should found two users's name in 1, 2, but got %v", result.RowsAffected)
	}

	userTable := func(q gorm.Query[User]) gorm.Query[User] {
		return q.Table("users")
	}
	if _, err := gorm.ScanInto[int64](ctx, gorm.G[User](DB).Scopes(userTable).SelectRaw("max(id)")); err != nil {
		t.Errorf("select max(id)")
	}
}

func TestComplexScopes(t *testing.T) {
	ctx := context.Background()
	raw := gorm.SQL[Language]
	tests := []struct {
		name     string
		query    func(q gorm.Query[Language]) gorm.Query[Language]
		expected string
	}{
		{
			name: "depth_1",
			query: func(q gorm.Query[Language]) gorm.Query[Language] {
				return q.Scopes(
					func(d gorm.Query[Language]) gorm.Query[Language] { return d.WhereRaw("a = 1") },
					func(d gorm.Query[Language]) gorm.Query[Language] {
						return d.Where(gorm.Or(raw("b = 2"), raw("c = 3")))
					},
				)
			},
			expected: `SELECT * FROM "languages" WHERE a = 1 AND (b = 2 OR c = 3)`,
		}, {
			name: "depth_1_pre_cond",
			query: func(q gorm.Query[Language]) gorm.Query[Language] {
				return q.WhereRaw("z = 0").Scopes(
					func(d gorm.Query[Language]) gorm.Query[Language] { return d.WhereRaw("a = 1") },
					func(d gorm.Query[Language]) gorm.Query[Language] {
						return d.Where(gorm.Or(raw("b = 2"), raw("c = 3")))
					},
				)
			},
			expected: `SELECT * FROM "languages" WHERE z = 0 AND a = 1 AND (b = 2 OR c = 3)`,
		}, {
			name: "depth_2",
			query: func(q gorm.Query[Language]) gorm.Query[Language] {
				return q.Scopes(
					func(d gorm.Query[Language]) gorm.Query[Language] {
						return d.Scopes(
							func(d gorm.Query[Language]) gorm.Query[Language] { return d.WhereRaw("a = 1") },
							func(d gorm.Query[Language]) gorm.Query[Language] { return d.WhereRaw("b = 2") },
						)
					},
					func(d gorm.Query[Language]) gorm.Query[Language] { return d.Where(raw("c = 3")) },
					func(d gorm.Query[Language]) gorm.Query[Language] { return d.WhereRaw("d = 4") },
				)
			},
			expected: `SELECT * FROM "languages" WHERE a = 1 AND b = 2 AND c = 3 AND d = 4`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sql := DB.ToSQL(func(tx *gorm.DB) *gorm.DB {
				test.query(gorm.G[Language](tx).Query).Find(ctx)
				return tx
			})
			sql = strings.NewReplacer("`", `"`, `'`, `"`).Replace(strings.TrimSpace(sql))
			if sql != test.expected {
				t.Fatalf("\nexpected: %s\nactually: %s", test.expected, sql)
			}
		})
	}
}
