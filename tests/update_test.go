package tests_test

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/utils"
	. "gorm.io/gorm/utils/tests"
)

func TestUpdate(t *testing.T) {
	ctx := context.Background()
	var (
		users = []*User{
			GetUser("update-1", Config{}),
			GetUser("update-2", Config{}),
			GetUser("update-3", Config{}),
		}
		user          = users[1]
		lastUpdatedAt time.Time
	)

	checkUpdatedAtChanged := func(name string, n time.Time) {
		if n.UnixNano() == lastUpdatedAt.UnixNano() {
			t.Errorf("%v: user's updated at should be changed, but got %v, was %v", name, n, lastUpdatedAt)
		}
		lastUpdatedAt = n
	}

	checkOtherData := func(name string) {
		first, err := gorm.G[User](DB).Where(UserCols.ID.Eq(users[0].ID)).First(ctx)
		if err != nil {
			t.Errorf("errors happened when query before user: %v", err)
		}
		CheckUser(t, first, *users[0])

		last, err := gorm.G[User](DB).Where(UserCols.ID.Eq(users[2].ID)).First(ctx)
		if err != nil {
			t.Errorf("errors happened when query after user: %v", err)
		}
		CheckUser(t, last, *users[2])
	}

	for _, u := range users {
		if err := gorm.G[User](DB).Create(ctx, u); err != nil {
			t.Fatalf("errors happened when create: %v", err)
		}
	}
	if user.ID == 0 {
		t.Fatalf("user's primary value should not zero, %v", user.ID)
	} else if user.UpdatedAt.IsZero() {
		t.Fatalf("user's updated at should not zero, %v", user.UpdatedAt)
	}
	lastUpdatedAt = user.UpdatedAt

	if _, err := gorm.G[User](DB).UpdateObj(ctx, user, UserCols.Age.Set(10)); err != nil {
		t.Errorf("errors happened when update: %v", err)
	} else if user.Age != 10 {
		t.Errorf("Age should equals to 10, but got %v", user.Age)
	}
	checkUpdatedAtChanged("Update", user.UpdatedAt)
	checkOtherData("Update")

	if result, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).First(ctx); err != nil {
		t.Errorf("errors happened when query: %v", err)
	} else {
		CheckUser(t, result, *user)
	}

	if rows, err := gorm.G[User](DB).UpdateObj(ctx, user, UserCols.Active.Set(true), UserCols.Age.Set(5)); err != nil {
		t.Errorf("errors happened when update: %v", err)
	} else if rows != 1 {
		t.Errorf("rows affected should be 1, but got : %v", rows)
	} else if user.Age != 5 {
		t.Errorf("Age should equals to 5, but got %v", user.Age)
	} else if user.Active != true {
		t.Errorf("Active should be true, but got %v", user.Active)
	}
	checkUpdatedAtChanged("Updates with map", user.UpdatedAt)
	checkOtherData("Updates with map")

	if result2, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).First(ctx); err != nil {
		t.Errorf("errors happened when query: %v", err)
	} else {
		CheckUser(t, result2, *user)
	}

	if _, err := gorm.G[User](DB).UpdateObj(ctx, user, UserCols.Age.Set(2)); err != nil {
		t.Errorf("errors happened when update: %v", err)
	} else if user.Age != 2 {
		t.Errorf("Age should equals to 2, but got %v", user.Age)
	}
	checkUpdatedAtChanged("Updates with struct", user.UpdatedAt)
	checkOtherData("Updates with struct")

	if result3, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).First(ctx); err != nil {
		t.Errorf("errors happened when query: %v", err)
	} else {
		CheckUser(t, result3, *user)
	}

	user.Active = false
	user.Age = 1
	if err := gorm.G[User](DB).Save(ctx, user); err != nil {
		t.Errorf("errors happened when update: %v", err)
	} else if user.Age != 1 {
		t.Errorf("Age should equals to 1, but got %v", user.Age)
	} else if user.Active != false {
		t.Errorf("Active should equals to false, but got %v", user.Active)
	}
	checkUpdatedAtChanged("Save", user.UpdatedAt)
	checkOtherData("Save")

	result4, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).First(ctx)
	if err != nil {
		t.Errorf("errors happened when query: %v", err)
	} else {
		CheckUser(t, result4, *user)
	}

	if rowsAffected, _ := gorm.G[User](DB).Where(gorm.PK[User](result4.ID), UserCols.Age.Gt(0)).Update(ctx, UserCols.Name.Set("jinzhu")); rowsAffected != 1 {
		t.Errorf("should only update one record, but got %v", rowsAffected)
	}

	ids := make([]any, len(users))
	for i, u := range users {
		ids[i] = u.ID
	}
	if rowsAffected, _ := gorm.G[User](DB).Where(gorm.PK[User](ids...), UserCols.Age.Gt(0)).Update(ctx, UserCols.Name.Set("jinzhu")); rowsAffected != 3 {
		t.Errorf("should only update one record, but got %v", rowsAffected)
	}
}

func TestUpdates(t *testing.T) {
	ctx := context.Background()
	users := []*User{
		GetUser("updates_01", Config{}),
		GetUser("updates_02", Config{}),
	}

	for _, u := range users {
		gorm.G[User](DB).Create(ctx, u)
	}
	lastUpdatedAt := users[0].UpdatedAt

	// update with map
	if rows, err := gorm.G[User](DB).UpdateObj(ctx, users[0], UserCols.Name.Set("updates_01_newname"), UserCols.Age.Set(100)); err != nil || rows != 1 {
		t.Errorf("Failed to update users")
	}

	if users[0].Name != "updates_01_newname" || users[0].Age != 100 {
		t.Errorf("Record should be updated also with map")
	}

	if users[0].UpdatedAt.UnixNano() == lastUpdatedAt.UnixNano() {
		t.Errorf("User's updated at should be changed, but got %v, was %v", users[0].UpdatedAt.UnixNano(), lastUpdatedAt)
	}

	// user2 should not be updated
	user1, _ := gorm.G[User](DB).Where(gorm.PK[User](users[0].ID)).First(ctx)
	user2, _ := gorm.G[User](DB).Where(gorm.PK[User](users[1].ID)).First(ctx)
	CheckUser(t, user1, *users[0])
	CheckUser(t, user2, *users[1])

	// update with struct
	time.Sleep(1 * time.Second)
	gorm.G[User](DB).Table("users").Where(UserCols.Name.In(users[1].Name)).Updates(ctx, User{Name: "updates_02_newname"})

	user3, err := gorm.G[User](DB).Where(UserCols.Name.Eq("updates_02_newname")).First(ctx)
	if err != nil {
		t.Errorf("User2's name should be updated")
	}

	if user2.UpdatedAt.Format(time.RFC1123Z) == user3.UpdatedAt.Format(time.RFC1123Z) {
		t.Errorf("User's updated at should be changed, old %v, new %v", user2.UpdatedAt.Format(time.RFC1123Z), user3.UpdatedAt.Format(time.RFC1123Z))
	}

	// update with gorm exprs
	if _, err := gorm.G[User](DB).UpdateObj(ctx, &user3, UserCols.Age.SetExpr("age + ?", 100)); err != nil {
		t.Errorf("Not error should happen when updating with gorm expr, but got %v", err)
	}
	user4, _ := gorm.G[User](DB).Where(gorm.PK[User](user3.ID)).First(ctx)

	user3.Age += 100
	AssertObjEqual(t, user4, user3, "UpdatedAt", "Age")
}

func TestUpdateColumn(t *testing.T) {
	ctx := context.Background()
	users := []*User{
		GetUser("update_column_01", Config{}),
		GetUser("update_column_02", Config{}),
	}

	for _, u := range users {
		gorm.G[User](DB).Create(ctx, u)
	}
	lastUpdatedAt := users[1].UpdatedAt

	// update with map
	gorm.G[User](DB).SkipHooks().UpdateObj(ctx, users[1], UserCols.Name.Set("update_column_02_newname"), UserCols.Age.Set(100))
	if users[1].Name != "update_column_02_newname" || users[1].Age != 100 {
		t.Errorf("user 2 should be updated with update column")
	}
	AssertEqual(t, lastUpdatedAt.UnixNano(), users[1].UpdatedAt.UnixNano())

	// user2 should not be updated
	user1, _ := gorm.G[User](DB).Where(gorm.PK[User](users[0].ID)).First(ctx)
	user2, _ := gorm.G[User](DB).Where(gorm.PK[User](users[1].ID)).First(ctx)
	CheckUser(t, user1, *users[0])
	CheckUser(t, user2, *users[1])

	gorm.G[User](DB).SkipHooks().UpdateObj(ctx, users[1], UserCols.Name.Set("update_column_02_newnew"))
	gorm.G[User](DB).SkipHooks().UpdateObj(ctx, users[1], UserCols.Age.Set(19))
	AssertEqual(t, lastUpdatedAt.UnixNano(), users[1].UpdatedAt.UnixNano())

	if users[1].Name != "update_column_02_newnew" {
		t.Errorf("user 2's name should be updated, but got %v", users[1].Name)
	}

	if users[1].Age != 19 {
		t.Errorf("user 2's name should be updated, but got %v", users[1].Age)
	}

	gorm.G[User](DB).SkipHooks().UpdateObj(ctx, users[1], UserCols.Age.SetExpr("age + 100 - 50"))
	user3, _ := gorm.G[User](DB).Where(gorm.PK[User](users[1].ID)).First(ctx)

	users[1].Age += 50
	CheckUser(t, user3, *users[1])

	// update with struct
	gorm.G[User](DB).SkipHooks().UpdateObj(ctx, users[1], UserCols.Name.Set("update_column_02_newnew2"), UserCols.Age.Set(200))
	if users[1].Name != "update_column_02_newnew2" || users[1].Age != 200 {
		t.Errorf("user 2 should be updated with update column")
	}
	AssertEqual(t, lastUpdatedAt.UnixNano(), users[1].UpdatedAt.UnixNano())

	// user2 should not be updated
	user5, _ := gorm.G[User](DB).Where(gorm.PK[User](users[0].ID)).First(ctx)
	user6, _ := gorm.G[User](DB).Where(gorm.PK[User](users[1].ID)).First(ctx)
	CheckUser(t, user5, *users[0])
	CheckUser(t, user6, *users[1])
}

func TestBlockGlobalUpdate(t *testing.T) {
	ctx := context.Background()
	if _, err := gorm.G[User](DB).Update(ctx, UserCols.Name.Set("jinzhu")); err == nil || !errors.Is(err, gorm.ErrMissingWhereClause) {
		t.Errorf("should returns missing WHERE clause while updating error, got err %v", err)
	}

	if _, err := gorm.G[User](DB.Session(&gorm.Session{AllowGlobalUpdate: true})).Update(ctx, UserCols.Name.Set("jinzhu")); err != nil {
		t.Errorf("should returns no error while enable global update, but got err %v", err)
	}
}

// updateTestLoadUser loads the user with the associations the update tests compare.
func updateTestLoadUser(ctx context.Context, id uint) User {
	user, _ := gorm.G[User](DB).Preload(
		UserCols.AccountRel.Preload(), UserCols.PetsRel.Preload(), UserCols.ToysRel.Preload(), UserCols.CompanyRel.Preload(),
		UserCols.ManagerRel.Preload(), UserCols.TeamRel.Preload(), UserCols.LanguagesRel.Preload(), UserCols.FriendsRel.Preload(),
	).Where(gorm.PK[User](id)).First(ctx)
	return user
}

func TestSelectWithUpdate(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("select_update", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	gorm.G[User](DB).Create(ctx, &user)

	result, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)

	user2 := *GetUser("select_update_new", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	result.Name = user2.Name
	result.Age = 50
	result.Account = user2.Account
	result.Pets = user2.Pets
	result.Toys = user2.Toys
	result.Company = user2.Company
	result.Manager = user2.Manager
	result.Team = user2.Team
	result.Languages = user2.Languages
	result.Friends = user2.Friends

	gorm.G[User](DB).SelectRaw("Name", "Account", "Toys", "Manager", "ManagerID", "Languages").Save(ctx, &result)

	result2 := updateTestLoadUser(ctx, user.ID)

	result.Languages = append(user.Languages, result.Languages...)
	result.Toys = append(user.Toys, result.Toys...)

	sort.Slice(result.Languages, func(i, j int) bool {
		return strings.Compare(result.Languages[i].Code, result.Languages[j].Code) > 0
	})

	sort.Slice(result.Toys, func(i, j int) bool {
		return result.Toys[i].ID < result.Toys[j].ID
	})

	sort.Slice(result2.Languages, func(i, j int) bool {
		return strings.Compare(result2.Languages[i].Code, result2.Languages[j].Code) > 0
	})

	sort.Slice(result2.Toys, func(i, j int) bool {
		return result2.Toys[i].ID < result2.Toys[j].ID
	})

	AssertObjEqual(t, result2, result, "Name", "Account", "Toys", "Manager", "ManagerID", "Languages")

	// Updates(User{Name: ...}) with Select("Name", "Age") also writes the zero Age.
	gorm.G[User](DB).Select(UserCols.Name.Column, UserCols.Age.Column).UpdateObj(ctx, &result, UserCols.Name.Set("update_with_select"), UserCols.Age.Set(0))
	if result.Age != 0 || result.Name != "update_with_select" {
		t.Fatalf("Failed to update struct with select, got %+v", result)
	}
	AssertObjEqual(t, result, user, "UpdatedAt")

	result3, _ := gorm.G[User](DB).Where(gorm.PK[User](result.ID)).First(ctx)
	AssertObjEqual(t, result, result3, "Name", "Age", "UpdatedAt")

	gorm.G[User](DB).Select(UserCols.Name.Column, UserCols.Age.Column, UserCols.UpdatedAt.Column).UpdateObj(ctx, &result, UserCols.Name.Set("update_with_select"), UserCols.Age.Set(0))

	if utils.AssertEqual(result.UpdatedAt, user.UpdatedAt) {
		t.Fatalf("Update struct should update UpdatedAt, was %+v, got %+v", result.UpdatedAt, user.UpdatedAt)
	}

	AssertObjEqual(t, result, User{Name: "update_with_select"}, "Name", "Age")
}

func TestSelectWithUpdateWithMap(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("select_update_map", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	gorm.G[User](DB).Create(ctx, &user)

	result, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)

	// Typed assignments cannot carry association values, so the old map's values are set on the
	// object and its non-zero fields are updated; omitted Name is left untouched like the map did.
	user2 := *GetUser("select_update_map_new", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	result.Age = 50
	result.Account = user2.Account
	result.Pets = user2.Pets
	result.Toys = user2.Toys
	result.Company = user2.Company
	result.Manager = user2.Manager
	result.Team = user2.Team
	result.Languages = user2.Languages
	result.Friends = user2.Friends

	gorm.G[User](DB).Omit(UserCols.Name.Column, UserCols.UpdatedAt.Column).UpdateObj(ctx, &result)

	result2 := updateTestLoadUser(ctx, user.ID)

	result.Languages = append(user.Languages, result.Languages...)
	result.Toys = append(user.Toys, result.Toys...)

	sort.Slice(result.Languages, func(i, j int) bool {
		return strings.Compare(result.Languages[i].Code, result.Languages[j].Code) > 0
	})

	sort.Slice(result.Toys, func(i, j int) bool {
		return result.Toys[i].ID < result.Toys[j].ID
	})

	sort.Slice(result2.Languages, func(i, j int) bool {
		return strings.Compare(result2.Languages[i].Code, result2.Languages[j].Code) > 0
	})

	sort.Slice(result2.Toys, func(i, j int) bool {
		return result2.Toys[i].ID < result2.Toys[j].ID
	})

	AssertObjEqual(t, result2, result, "Name", "Account", "Toys", "Manager", "ManagerID", "Languages")
}

func TestOmitWithUpdate(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("omit_update", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	gorm.G[User](DB).Create(ctx, &user)

	result, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)

	user2 := *GetUser("omit_update_new", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	result.Name = user2.Name
	result.Age = 50
	result.Account = user2.Account
	result.Pets = user2.Pets
	result.Toys = user2.Toys
	result.Company = user2.Company
	result.Manager = user2.Manager
	result.Team = user2.Team
	result.Languages = user2.Languages
	result.Friends = user2.Friends

	gorm.G[User](DB).OmitRaw("Name", "Account", "Toys", "Manager", "ManagerID", "Languages").Save(ctx, &result)

	result2 := updateTestLoadUser(ctx, user.ID)

	result.Pets = append(user.Pets, result.Pets...)
	result.Team = append(user.Team, result.Team...)
	result.Friends = append(user.Friends, result.Friends...)

	sort.Slice(result.Pets, func(i, j int) bool {
		return result.Pets[i].ID < result.Pets[j].ID
	})
	sort.Slice(result.Team, func(i, j int) bool {
		return result.Team[i].ID < result.Team[j].ID
	})
	sort.Slice(result.Friends, func(i, j int) bool {
		return result.Friends[i].ID < result.Friends[j].ID
	})
	sort.Slice(result2.Pets, func(i, j int) bool {
		return result2.Pets[i].ID < result2.Pets[j].ID
	})
	sort.Slice(result2.Team, func(i, j int) bool {
		return result2.Team[i].ID < result2.Team[j].ID
	})
	sort.Slice(result2.Friends, func(i, j int) bool {
		return result2.Friends[i].ID < result2.Friends[j].ID
	})

	AssertObjEqual(t, result2, result, "Age", "Pets", "Company", "CompanyID", "Team", "Friends")
}

func TestOmitWithUpdateWithMap(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("omit_update_map", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	gorm.G[User](DB).Create(ctx, &user)

	result, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)

	// Typed assignments cannot carry association values, so the old map's values are set on the
	// object and its non-zero fields are updated.
	user2 := *GetUser("omit_update_map_new", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	result.Name = user2.Name
	result.Age = 50
	result.Account = user2.Account
	result.Pets = user2.Pets
	result.Toys = user2.Toys
	result.Company = user2.Company
	result.Manager = user2.Manager
	result.Team = user2.Team
	result.Languages = user2.Languages
	result.Friends = user2.Friends

	gorm.G[User](DB).OmitRaw("Name", "Account", "Toys", "Manager", "ManagerID", "Languages").UpdateObj(ctx, &result)

	result2 := updateTestLoadUser(ctx, user.ID)

	result.Pets = append(user.Pets, result.Pets...)
	result.Team = append(user.Team, result.Team...)
	result.Friends = append(user.Friends, result.Friends...)

	sort.Slice(result.Pets, func(i, j int) bool {
		return result.Pets[i].ID < result.Pets[j].ID
	})
	sort.Slice(result.Team, func(i, j int) bool {
		return result.Team[i].ID < result.Team[j].ID
	})
	sort.Slice(result.Friends, func(i, j int) bool {
		return result.Friends[i].ID < result.Friends[j].ID
	})
	sort.Slice(result2.Pets, func(i, j int) bool {
		return result2.Pets[i].ID < result2.Pets[j].ID
	})
	sort.Slice(result2.Team, func(i, j int) bool {
		return result2.Team[i].ID < result2.Team[j].ID
	})
	sort.Slice(result2.Friends, func(i, j int) bool {
		return result2.Friends[i].ID < result2.Friends[j].ID
	})

	AssertObjEqual(t, result2, result, "Age", "Pets", "Company", "CompanyID", "Team", "Friends")
}

func TestSelectWithUpdateColumn(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("select_with_update_column", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	gorm.G[User](DB).Create(ctx, &user)

	result, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)

	time.Sleep(time.Second)
	lastUpdatedAt := result.UpdatedAt
	gorm.G[User](DB).Select(UserCols.Name.Column).UpdateObj(ctx, &result, UserCols.Name.Set("new_name"), UserCols.Age.Set(50))

	result2, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)

	if lastUpdatedAt.Format(time.RFC3339Nano) == result2.UpdatedAt.Format(time.RFC3339Nano) {
		t.Errorf("UpdatedAt should be changed")
	}

	if result2.Name == user.Name || result2.Age != user.Age {
		t.Errorf("Should only update users with name column")
	}
}

func TestOmitWithUpdateColumn(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("omit_with_update_column", Config{Account: true, Pets: 3, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 4})
	gorm.G[User](DB).Create(ctx, &user)

	result, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)
	gorm.G[User](DB).Omit(UserCols.Name.Column).SkipHooks().UpdateObj(ctx, &result, UserCols.Name.Set("new_name"), UserCols.Age.Set(50))

	result2, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)

	if result2.Name != user.Name || result2.Age == user.Age {
		t.Errorf("Should only update users with name column")
	}
}

func TestUpdateColumnsSkipsAssociations(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("update_column_skips_association", Config{})
	gorm.G[User](DB).Create(ctx, &user)

	// Update a single field of the user and verify that the changed address is not stored.
	newAge := uint(100)
	user.Account.Number = "new_account_number"
	rows, _ := gorm.G[User](DB).SkipHooks().UpdateObj(ctx, &user, UserCols.Age.Set(newAge))

	if rows != 1 {
		t.Errorf("Expected RowsAffected=1 but instead RowsAffected=%v", rows)
	}

	// Verify that Age now=`newAge`.
	result, _ := gorm.G[User](DB).Preload(UserCols.AccountRel.Preload()).Where(gorm.PK[User](user.ID)).First(ctx)

	if result.Age != newAge {
		t.Errorf("Expected freshly queried user to have Age=%v but instead found Age=%v", newAge, result.Age)
	}

	if result.Account.Number != user.Account.Number {
		t.Errorf("account number should not been changed, expects: %v, got %v", user.Account.Number, result.Account.Number)
	}
}

func TestUpdatesWithBlankValues(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("updates_with_blank_value", Config{})
	gorm.G[User](DB).Save(ctx, &user)

	var user2 User
	user2.ID = user.ID
	gorm.G[User](DB).UpdateObj(ctx, &user2, UserCols.Age.Set(100))

	result, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)

	if result.Name != user.Name || result.Age != 100 {
		t.Errorf("user's name should not be updated")
	}
}

func TestUpdatesTableWithIgnoredValues(t *testing.T) {
	ctx := context.Background()
	type ElementWithIgnoredField struct {
		Id           int64
		Value        string
		IgnoredField int64 `gorm:"-"`
	}
	DB.Migrator().DropTable(&ElementWithIgnoredField{})
	DB.AutoMigrate(&ElementWithIgnoredField{})

	elem := ElementWithIgnoredField{Value: "foo", IgnoredField: 10}
	gorm.G[ElementWithIgnoredField](DB).Save(ctx, &elem)

	gorm.G[ElementWithIgnoredField](DB).
		Where(gorm.PK[ElementWithIgnoredField](elem.Id)).
		Updates(ctx, ElementWithIgnoredField{Value: "bar", IgnoredField: 100})

	result, err := gorm.G[ElementWithIgnoredField](DB).Where(gorm.PK[ElementWithIgnoredField](elem.Id)).First(ctx)
	if err != nil {
		t.Errorf("error getting an element from database: %s", err.Error())
	}

	if result.IgnoredField != 0 {
		t.Errorf("element's ignored field should not be updated")
	}
}

func TestUpdateFromSubQuery(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("update_from_sub_query", Config{Company: true})
	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Errorf("failed to create user, got error: %v", err)
	}

	companyName := gorm.G[Company](DB).Select(CompanyCols.Name.Column).WhereRaw("companies.id = users.company_id")
	if _, err := gorm.G[User](DB).UpdateObj(ctx, &user, UserCols.Name.SetExpr("(?)", companyName)); err != nil {
		t.Errorf("failed to update with sub query, got error %v", err)
	}

	result, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)

	if result.Name != user.Company.Name {
		t.Errorf("name should be %v, but got %v", user.Company.Name, result.Name)
	}

	gorm.G[Company](DB).UpdateObj(ctx, &user.Company, CompanyCols.Name.Set("new company name"))
	companyTableName := gorm.G[Company](DB).Table("companies").Select(CompanyCols.Name.Column).WhereRaw("companies.id = users.company_id")
	if _, err := gorm.G[User](DB).Table("users").WhereRaw("1 = 1").Update(ctx, UserCols.Name.SetExpr("(?)", companyTableName)); err != nil {
		t.Errorf("failed to update with sub query, got error %v", err)
	}

	result, _ = gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)
	if result.Name != "new company name" {
		t.Errorf("name should be %v, but got %v", user.Company.Name, result.Name)
	}
}

func TestIdempotentSave(t *testing.T) {
	ctx := context.Background()
	create := Company{
		Name: "company_idempotent",
	}
	gorm.G[Company](DB).Create(ctx, &create)

	companies, err := gorm.G[Company](DB).Where(CompanyCols.ID.Eq(create.ID)).Find(ctx)
	if err != nil || len(companies) != 1 {
		t.Fatalf("failed to find created company, got err: %v, found %v", err, len(companies))
	}
	company := companies[0]

	if err := gorm.G[Company](DB).Save(ctx, &company); err != nil || company.ID != create.ID {
		t.Errorf("failed to save company, got err: %v", err)
	}
	if err := gorm.G[Company](DB).Save(ctx, &company); err != nil || company.ID != create.ID {
		t.Errorf("failed to save company, got err: %v", err)
	}
}

func TestSave(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("save", Config{})
	gorm.G[User](DB).Create(ctx, &user)

	if _, err := gorm.G[User](DB).Where(UserCols.Name.Eq("save")).First(ctx); err != nil {
		t.Fatalf("failed to find created user")
	}

	user.Name = "save2"
	gorm.G[User](DB).Save(ctx, &user)

	result, err := gorm.G[User](DB).Where(UserCols.Name.Eq("save2")).First(ctx)
	if err != nil || result.ID != user.ID {
		t.Fatalf("failed to find updated user")
	}

	user2 := *GetUser("save2", Config{})
	gorm.G[User](DB).Create(ctx, &user2)

	time.Sleep(time.Second)
	user1UpdatedAt := result.UpdatedAt
	user2UpdatedAt := user2.UpdatedAt
	for _, u := range []*User{&result, &user2} {
		gorm.G[User](DB).Save(ctx, u)
	}

	if user1UpdatedAt.Format(time.RFC1123Z) == result.UpdatedAt.Format(time.RFC1123Z) {
		t.Fatalf("user's updated at should be changed, expects: %+v, got: %+v", user1UpdatedAt, result.UpdatedAt)
	}

	if user2UpdatedAt.Format(time.RFC1123Z) == user2.UpdatedAt.Format(time.RFC1123Z) {
		t.Fatalf("user's updated at should be changed, expects: %+v, got: %+v", user2UpdatedAt, user2.UpdatedAt)
	}

	result, _ = gorm.G[User](DB).Where(gorm.PK[User](result.ID)).First(ctx)
	if user1UpdatedAt.Format(time.RFC1123Z) == result.UpdatedAt.Format(time.RFC1123Z) {
		t.Fatalf("user's updated at should be changed after reload, expects: %+v, got: %+v", user1UpdatedAt, result.UpdatedAt)
	}

	user2, _ = gorm.G[User](DB).Where(gorm.PK[User](user2.ID)).First(ctx)
	if user2UpdatedAt.Format(time.RFC1123Z) == user2.UpdatedAt.Format(time.RFC1123Z) {
		t.Fatalf("user2's updated at should be changed after reload, expects: %+v, got: %+v", user2UpdatedAt, user2.UpdatedAt)
	}

	sql := dryRunLastSQL(func(tx *gorm.DB) { gorm.G[User](tx).Save(ctx, &user) })
	if !regexp.MustCompile(`.users.\..deleted_at. IS NULL`).MatchString(sql) {
		t.Fatalf("invalid updating SQL, got %v", sql)
	}

	user3 := *GetUser("save3", Config{})
	gorm.G[User](DB).Create(ctx, &user3)

	if _, err := gorm.G[User](DB).Where(UserCols.Name.Eq("save3")).First(ctx); err != nil {
		t.Fatalf("failed to find created user")
	}

	user3.Name = "save3_"
	if err := gorm.G[User](DB).Save(ctx, &user3); err != nil {
		t.Fatalf("failed to save user, got %v", err)
	}

	result2, err := gorm.G[User](DB).Where(UserCols.Name.Eq("save3_")).First(ctx)
	if err != nil || result2.ID != user3.ID {
		t.Fatalf("failed to find updated user, got %v", err)
	}
}

func TestSaveUnscoped(t *testing.T) {
	t.Skip("TODO(api): Save is only on Entry and Unscoped returns a Query, so there is no typed unscoped Save (old: DB.Unscoped().Save(&user), whose UPDATE has no deleted_at condition)")
	ctx := context.Background()
	user := *GetUser("save_unscoped", Config{})
	gorm.G[User](DB).Create(ctx, &user)

	sql := dryRunLastSQL(func(tx *gorm.DB) { gorm.G[User](tx).Save(ctx, &user) }) // should be an unscoped Save
	if !regexp.MustCompile(`WHERE .id. = [^ ]+$`).MatchString(sql) {
		t.Fatalf("invalid updating SQL, got %v", sql)
	}
}

func TestSaveWithPrimaryValue(t *testing.T) {
	ctx := context.Background()
	lang := Language{Code: "save", Name: "save"}
	res := gorm.WithResult()
	if gorm.G[Language](DB, res).Save(ctx, &lang); res.RowsAffected != 1 {
		t.Errorf("should create language, rows affected: %v", res.RowsAffected)
	}

	result, _ := gorm.G[Language](DB).Where(LanguageCols.Code.Eq("save")).First(ctx)
	AssertEqual(t, result, lang)

	lang.Name = "save name2"
	res = gorm.WithResult()
	if gorm.G[Language](DB, res).Save(ctx, &lang); res.RowsAffected != 1 {
		t.Errorf("should update language")
	}

	result2, _ := gorm.G[Language](DB).Where(LanguageCols.Code.Eq("save")).First(ctx)
	AssertEqual(t, result2, lang)

	DB.Table("langs").Migrator().DropTable(&Language{})
	DB.Table("langs").AutoMigrate(&Language{})

	langs := gorm.G[Language](DB).Table("langs")
	if err := langs.Save(ctx, &lang); err != nil {
		t.Errorf("no error should happen when creating data, but got %v", err)
	}

	result3, err := langs.Where(LanguageCols.Code.Eq(lang.Code)).First(ctx)
	if err != nil || result3.Name != lang.Name {
		t.Errorf("failed to find created record, got error: %v, result: %+v", err, result3)
	}

	lang.Name += "name2"
	if err := langs.Save(ctx, &lang); err != nil {
		t.Errorf("no error should happen when creating data, but got %v", err)
	}

	result4, err := langs.Where(LanguageCols.Code.Eq(lang.Code)).First(ctx)
	if err != nil || result4.Name != lang.Name {
		t.Errorf("failed to find created record, got error: %v, result: %+v", err, result4)
	}
}

// only sqlite, postgres, gaussdb, sqlserver support returning
func TestUpdateReturning(t *testing.T) {
	t.Skip("TODO(api): Query.Update / Set(...).Update discard the rows of clause.Returning{}; there is no typed way to update matching rows and get them back as []M (old: Model(&results).Where(...).Clauses(clause.Returning{}).Update(\"age\", 88))")
	if DB.Dialector.Name() != "sqlite" && DB.Dialector.Name() != "postgres" && DB.Dialector.Name() != "gaussdb" && DB.Dialector.Name() != "sqlserver" {
		return
	}
	ctx := context.Background()

	users := []User{
		*GetUser("update-returning-1", Config{}),
		*GetUser("update-returning-2", Config{}),
		*GetUser("update-returning-3", Config{}),
	}
	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	var results []User // should receive the updated rows
	gorm.G[User](DB).Where(UserCols.Name.In(users[0].Name, users[1].Name)).Clauses(clause.Returning{}).Update(ctx, UserCols.Age.Set(88))
	if len(results) != 2 || results[0].Age != 88 || results[1].Age != 88 {
		t.Fatalf("failed to return updated data, got %v", results)
	}

	if _, err := gorm.G[User](DB).UpdateObj(ctx, &results[0], UserCols.Age.SetExpr("age + ?", 100)); err != nil {
		t.Errorf("Not error should happen when updating with gorm expr, but got %v", err)
	}

	if _, err := gorm.G[User](DB, clause.Returning{Columns: []clause.Column{{Name: "age"}}}).UpdateObj(ctx, &results[1], UserCols.Age.SetExpr("age + ?", 100)); err != nil {
		t.Errorf("Not error should happen when updating with gorm expr, but got %v", err)
	}

	if results[1].Age-results[0].Age != 100 {
		t.Errorf("failed to return updated age column")
	}
}

type TokenOwner struct {
	ID    int
	Name  string
	Token Token `gorm:"foreignKey:UserID"`
}

var tokenOwnerTokenRel = gorm.Rel(func(o *TokenOwner) *Token { return &o.Token })

func (t *TokenOwner) BeforeSave(tx *gorm.DB) error {
	t.Name += "_name"
	return nil
}

type Token struct {
	UserID  int    `gorm:"primary_key"`
	Content string `gorm:"type:varchar(100)"`
}

func (t *Token) BeforeSave(tx *gorm.DB) error {
	t.Content += "_encrypted"
	return nil
}

func TestSaveWithHooks(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Token{}, &TokenOwner{})
	DB.AutoMigrate(&Token{}, &TokenOwner{})

	saveTokenOwner := func(owner *TokenOwner) (*TokenOwner, error) {
		var newOwner TokenOwner
		if err := DB.Transaction(func(tx *gorm.DB) error {
			if err := gorm.G[TokenOwner](tx.Session(&gorm.Session{FullSaveAssociations: true})).Save(ctx, owner); err != nil {
				return err
			}
			found, err := gorm.G[TokenOwner](tx).Preload(tokenOwnerTokenRel.Preload()).Where(gorm.PK[TokenOwner](owner.ID)).First(ctx)
			if err != nil {
				return err
			}
			newOwner = found
			return nil
		}); err != nil {
			return nil, err
		}
		return &newOwner, nil
	}

	owner := TokenOwner{
		Name:  "user",
		Token: Token{Content: "token"},
	}
	o1, err := saveTokenOwner(&owner)
	if err != nil {
		t.Errorf("failed to save token owner, got error: %v", err)
	}
	if o1.Name != "user_name" {
		t.Errorf(`owner name should be "user_name", but got: "%s"`, o1.Name)
	}
	if o1.Token.Content != "token_encrypted" {
		t.Errorf(`token content should be "token_encrypted", but got: "%s"`, o1.Token.Content)
	}

	owner = TokenOwner{
		ID:    owner.ID,
		Name:  "user",
		Token: Token{Content: "token2"},
	}
	o2, err := saveTokenOwner(&owner)
	if err != nil {
		t.Errorf("failed to save token owner, got error: %v", err)
	}
	if o2.Name != "user_name" {
		t.Errorf(`owner name should be "user_name", but got: "%s"`, o2.Name)
	}
	if o2.Token.Content != "token2_encrypted" {
		t.Errorf(`token content should be "token2_encrypted", but got: "%s"`, o2.Token.Content)
	}
}

// only postgres, gaussdb, sqlserver, sqlite support update from
func TestUpdateFrom(t *testing.T) {
	if DB.Dialector.Name() != "postgres" && DB.Dialector.Name() != "gaussdb" && DB.Dialector.Name() != "sqlite" && DB.Dialector.Name() != "sqlserver" {
		return
	}
	ctx := context.Background()

	users := []*User{
		GetUser("update-from-1", Config{Account: true}),
		GetUser("update-from-2", Config{Account: true}),
		GetUser("update-from-3", Config{}),
	}

	for _, u := range users {
		if err := gorm.G[User](DB).Create(ctx, u); err != nil {
			t.Fatalf("errors happened when create: %v", err)
		}
	}
	if users[0].ID == 0 {
		t.Fatalf("user's primary value should not zero, %v", users[0].ID)
	} else if users[0].UpdatedAt.IsZero() {
		t.Fatalf("user's updated at should not zero, %v", users[0].UpdatedAt)
	}

	fromAccounts := clause.From{Tables: []clause.Table{{Name: "accounts"}}}
	if rowsAffected, _ := gorm.G[User](DB, fromAccounts).WhereRaw("accounts.user_id = users.id AND accounts.number = ? AND accounts.deleted_at IS NULL", users[0].Account.Number).Update(ctx, UserCols.Name.Set("franco")); rowsAffected != 1 {
		t.Errorf("should only update one record, but got %v", rowsAffected)
	}

	if result, err := gorm.G[User](DB).Where(UserCols.ID.Eq(users[0].ID)).First(ctx); err != nil {
		t.Errorf("errors happened when query before user: %v", err)
	} else if result.UpdatedAt.UnixNano() == users[0].UpdatedAt.UnixNano() {
		t.Errorf("user's updated at should be changed, but got %v, was %v", result.UpdatedAt, users[0].UpdatedAt)
	} else if result.Name != "franco" {
		t.Errorf("user's name should be updated")
	}

	if rowsAffected, _ := gorm.G[User](DB, fromAccounts).WhereRaw("accounts.user_id = users.id AND accounts.number IN ? AND accounts.deleted_at IS NULL", []string{users[0].Account.Number, users[1].Account.Number}).Update(ctx, UserCols.Name.SetExpr("accounts.number")); rowsAffected != 2 {
		t.Errorf("should update two records, but got %v", rowsAffected)
	}

	results, err := gorm.G[User](DB).Preload(UserCols.AccountRel.Preload()).Where(gorm.PK[User](users[0].ID, users[1].ID)).Find(ctx)
	if err != nil {
		t.Errorf("Not error should happen when finding users, but got %v", err)
	}

	for _, user := range results {
		if user.Name != user.Account.Number {
			t.Errorf("user's name should be equal to the account's number %v, but got %v", user.Account.Number, user.Name)
		}
	}
}
