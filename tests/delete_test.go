package tests_test

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	. "gorm.io/gorm/utils/tests"
)

func TestDelete(t *testing.T) {
	ctx := context.Background()
	users := []User{*GetUser("delete", Config{}), *GetUser("delete", Config{}), *GetUser("delete", Config{})}

	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Errorf("errors happened when create: %v", err)
	}

	for _, user := range users {
		if user.ID == 0 {
			t.Fatalf("user's primary key should has value after create, got : %v", user.ID)
		}
	}

	if rows, err := gorm.G[User](DB).DeleteObj(ctx, &users[1]); err != nil || rows != 1 {
		t.Errorf("errors happened when delete: %v, affected: %v", err, rows)
	}

	if _, err := gorm.G[User](DB).Where(UserCols.ID.Eq(users[1].ID)).First(ctx); err == nil || !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("should returns record not found error, but got %v", err)
	}

	for _, user := range []User{users[0], users[2]} {
		if _, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).First(ctx); err != nil {
			t.Errorf("no error should returns when query %v, but got %v", user.ID, err)
		}
	}

	for _, user := range []User{users[0], users[2]} {
		if _, err := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID)).First(ctx); err != nil {
			t.Errorf("no error should returns when query %v, but got %v", user.ID, err)
		}
	}

	if _, err := gorm.G[User](DB).DeleteObj(ctx, &users[0]); err != nil {
		t.Errorf("errors happened when delete: %v", err)
	}

	if _, err := gorm.G[User](DB).DeleteObj(ctx, &User{}); err != gorm.ErrMissingWhereClause {
		t.Errorf("errors happened when delete: %v", err)
	}

	if _, err := gorm.G[User](DB).Where(UserCols.ID.Eq(users[0].ID)).First(ctx); err == nil || !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("should returns record not found error, but got %v", err)
	}
}

func TestDeleteWithTable(t *testing.T) {
	ctx := context.Background()
	type UserWithDelete struct {
		gorm.Model
		Name string
	}

	DB.Table("deleted_users").Migrator().DropTable(UserWithDelete{})
	DB.Table("deleted_users").AutoMigrate(UserWithDelete{})

	deletedUsers := gorm.G[UserWithDelete](DB).Table("deleted_users")

	user := UserWithDelete{Name: "delete1"}
	deletedUsers.Create(ctx, &user)

	result, err := deletedUsers.First(ctx)
	if err != nil {
		t.Errorf("failed to find deleted user, got error %v", err)
	}

	AssertEqual(t, result, user)

	if _, err := deletedUsers.DeleteObj(ctx, &result); err != nil {
		t.Errorf("failed to delete user, got error %v", err)
	}

	if _, err := deletedUsers.Where(gorm.PK[UserWithDelete](user.ID)).First(ctx); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("should raise record not found error, but got error %v", err)
	}

	if _, err := deletedUsers.Unscoped().Where(gorm.PK[UserWithDelete](user.ID)).First(ctx); err != nil {
		t.Fatalf("failed to find record, got error %v", err)
	}

	if _, err := deletedUsers.Unscoped().DeleteObj(ctx, &result); err != nil {
		t.Errorf("failed to delete user with unscoped, got error %v", err)
	}

	if _, err := deletedUsers.Unscoped().Where(gorm.PK[UserWithDelete](user.ID)).First(ctx); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("should raise record not found error, but got error %v", err)
	}
}

func TestInlineCondDelete(t *testing.T) {
	ctx := context.Background()
	user1 := *GetUser("inline_delete_1", Config{})
	user2 := *GetUser("inline_delete_2", Config{})
	gorm.G[User](DB).Save(ctx, &user1)
	gorm.G[User](DB).Save(ctx, &user2)

	if _, err := gorm.G[User](DB).Where(gorm.PK[User](user1.ID)).Delete(ctx); err != nil {
		t.Errorf("No error should happen when delete a record")
	} else if _, err := gorm.G[User](DB).Where(UserCols.Name.Eq(user1.Name)).First(ctx); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("User can't be found after delete")
	}

	if _, err := gorm.G[User](DB).WhereRaw("name = ?", user2.Name).Delete(ctx); err != nil {
		t.Errorf("No error should happen when delete a record, err=%s", err)
	} else if _, err := gorm.G[User](DB).Where(UserCols.Name.Eq(user2.Name)).First(ctx); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("User can't be found after delete")
	}
}

func TestBlockGlobalDelete(t *testing.T) {
	ctx := context.Background()
	if _, err := gorm.G[User](DB).Delete(ctx); err == nil || !errors.Is(err, gorm.ErrMissingWhereClause) {
		t.Errorf("should returns missing WHERE clause while deleting error")
	}

	if _, err := gorm.G[User](DB.Session(&gorm.Session{AllowGlobalUpdate: true})).Delete(ctx); err != nil {
		t.Errorf("should returns no error while enable global update, but got err %v", err)
	}
}

// userAssocCounts counts every association of owner (a *User or *[]User), including
// soft-deleted associated records when unscoped.
func userAssocCounts(t *testing.T, owner any, unscoped bool) map[string]int64 {
	t.Helper()
	counts := map[string]int64{}
	record := func(name string, n int64, err error) {
		if err != nil {
			t.Errorf("failed to count user's %v, got error %v", name, err)
		}
		counts[name] = n
	}
	record(countUserAssoc(owner, UserCols.AccountRel, unscoped))
	record(countUserAssoc(owner, UserCols.PetsRel, unscoped))
	record(countUserAssoc(owner, UserCols.ToysRel, unscoped))
	record(countUserAssoc(owner, UserCols.CompanyRel, unscoped))
	record(countUserAssoc(owner, UserCols.ManagerRel, unscoped))
	record(countUserAssoc(owner, UserCols.TeamRel, unscoped))
	record(countUserAssoc(owner, UserCols.LanguagesRel, unscoped))
	record(countUserAssoc(owner, UserCols.FriendsRel, unscoped))
	return counts
}

func countUserAssoc[R any](owner any, rel gorm.Relation[User, R], unscoped bool) (string, int64, error) {
	var assoc gorm.Assoc[User, R]
	switch o := owner.(type) {
	case *User:
		assoc = rel.Of(DB, o)
	case *[]User:
		assoc = rel.OfAll(DB, o)
	default:
		panic("unsupported owner")
	}
	if unscoped {
		assoc = assoc.Unscoped()
	}
	n, err := assoc.Count(context.Background())
	return rel.Name(), n, err
}

func TestDeleteWithAssociations(t *testing.T) {
	ctx := context.Background()
	user := GetUser("delete_with_associations", Config{Account: true, Pets: 2, Toys: 4, Company: true, Manager: true, Team: 1, Languages: 1, Friends: 1})

	if err := gorm.G[User](DB).Create(ctx, user); err != nil {
		t.Fatalf("failed to create user, got error %v", err)
	}

	if _, err := gorm.G[User](DB).SelectRaw(clause.Associations, "Pets.Toy").DeleteObj(ctx, user); err != nil {
		t.Fatalf("failed to delete user, got error %v", err)
	}

	counts := userAssocCounts(t, user, true)
	for key, value := range map[string]int64{"Account": 1, "Pets": 2, "Toys": 4, "Company": 1, "Manager": 1, "Team": 1, "Languages": 0, "Friends": 0} {
		if count := counts[key]; count != value {
			t.Errorf("user's %v expects: %v, got %v", key, value, count)
		}
	}

	counts = userAssocCounts(t, user, false)
	for key, value := range map[string]int64{"Account": 0, "Pets": 0, "Toys": 0, "Company": 1, "Manager": 1, "Team": 0, "Languages": 0, "Friends": 0} {
		if count := counts[key]; count != value {
			t.Errorf("user's %v expects: %v, got %v", key, value, count)
		}
	}
}

func TestDeleteAssociationsWithUnscoped(t *testing.T) {
	ctx := context.Background()
	user := GetUser("unscoped_delete_with_associations", Config{Account: true, Pets: 2, Toys: 4, Company: true, Manager: true, Team: 1, Languages: 1, Friends: 1})

	if err := gorm.G[User](DB).Create(ctx, user); err != nil {
		t.Fatalf("failed to create user, got error %v", err)
	}

	if _, err := gorm.G[User](DB).Unscoped().SelectRaw(clause.Associations, "Pets.Toy").DeleteObj(ctx, user); err != nil {
		t.Fatalf("failed to delete user, got error %v", err)
	}

	counts := userAssocCounts(t, user, true)
	for key, value := range map[string]int64{"Account": 0, "Pets": 0, "Toys": 0, "Company": 1, "Manager": 1, "Team": 0, "Languages": 0, "Friends": 0} {
		if count := counts[key]; count != value {
			t.Errorf("user's %v expects: %v, got %v", key, value, count)
		}
	}

	counts = userAssocCounts(t, user, false)
	for key, value := range map[string]int64{"Account": 0, "Pets": 0, "Toys": 0, "Company": 1, "Manager": 1, "Team": 0, "Languages": 0, "Friends": 0} {
		if count := counts[key]; count != value {
			t.Errorf("user's %v expects: %v, got %v", key, value, count)
		}
	}
}

func TestDeleteSliceWithAssociations(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("delete_slice_with_associations1", Config{Account: true, Pets: 4, Toys: 1, Company: true, Manager: true, Team: 1, Languages: 1, Friends: 4}),
		*GetUser("delete_slice_with_associations2", Config{Account: true, Pets: 3, Toys: 2, Company: true, Manager: true, Team: 2, Languages: 2, Friends: 3}),
		*GetUser("delete_slice_with_associations3", Config{Account: true, Pets: 2, Toys: 3, Company: true, Manager: true, Team: 3, Languages: 3, Friends: 2}),
		*GetUser("delete_slice_with_associations4", Config{Account: true, Pets: 1, Toys: 4, Company: true, Manager: true, Team: 4, Languages: 4, Friends: 1}),
	}

	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Fatalf("failed to create user, got error %v", err)
	}

	for i := range users {
		if _, err := gorm.G[User](DB).SelectRaw(clause.Associations).DeleteObj(ctx, &users[i]); err != nil {
			t.Fatalf("failed to delete user, got error %v", err)
		}
	}

	counts := userAssocCounts(t, &users, true)
	for key, value := range map[string]int64{"Account": 4, "Pets": 10, "Toys": 10, "Company": 4, "Manager": 4, "Team": 10, "Languages": 0, "Friends": 0} {
		if count := counts[key]; count != value {
			t.Errorf("user's %v expects: %v, got %v", key, value, count)
		}
	}

	counts = userAssocCounts(t, &users, false)
	for key, value := range map[string]int64{"Account": 0, "Pets": 0, "Toys": 0, "Company": 4, "Manager": 4, "Team": 0, "Languages": 0, "Friends": 0} {
		if count := counts[key]; count != value {
			t.Errorf("user's %v expects: %v, got %v", key, value, count)
		}
	}
}

// only sqlite, postgres, gaussdb, sqlserver support returning
func TestSoftDeleteReturning(t *testing.T) {
	t.Skip("TODO(api): Query.Delete discards the rows of clause.Returning{}; there is no typed way to delete matching rows and get them back as []M (old: Where(...).Clauses(clause.Returning{}).Delete(&results))")
	if DB.Dialector.Name() != "sqlite" && DB.Dialector.Name() != "postgres" && DB.Dialector.Name() != "gaussdb" && DB.Dialector.Name() != "sqlserver" {
		return
	}
	ctx := context.Background()

	users := []User{
		*GetUser("delete-returning-1", Config{}),
		*GetUser("delete-returning-2", Config{}),
		*GetUser("delete-returning-3", Config{}),
	}
	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	var results []User // should receive the deleted rows
	gorm.G[User](DB).Where(UserCols.Name.In(users[0].Name, users[1].Name)).Clauses(clause.Returning{}).Delete(ctx)
	if len(results) != 2 {
		t.Errorf("failed to return delete data, got %v", results)
	}

	count, _ := gorm.G[User](DB).Where(UserCols.Name.In(users[0].Name, users[1].Name, users[2].Name)).Count(ctx)
	if count != 1 {
		t.Errorf("failed to delete data, current count %v", count)
	}
}

func TestDeleteReturning(t *testing.T) {
	t.Skip("TODO(api): Query.Delete discards the rows of clause.Returning{}; there is no typed way to delete matching rows and get them back as []M (old: Where(...).Clauses(clause.Returning{}).Delete(&results))")
	if DB.Dialector.Name() != "sqlite" && DB.Dialector.Name() != "postgres" && DB.Dialector.Name() != "gaussdb" && DB.Dialector.Name() != "sqlserver" {
		return
	}
	ctx := context.Background()

	companies := []Company{
		{Name: "delete-returning-1"},
		{Name: "delete-returning-2"},
		{Name: "delete-returning-3"},
	}
	gorm.G[Company](DB).CreateInBatches(ctx, &companies, len(companies))

	var results []Company // should receive the deleted rows
	gorm.G[Company](DB).Where(CompanyCols.Name.In(companies[0].Name, companies[1].Name)).Clauses(clause.Returning{}).Delete(ctx)
	if len(results) != 2 {
		t.Errorf("failed to return delete data, got %v", results)
	}

	count, _ := gorm.G[Company](DB).Where(CompanyCols.Name.In(companies[0].Name, companies[1].Name, companies[2].Name)).Count(ctx)
	if count != 1 {
		t.Errorf("failed to delete data, current count %v", count)
	}
}
