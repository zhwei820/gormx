// Package tests_test contains tests for GORM's utility functions and error handling.
package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestExceptionsWithInvalidSql(t *testing.T) {
	if name := DB.Dialector.Name(); name == "sqlserver" {
		t.Skip("skip sqlserver due to it will raise data race for invalid sql")
	}
	ctx := context.Background()
	invalid := gorm.G[User](DB).WhereRaw("sdsd.zaaa = ?", "sd;;;aa")

	if _, err := gorm.Pluck(ctx, invalid, UserCols.Name); err == nil {
		t.Errorf("Should got error with invalid SQL")
	}

	if _, err := invalid.Find(ctx); err == nil {
		t.Errorf("Should got error with invalid SQL")
	}

	count1, _ := gorm.G[User](DB).Count(ctx)
	if count1 <= 0 {
		t.Errorf("Should find some users")
	}

	if _, err := gorm.G[User](DB).Where(UserCols.Name.Eq("jinzhu; delete * from users")).First(ctx); err == nil {
		t.Errorf("Should got error with invalid SQL")
	}

	count2, _ := gorm.G[User](DB).Count(ctx)
	if count1 != count2 {
		t.Errorf("No user should not be deleted by invalid SQL")
	}
}

func TestSetAndGet(t *testing.T) {
	if value, ok := DB.Set("hello", "world").Get("hello"); !ok {
		t.Errorf("Should be able to get setting after set")
	} else if value.(string) != "world" {
		t.Errorf("Set value should not be changed")
	}

	if _, ok := DB.Get("non_existing"); ok {
		t.Errorf("Get non existing key should return error")
	}
}
