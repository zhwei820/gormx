package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestGroupBy(t *testing.T) {
	ctx := context.Background()
	users := []User{{
		Name:     "groupby",
		Age:      10,
		Birthday: Now(),
		Active:   true,
	}, {
		Name:     "groupby",
		Age:      20,
		Birthday: Now(),
	}, {
		Name:     "groupby",
		Age:      30,
		Birthday: Now(),
		Active:   true,
	}, {
		Name:     "groupby1",
		Age:      110,
		Birthday: Now(),
	}, {
		Name:     "groupby1",
		Age:      220,
		Birthday: Now(),
		Active:   true,
	}, {
		Name:     "groupby1",
		Age:      330,
		Birthday: Now(),
		Active:   true,
	}}

	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Errorf("errors happened when create: %v", err)
	}

	var name string
	var total int
	if err := gorm.G[User](DB).SelectRaw("name, sum(age)").Where(UserCols.Name.Eq("groupby")).Group(UserCols.Name.Column).Row(ctx).Scan(&name, &total); err != nil {
		t.Errorf("no error should happen, but got %v", err)
	}

	if name != "groupby" || total != 60 {
		t.Errorf("name should be groupby, but got %v, total should be 60, but got %v", name, total)
	}

	if err := gorm.G[User](DB).SelectRaw("name, sum(age)").Where(UserCols.Name.Eq("groupby")).GroupRaw("users.name").Row(ctx).Scan(&name, &total); err != nil {
		t.Errorf("no error should happen, but got %v", err)
	}

	if name != "groupby" || total != 60 {
		t.Errorf("name should be groupby, but got %v, total should be 60, but got %v", name, total)
	}

	if err := gorm.G[User](DB).SelectRaw("name, sum(age) as total").Where(gorm.Like(UserCols.Name, "groupby%")).Group(UserCols.Name.Column).Having(UserCols.Name.Eq("groupby1")).Row(ctx).Scan(&name, &total); err != nil {
		t.Errorf("no error should happen, but got %v", err)
	}

	if name != "groupby1" || total != 660 {
		t.Errorf("name should be groupby, but got %v, total should be 660, but got %v", name, total)
	}

	type groupResult struct {
		Name  string
		Total int64
	}

	results, err := gorm.ScanAs[groupResult](ctx, gorm.G[User](DB).SelectRaw("name, sum(age) as total").WhereRaw("name LIKE ?", "groupby%").GroupRaw("name").HavingRaw("name = ?", "groupby1"))
	if err != nil {
		t.Errorf("no error should happen, but got %v", err)
	}

	if len(results) != 1 || results[0].Name != "groupby1" || results[0].Total != 660 {
		t.Errorf("name should be groupby, total should be 660, but got %+v", results)
	}

	result, err := gorm.ScanInto[groupResult](ctx, gorm.G[User](DB).SelectRaw("name, sum(age) as total").WhereRaw("name LIKE ?", "groupby%").GroupRaw("name").HavingRaw("name = ?", "groupby1"))
	if err != nil {
		t.Errorf("no error should happen, but got %v", err)
	}

	if result.Name != "groupby1" || result.Total != 660 {
		t.Errorf("name should be groupby, total should be 660, but got %+v", result)
	}

	var active bool
	if err := gorm.G[User](DB).SelectRaw("name, active, sum(age)").Where(UserCols.Name.Eq("groupby"), UserCols.Active.Eq(true)).Group(UserCols.Name.Column).Group(UserCols.Active.Column).Row(ctx).Scan(&name, &active, &total); err != nil {
		t.Errorf("no error should happen, but got %v", err)
	}

	if name != "groupby" || active != true || total != 40 {
		t.Errorf("group by two columns, name %v, age %v, active: %v", name, total, active)
	}

	if DB.Dialector.Name() == "mysql" {
		result, err := gorm.ScanInto[groupResult](ctx, gorm.G[User](DB).SelectRaw("name, age as total").WhereRaw("name LIKE ?", "groupby%").HavingRaw("total > ?", 300))
		if err != nil {
			t.Errorf("no error should happen, but got %v", err)
		}

		if result.Name != "groupby1" || result.Total != 330 {
			t.Errorf("name should be groupby, total should be 660, but got %+v", result)
		}
	}
}
