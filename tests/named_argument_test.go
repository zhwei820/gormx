package tests_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestNamedArg(t *testing.T) {
	ctx := context.Background()
	type NamedUser struct {
		gorm.Model
		Name1 string
		Name2 string
		Name3 string
	}

	DB.Migrator().DropTable(&NamedUser{})
	DB.AutoMigrate(&NamedUser{})

	namedUser := NamedUser{Name1: "jinzhu1", Name2: "jinzhu2", Name3: "jinzhu3"}
	gorm.G[NamedUser](DB).Create(ctx, &namedUser)

	result, _ := gorm.G[NamedUser](DB).Where(gorm.SQL[NamedUser]("name1 = @name OR name2 = @name OR name3 = @name", sql.Named("name", "jinzhu2"))).First(ctx)

	AssertEqual(t, result, namedUser)

	result2, _ := gorm.G[NamedUser](DB).WhereRaw("name1 = @name OR name2 = @name OR name3 = @name", sql.Named("name", "jinzhu2")).First(ctx)

	AssertEqual(t, result2, namedUser)

	result3, _ := gorm.G[NamedUser](DB).WhereRaw("name1 = @name OR name2 = @name OR name3 = @name", map[string]interface{}{"name": "jinzhu2"}).First(ctx)

	AssertEqual(t, result3, namedUser)

	result4, err := gorm.ScanInto[NamedUser](ctx, gorm.G[NamedUser](DB).Raw("SELECT * FROM named_users WHERE name1 = @name OR name2 = @name2 OR name3 = @name", sql.Named("name", "jinzhu-none"), sql.Named("name2", "jinzhu2")))
	if err != nil {
		t.Errorf("failed to update with named arg")
	}

	AssertEqual(t, result4, namedUser)

	if err := gorm.G[NamedUser](DB).Exec(ctx, "UPDATE named_users SET name1 = @name, name2 = @name2, name3 = @name", sql.Named("name", "jinzhu-new"), sql.Named("name2", "jinzhu-new2")); err != nil {
		t.Errorf("failed to update with named arg")
	}

	namedUser.Name1 = "jinzhu-new"
	namedUser.Name2 = "jinzhu-new2"
	namedUser.Name3 = "jinzhu-new"

	result5, err := gorm.ScanInto[NamedUser](ctx, gorm.G[NamedUser](DB).Raw("SELECT * FROM named_users WHERE (name1 = @name AND name3 = @name) AND name2 = @name2", map[string]interface{}{"name": "jinzhu-new", "name2": "jinzhu-new2"}))
	if err != nil {
		t.Errorf("failed to update with named arg")
	}

	AssertEqual(t, result5, namedUser)

	result6, err := gorm.ScanInto[NamedUser](ctx, gorm.G[NamedUser](DB).Raw(`SELECT * FROM named_users WHERE (name1 = @name
	AND name3 = @name) AND name2 = @name2`, map[string]interface{}{"name": "jinzhu-new", "name2": "jinzhu-new2"}))
	if err != nil {
		t.Errorf("failed to update with named arg")
	}

	AssertEqual(t, result6, namedUser)

	if _, err := gorm.G[NamedUser](DB).WhereRaw("name1 = @name OR name2 = @name", sql.Named("name", "jinzhu-new")).WhereRaw("name3 = 'jinzhu-new3'").First(ctx); err == nil || !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("should return record not found error, but got %v", err)
	}

	gorm.G[NamedUser](DB).DeleteObj(ctx, &namedUser)

	if _, err := gorm.G[NamedUser](DB).WhereRaw("name1 = @name OR name2 = @name", map[string]interface{}{"name": "jinzhu-new"}).First(ctx); err == nil || !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("should return record not found error, but got %v", err)
	}
}
