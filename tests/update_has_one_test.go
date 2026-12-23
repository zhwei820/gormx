package tests_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestUpdateHasOne(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("update-has-one", Config{})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	user.Account = Account{Number: "account-has-one-association"}

	if err := gorm.G[User](DB).Save(ctx, &user); err != nil {
		t.Fatalf("errors happened when update: %v", err)
	}

	user2, err := gorm.G[User](DB).Preload(UserCols.AccountRel.Preload()).Where(UserCols.ID.Eq(user.ID)).First(ctx)
	if err != nil {
		t.Fatalf("errors happened when query: %v", err)
	}
	CheckUser(t, user2, user)

	user.Account.Number += "new"
	if err := gorm.G[User](DB).Save(ctx, &user); err != nil {
		t.Fatalf("errors happened when update: %v", err)
	}

	user3, err := gorm.G[User](DB).Preload(UserCols.AccountRel.Preload()).Where(UserCols.ID.Eq(user.ID)).First(ctx)
	if err != nil {
		t.Fatalf("errors happened when query: %v", err)
	}

	CheckUser(t, user2, user3)
	lastUpdatedAt := user2.Account.UpdatedAt
	time.Sleep(time.Second)

	if err := gorm.G[User](DB.Session(&gorm.Session{FullSaveAssociations: true})).Save(ctx, &user); err != nil {
		t.Fatalf("errors happened when update: %v", err)
	}

	user4, err := gorm.G[User](DB).Preload(UserCols.AccountRel.Preload()).Where(UserCols.ID.Eq(user.ID)).First(ctx)
	if err != nil {
		t.Fatalf("errors happened when query: %v", err)
	}

	if lastUpdatedAt.Format(time.RFC3339) == user4.Account.UpdatedAt.Format(time.RFC3339) {
		t.Fatalf("updated at should be updated, but not, old: %v, new %v", lastUpdatedAt.Format(time.RFC3339), user3.Account.UpdatedAt.Format(time.RFC3339))
	} else {
		user.Account.UpdatedAt = user4.Account.UpdatedAt
		CheckUser(t, user4, user)
	}

	t.Run("Polymorphic", func(t *testing.T) {
		pet := Pet{Name: "create"}

		if err := gorm.G[Pet](DB).Create(ctx, &pet); err != nil {
			t.Fatalf("errors happened when create: %v", err)
		}

		pet.Toy = Toy{Name: "Update-HasOneAssociation-Polymorphic"}

		if err := gorm.G[Pet](DB).Save(ctx, &pet); err != nil {
			t.Fatalf("errors happened when create: %v", err)
		}

		pet2, err := gorm.G[Pet](DB).Preload(PetCols.ToyRel.Preload()).Where(PetCols.ID.Eq(pet.ID)).First(ctx)
		if err != nil {
			t.Fatalf("errors happened when query: %v", err)
		}
		CheckPet(t, pet2, pet)

		pet.Toy.Name += "new"
		if err := gorm.G[Pet](DB).Save(ctx, &pet); err != nil {
			t.Fatalf("errors happened when update: %v", err)
		}

		pet3, err := gorm.G[Pet](DB).Preload(PetCols.ToyRel.Preload()).Where(PetCols.ID.Eq(pet.ID)).First(ctx)
		if err != nil {
			t.Fatalf("errors happened when query: %v", err)
		}
		CheckPet(t, pet2, pet3)

		if err := gorm.G[Pet](DB.Session(&gorm.Session{FullSaveAssociations: true})).Save(ctx, &pet); err != nil {
			t.Fatalf("errors happened when update: %v", err)
		}

		pet4, err := gorm.G[Pet](DB).Preload(PetCols.ToyRel.Preload()).Where(PetCols.ID.Eq(pet.ID)).First(ctx)
		if err != nil {
			t.Fatalf("errors happened when query: %v", err)
		}
		CheckPet(t, pet4, pet)
	})

	t.Run("Restriction", func(t *testing.T) {
		type CustomizeAccount struct {
			gorm.Model
			UserID  sql.NullInt64
			Number  string `gorm:"<-:create"`
			Number2 string
		}

		type CustomizeUser struct {
			gorm.Model
			Name    string
			Account CustomizeAccount `gorm:"foreignkey:UserID"`
		}

		DB.Migrator().DropTable(&CustomizeUser{})
		DB.Migrator().DropTable(&CustomizeAccount{})

		if err := DB.AutoMigrate(&CustomizeUser{}); err != nil {
			t.Fatalf("failed to migrate, got error: %v", err)
		}
		if err := DB.AutoMigrate(&CustomizeAccount{}); err != nil {
			t.Fatalf("failed to migrate, got error: %v", err)
		}

		accountUserID := gorm.Col(func(a *CustomizeAccount) *sql.NullInt64 { return &a.UserID })

		number := "number-has-one-associations"
		cusUser := CustomizeUser{
			Name: "update-has-one-associations",
			Account: CustomizeAccount{
				Number:  number,
				Number2: number,
			},
		}

		if err := gorm.G[CustomizeUser](DB).Create(ctx, &cusUser); err != nil {
			t.Fatalf("errors happened when create: %v", err)
		}
		cusUser.Account.Number += "-update"
		cusUser.Account.Number2 += "-update"
		if _, err := gorm.G[CustomizeUser](DB.Session(&gorm.Session{FullSaveAssociations: true})).UpdateObj(ctx, &cusUser); err != nil {
			t.Fatalf("errors happened when create: %v", err)
		}

		account2, err := gorm.G[CustomizeAccount](DB).Where(accountUserID.Eq(sql.NullInt64{Int64: int64(cusUser.ID), Valid: true})).First(ctx)
		if err != nil {
			t.Fatalf("errors happened when query: %v", err)
		}
		AssertEqual(t, account2.Number, number)
		AssertEqual(t, account2.Number2, cusUser.Account.Number2)
	})
}
