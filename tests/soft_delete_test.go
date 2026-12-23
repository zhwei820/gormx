package tests_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"testing"

	"github.com/jinzhu/now"
	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestSoftDelete(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("SoftDelete", Config{})
	gorm.G[User](DB).Save(ctx, &user)

	byName := gorm.G[User](DB).Where(UserCols.Name.Eq(user.Name))
	ageByName := gorm.G[User](DB).Select(UserCols.Age.Column).Where(UserCols.Name.Eq(user.Name))

	if count, err := byName.Count(ctx); err != nil || count != 1 {
		t.Errorf("Count soft deleted record, expects: %v, got: %v", 1, count)
	}

	if age, err := gorm.ScanInto[uint](ctx, ageByName); err != nil || age != user.Age {
		t.Errorf("Age soft deleted record, expects: %v, got: %v", 0, age)
	}

	if _, err := gorm.G[User](DB).DeleteObj(ctx, &user); err != nil {
		t.Fatalf("No error should happen when soft delete user, but got %v", err)
	}

	if sql.NullTime(user.DeletedAt).Time.IsZero() {
		t.Fatalf("user's deleted at is zero")
	}

	sql := dryRunLastSQL(func(tx *gorm.DB) { gorm.G[User](tx).DeleteObj(ctx, &user) })
	if !regexp.MustCompile(`UPDATE .users. SET .deleted_at.=.* WHERE .users.\..id. = .* AND .users.\..deleted_at. IS NULL`).MatchString(sql) {
		t.Fatalf("invalid sql generated, got %v", sql)
	}

	sql = dryRunLastSQL(func(tx *gorm.DB) { gorm.G[User](tx).Table("user u").Select(UserCols.Name.Column).Find(ctx) })
	if !regexp.MustCompile(`SELECT .name. FROM user u WHERE .u.\..deleted_at. IS NULL`).MatchString(sql) {
		t.Errorf("Table with escape character, got %v", sql)
	}

	if _, err := gorm.G[User](DB).WhereRaw("name = ?", user.Name).First(ctx); err == nil {
		t.Errorf("Can't find a soft deleted record")
	}

	if count, err := byName.Count(ctx); err != nil || count != 0 {
		t.Errorf("Count soft deleted record, expects: %v, got: %v", 0, count)
	}

	if age, err := gorm.ScanInto[uint](ctx, ageByName); err != nil || age != 0 {
		t.Errorf("Age soft deleted record, expects: %v, got: %v", 0, age)
	}

	if _, err := gorm.G[User](DB).Unscoped().WhereRaw("name = ?", user.Name).First(ctx); err != nil {
		t.Errorf("Should find soft deleted record with Unscoped, but got err %s", err)
	}

	if count, err := byName.Unscoped().Count(ctx); err != nil || count != 1 {
		t.Errorf("Count soft deleted record, expects: %v, count: %v", 1, count)
	}

	if age, err := gorm.ScanInto[uint](ctx, ageByName.Unscoped()); err != nil || age != user.Age {
		t.Errorf("Age soft deleted record, expects: %v, got: %v", 0, age)
	}

	gorm.G[User](DB).Unscoped().DeleteObj(ctx, &user)
	if _, err := gorm.G[User](DB).Unscoped().WhereRaw("name = ?", user.Name).First(ctx); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("Can't find permanently deleted record")
	}
}

func TestDeletedAtUnMarshal(t *testing.T) {
	expected := &gorm.Model{}
	b, _ := json.Marshal(expected)

	result := &gorm.Model{}
	_ = json.Unmarshal(b, result)
	if result.DeletedAt != expected.DeletedAt {
		t.Errorf("Failed, result.DeletedAt: %v is not same as expected.DeletedAt: %v", result.DeletedAt, expected.DeletedAt)
	}
}

func TestDeletedAtOneOr(t *testing.T) {
	ctx := context.Background()
	actualSQL := dryRunLastSQL(func(tx *gorm.DB) {
		gorm.G[User](tx).Where(gorm.Or(gorm.SQL[User]("id = ?", 1))).Find(ctx)
	})

	if !regexp.MustCompile(` WHERE id = 1 AND .users.\..deleted_at. IS NULL`).MatchString(actualSQL) {
		t.Fatalf("invalid sql generated, got %v", actualSQL)
	}
}

func TestSoftDeleteZeroValue(t *testing.T) {
	ctx := context.Background()
	type SoftDeleteBook struct {
		ID        uint
		Name      string
		Pages     uint
		DeletedAt gorm.DeletedAt `gorm:"zeroValue:'1970-01-01 00:00:01'"`
	}
	bookName := gorm.Col(func(b *SoftDeleteBook) *string { return &b.Name })
	bookPages := gorm.Col(func(b *SoftDeleteBook) *uint { return &b.Pages })

	DB.Migrator().DropTable(&SoftDeleteBook{})
	if err := DB.AutoMigrate(&SoftDeleteBook{}); err != nil {
		t.Fatalf("failed to auto migrate soft delete table")
	}

	book := SoftDeleteBook{Name: "jinzhu", Pages: 10}
	gorm.G[SoftDeleteBook](DB).Save(ctx, &book)

	byName := gorm.G[SoftDeleteBook](DB).Where(bookName.Eq(book.Name))
	pagesByName := gorm.G[SoftDeleteBook](DB).Select(bookPages.Column).Where(bookName.Eq(book.Name))

	if count, err := byName.Count(ctx); err != nil || count != 1 {
		t.Errorf("Count soft deleted record, expects: %v, got: %v", 1, count)
	}

	if pages, err := gorm.ScanInto[uint](ctx, pagesByName); err != nil || pages != book.Pages {
		t.Errorf("Pages soft deleted record, expects: %v, got: %v", 0, pages)
	}

	if _, err := gorm.G[SoftDeleteBook](DB).DeleteObj(ctx, &book); err != nil {
		t.Fatalf("No error should happen when soft delete user, but got %v", err)
	}

	zeroTime, _ := now.Parse("1970-01-01 00:00:01")
	if book.DeletedAt.Time.Equal(zeroTime) {
		t.Errorf("book's deleted at should not be zero, DeletedAt: %v", book.DeletedAt)
	}

	if _, err := gorm.G[SoftDeleteBook](DB).WhereRaw("name = ?", book.Name).First(ctx); err == nil {
		t.Errorf("Can't find a soft deleted record")
	}

	if count, err := byName.Count(ctx); err != nil || count != 0 {
		t.Errorf("Count soft deleted record, expects: %v, got: %v", 0, count)
	}

	if pages, err := gorm.ScanInto[uint](ctx, pagesByName); err != nil || pages != 0 {
		t.Fatalf("Age soft deleted record, expects: %v, got: %v, err %v", 0, pages, err)
	}

	if _, err := gorm.G[SoftDeleteBook](DB).Unscoped().WhereRaw("name = ?", book.Name).First(ctx); err != nil {
		t.Errorf("Should find soft deleted record with Unscoped, but got err %s", err)
	}

	if count, err := byName.Unscoped().Count(ctx); err != nil || count != 1 {
		t.Errorf("Count soft deleted record, expects: %v, count: %v", 1, count)
	}

	if pages, err := gorm.ScanInto[uint](ctx, pagesByName.Unscoped()); err != nil || pages != book.Pages {
		t.Errorf("Age soft deleted record, expects: %v, got: %v", 0, pages)
	}

	gorm.G[SoftDeleteBook](DB).Unscoped().DeleteObj(ctx, &book)
	if _, err := gorm.G[SoftDeleteBook](DB).Unscoped().WhereRaw("name = ?", book.Name).First(ctx); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("Can't find permanently deleted record")
	}
}
