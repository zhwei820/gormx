package tests_test

import (
	"context"
	"testing"
	"time"

	"gorm.io/gorm"
)

type Animal struct {
	Counter    uint64 `gorm:"primary_key:yes"`
	Name       string `gorm:"DEFAULT:'galeone'"`
	From       string // test reserved sql keyword as field name
	Age        *time.Time
	unexported string // unexported value
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

var AnimalCols = struct {
	Name      gorm.Field[Animal, string]
	From      gorm.Field[Animal, string]
	CreatedAt gorm.Field[Animal, time.Time]
}{
	gorm.Col(func(a *Animal) *string { return &a.Name }),
	gorm.Col(func(a *Animal) *string { return &a.From }),
	gorm.Col(func(a *Animal) *time.Time { return &a.CreatedAt }),
}

func TestNonStdPrimaryKeyAndDefaultValues(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Animal{})
	if err := DB.AutoMigrate(&Animal{}); err != nil {
		t.Fatalf("no error should happen when migrate but got %v", err)
	}

	animal := Animal{Name: "Ferdinand"}
	gorm.G[Animal](DB).Save(ctx, &animal)
	updatedAt1 := animal.UpdatedAt

	gorm.G[Animal](DB).Save(ctx, &animal)
	gorm.G[Animal](DB).UpdateObj(ctx, &animal, AnimalCols.Name.Set("Francis"))
	if updatedAt1.Format(time.RFC3339Nano) == animal.UpdatedAt.Format(time.RFC3339Nano) {
		t.Errorf("UpdatedAt should be updated")
	}

	animals, _ := gorm.G[Animal](DB).Find(ctx)
	if count, _ := gorm.G[Animal](DB).WhereRaw("1=1").Update(ctx, AnimalCols.CreatedAt.Set(time.Now().Add(2*time.Hour))); count != len(animals) {
		t.Error("RowsAffected should be correct when do batch update")
	}

	animal = Animal{From: "somewhere"} // No name fields, should be filled with the default value (galeone)
	gorm.G[Animal](DB).Save(ctx, &animal)
	gorm.G[Animal](DB).UpdateObj(ctx, &animal, AnimalCols.From.Set("a nice place")) // The name field should be untouched
	animal, _ = gorm.G[Animal](DB).Where(gorm.PK[Animal](animal.Counter)).First(ctx)
	if animal.Name != "galeone" {
		t.Errorf("Name fields shouldn't be changed if untouched, but got %v", animal.Name)
	}

	// When changing a field with a default value, the change must occur
	animal.Name = "amazing horse"
	gorm.G[Animal](DB).Save(ctx, &animal)
	animal, _ = gorm.G[Animal](DB).Where(gorm.PK[Animal](animal.Counter)).First(ctx)
	if animal.Name != "amazing horse" {
		t.Errorf("Update a filed with a default value should occur. But got %v\n", animal.Name)
	}

	// When changing a field with a default value with blank value
	animal.Name = ""
	gorm.G[Animal](DB).Save(ctx, &animal)
	animal, _ = gorm.G[Animal](DB).Where(gorm.PK[Animal](animal.Counter)).First(ctx)
	if animal.Name != "" {
		t.Errorf("Update a filed to blank with a default value should occur. But got %v\n", animal.Name)
	}
}
