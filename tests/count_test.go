package tests_test

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	. "gorm.io/gorm/utils/tests"
)

func TestCountWithGroup(t *testing.T) {
	ctx := context.Background()
	companies := []Company{
		{Name: "company_count_group_a"},
		{Name: "company_count_group_a"},
		{Name: "company_count_group_a"},
		{Name: "company_count_group_b"},
		{Name: "company_count_group_c"},
	}
	gorm.G[Company](DB).CreateInBatches(ctx, &companies, len(companies))

	count1, err := gorm.G[Company](DB).Where(CompanyCols.Name.Eq("company_count_group_a")).Group(CompanyCols.Name.Column).Count(ctx)
	if err != nil {
		t.Errorf("Count should work, but got err %v", err)
	}
	if count1 != 1 {
		t.Errorf("Count with group should be 1, but got count: %v", count1)
	}

	count2, err := gorm.G[Company](DB).Where(CompanyCols.Name.In("company_count_group_b", "company_count_group_c")).Group(CompanyCols.Name.Column).Count(ctx)
	if err != nil {
		t.Errorf("Count should work, but got err %v", err)
	}
	if count2 != 2 {
		t.Errorf("Count with group should be 2, but got count: %v", count2)
	}
}

func TestCount(t *testing.T) {
	ctx := context.Background()
	var (
		user1 = *GetUser("count-1", Config{})
		user2 = *GetUser("count-2", Config{})
		user3 = *GetUser("count-3", Config{})
	)

	gorm.G[User](DB).Save(ctx, &user1)
	gorm.G[User](DB).Save(ctx, &user2)
	gorm.G[User](DB).Save(ctx, &user3)

	user1Or3 := gorm.G[User](DB).Where(gorm.Or(UserCols.Name.Eq(user1.Name), UserCols.Name.Eq(user3.Name)))
	users, err := user1Or3.Find(ctx)
	if err != nil {
		t.Errorf("Count should work, but got err %v", err)
	}
	count, err := user1Or3.Count(ctx)
	if err != nil {
		t.Errorf("Count should work, but got err %v", err)
	}

	if count != int64(len(users)) {
		t.Errorf("Count() method should get correct value, expect: %v, got %v", count, len(users))
	}

	count, err = user1Or3.Count(ctx)
	if err != nil {
		t.Errorf("Count should work, but got err %v", err)
	}
	users, err = user1Or3.Find(ctx)
	if err != nil {
		t.Errorf("Count should work, but got err %v", err)
	}

	if count != int64(len(users)) {
		t.Errorf("Count() method should get correct value, expect: %v, got %v", count, len(users))
	}

	count1, _ := gorm.G[User](DB).Where(UserCols.Name.Eq(user1.Name)).Count(ctx)
	count2, _ := gorm.G[User](DB).Where(gorm.Or(UserCols.Name.Eq(user1.Name), UserCols.Name.In(user2.Name, user3.Name))).Count(ctx)
	if count1 != 1 || count2 != 3 {
		t.Errorf("multiple count in chain should works")
	}

	tx := DB.Session(&gorm.Session{})
	count1, _ = gorm.G[User](tx).Where(UserCols.Name.Eq(user1.Name)).Count(ctx)
	count2, _ = gorm.G[User](tx).Where(gorm.Or(UserCols.Name.Eq(user1.Name), UserCols.Name.In(user2.Name, user3.Name))).Count(ctx)
	if count1 != 1 || count2 != 3 {
		t.Errorf("count after new session should works")
	}

	count3, err := gorm.G[User](DB).Where(UserCols.Name.In(user2.Name, user2.Name, user3.Name)).Group(UserCols.ID.Column).Count(ctx)
	if err != nil {
		t.Errorf("Error happened when count with group, but got %v", err)
	}

	if count3 != 2 {
		t.Errorf("Should get correct count for count with group, but got %v", count3)
	}

	sql := dryRunLastSQL(func(tx *gorm.DB) {
		gorm.G[User](tx).Table("users").Select(UserCols.Name.Column).Count(ctx)
	})
	if !regexp.MustCompile(`SELECT COUNT\(.name.\) FROM .*users.*`).MatchString(sql) {
		t.Fatalf("Build count with select, but got %v", sql)
	}

	sql = dryRunLastSQL(func(tx *gorm.DB) {
		gorm.G[User](tx).Table("users").Distinct(UserCols.Name.Column).Count(ctx)
	})
	if !regexp.MustCompile(`SELECT COUNT\(DISTINCT\(.name.\)\) FROM .*users.*`).MatchString(sql) {
		t.Fatalf("Build count with select, but got %v", sql)
	}

	count4, err := gorm.G[User](DB).Table("users").JoinRaw("LEFT JOIN companies on companies.name = users.name").WhereRaw("users.name = ?", user1.Name).Count(ctx)
	if err != nil || count4 != 1 {
		t.Errorf("count with join, got error: %v, count %v", err, count4)
	}

	count5, err := gorm.G[User](DB).Table("users").WhereRaw("users.name = ?", user1.Name).OrderRaw("name").Count(ctx)
	if err != nil || count5 != 1 {
		t.Errorf("count with join, got error: %v, count %v", err, count)
	}

	caseName := gorm.G[User](DB).Where(UserCols.Name.In(user1.Name, user2.Name, user3.Name)).SelectRaw(
		"(CASE WHEN name=? THEN ? ELSE ? END) as name", "count-1", "main", "other",
	)
	count6, err := caseName.Count(ctx)
	if err == nil {
		users, err = caseName.Find(ctx)
	}
	if err != nil || count6 != 3 {
		t.Fatalf("Count should work, but got err %v", err)
	}

	expects := []User{{Name: "main"}, {Name: "other"}, {Name: "other"}}
	sort.SliceStable(users, func(i, j int) bool {
		return strings.Compare(users[i].Name, users[j].Name) < 0
	})

	AssertEqual(t, users, expects)

	caseNameAge := gorm.G[User](DB).Where(UserCols.Name.In(user1.Name, user2.Name, user3.Name)).SelectRaw(
		"(CASE WHEN name=? THEN ? ELSE ? END) as name, age", "count-1", "main", "other",
	)
	count7, err := caseNameAge.Count(ctx)
	if err == nil {
		users, err = caseNameAge.Find(ctx)
	}
	if err != nil || count7 != 3 {
		t.Fatalf("Count should work, but got err %v", err)
	}

	expects = []User{{Name: "main", Age: 18}, {Name: "other", Age: 18}, {Name: "other", Age: 18}}
	sort.SliceStable(users, func(i, j int) bool {
		return strings.Compare(users[i].Name, users[j].Name) < 0
	})

	AssertEqual(t, users, expects)

	caseAge := gorm.G[User](DB).Where(UserCols.Name.In(user1.Name, user2.Name, user3.Name)).SelectRaw(
		"(CASE WHEN age=18 THEN 1 ELSE 2 END) as age", "name",
	)
	count8, err := caseAge.Count(ctx)
	if err == nil {
		users, err = caseAge.Find(ctx)
	}
	if err != nil || count8 != 3 {
		t.Fatalf("Count should work, but got err %v", err)
	}

	expects = []User{{Name: "count-1", Age: 1}, {Name: "count-2", Age: 1}, {Name: "count-3", Age: 1}}
	sort.SliceStable(users, func(i, j int) bool {
		return strings.Compare(users[i].Name, users[j].Name) < 0
	})

	AssertEqual(t, users, expects)

	scoped := gorm.G[User](DB).Scopes(func(q gorm.Query[User]) gorm.Query[User] {
		return q.Table("users")
	}).Where(UserCols.Name.In(user1.Name, user2.Name, user3.Name))
	count9, err := scoped.Count(ctx)
	if err == nil {
		users, err = scoped.Find(ctx)
	}
	if err != nil || count9 != 3 {
		t.Fatalf("Count should work, but got err %v", err)
	}

	count10, err := gorm.G[User](DB).SelectRaw("*").Where(UserCols.Name.In(user1.Name, user2.Name, user3.Name)).Count(ctx)
	if err != nil || count10 != 3 {
		t.Fatalf("Count should be 3, but got count: %v err %v", count10, err)
	}

	for i := 0; i < 3; i++ {
		gorm.G[User](DB).Create(ctx, GetUser("count-4", Config{}))
	}

	count11, err := gorm.G[User](DB).Where(UserCols.Name.Eq("count-4")).Group(UserCols.Name.Column).Count(ctx)
	if err != nil || count11 != 1 {
		t.Fatalf("Count should be 1, but got count: %v err %v", count11, err)
	}

	if _, err := gorm.G[User](DB).
		Where(UserCols.Name.In(user1.Name, user2.Name, user3.Name)).
		Preload(UserCols.ToysRel.Preload(func(p gorm.PreloadQuery[Toy]) gorm.PreloadQuery[Toy] {
			return p.Select(ToyCols.Name.Column)
		})).Count(ctx); err != nil {
		t.Errorf("no error should raise when using count with preload, but got %v", err)
	}
}

// lastSQLLogger records the SQL of the last statement it traces.
type lastSQLLogger struct {
	logger.Interface
	sql string
}

func (l *lastSQLLogger) Trace(_ context.Context, _ time.Time, fc func() (string, int64), _ error) {
	l.sql, _ = fc()
}

// dryRunLastSQL runs fn in a dry-run session and returns the last SQL it built, with vars inlined.
func dryRunLastSQL(fn func(tx *gorm.DB)) string {
	l := &lastSQLLogger{Interface: DB.Logger}
	fn(DB.Session(&gorm.Session{DryRun: true, Logger: l}))
	return l.sql
}
