package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestHasOneAssociation(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("hasone", Config{Account: true})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	CheckUser(t, user, user)

	// Find
	user2, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).First(ctx)
	if err != nil {
		t.Fatalf("errors happened when query: %v", err)
	}
	if accounts, err := UserCols.AccountRel.Of(DB, &user2).Find(ctx); err != nil {
		t.Fatalf("errors happened when find account: %v", err)
	} else if len(accounts) > 0 {
		user2.Account = accounts[0]
	}
	CheckUser(t, user2, user)

	// Count
	AssertAssociationCount(t, user, UserCols.AccountRel, 1, "")

	// Append
	account := Account{Number: "account-has-one-append"}

	if err := UserCols.AccountRel.Of(DB, &user2).Append(ctx, &account); err != nil {
		t.Fatalf("Error happened when append account, got %v", err)
	}

	if account.ID == 0 {
		t.Fatalf("Account's ID should be created")
	}

	user.Account = account
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user, UserCols.AccountRel, 1, "AfterAppend")

	// Replace
	account2 := Account{Number: "account-has-one-replace"}

	if err := UserCols.AccountRel.Of(DB, &user2).Replace(ctx, &account2); err != nil {
		t.Fatalf("Error happened when append Account, got %v", err)
	}

	if account2.ID == 0 {
		t.Fatalf("account2's ID should be created")
	}

	user.Account = account2
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user2, UserCols.AccountRel, 1, "AfterReplace")

	// Delete
	if err := UserCols.AccountRel.Of(DB, &user2).Delete(ctx, &Account{}); err != nil {
		t.Fatalf("Error happened when delete account, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.AccountRel, 1, "after delete non-existing data")

	if err := UserCols.AccountRel.Of(DB, &user2).Delete(ctx, &account2); err != nil {
		t.Fatalf("Error happened when delete Account, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.AccountRel, 0, "after delete")

	// Prepare Data for Clear
	account = Account{Number: "account-has-one-append"}
	if err := UserCols.AccountRel.Of(DB, &user2).Append(ctx, &account); err != nil {
		t.Fatalf("Error happened when append Account, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.AccountRel, 1, "after prepare data")

	// Clear
	if err := UserCols.AccountRel.Of(DB, &user2).Clear(ctx); err != nil {
		t.Errorf("Error happened when clear Account, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.AccountRel, 0, "after clear")
}

func TestHasOneAssociationWithSelect(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("hasone", Config{Account: true})

	if err := gorm.G[User](DB).OmitRaw("Account.Number").Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	AssertAssociationCount(t, user, UserCols.AccountRel, 1, "")

	accounts, err := UserCols.AccountRel.Of(DB, &user).Find(ctx)
	if err != nil {
		t.Fatalf("errors happened when find account: %v", err)
	}
	var account Account
	if len(accounts) > 0 {
		account = accounts[0]
	}
	if account.Number != "" {
		t.Errorf("account's number should not be saved")
	}
}

func TestHasOneAssociationForSlice(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("slice-hasone-1", Config{Account: true}),
		*GetUser("slice-hasone-2", Config{Account: false}),
		*GetUser("slice-hasone-3", Config{Account: true}),
	}

	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	// Count
	AssertAssociationCount(t, users, UserCols.AccountRel, 2, "")

	// Find
	accounts, err := UserCols.AccountRel.OfAll(DB, &users).Find(ctx)
	if err != nil {
		t.Fatalf("errors happened when find: %v", err)
	}
	if len(accounts) != 2 {
		t.Errorf("accounts count should be %v, but got %v", 3, len(accounts))
	}

	// Append
	if err := UserCols.AccountRel.OfAll(DB, &users).Append(ctx,
		&Account{Number: "account-slice-append-1"},
		&Account{Number: "account-slice-append-2"},
		&Account{Number: "account-slice-append-3"},
	); err != nil {
		t.Fatalf("errors happened when append: %v", err)
	}

	AssertAssociationCount(t, users, UserCols.AccountRel, 3, "After Append")

	// Replace -> same as append

	// Delete
	if err := UserCols.AccountRel.OfAll(DB, &users).Delete(ctx, &users[0].Account); err != nil {
		t.Errorf("no error should happened when deleting account, but got %v", err)
	}

	AssertAssociationCount(t, users, UserCols.AccountRel, 2, "after delete")

	// Clear
	if err := UserCols.AccountRel.OfAll(DB, &users).Clear(ctx); err != nil {
		t.Fatalf("errors happened when clear: %v", err)
	}
	AssertAssociationCount(t, users, UserCols.AccountRel, 0, "After Clear")
}

func TestPolymorphicHasOneAssociation(t *testing.T) {
	ctx := context.Background()
	pet := Pet{Name: "hasone", Toy: Toy{Name: "toy-has-one"}}

	if err := gorm.G[Pet](DB).Create(ctx, &pet); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	CheckPet(t, pet, pet)

	// Find
	pet2, err := gorm.G[Pet](DB).Where(PetCols.ID.Eq(pet.ID)).First(ctx)
	if err != nil {
		t.Fatalf("errors happened when query: %v", err)
	}
	if toys, err := PetCols.ToyRel.Of(DB, &pet2).Find(ctx); err != nil {
		t.Fatalf("errors happened when find toy: %v", err)
	} else if len(toys) > 0 {
		pet2.Toy = toys[0]
	}
	CheckPet(t, pet2, pet)

	// Count
	AssertAssociationCount(t, pet, PetCols.ToyRel, 1, "")

	// Append
	toy := Toy{Name: "toy-has-one-append"}

	if err := PetCols.ToyRel.Of(DB, &pet2).Append(ctx, &toy); err != nil {
		t.Fatalf("Error happened when append toy, got %v", err)
	}

	if toy.ID == 0 {
		t.Fatalf("Toy's ID should be created")
	}

	pet.Toy = toy
	CheckPet(t, pet2, pet)

	AssertAssociationCount(t, pet, PetCols.ToyRel, 1, "AfterAppend")

	// Replace
	toy2 := Toy{Name: "toy-has-one-replace"}

	if err := PetCols.ToyRel.Of(DB, &pet2).Replace(ctx, &toy2); err != nil {
		t.Fatalf("Error happened when append Toy, got %v", err)
	}

	if toy2.ID == 0 {
		t.Fatalf("toy2's ID should be created")
	}

	pet.Toy = toy2
	CheckPet(t, pet2, pet)

	AssertAssociationCount(t, pet2, PetCols.ToyRel, 1, "AfterReplace")

	// Delete
	if err := PetCols.ToyRel.Of(DB, &pet2).Delete(ctx, &Toy{}); err != nil {
		t.Fatalf("Error happened when delete toy, got %v", err)
	}
	AssertAssociationCount(t, pet2, PetCols.ToyRel, 1, "after delete non-existing data")

	if err := PetCols.ToyRel.Of(DB, &pet2).Delete(ctx, &toy2); err != nil {
		t.Fatalf("Error happened when delete Toy, got %v", err)
	}
	AssertAssociationCount(t, pet2, PetCols.ToyRel, 0, "after delete")

	// Prepare Data for Clear
	toy = Toy{Name: "toy-has-one-append"}
	if err := PetCols.ToyRel.Of(DB, &pet2).Append(ctx, &toy); err != nil {
		t.Fatalf("Error happened when append Toy, got %v", err)
	}

	AssertAssociationCount(t, pet2, PetCols.ToyRel, 1, "after prepare data")

	// Clear
	if err := PetCols.ToyRel.Of(DB, &pet2).Clear(ctx); err != nil {
		t.Errorf("Error happened when clear Toy, got %v", err)
	}

	AssertAssociationCount(t, pet2, PetCols.ToyRel, 0, "after clear")
}

func TestPolymorphicHasOneAssociationForSlice(t *testing.T) {
	ctx := context.Background()
	pets := []Pet{
		{Name: "hasone-1", Toy: Toy{Name: "toy-has-one"}},
		{Name: "hasone-2", Toy: Toy{}},
		{Name: "hasone-3", Toy: Toy{Name: "toy-has-one"}},
	}

	if err := gorm.G[Pet](DB).CreateInBatches(ctx, &pets, len(pets)); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	// Count
	AssertAssociationCount(t, pets, PetCols.ToyRel, 2, "")

	// Find
	toys, err := PetCols.ToyRel.OfAll(DB, &pets).Find(ctx)
	if err != nil {
		t.Fatalf("errors happened when find: %v", err)
	}
	if len(toys) != 2 {
		t.Errorf("toys count should be %v, but got %v", 3, len(toys))
	}

	// Append
	if err := PetCols.ToyRel.OfAll(DB, &pets).Append(ctx,
		&Toy{Name: "toy-slice-append-1"},
		&Toy{Name: "toy-slice-append-2"},
		&Toy{Name: "toy-slice-append-3"},
	); err != nil {
		t.Fatalf("errors happened when append: %v", err)
	}

	AssertAssociationCount(t, pets, PetCols.ToyRel, 3, "After Append")

	// Replace -> same as append

	// Delete
	if err := PetCols.ToyRel.OfAll(DB, &pets).Delete(ctx, &pets[0].Toy); err != nil {
		t.Errorf("no error should happened when deleting toy, but got %v", err)
	}

	AssertAssociationCount(t, pets, PetCols.ToyRel, 2, "after delete")

	// Clear
	if err := PetCols.ToyRel.OfAll(DB, &pets).Clear(ctx); err != nil {
		t.Fatalf("errors happened when clear: %v", err)
	}
	AssertAssociationCount(t, pets, PetCols.ToyRel, 0, "After Clear")
}

func TestHasOneAssociationReplaceWithNonValidValue(t *testing.T) {
	ctx := context.Background()
	user := User{Name: "jinzhu", Account: Account{Number: "1"}}

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	// RelNamed bypasses the type check to pass a value of the wrong type to the association.
	if err := gorm.RelNamed[User, Account]("Languages").Of(DB, &user).Replace(ctx, &Account{Number: "2"}); err == nil {
		t.Error("expected association error to be not nil")
	}
}
