package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

type Hamster struct {
	Id           int
	Name         string
	PreferredToy Toy `gorm:"polymorphic:Owner;polymorphicValue:hamster_preferred"`
	OtherToy     Toy `gorm:"polymorphic:Owner;polymorphicValue:hamster_other"`
}

var (
	hamsterPreferredToy = gorm.Rel(func(h *Hamster) *Toy { return &h.PreferredToy })
	hamsterOtherToy     = gorm.Rel(func(h *Hamster) *Toy { return &h.OtherToy })
)

func TestNamedPolymorphic(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Hamster{})
	DB.AutoMigrate(&Hamster{})

	hamster := Hamster{Name: "Mr. Hammond", PreferredToy: Toy{Name: "bike"}, OtherToy: Toy{Name: "treadmill"}}
	if err := gorm.G[Hamster](DB).Save(ctx, &hamster); err != nil {
		t.Fatalf("failed to save hamster: %v", err)
	}

	hamster2, err := gorm.G[Hamster](DB).Preload(hamsterPreferredToy.Preload(), hamsterOtherToy.Preload()).Where(gorm.PK[Hamster](hamster.Id)).First(ctx)
	if err != nil {
		t.Fatalf("failed to query hamster: %v", err)
	}

	count := func(owner *Hamster, rel gorm.Relation[Hamster, Toy]) int64 {
		t.Helper()
		n, err := rel.Of(DB, owner).Count(ctx)
		if err != nil {
			t.Fatalf("failed to count %s: %v", rel.Name(), err)
		}
		return n
	}

	findOne := func(owner *Hamster, rel gorm.Relation[Hamster, Toy]) Toy {
		t.Helper()
		toys, err := rel.Of(DB, owner).Find(ctx)
		if err != nil {
			t.Fatalf("failed to find %s: %v", rel.Name(), err)
		}
		if len(toys) == 0 {
			return Toy{}
		}
		return toys[0]
	}

	appendOne := func(owner *Hamster, rel gorm.Relation[Hamster, Toy], toy *Toy) {
		t.Helper()
		if err := rel.Of(DB, owner).Append(ctx, toy); err != nil {
			t.Fatalf("failed to append %s: %v", rel.Name(), err)
		}
	}

	if hamster2.PreferredToy.ID != hamster.PreferredToy.ID || hamster2.PreferredToy.Name != hamster.PreferredToy.Name {
		t.Errorf("Hamster's preferred toy failed to preload")
	}

	if hamster2.OtherToy.ID != hamster.OtherToy.ID || hamster2.OtherToy.Name != hamster.OtherToy.Name {
		t.Errorf("Hamster's other toy failed to preload")
	}

	// clear to omit Toy.ID in count
	hamster2.PreferredToy = Toy{}
	hamster2.OtherToy = Toy{}

	if count(&hamster2, hamsterPreferredToy) != 1 {
		t.Errorf("Hamster's preferred toy count should be 1")
	}

	if count(&hamster2, hamsterOtherToy) != 1 {
		t.Errorf("Hamster's other toy count should be 1")
	}

	// Query
	hamsterToy := findOne(&hamster, hamsterPreferredToy)
	if hamsterToy.Name != hamster.PreferredToy.Name {
		t.Errorf("Should find has one polymorphic association")
	}

	hamsterToy = findOne(&hamster, hamsterOtherToy)
	if hamsterToy.Name != hamster.OtherToy.Name {
		t.Errorf("Should find has one polymorphic association")
	}

	// Append
	appendOne(&hamster, hamsterPreferredToy, &Toy{Name: "bike 2"})

	appendOne(&hamster, hamsterOtherToy, &Toy{Name: "treadmill 2"})

	hamsterToy = findOne(&hamster, hamsterPreferredToy)
	if hamsterToy.Name != "bike 2" {
		t.Errorf("Should update has one polymorphic association with Append")
	}

	hamsterToy = findOne(&hamster, hamsterOtherToy)
	if hamsterToy.Name != "treadmill 2" {
		t.Errorf("Should update has one polymorphic association with Append")
	}

	if count(&hamster2, hamsterPreferredToy) != 1 {
		t.Errorf("Hamster's toys count should be 1 after Append")
	}

	if count(&hamster2, hamsterOtherToy) != 1 {
		t.Errorf("Hamster's toys count should be 1 after Append")
	}

	// Replace
	if err := hamsterPreferredToy.Of(DB, &hamster).Replace(ctx, &Toy{Name: "bike 3"}); err != nil {
		t.Fatalf("failed to replace: %v", err)
	}

	if err := hamsterOtherToy.Of(DB, &hamster).Replace(ctx, &Toy{Name: "treadmill 3"}); err != nil {
		t.Fatalf("failed to replace: %v", err)
	}

	hamsterToy = findOne(&hamster, hamsterPreferredToy)
	if hamsterToy.Name != "bike 3" {
		t.Errorf("Should update has one polymorphic association with Replace")
	}

	hamsterToy = findOne(&hamster, hamsterOtherToy)
	if hamsterToy.Name != "treadmill 3" {
		t.Errorf("Should update has one polymorphic association with Replace")
	}

	if count(&hamster2, hamsterPreferredToy) != 1 {
		t.Errorf("hamster's toys count should be 1 after Replace")
	}

	if count(&hamster2, hamsterOtherToy) != 1 {
		t.Errorf("hamster's toys count should be 1 after Replace")
	}

	// Clear
	appendOne(&hamster, hamsterPreferredToy, &Toy{Name: "bike 2"})
	appendOne(&hamster, hamsterOtherToy, &Toy{Name: "treadmill 2"})

	if count(&hamster, hamsterPreferredToy) != 1 {
		t.Errorf("Hamster's toys should be added with Append")
	}

	if count(&hamster, hamsterOtherToy) != 1 {
		t.Errorf("Hamster's toys should be added with Append")
	}

	if err := hamsterPreferredToy.Of(DB, &hamster).Clear(ctx); err != nil {
		t.Fatalf("failed to clear: %v", err)
	}

	if count(&hamster2, hamsterPreferredToy) != 0 {
		t.Errorf("Hamster's preferred toy should be cleared with Clear")
	}

	if count(&hamster2, hamsterOtherToy) != 1 {
		t.Errorf("Hamster's other toy should be still available")
	}

	if err := hamsterOtherToy.Of(DB, &hamster).Clear(ctx); err != nil {
		t.Fatalf("failed to clear: %v", err)
	}
	if count(&hamster, hamsterOtherToy) != 0 {
		t.Errorf("Hamster's other toy should be cleared with Clear")
	}
}
