package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestUpdateMany2ManyAssociations(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("update-many2many", Config{})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	user.Languages = []Language{{Code: "zh-CN", Name: "Chinese"}, {Code: "en", Name: "English"}}
	for _, lang := range user.Languages {
		gorm.G[Language](DB).Create(ctx, &lang)
	}
	user.Friends = []*User{{Name: "friend-1"}, {Name: "friend-2"}}

	if err := gorm.G[User](DB).Save(ctx, &user); err != nil {
		t.Fatalf("errors happened when update: %v", err)
	}

	loadUser := func(t *testing.T) User {
		t.Helper()
		u, err := gorm.G[User](DB).Preload(UserCols.LanguagesRel.Preload(), UserCols.FriendsRel.Preload()).Where(UserCols.ID.Eq(user.ID)).First(ctx)
		if err != nil {
			t.Fatalf("errors happened when query: %v", err)
		}
		return u
	}

	user2 := loadUser(t)
	CheckUser(t, user2, user)

	for idx := range user.Friends {
		user.Friends[idx].Name += "new"
	}

	for idx := range user.Languages {
		user.Languages[idx].Name += "new"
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
}
