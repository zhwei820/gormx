package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
)

type Man struct {
	ID     int
	Age    int
	Name   string
	Detail string
}

// Panic-safe BeforeUpdate hook that checks for Changed("age")
func (m *Man) BeforeUpdate(tx *gorm.DB) (err error) {
	if !tx.Statement.Changed("age") {
		return nil
	}
	return nil
}

func TestSubModel(t *testing.T) {
	ctx := context.Background()
	manID := gorm.Col(func(m *Man) *int { return &m.ID })
	manAge := gorm.Col(func(m *Man) *int { return &m.Age })

	// Man is otherwise migrated by TestMigrate; migrate it here so this test does not depend on test order.
	if err := DB.AutoMigrate(&Man{}); err != nil {
		t.Fatalf("failed to migrate, got error %v", err)
	}

	man := Man{Age: 18, Name: "random-name"}
	if err := gorm.G[Man](DB).Create(ctx, &man); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := gorm.G[Man](DB).Where(manID.Eq(man.ID)).UpdateObj(ctx, &man, manAge.Set(20)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result, err := gorm.ScanInto[struct {
		ID  int
		Age int
	}](ctx, gorm.G[Man](DB).Where(manID.Eq(man.ID)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != man.ID || result.Age != 20 {
		t.Fatalf("expected ID %d and Age 20, got ID %d and age", result.ID, result.Age)
	}
}
