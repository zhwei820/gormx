package tests_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestJoins(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("joins-1", Config{Company: true, Manager: true, Account: true, NamedPet: false})

	gorm.G[User](DB).Create(ctx, &user)

	user2, err := gorm.G[User](DB).Join(
		UserCols.NamedPetRel.LeftJoin(),
		UserCols.CompanyRel.LeftJoin(),
		UserCols.ManagerRel.LeftJoin(),
		UserCols.AccountRel.LeftJoin(),
	).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	if err != nil {
		t.Fatalf("Failed to load with joins, got error: %v", err)
	}

	CheckUser(t, user2, user)
}

func TestJoinsForSlice(t *testing.T) {
	ctx := context.Background()
	users := []User{
		*GetUser("slice-joins-1", Config{Company: true, Manager: true, Account: true}),
		*GetUser("slice-joins-2", Config{Company: true, Manager: true, Account: true}),
		*GetUser("slice-joins-3", Config{Company: true, Manager: true, Account: true}),
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	var userIDs []uint
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	users2, err := gorm.G[User](DB).Join(
		UserCols.CompanyRel.LeftJoin(),
		UserCols.ManagerRel.LeftJoin(),
		UserCols.AccountRel.LeftJoin(),
	).Where(UserCols.ID.In(userIDs...)).Find(ctx)
	if err != nil {
		t.Fatalf("Failed to load with joins, got error: %v", err)
	} else if len(users2) != len(users) {
		t.Fatalf("Failed to load join users, got: %v, expect: %v", len(users2), len(users))
	}

	sort.Slice(users2, func(i, j int) bool {
		return users2[i].ID > users2[j].ID
	})

	sort.Slice(users, func(i, j int) bool {
		return users[i].ID > users[j].ID
	})

	for idx, user := range users {
		CheckUser(t, user, users2[idx])
	}
}

// foundOne reports whether a First/Take call found a row, failing on errors other than not found.
func foundOne(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return 1
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("unexpected error: %v", err)
	}
	return 0
}

func TestJoinConds(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("joins-conds", Config{Account: true, Pets: 3})
	gorm.G[User](DB).Save(ctx, &user)

	users1, _ := gorm.G[User](DB).JoinRaw("inner join pets on pets.user_id = users.id").Where(UserCols.Name.Eq(user.Name)).Find(ctx)
	if len(users1) != 3 {
		t.Errorf("should find two users using left join, but got %v", len(users1))
	}

	_, err := gorm.G[User](DB).JoinRaw("inner join pets on pets.user_id = users.id AND pets.name = ?", user.Pets[0].Name).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	if n := foundOne(t, err); n != 1 {
		t.Errorf("should find one users using left join with conditions, but got %v", n)
	}

	_, err = gorm.G[User](DB).JoinRaw("inner join pets on pets.user_id = users.id AND pets.name = ?", user.Pets[0].Name).JoinRaw("join accounts on accounts.user_id = users.id AND accounts.number = ?", user.Account.Number).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	if n := foundOne(t, err); n != 1 {
		t.Errorf("should find one users using multiple left join conditions, but got %v", n)
	}

	_, err = gorm.G[User](DB).JoinRaw("inner join pets on pets.user_id = users.id AND pets.name = ?", user.Pets[0].Name).JoinRaw("join accounts on accounts.user_id = users.id AND accounts.number = ?", user.Account.Number+"non-exist").Where(UserCols.Name.Eq(user.Name)).First(ctx)
	if n := foundOne(t, err); n != 0 {
		t.Errorf("should find no user when searching with unexisting credit card, but got %v", n)
	}

	identicalFields := func(q gorm.Query[User]) gorm.Query[User] {
		return q.Where(
			gorm.Match(User{Model: gorm.Model{ID: 1}}),
			gorm.SQL[User]("accounts.id = ?", 1),
			gorm.Not(gorm.SQL[User]("pets.id = ?", 1)),
		)
	}
	if _, err := gorm.G[User](DB).JoinRaw("inner join pets on pets.user_id = users.id AND pets.name = ?", user.Pets[0].Name).JoinRaw("join accounts on accounts.user_id = users.id AND accounts.number = ?", user.Account.Number).Scopes(identicalFields).Find(ctx); err != nil {
		t.Errorf("Should not raise error for join where identical fields in different tables. Error: %s", err.Error())
	}

	_, err = gorm.G[User](DB).JoinRaw("inner join pets on pets.user_id = users.id AND pets.name = @Name", user.Pets[0]).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	if n := foundOne(t, err); n != 1 {
		t.Errorf("should find one users using left join with conditions, but got %v", n)
	}

	sql := DB.ToSQL(func(tx *gorm.DB) *gorm.DB {
		gorm.G[User](tx).JoinRaw("left join pets on pets.user_id = users.id AND pets.name = ?", user.Pets[0].Name).JoinRaw("join accounts on accounts.user_id = users.id AND accounts.number = ?", user.Account.Number).Scopes(identicalFields).Find(ctx)
		return tx
	})

	if !regexp.MustCompile("SELECT .* FROM .users. left join pets.*join accounts.*").MatchString(sql) {
		t.Errorf("joins should be ordered, but got %v", sql)
	}

	iv := gorm.G[map[string]any](DB).Table(`table_invoices`).SelectRaw(`seller, SUM(total) as total, SUM(paid) as paid, SUM(balance) as balance`).GroupRaw(`seller`)
	sql = DB.ToSQL(func(tx *gorm.DB) *gorm.DB {
		gorm.ScanInto[User](ctx, gorm.G[map[string]any](tx).Table(`table_employees`).SelectRaw(`id, name, iv.total, iv.paid, iv.balance`).JoinRaw(`LEFT JOIN (?) AS iv ON iv.seller = table_employees.id`, iv))
		return tx
	})
	if !regexp.MustCompile("SELECT id, name, iv.total, iv.paid, iv.balance FROM .table_employees. LEFT JOIN \\(SELECT seller, SUM\\(total\\) as total, SUM\\(paid\\) as paid, SUM\\(balance\\) as balance FROM .table_invoices. GROUP BY .seller.\\) AS iv ON iv.seller = table_employees.id").MatchString(sql) {
		t.Errorf("joins should be ordered, but got %v", sql)
	}
}

func TestJoinOn(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("joins-on", Config{Pets: 2})
	gorm.G[User](DB).Save(ctx, &user)

	user1, err := gorm.G[User](DB).Join(UserCols.NamedPetRel.LeftJoin(func(j gorm.JoinQuery[Pet]) gorm.JoinQuery[Pet] {
		return j.Where(PetCols.Name.Eq("joins-on_pet_1"))
	})).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	if err != nil {
		t.Fatalf("Failed to load with joins on, got error: %v", err)
	}

	AssertEqual(t, user1.NamedPet.Name, "joins-on_pet_1")

	user2, err := gorm.G[User](DB).Join(UserCols.NamedPetRel.LeftJoin(func(j gorm.JoinQuery[Pet]) gorm.JoinQuery[Pet] {
		return j.Where(PetCols.Name.Eq("joins-on_pet_2"))
	})).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	if err != nil {
		t.Fatalf("Failed to load with joins on, got error: %v", err)
	}
	AssertEqual(t, user2.NamedPet.Name, "joins-on_pet_2")
}

func TestJoinsWithSelect(t *testing.T) {
	ctx := context.Background()
	type result struct {
		ID    uint
		PetID uint
		Name  string
	}

	user := *GetUser("joins_with_select", Config{Pets: 2})
	gorm.G[User](DB).Save(ctx, &user)

	results, _ := gorm.ScanAs[result](ctx, gorm.G[User](DB).Table("users").SelectRaw("users.id, pets.id as pet_id, pets.name").JoinRaw("left join pets on pets.user_id = users.id").Where(UserCols.Name.Eq("joins_with_select")))

	sort.Slice(results, func(i, j int) bool {
		return results[i].PetID > results[j].PetID
	})

	sort.Slice(results, func(i, j int) bool {
		return user.Pets[i].ID > user.Pets[j].ID
	})

	if len(results) != 2 || results[0].Name != user.Pets[0].Name || results[1].Name != user.Pets[1].Name {
		t.Errorf("Should find all two pets with Join select, got %+v", results)
	}
}

func TestJoinWithOmit(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("joins_with_omit", Config{Pets: 2})
	gorm.G[User](DB).Save(ctx, &user)

	results, err := gorm.G[User](DB).Table("users").Omit(UserCols.Name.Column).Where(UserCols.Name.Eq("joins_with_omit")).JoinRaw("left join pets on pets.user_id = users.id").Find(ctx)
	if err != nil {
		t.Fatalf("failed to query with join omit, got error: %v", err)
	}

	if len(results) != 2 || results[0].Name != "" || results[1].Name != "" {
		t.Errorf("Should find all two pets with Join omit and should not find user's name, got %+v", results)
		return
	}
}

func TestJoinCount(t *testing.T) {
	ctx := context.Background()
	companyA := Company{Name: "A"}
	companyB := Company{Name: "B"}
	gorm.G[Company](DB).Create(ctx, &companyA)
	gorm.G[Company](DB).Create(ctx, &companyB)

	user := User{Name: "kingGo", CompanyID: &companyB.ID}
	gorm.G[User](DB).Create(ctx, &user)

	query := gorm.G[User](DB).Join(UserCols.CompanyRel.LeftJoin())

	query.Count(ctx)

	result, err := query.Where(gorm.PK[User](user.ID)).First(ctx)
	if err != nil {
		t.Fatalf("Failed, got error: %v", err)
	}

	if result.ID != user.ID {
		t.Fatalf("result's id, %d, doesn't match user's id, %d", result.ID, user.ID)
	}
	// should find company
	if result.Company.ID != *user.CompanyID {
		t.Fatalf("result's id, %d, doesn't match user's company id, %d", result.Company.ID, *user.CompanyID)
	}
}

func TestJoinWithSoftDeleted(t *testing.T) {
	ctx := context.Background()
	user := GetUser("TestJoinWithSoftDeletedUser", Config{Account: true, NamedPet: true})
	gorm.G[User](DB).Create(ctx, user)

	query := gorm.G[User](DB).Join(UserCols.NamedPetRel.LeftJoin(), UserCols.AccountRel.LeftJoin()).Where(gorm.PK[User](user.ID))

	user1, _ := query.First(ctx)
	if user1.NamedPet == nil || user1.Account.ID == 0 {
		t.Fatalf("joins NamedPet and Account should not empty:%v", user1)
	}

	// Account should empty
	gorm.G[Account](DB).DeleteObj(ctx, &user1.Account)

	user2, _ := query.First(ctx)
	if user2.NamedPet == nil || user2.Account.ID != 0 {
		t.Fatalf("joins Account should not empty:%v", user2)
	}

	// NamedPet should empty
	gorm.G[Pet](DB).DeleteObj(ctx, user1.NamedPet)

	user3, _ := query.First(ctx)
	if user3.NamedPet != nil || user2.Account.ID != 0 {
		t.Fatalf("joins NamedPet and Account should not empty:%v", user2)
	}
}

func TestInnerJoins(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("inner-joins-1", Config{Company: true, Manager: true, Account: true, NamedPet: false})

	gorm.G[User](DB).Create(ctx, &user)

	user2, err := gorm.G[User](DB).Join(
		UserCols.CompanyRel.InnerJoin(),
		UserCols.ManagerRel.InnerJoin(),
		UserCols.AccountRel.InnerJoin(),
	).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	AssertEqual(t, err, nil)
	CheckUser(t, user2, user)

	// inner join and NamedPet is nil
	_, err = gorm.G[User](DB).Join(
		UserCols.NamedPetRel.InnerJoin(),
		UserCols.CompanyRel.InnerJoin(),
		UserCols.ManagerRel.InnerJoin(),
		UserCols.AccountRel.InnerJoin(),
	).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	AssertEqual(t, err, gorm.ErrRecordNotFound)

	// mixed inner join and left join
	user3, err := gorm.G[User](DB).Join(
		UserCols.NamedPetRel.LeftJoin(),
		UserCols.CompanyRel.InnerJoin(),
		UserCols.ManagerRel.InnerJoin(),
		UserCols.AccountRel.InnerJoin(),
	).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	AssertEqual(t, err, nil)
	CheckUser(t, user3, user)
}

func TestJoinWithSameColumnName(t *testing.T) {
	ctx := context.Background()
	user := GetUser("TestJoinWithSameColumnName", Config{
		Languages: 1,
		Pets:      1,
	})
	gorm.G[User](DB).Create(ctx, user)
	type UserSpeak struct {
		UserID       uint
		LanguageCode string
	}
	type Result struct {
		User
		UserSpeak
		Language
		Pet
	}

	results, _ := gorm.ScanAs[Result](ctx, gorm.G[User](DB).SelectRaw("users.*, user_speaks.*,  languages.*, pets.*").Table("users").JoinRaw("JOIN user_speaks ON user_speaks.user_id = users.id").
		JoinRaw("JOIN languages ON languages.code = user_speaks.language_code").
		JoinRaw("LEFT OUTER JOIN pets ON pets.user_id = users.id").WhereRaw("users.id = ?", user.ID))

	if len(results) == 0 {
		t.Fatalf("no record find")
	} else if results[0].Pet.UserID == nil || *(results[0].Pet.UserID) != user.ID {
		t.Fatalf("wrong user id in pet")
	} else if results[0].Pet.Name != user.Pets[0].Name {
		t.Fatalf("wrong pet name")
	}
}

func TestJoinArgsWithDB(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("joins-args-db", Config{Pets: 2})
	gorm.G[User](DB).Save(ctx, &user)

	findWithNamedPet := func(opt func(gorm.JoinQuery[Pet]) gorm.JoinQuery[Pet]) (User, error) {
		return gorm.G[User](DB).Join(UserCols.NamedPetRel.LeftJoin(opt)).Where(UserCols.Name.Eq(user.Name)).First(ctx)
	}

	// test where
	user1, err := findWithNamedPet(func(j gorm.JoinQuery[Pet]) gorm.JoinQuery[Pet] {
		return j.Where(PetCols.Name.Eq("joins-args-db_pet_2"))
	})
	if err != nil {
		t.Fatalf("Failed to load with joins on, got error: %v", err)
	}

	AssertEqual(t, user1.NamedPet.Name, "joins-args-db_pet_2")

	// test where and omit
	user2, err := findWithNamedPet(func(j gorm.JoinQuery[Pet]) gorm.JoinQuery[Pet] {
		return j.Where(PetCols.Name.Eq("joins-args-db_pet_2")).Omit(PetCols.Name.Column)
	})
	if err != nil {
		t.Fatalf("Failed to load with joins on, got error: %v", err)
	}
	AssertEqual(t, user2.NamedPet.ID, user1.NamedPet.ID)
	AssertEqual(t, user2.NamedPet.Name, "")

	// test where and select
	user3, err := findWithNamedPet(func(j gorm.JoinQuery[Pet]) gorm.JoinQuery[Pet] {
		return j.Where(PetCols.Name.Eq("joins-args-db_pet_2")).Select(PetCols.Name.Column)
	})
	if err != nil {
		t.Fatalf("Failed to load with joins on, got error: %v", err)
	}
	AssertEqual(t, user3.NamedPet.ID, 0)
	AssertEqual(t, user3.NamedPet.Name, "joins-args-db_pet_2")

	// test select
	user4, err := findWithNamedPet(func(j gorm.JoinQuery[Pet]) gorm.JoinQuery[Pet] {
		return j.Select(PetCols.ID.Column)
	})
	if err != nil {
		t.Fatalf("Failed to load with joins on, got error: %v", err)
	}
	if user4.NamedPet.ID == 0 {
		t.Fatal("Pet ID can not be empty")
	}
	AssertEqual(t, user4.NamedPet.Name, "")
}

func TestNestedJoins(t *testing.T) {
	ctx := context.Background()
	users := []User{
		{
			Name: "nested-joins-1",
			Manager: &User{
				Name: "nested-joins-manager-1",
				Company: Company{
					Name: "nested-joins-manager-company-1",
				},
				NamedPet: &Pet{
					Name: "nested-joins-manager-namepet-1",
					Toy: Toy{
						Name: "nested-joins-manager-namepet-toy-1",
					},
				},
			},
			NamedPet: &Pet{Name: "nested-joins-namepet-1", Toy: Toy{Name: "nested-joins-namepet-toy-1"}},
		},
		{
			Name:     "nested-joins-2",
			Manager:  GetUser("nested-joins-manager-2", Config{Company: true, NamedPet: true}),
			NamedPet: &Pet{Name: "nested-joins-namepet-2", Toy: Toy{Name: "nested-joins-namepet-toy-2"}},
		},
	}

	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	var userIDs []uint
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	managerNamedPet := gorm.Then(UserCols.ManagerRel, UserCols.NamedPetRel)
	users2, err := gorm.G[User](DB).Join(
		UserCols.ManagerRel.LeftJoin(),
		gorm.Then(UserCols.ManagerRel, UserCols.CompanyRel).LeftJoin(),
		managerNamedPet.LeftJoin(),
		gorm.Then(managerNamedPet, PetCols.ToyRel).LeftJoin(),
		UserCols.NamedPetRel.LeftJoin(),
		gorm.Then(UserCols.NamedPetRel, PetCols.ToyRel).LeftJoin(),
	).Where(UserCols.ID.In(userIDs...)).Find(ctx)
	if err != nil {
		t.Fatalf("Failed to load with joins, got error: %v", err)
	} else if len(users2) != len(users) {
		t.Fatalf("Failed to load join users, got: %v, expect: %v", len(users2), len(users))
	}

	sort.Slice(users2, func(i, j int) bool {
		return users2[i].ID > users2[j].ID
	})

	sort.Slice(users, func(i, j int) bool {
		return users[i].ID > users[j].ID
	})

	for idx, user := range users {
		// user
		CheckUser(t, user, users2[idx])
		if users2[idx].Manager == nil {
			t.Fatalf("Failed to load Manager")
		}
		// manager
		CheckUser(t, *user.Manager, *users2[idx].Manager)
		// user pet
		if users2[idx].NamedPet == nil {
			t.Fatalf("Failed to load NamedPet")
		}
		CheckPet(t, *user.NamedPet, *users2[idx].NamedPet)
		// manager pet
		if users2[idx].Manager.NamedPet == nil {
			t.Fatalf("Failed to load NamedPet")
		}
		CheckPet(t, *user.Manager.NamedPet, *users2[idx].Manager.NamedPet)
	}
}

func TestJoinsPreload_Issue7013(t *testing.T) {
	ctx := context.Background()
	manager := &User{Name: "Manager"}
	gorm.G[User](DB).Create(ctx, manager)

	var userIDs []uint
	for i := 0; i < 21; i++ {
		user := &User{Name: fmt.Sprintf("User%d", i), ManagerID: &manager.ID}
		gorm.G[User](DB).Create(ctx, user)
		userIDs = append(userIDs, user.ID)
	}

	assert.NotPanics(t, func() {
		_, err := gorm.G[User](DB).
			Preload(gorm.Then(UserCols.ManagerRel, UserCols.TeamRel).Preload()).
			Join(gorm.Then(UserCols.ManagerRel, UserCols.CompanyRel).LeftJoin()).
			Find(ctx)
		assert.NoError(t, err)
	})
}

func TestJoinsPreload_Issue7013_RelationEmpty(t *testing.T) {
	ctx := context.Background()
	type (
		Furniture struct {
			gorm.Model
			OwnerID *uint
		}

		Owner struct {
			gorm.Model
			Furnitures []Furniture
			CompanyID  *uint
			Company    Company
		}

		Building struct {
			gorm.Model
			Name    string
			OwnerID *uint
			Owner   Owner
		}
	)

	buildingOwner := gorm.Rel(func(b *Building) *Owner { return &b.Owner })
	ownerFurnitures := gorm.RelMany(func(o *Owner) *[]Furniture { return &o.Furnitures })
	ownerCompany := gorm.Rel(func(o *Owner) *Company { return &o.Company })

	DB.Migrator().DropTable(&Building{}, &Owner{}, &Furniture{})
	DB.Migrator().AutoMigrate(&Building{}, &Owner{}, &Furniture{})

	home := &Building{Name: "relation_empty"}
	gorm.G[Building](DB).Create(ctx, home)

	var entries []Building
	assert.NotPanics(t, func() {
		var err error
		entries, err = gorm.G[Building](DB).
			Preload(gorm.Then(buildingOwner, ownerFurnitures).Preload()).
			Join(gorm.Then(buildingOwner, ownerCompany).LeftJoin()).
			Find(ctx)
		assert.NoError(t, err)
	})

	AssertEqual(t, entries, []Building{{Model: home.Model, Name: "relation_empty", Owner: Owner{Company: Company{}}}})
}

func TestJoinsPreload_Issue7013_NoEntries(t *testing.T) {
	ctx := context.Background()
	var entries []User
	assert.NotPanics(t, func() {
		var err error
		entries, err = gorm.G[User](DB).
			Preload(gorm.Then(UserCols.ManagerRel, UserCols.TeamRel).Preload()).
			Join(gorm.Then(UserCols.ManagerRel, UserCols.CompanyRel).LeftJoin()).
			WhereRaw("1 <> 1").
			Find(ctx)
		assert.NoError(t, err)
	})

	AssertEqual(t, len(entries), 0)
}
