package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestUpdateHasManyAssociations(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("update-has-many", Config{})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	loadUser := func(t *testing.T, id uint, rel gorm.Relation[User, Pet]) User {
		t.Helper()
		u, err := gorm.G[User](DB).Preload(rel.Preload()).Where(UserCols.ID.Eq(id)).First(ctx)
		if err != nil {
			t.Fatalf("errors happened when query: %v", err)
		}
		return u
	}

	user.Pets = []*Pet{{Name: "pet1"}, {Name: "pet2"}}
	if err := gorm.G[User](DB).Save(ctx, &user); err != nil {
		t.Fatalf("errors happened when update: %v", err)
	}

	user2 := loadUser(t, user.ID, UserCols.PetsRel)
	CheckUser(t, user2, user)

	for _, pet := range user.Pets {
		pet.Name += "new"
	}

	if err := gorm.G[User](DB).Save(ctx, &user); err != nil {
		t.Fatalf("errors happened when update: %v", err)
	}

	user3 := loadUser(t, user.ID, UserCols.PetsRel)
	CheckUser(t, user2, user3)

	if err := gorm.G[User](DB.Session(&gorm.Session{FullSaveAssociations: true})).Save(ctx, &user); err != nil {
		t.Fatalf("errors happened when update: %v", err)
	}

	user4 := loadUser(t, user.ID, UserCols.PetsRel)
	CheckUser(t, user4, user)

	t.Run("Polymorphic", func(t *testing.T) {
		user := *GetUser("update-has-many", Config{})

		if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
			t.Fatalf("errors happened when create: %v", err)
		}

		loadUser := func(t *testing.T) User {
			t.Helper()
			u, err := gorm.G[User](DB).Preload(UserCols.ToysRel.Preload()).Where(UserCols.ID.Eq(user.ID)).First(ctx)
			if err != nil {
				t.Fatalf("errors happened when query: %v", err)
			}
			return u
		}

		user.Toys = []Toy{{Name: "toy1"}, {Name: "toy2"}}
		if err := gorm.G[User](DB).Save(ctx, &user); err != nil {
			t.Fatalf("errors happened when update: %v", err)
		}

		user2 := loadUser(t)
		CheckUser(t, user2, user)

		for idx := range user.Toys {
			user.Toys[idx].Name += "new"
		}

		if err := gorm.G[User](DB).Save(ctx, &user); err != nil {
			t.Fatalf("errors happened when update: %v", err)
		}

		user3 := loadUser(t)
		CheckUser(t, user2, user3)

		if err := gorm.G[User](DB.Session(&gorm.Session{FullSaveAssociations: true})).Save(ctx, &user); err != nil {
			t.Fatalf("errors happened when update: %v", err)
		}

		user4 := loadUser(t)
		CheckUser(t, user4, user)
	})
}
