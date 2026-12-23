package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestBelongsToAssociation(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("belongs-to", Config{Company: true, Manager: true})

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	CheckUser(t, user, user)

	// Find
	user2, err := gorm.G[User](DB).WhereRaw("id = ?", user.ID).First(ctx)
	if err != nil {
		t.Fatalf("failed to query user, got error %v", err)
	}
	pointerOfUser := &user2
	if companies, err := UserCols.CompanyRel.Of(DB, pointerOfUser).Find(ctx); err != nil {
		t.Errorf("failed to query users, got error %#v", err)
	} else if len(companies) != 1 {
		t.Errorf("expects 1 company, got %v", len(companies))
	} else {
		user2.Company = companies[0]
	}
	if managers, err := UserCols.ManagerRel.Of(DB, &user2).Find(ctx); err != nil || len(managers) != 1 {
		t.Errorf("expects 1 manager, got %v, err %v", len(managers), err)
	} else {
		user2.Manager = &managers[0]
	}
	CheckUser(t, user2, user)

	// Count
	AssertAssociationCount(t, user, UserCols.CompanyRel, 1, "")
	AssertAssociationCount(t, user, UserCols.ManagerRel, 1, "")

	// Append
	company := Company{Name: "company-belongs-to-append"}
	manager := GetUser("manager-belongs-to-append", Config{})

	if err := UserCols.CompanyRel.Of(DB, &user2).Append(ctx, &company); err != nil {
		t.Fatalf("Error happened when append Company, got %v", err)
	}

	if company.ID == 0 {
		t.Fatalf("Company's ID should be created")
	}

	if err := UserCols.ManagerRel.Of(DB, &user2).Append(ctx, manager); err != nil {
		t.Fatalf("Error happened when append Manager, got %v", err)
	}

	if manager.ID == 0 {
		t.Fatalf("Manager's ID should be created")
	}

	user.Company = company
	user.Manager = manager
	user.CompanyID = &company.ID
	user.ManagerID = &manager.ID
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user2, UserCols.CompanyRel, 1, "AfterAppend")
	AssertAssociationCount(t, user2, UserCols.ManagerRel, 1, "AfterAppend")

	// Replace
	company2 := Company{Name: "company-belongs-to-replace"}
	manager2 := GetUser("manager-belongs-to-replace", Config{})

	if err := UserCols.CompanyRel.Of(DB, &user2).Replace(ctx, &company2); err != nil {
		t.Fatalf("Error happened when replace Company, got %v", err)
	}

	if company2.ID == 0 {
		t.Fatalf("Company's ID should be created")
	}

	if err := UserCols.ManagerRel.Of(DB, &user2).Replace(ctx, manager2); err != nil {
		t.Fatalf("Error happened when replace Manager, got %v", err)
	}

	if manager2.ID == 0 {
		t.Fatalf("Manager's ID should be created")
	}

	user.Company = company2
	user.Manager = manager2
	user.CompanyID = &company2.ID
	user.ManagerID = &manager2.ID
	CheckUser(t, user2, user)

	AssertAssociationCount(t, user2, UserCols.CompanyRel, 1, "AfterReplace")
	AssertAssociationCount(t, user2, UserCols.ManagerRel, 1, "AfterReplace")

	// Delete
	if err := UserCols.CompanyRel.Of(DB, &user2).Delete(ctx, &Company{}); err != nil {
		t.Fatalf("Error happened when delete Company, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.CompanyRel, 1, "after delete non-existing data")

	if err := UserCols.CompanyRel.Of(DB, &user2).Delete(ctx, &company2); err != nil {
		t.Fatalf("Error happened when delete Company, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.CompanyRel, 0, "after delete")

	if err := UserCols.ManagerRel.Of(DB, &user2).Delete(ctx, &User{}); err != nil {
		t.Fatalf("Error happened when delete Manager, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.ManagerRel, 1, "after delete non-existing data")

	if err := UserCols.ManagerRel.Of(DB, &user2).Delete(ctx, manager2); err != nil {
		t.Fatalf("Error happened when delete Manager, got %v", err)
	}
	AssertAssociationCount(t, user2, UserCols.ManagerRel, 0, "after delete")

	// Prepare Data for Clear
	if err := UserCols.CompanyRel.Of(DB, &user2).Append(ctx, &company); err != nil {
		t.Fatalf("Error happened when append Company, got %v", err)
	}

	if err := UserCols.ManagerRel.Of(DB, &user2).Append(ctx, manager); err != nil {
		t.Fatalf("Error happened when append Manager, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.CompanyRel, 1, "after prepare data")
	AssertAssociationCount(t, user2, UserCols.ManagerRel, 1, "after prepare data")

	// Clear
	if err := UserCols.CompanyRel.Of(DB, &user2).Clear(ctx); err != nil {
		t.Errorf("Error happened when clear Company, got %v", err)
	}

	if err := UserCols.ManagerRel.Of(DB, &user2).Clear(ctx); err != nil {
		t.Errorf("Error happened when clear Manager, got %v", err)
	}

	AssertAssociationCount(t, user2, UserCols.CompanyRel, 0, "after clear")
	AssertAssociationCount(t, user2, UserCols.ManagerRel, 0, "after clear")

	// unexist company id
	unexistCompanyID := company.ID + 9999999
	user = User{Name: "invalid-user-with-invalid-belongs-to-foreign-key", CompanyID: &unexistCompanyID}
	if err := gorm.G[User](DB).Create(ctx, &user); err == nil {
		tidbSkip(t, "not support the foreign key feature")
		t.Errorf("should have gotten foreign key violation error")
	}
}

func TestBelongsToAssociationForSlice(t *testing.T) {
	users := []User{
		*GetUser("slice-belongs-to-1", Config{Company: true, Manager: true}),
		*GetUser("slice-belongs-to-2", Config{Company: true, Manager: false}),
		*GetUser("slice-belongs-to-3", Config{Company: true, Manager: true}),
	}

	ctx := context.Background()
	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Fatalf("failed to create users, got %v", err)
	}

	AssertAssociationCount(t, users, UserCols.CompanyRel, 3, "")
	AssertAssociationCount(t, users, UserCols.ManagerRel, 2, "")

	// Find
	if companies, _ := UserCols.CompanyRel.OfAll(DB, &users).Find(ctx); len(companies) != 3 {
		t.Errorf("companies count should be %v, but got %v", 3, len(companies))
	}

	if managers, _ := UserCols.ManagerRel.OfAll(DB, &users).Find(ctx); len(managers) != 2 {
		t.Errorf("managers count should be %v, but got %v", 2, len(managers))
	}

	// Append
	UserCols.CompanyRel.OfAll(DB, &users).Append(ctx,
		&Company{Name: "company-slice-append-1"},
		&Company{Name: "company-slice-append-2"},
		&Company{Name: "company-slice-append-3"},
	)

	AssertAssociationCount(t, users, UserCols.CompanyRel, 3, "After Append")

	UserCols.ManagerRel.OfAll(DB, &users).Append(ctx,
		GetUser("manager-slice-belongs-to-1", Config{}),
		GetUser("manager-slice-belongs-to-2", Config{}),
		GetUser("manager-slice-belongs-to-3", Config{}),
	)
	AssertAssociationCount(t, users, UserCols.ManagerRel, 3, "After Append")

	if err := UserCols.ManagerRel.OfAll(DB, &users).Append(ctx,
		GetUser("manager-slice-belongs-to-test-1", Config{}),
	); err == nil {
		t.Errorf("unmatched length when update user's manager")
	}

	// Replace -> same as append

	// Delete
	if err := UserCols.CompanyRel.OfAll(DB, &users).Delete(ctx, &users[0].Company); err != nil {
		t.Errorf("no error should happened when deleting company, but got %v", err)
	}

	if users[0].CompanyID != nil || users[0].Company.ID != 0 {
		t.Errorf("users[0]'s company should be deleted'")
	}

	AssertAssociationCount(t, users, UserCols.CompanyRel, 2, "After Delete")

	// Clear
	UserCols.CompanyRel.OfAll(DB, &users).Clear(ctx)
	AssertAssociationCount(t, users, UserCols.CompanyRel, 0, "After Clear")

	UserCols.ManagerRel.OfAll(DB, &users).Clear(ctx)
	AssertAssociationCount(t, users, UserCols.ManagerRel, 0, "After Clear")

	// shared company
	company := Company{Name: "shared"}
	if err := UserCols.CompanyRel.Of(DB, &users[0]).Append(ctx, &company); err != nil {
		t.Errorf("Error happened when append company to user, got %v", err)
	}

	if err := UserCols.CompanyRel.Of(DB, &users[1]).Append(ctx, &company); err != nil {
		t.Errorf("Error happened when append company to user, got %v", err)
	}

	if users[0].CompanyID == nil || users[1].CompanyID == nil || *users[0].CompanyID != *users[1].CompanyID {
		t.Errorf("user's company id should exists and equal, but its: %v, %v", users[0].CompanyID, users[1].CompanyID)
	}

	UserCols.CompanyRel.Of(DB, &users[0]).Delete(ctx, &company)
	AssertAssociationCount(t, users[0], UserCols.CompanyRel, 0, "After Delete")
	AssertAssociationCount(t, users[1], UserCols.CompanyRel, 1, "After other user Delete")
}

func TestBelongsToDefaultValue(t *testing.T) {
	type Org struct {
		ID string
	}
	type BelongsToUser struct {
		OrgID string
		Org   Org `gorm:"default:NULL"`
	}

	tx := DB.Session(&gorm.Session{})
	tx.Config.DisableForeignKeyConstraintWhenMigrating = true
	AssertEqual(t, DB.Config.DisableForeignKeyConstraintWhenMigrating, false)

	tx.Migrator().DropTable(&BelongsToUser{}, &Org{})
	tx.AutoMigrate(&BelongsToUser{}, &Org{})

	user := &BelongsToUser{
		Org: Org{
			ID: "BelongsToUser_Org_1",
		},
	}
	err := gorm.G[BelongsToUser](DB).Create(context.Background(), user)
	AssertEqual(t, err, nil)
}

func TestBelongsToAssociationUnscoped(t *testing.T) {
	type ItemParent struct {
		gorm.Model
		Logo string `gorm:"not null;type:varchar(50)"`
	}
	type ItemChild struct {
		gorm.Model
		Name         string `gorm:"type:varchar(50)"`
		ItemParentID uint
		ItemParent   ItemParent
	}

	ctx := context.Background()
	itemParentRel := gorm.Rel(func(c *ItemChild) *ItemParent { return &c.ItemParent })

	tx := DB.Session(&gorm.Session{})
	tx.Migrator().DropTable(&ItemParent{}, &ItemChild{})
	tx.AutoMigrate(&ItemParent{}, &ItemChild{})

	item := ItemChild{
		Name: "name",
		ItemParent: ItemParent{
			Logo: "logo",
		},
	}
	if err := gorm.G[ItemChild](tx).Create(ctx, &item); err != nil {
		t.Fatalf("failed to create items, got error: %v", err)
	}

	// test replace
	if err := itemParentRel.Of(tx, &item).Unscoped().Replace(ctx, &ItemParent{
		Logo: "updated logo",
	}); err != nil {
		t.Errorf("failed to replace item parent, got error: %v", err)
	}

	parents, err := gorm.G[ItemParent](tx).Find(ctx)
	if err != nil {
		t.Errorf("failed to find item parent, got error: %v", err)
	}
	if len(parents) != 1 {
		t.Errorf("expected %d parents, got %d", 1, len(parents))
	}

	// test delete
	parentPtrs := make([]*ItemParent, len(parents))
	for i := range parents {
		parentPtrs[i] = &parents[i]
	}
	if err := itemParentRel.Of(tx, &item).Unscoped().Delete(ctx, parentPtrs...); err != nil {
		t.Errorf("failed to delete item parent, got error: %v", err)
	}
	if parents, err = gorm.G[ItemParent](tx).Find(ctx); err != nil {
		t.Errorf("failed to find item parent, got error: %v", err)
	}
	if len(parents) != 0 {
		t.Errorf("expected %d parents, got %d", 0, len(parents))
	}
}
