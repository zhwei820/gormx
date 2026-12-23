package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestUpdateBelongsTo(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("update-belongs-to", Config{})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	loadUser := func(t *testing.T) User {
		t.Helper()
		u, err := gorm.G[User](DB).Preload(UserCols.CompanyRel.Preload(), UserCols.ManagerRel.Preload()).Where(UserCols.ID.Eq(user.ID)).First(ctx)
		if err != nil {
			t.Fatalf("errors happened when query: %v", err)
		}
		return u
	}

	user.Company = Company{Name: "company-belongs-to-association"}
	user.Manager = &User{Name: "manager-belongs-to-association"}
	if err := gorm.G[User](DB).Save(ctx, &user); err != nil {
		t.Fatalf("errors happened when update: %v", err)
	}

	user2 := loadUser(t)
	CheckUser(t, user2, user)

	user.Company.Name += "new"
	user.Manager.Name += "new"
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

	user.Company.Name += "new2"
	user.Manager.Name += "new2"
	if err := gorm.G[User](DB.Session(&gorm.Session{FullSaveAssociations: true})).SelectRaw("`Company`").Save(ctx, &user); err != nil {
		t.Fatalf("errors happened when update: %v", err)
	}

	user5 := loadUser(t)
	if user5.Manager.Name != user4.Manager.Name {
		t.Errorf("should not update user's manager")
	} else {
		user.Manager.Name = user4.Manager.Name
	}
	CheckUser(t, user, user5)
}
