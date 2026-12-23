package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

// elemPtrs returns pointers to the elements of vs, in place.
func elemPtrs[T any](vs []T) []*T {
	out := make([]*T, len(vs))
	for i := range vs {
		out[i] = &vs[i]
	}
	return out
}

func TestHasManyAssociation(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("hasmany", Config{Pets: 2})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	CheckUser(t, user, user)

	// Find
	user2, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).Take(ctx)
	if err != nil {
		t.Fatalf("failed to find user, got error: %v", err)
	}
	user2Pets, err := UserCols.PetsRel.Of(DB, &user2).Find(ctx)
	if err != nil {
		t.Fatalf("failed to find pets, got error: %v", err)
	}
	user2.Pets = elemPtrs(user2Pets)
	CheckUser(t, user2, user)

	pets, _ := UserCols.PetsRel.Of(DB, &user).Find(ctx, PetCols.Name.Eq(user.Pets[0].Name))

	if len(pets) != 1 {
		t.Fatalf("should only find one pets, but got %v", len(pets))
	}

	CheckPet(t, pets[0], *user.Pets[0])

	if count, err := UserCols.PetsRel.Of(DB, &user).Count(ctx, PetCols.Name.Eq(user.Pets[1].Name)); err != nil || count != 1 {
		t.Fatalf("should only find one pets, but got %v (err %v)", count, err)
	}

	if count, err := UserCols.PetsRel.Of(DB, &user).Count(ctx, PetCols.Name.Eq("not found")); err != nil || count != 0 {
		t.Fatalf("should only find no pet with invalid conditions, but got %v (err %v)", count, err)
	}

	// Count
	AssertAssociationCount(t, user, UserCols.PetsRel, 2, "")

	// Append
	pet := Pet{Name: "pet-has-many-append"}

	if err := UserCols.PetsRel.Of(DB, &user2).Append(ctx, &pet); err != nil {
		t.Fatalf("Error happened when append account, got %v", err)
	}

	if pet.ID == 0 {
		t.Fatalf("Pet's ID should be created")
	}

	user.Pets = append(user.Pets, &pet)
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user, UserCols.PetsRel, 3, "AfterAppend")

	pets2 := []Pet{{Name: "pet-has-many-append-1-1"}, {Name: "pet-has-many-append-1-1"}}

	if err := UserCols.PetsRel.Of(DB, &user2).Append(ctx, elemPtrs(pets2)...); err != nil {
		t.Fatalf("Error happened when append pet, got %v", err)
	}

	for _, pet := range pets2 {
		pet := pet
		if pet.ID == 0 {
			t.Fatalf("Pet's ID should be created")
		}

		user.Pets = append(user.Pets, &pet)
	}

	CheckUser(t, user2, user)

	AssertAssociationCount(t, user, UserCols.PetsRel, 5, "AfterAppendSlice")

	// Replace
	pet2 := Pet{Name: "pet-has-many-replace"}

	if err := UserCols.PetsRel.Of(DB, &user2).Replace(ctx, &pet2); err != nil {
		t.Fatalf("Error happened when append pet, got %v", err)
	}

	if pet2.ID == 0 {
		t.Fatalf("pet2's ID should be created")
	}

	user.Pets = []*Pet{&pet2}
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user2, UserCols.PetsRel, 1, "AfterReplace")

	// Delete
	if err := UserCols.PetsRel.Of(DB, &user2).Delete(ctx, &Pet{}); err != nil {
		t.Fatalf("Error happened when delete pet, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.PetsRel, 1, "after delete non-existing data")

	if err := UserCols.PetsRel.Of(DB, &user2).Delete(ctx, &pet2); err != nil {
		t.Fatalf("Error happened when delete Pets, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.PetsRel, 0, "after delete")

	// Prepare Data for Clear
	if err := UserCols.PetsRel.Of(DB, &user2).Append(ctx, &pet); err != nil {
		t.Fatalf("Error happened when append Pets, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.PetsRel, 1, "after prepare data")

	// Clear
	if err := UserCols.PetsRel.Of(DB, &user2).Clear(ctx); err != nil {
		t.Errorf("Error happened when clear Pets, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.PetsRel, 0, "after clear")
}

func TestSingleTableHasManyAssociation(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("hasmany", Config{Team: 2})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	CheckUser(t, user, user)

	// Find
	user2, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).Take(ctx)
	if err != nil {
		t.Fatalf("failed to find user, got error: %v", err)
	}
	if user2.Team, err = UserCols.TeamRel.Of(DB, &user2).Find(ctx); err != nil {
		t.Fatalf("failed to find team, got error: %v", err)
	}
	CheckUser(t, user2, user)

	// Count
	AssertAssociationCount(t, user, UserCols.TeamRel, 2, "")

	// Append
	team := *GetUser("team", Config{})

	if err := UserCols.TeamRel.Of(DB, &user2).Append(ctx, &team); err != nil {
		t.Fatalf("Error happened when append account, got %v", err)
	}

	if team.ID == 0 {
		t.Fatalf("Team's ID should be created")
	}

	user.Team = append(user.Team, team)
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user, UserCols.TeamRel, 3, "AfterAppend")

	teams := []User{*GetUser("team-append-1", Config{}), *GetUser("team-append-2", Config{})}

	if err := UserCols.TeamRel.Of(DB, &user2).Append(ctx, elemPtrs(teams)...); err != nil {
		t.Fatalf("Error happened when append team, got %v", err)
	}

	for _, team := range teams {
		team := team
		if team.ID == 0 {
			t.Fatalf("Team's ID should be created")
		}

		user.Team = append(user.Team, team)
	}

	CheckUser(t, user2, user)

	AssertAssociationCount(t, user, UserCols.TeamRel, 5, "AfterAppendSlice")

	// Replace
	team2 := *GetUser("team-replace", Config{})

	if err := UserCols.TeamRel.Of(DB, &user2).Replace(ctx, &team2); err != nil {
		t.Fatalf("Error happened when append team, got %v", err)
	}

	if team2.ID == 0 {
		t.Fatalf("team2's ID should be created")
	}

	user.Team = []User{team2}
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user2, UserCols.TeamRel, 1, "AfterReplace")

	// Delete
	if err := UserCols.TeamRel.Of(DB, &user2).Delete(ctx, &User{}); err != nil {
		t.Fatalf("Error happened when delete team, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.TeamRel, 1, "after delete non-existing data")

	if err := UserCols.TeamRel.Of(DB, &user2).Delete(ctx, &team2); err != nil {
		t.Fatalf("Error happened when delete Team, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.TeamRel, 0, "after delete")

	// Prepare Data for Clear
	if err := UserCols.TeamRel.Of(DB, &user2).Append(ctx, &team); err != nil {
		t.Fatalf("Error happened when append Team, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.TeamRel, 1, "after prepare data")

	// Clear
	if err := UserCols.TeamRel.Of(DB, &user2).Clear(ctx); err != nil {
		t.Errorf("Error happened when clear Team, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.TeamRel, 0, "after clear")
}

func TestHasManyAssociationForSlice(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("slice-hasmany-1", Config{Pets: 2}),
		*GetUser("slice-hasmany-2", Config{Pets: 0}),
		*GetUser("slice-hasmany-3", Config{Pets: 4}),
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	// Count
	AssertAssociationCount(t, users, UserCols.PetsRel, 6, "")

	// Find
	if pets, _ := UserCols.PetsRel.OfAll(DB, &users).Find(ctx); len(pets) != 6 {
		t.Errorf("pets count should be %v, but got %v", 6, len(pets))
	}

	// Append
	if err := UserCols.PetsRel.OfAll(DB, &users).AppendEach(ctx,
		[]*Pet{{Name: "pet-slice-append-1"}},
		[]*Pet{{Name: "pet-slice-append-2-1"}, {Name: "pet-slice-append-2-2"}},
		[]*Pet{{Name: "pet-slice-append-3"}},
	); err != nil {
		t.Fatalf("append each: %v", err)
	}

	AssertAssociationCount(t, users, UserCols.PetsRel, 10, "After Append")

	// Replace -> same as append
	if err := UserCols.PetsRel.OfAll(DB, &users).ReplaceEach(ctx,
		[]*Pet{{Name: "pet-slice-replace-1-1"}, {Name: "pet-slice-replace-1-2"}},
		[]*Pet{{Name: "pet-slice-replace-2-1"}, {Name: "pet-slice-replace-2-2"}},
		[]*Pet{{Name: "pet-slice-replace-3"}},
	); err != nil {
		t.Fatalf("replace each: %v", err)
	}

	AssertAssociationCount(t, users, UserCols.PetsRel, 5, "After Append")

	// Delete
	if err := UserCols.PetsRel.OfAll(DB, &users).Delete(ctx, users[2].Pets...); err != nil {
		t.Errorf("no error should happened when deleting pet, but got %v", err)
	}

	AssertAssociationCount(t, users, UserCols.PetsRel, 4, "after delete")

	if err := UserCols.PetsRel.OfAll(DB, &users).Delete(ctx, users[0].Pets[0], users[1].Pets[1]); err != nil {
		t.Errorf("no error should happened when deleting pet, but got %v", err)
	}

	AssertAssociationCount(t, users, UserCols.PetsRel, 2, "after delete")

	// Clear
	UserCols.PetsRel.OfAll(DB, &users).Clear(ctx)
	AssertAssociationCount(t, users, UserCols.PetsRel, 0, "After Clear")
}

func TestSingleTableHasManyAssociationForSlice(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("slice-hasmany-1", Config{Team: 2}),
		*GetUser("slice-hasmany-2", Config{Team: 0}),
		*GetUser("slice-hasmany-3", Config{Team: 4}),
	}

	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	// Count
	AssertAssociationCount(t, users, UserCols.TeamRel, 6, "")

	// Find
	if teams, _ := UserCols.TeamRel.OfAll(DB, &users).Find(ctx); len(teams) != 6 {
		t.Errorf("teams count should be %v, but got %v", 6, len(teams))
	}

	// Append
	if err := UserCols.TeamRel.OfAll(DB, &users).AppendEach(ctx,
		[]*User{{Name: "pet-slice-append-1"}},
		[]*User{{Name: "pet-slice-append-2-1"}, {Name: "pet-slice-append-2-2"}},
		[]*User{{Name: "pet-slice-append-3"}},
	); err != nil {
		t.Fatalf("append each: %v", err)
	}

	AssertAssociationCount(t, users, UserCols.TeamRel, 10, "After Append")

	// Replace -> same as append
	if err := UserCols.TeamRel.OfAll(DB, &users).ReplaceEach(ctx,
		[]*User{{Name: "pet-slice-replace-1-1"}, {Name: "pet-slice-replace-1-2"}},
		[]*User{{Name: "pet-slice-replace-2-1"}, {Name: "pet-slice-replace-2-2"}},
		[]*User{{Name: "pet-slice-replace-3"}},
	); err != nil {
		t.Fatalf("replace each: %v", err)
	}

	AssertAssociationCount(t, users, UserCols.TeamRel, 5, "After Append")

	// Delete
	if err := UserCols.TeamRel.OfAll(DB, &users).Delete(ctx, elemPtrs(users[2].Team)...); err != nil {
		t.Errorf("no error should happened when deleting pet, but got %v", err)
	}

	AssertAssociationCount(t, users, UserCols.TeamRel, 4, "after delete")

	if err := UserCols.TeamRel.OfAll(DB, &users).Delete(ctx, &users[0].Team[0], &users[1].Team[1]); err != nil {
		t.Errorf("no error should happened when deleting pet, but got %v", err)
	}

	AssertAssociationCount(t, users, UserCols.TeamRel, 2, "after delete")

	// Clear
	UserCols.TeamRel.OfAll(DB, &users).Clear(ctx)
	AssertAssociationCount(t, users, UserCols.TeamRel, 0, "After Clear")
}

func TestPolymorphicHasManyAssociation(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("hasmany", Config{Toys: 2})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	CheckUser(t, user, user)

	// Find
	user2, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).Take(ctx)
	if err != nil {
		t.Fatalf("failed to find user, got error: %v", err)
	}
	if user2.Toys, err = UserCols.ToysRel.Of(DB, &user2).Find(ctx); err != nil {
		t.Fatalf("failed to find toys, got error: %v", err)
	}
	CheckUser(t, user2, user)

	// Count
	AssertAssociationCount(t, user, UserCols.ToysRel, 2, "")

	// Append
	toy := Toy{Name: "toy-has-many-append"}

	if err := UserCols.ToysRel.Of(DB, &user2).Append(ctx, &toy); err != nil {
		t.Fatalf("Error happened when append account, got %v", err)
	}

	if toy.ID == 0 {
		t.Fatalf("Toy's ID should be created")
	}

	user.Toys = append(user.Toys, toy)
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user, UserCols.ToysRel, 3, "AfterAppend")

	toys := []Toy{{Name: "toy-has-many-append-1-1"}, {Name: "toy-has-many-append-1-1"}}

	if err := UserCols.ToysRel.Of(DB, &user2).Append(ctx, elemPtrs(toys)...); err != nil {
		t.Fatalf("Error happened when append toy, got %v", err)
	}

	for _, toy := range toys {
		toy := toy
		if toy.ID == 0 {
			t.Fatalf("Toy's ID should be created")
		}

		user.Toys = append(user.Toys, toy)
	}

	CheckUser(t, user2, user)

	AssertAssociationCount(t, user, UserCols.ToysRel, 5, "AfterAppendSlice")

	// Replace
	toy2 := Toy{Name: "toy-has-many-replace"}

	if err := UserCols.ToysRel.Of(DB, &user2).Replace(ctx, &toy2); err != nil {
		t.Fatalf("Error happened when append toy, got %v", err)
	}

	if toy2.ID == 0 {
		t.Fatalf("toy2's ID should be created")
	}

	user.Toys = []Toy{toy2}
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user2, UserCols.ToysRel, 1, "AfterReplace")

	// Delete
	if err := UserCols.ToysRel.Of(DB, &user2).Delete(ctx, &Toy{}); err != nil {
		t.Fatalf("Error happened when delete toy, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.ToysRel, 1, "after delete non-existing data")

	if err := UserCols.ToysRel.Of(DB, &user2).Delete(ctx, &toy2); err != nil {
		t.Fatalf("Error happened when delete Toys, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.ToysRel, 0, "after delete")

	// Prepare Data for Clear
	if err := UserCols.ToysRel.Of(DB, &user2).Append(ctx, &toy); err != nil {
		t.Fatalf("Error happened when append Toys, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.ToysRel, 1, "after prepare data")

	// Clear
	if err := UserCols.ToysRel.Of(DB, &user2).Clear(ctx); err != nil {
		t.Errorf("Error happened when clear Toys, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.ToysRel, 0, "after clear")
}

func TestPolymorphicHasManyAssociationForSlice(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("slice-hasmany-1", Config{Toys: 2}),
		*GetUser("slice-hasmany-2", Config{Toys: 0, Tools: 2}),
		*GetUser("slice-hasmany-3", Config{Toys: 4}),
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	// Count
	AssertAssociationCount(t, users, UserCols.ToysRel, 6, "")
	AssertAssociationCount(t, users, UserCols.ToolsRel, 2, "")

	// Find
	if toys, _ := UserCols.ToysRel.OfAll(DB, &users).Find(ctx); len(toys) != 6 {
		t.Errorf("toys count should be %v, but got %v", 6, len(toys))
	}

	// Find Tools (polymorphic with custom type and id)
	tools, _ := UserCols.ToolsRel.OfAll(DB, &users).Find(ctx)

	if len(tools) != 2 {
		t.Errorf("tools count should be %v, but got %v", 2, len(tools))
	}

	// Append
	if err := UserCols.ToysRel.OfAll(DB, &users).AppendEach(ctx,
		[]*Toy{{Name: "toy-slice-append-1"}},
		[]*Toy{{Name: "toy-slice-append-2-1"}, {Name: "toy-slice-append-2-2"}},
		[]*Toy{{Name: "toy-slice-append-3"}},
	); err != nil {
		t.Fatalf("append each: %v", err)
	}

	AssertAssociationCount(t, users, UserCols.ToysRel, 10, "After Append")

	// Replace -> same as append
	if err := UserCols.ToysRel.OfAll(DB, &users).ReplaceEach(ctx,
		[]*Toy{{Name: "toy-slice-replace-1-1"}, {Name: "toy-slice-replace-1-2"}},
		[]*Toy{{Name: "toy-slice-replace-2-1"}, {Name: "toy-slice-replace-2-2"}},
		[]*Toy{{Name: "toy-slice-replace-3"}},
	); err != nil {
		t.Fatalf("replace each: %v", err)
	}

	AssertAssociationCount(t, users, UserCols.ToysRel, 5, "After Append")

	// Delete
	if err := UserCols.ToysRel.OfAll(DB, &users).Delete(ctx, elemPtrs(users[2].Toys)...); err != nil {
		t.Errorf("no error should happened when deleting toy, but got %v", err)
	}

	AssertAssociationCount(t, users, UserCols.ToysRel, 4, "after delete")

	if err := UserCols.ToysRel.OfAll(DB, &users).Delete(ctx, &users[0].Toys[0], &users[1].Toys[1]); err != nil {
		t.Errorf("no error should happened when deleting toy, but got %v", err)
	}

	AssertAssociationCount(t, users, UserCols.ToysRel, 2, "after delete")

	// Clear
	UserCols.ToysRel.OfAll(DB, &users).Clear(ctx)
	AssertAssociationCount(t, users, UserCols.ToysRel, 0, "After Clear")
}

func TestHasManyAssociationUnscoped(t *testing.T) {
	type ItemContent struct {
		gorm.Model
		ItemID       uint   `gorm:"not null"`
		Name         string `gorm:"not null;type:varchar(50)"`
		LanguageCode string `gorm:"not null;type:varchar(2)"`
	}
	type Item struct {
		gorm.Model
		Logo     string        `gorm:"not null;type:varchar(50)"`
		Contents []ItemContent `gorm:"foreignKey:ItemID"`
	}
	itemContents := gorm.RelMany(func(i *Item) *[]ItemContent { return &i.Contents })

	ctx := context.Background()
	tx := DB.Session(&gorm.Session{})
	tx.Migrator().DropTable(&ItemContent{}, &Item{})
	tx.AutoMigrate(&ItemContent{}, &Item{})

	item := Item{
		Logo: "logo",
		Contents: []ItemContent{
			{Name: "name", LanguageCode: "en"},
			{Name: "ar name", LanguageCode: "ar"},
		},
	}
	if err := gorm.G[Item](tx).Create(ctx, &item); err != nil {
		t.Fatalf("failed to create items, got error: %v", err)
	}

	// test Replace
	if err := itemContents.Of(tx, &item).Unscoped().Replace(ctx,
		&ItemContent{Name: "updated name", LanguageCode: "en"},
		&ItemContent{Name: "ar updated name", LanguageCode: "ar"},
		&ItemContent{Name: "le nom", LanguageCode: "fr"},
	); err != nil {
		t.Errorf("failed to replace item content, got error: %v", err)
	}

	if count, err := itemContents.Of(tx, &item).Count(ctx); err != nil || count != 3 {
		t.Errorf("expected %d contents, got %d (err %v)", 3, count, err)
	}

	contents, err := gorm.G[ItemContent](tx).Find(ctx)
	if err != nil {
		t.Errorf("failed to find contents, got error: %v", err)
	}
	if len(contents) != 3 {
		t.Errorf("expected %d contents, got %d", 3, len(contents))
	}

	// test delete
	if err := itemContents.Of(tx, &item).Unscoped().Delete(ctx, &contents[0]); err != nil {
		t.Errorf("failed to delete Contents, got error: %v", err)
	}
	if count, err := itemContents.Of(tx, &item).Count(ctx); err != nil || count != 2 {
		t.Errorf("expected %d contents, got %d (err %v)", 2, count, err)
	}

	// test clear
	if err := itemContents.Of(tx, &item).Unscoped().Clear(ctx); err != nil {
		t.Errorf("failed to clear contents association, got error: %v", err)
	}
	if count, err := itemContents.Of(tx, &item).Count(ctx); err != nil || count != 0 {
		t.Errorf("expected %d contents, got %d (err %v)", 0, count, err)
	}

	contents, err = gorm.G[ItemContent](tx).Find(ctx)
	if err != nil {
		t.Errorf("failed to find contents, got error: %v", err)
	}
	if len(contents) != 0 {
		t.Errorf("expected %d contents, got %d", 0, len(contents))
	}
}

func TestHasManyAssociationReplaceWithStructValue(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "HasManyAssociationReplaceWithStructValue", Languages: []Language{{Name: "EN", Code: "en"}}}

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	if err := UserCols.LanguagesRel.Of(DB, &user).Replace(ctx, &Language{Name: "DE", Code: "de"}, &Language{Name: "FR", Code: "fr"}); err != nil {
		t.Error("expected association error to be not nil")
	}

	result, _ := gorm.G[User](DB).Preload(UserCols.LanguagesRel.Preload()).Where(UserCols.Name.Eq("HasManyAssociationReplaceWithStructValue")).Take(ctx)
	if len(result.Languages) != 2 {
		t.Errorf("invalid languages found for user, got %v", result.Languages)
	}
}
