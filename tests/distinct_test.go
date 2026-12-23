package tests_test

import (
	"context"
	"regexp"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestDistinct(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("distinct", Config{}),
		*GetUser("distinct", Config{}),
		*GetUser("distinct", Config{}),
		*GetUser("distinct-2", Config{}),
		*GetUser("distinct-3", Config{}),
	}
	users[0].Age = 20

	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Fatalf("errors happened when create users: %v", err)
	}

	likeDistinct := gorm.Like(UserCols.Name, "distinct%")

	names, _ := gorm.Pluck(ctx, gorm.G[User](DB).Table("users").Where(likeDistinct).Order(UserCols.Name.Asc()), UserCols.Name)
	AssertEqual(t, names, []string{"distinct", "distinct", "distinct", "distinct-2", "distinct-3"})

	names1, _ := gorm.Pluck(ctx, gorm.G[User](DB).Where(likeDistinct).Distinct().Order(UserCols.Name.Asc()), UserCols.Name)

	AssertEqual(t, names1, []string{"distinct", "distinct-2", "distinct-3"})

	names2, _ := gorm.Pluck(ctx, gorm.G[User](DB).Scopes(func(q gorm.Query[User]) gorm.Query[User] {
		return q.Table("users")
	}).Where(likeDistinct).Order(UserCols.Name.Asc()), UserCols.Name)
	AssertEqual(t, names2, []string{"distinct", "distinct", "distinct", "distinct-2", "distinct-3"})

	results, err := gorm.G[User](DB).Distinct(UserCols.Name.Column, UserCols.Age.Column).Where(likeDistinct).Order(UserCols.Name.Asc(), UserCols.Age.Desc()).Find(ctx)
	if err != nil {
		t.Errorf("failed to query users, got error: %v", err)
	}

	expects := []User{
		{Name: "distinct", Age: 20},
		{Name: "distinct", Age: 18},
		{Name: "distinct-2", Age: 18},
		{Name: "distinct-3", Age: 18},
	}

	if len(results) != 4 {
		t.Fatalf("invalid results length found, expects: %v, got %v", len(expects), len(results))
	}

	for idx, expect := range expects {
		AssertObjEqual(t, results[idx], expect, "Name", "Age")
	}

	if count, err := gorm.G[User](DB).Where(likeDistinct).Count(ctx); err != nil || count != 5 {
		t.Errorf("failed to query users count, got error: %v, count: %v", err, count)
	}

	if count, err := gorm.G[User](DB).Distinct(UserCols.Name.Column).Where(likeDistinct).CountCol(ctx, UserCols.Name.Column); err != nil || count != 3 {
		t.Errorf("failed to query users count, got error: %v, count %v", err, count)
	}

	sql := DB.ToSQL(func(tx *gorm.DB) *gorm.DB {
		gorm.G[User](tx).DistinctRaw("u.id, u.*").Table("user_speaks as s").JoinRaw("inner join users as u on u.id = s.user_id").WhereRaw("s.language_code ='US' or s.language_code ='ES'").Find(ctx)
		return tx
	})
	if !regexp.MustCompile(`SELECT DISTINCT u\.id, u\.\* FROM user_speaks as s inner join users as u`).MatchString(sql) {
		t.Fatalf("Build Distinct with u.*, but got %v", sql)
	}
}
