package tests_test

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	. "gorm.io/gorm/utils/tests"
)

// preloadAllNested is Preload(clause.Associations + "." + clause.Associations), which PreloadAll cannot express.
var preloadAllNested = gorm.RelNamed[User, any](clause.Associations + "." + clause.Associations).Preload()

func TestPreloadWithAssociations(t *testing.T) {
	user := *GetUser("preload_with_associations", Config{
		Account:   true,
		Pets:      2,
		Toys:      3,
		Company:   true,
		Manager:   true,
		Team:      4,
		Languages: 3,
		Friends:   1,
	})

	ctx := context.Background()
	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	CheckUser(t, user, user)

	user2, _ := gorm.G[User](DB).PreloadAll().Where(UserCols.ID.Eq(user.ID)).First(ctx)
	CheckUser(t, user2, user)

	user3 := *GetUser("preload_with_associations_new", Config{
		Account:   true,
		Pets:      2,
		Toys:      3,
		Company:   true,
		Manager:   true,
		Team:      4,
		Languages: 3,
		Friends:   1,
	})

	// the old Find(&user3, ...) scanned into the prefilled user3; the typed First returns a fresh value
	user3, _ = gorm.G[User](DB).PreloadAll().Where(UserCols.ID.Eq(user.ID)).First(ctx)
	CheckUser(t, user3, user)
}

func TestNestedPreload(t *testing.T) {
	user := *GetUser("nested_preload", Config{Pets: 2})

	for idx, pet := range user.Pets {
		pet.Toy = Toy{Name: "toy_nested_preload_" + strconv.Itoa(idx+1)}
	}

	ctx := context.Background()
	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	petsToy := gorm.Then(UserCols.PetsRel, PetCols.ToyRel)
	user2, _ := gorm.G[User](DB).Preload(petsToy.Preload()).Where(UserCols.ID.Eq(user.ID)).First(ctx)
	CheckUser(t, user2, user)

	user3, _ := gorm.G[User](DB).Preload(preloadAllNested).Where(UserCols.ID.Eq(user.ID)).First(ctx)
	CheckUser(t, user3, user)

	user4, _ := gorm.G[User](DB).Preload(petsToy.Preload()).Where(UserCols.ID.Eq(user.ID)).Find(ctx)
	CheckUser(t, user4[0], user)
}

func TestNestedPreloadForSlice(t *testing.T) {
	users := []User{
		*GetUser("slice_nested_preload_1", Config{Pets: 2}),
		*GetUser("slice_nested_preload_2", Config{Pets: 0}),
		*GetUser("slice_nested_preload_3", Config{Pets: 3}),
	}

	for _, user := range users {
		for idx, pet := range user.Pets {
			pet.Toy = Toy{Name: user.Name + "_toy_nested_preload_" + strconv.Itoa(idx+1)}
		}
	}

	ctx := context.Background()
	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	var userIDs []uint
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	users2, _ := gorm.G[User](DB).Preload(gorm.Then(UserCols.PetsRel, PetCols.ToyRel).Preload()).Where(UserCols.ID.In(userIDs...)).Find(ctx)

	for idx, user := range users2 {
		CheckUser(t, user, users[idx])
	}
}

func TestPreloadWithConds(t *testing.T) {
	users := []User{
		*GetUser("slice_nested_preload_1", Config{Account: true}),
		*GetUser("slice_nested_preload_2", Config{Account: false}),
		*GetUser("slice_nested_preload_3", Config{Account: true}),
	}

	ctx := context.Background()
	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	var userIDs []uint
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	users2, _ := gorm.G[User](DB).Preload(UserCols.AccountRel.Preload(func(p gorm.PreloadQuery[Account]) gorm.PreloadQuery[Account] {
		return p.Where(AccountCols.Number.Eq(users[0].Account.Number))
	})).Where(UserCols.ID.In(userIDs...)).Find(ctx)
	sort.Slice(users2, func(i, j int) bool {
		return users2[i].ID < users2[j].ID
	})

	for idx, user := range users2[1:2] {
		if user.Account.Number != "" {
			t.Errorf("No account should found for user %v but got %v", idx+2, user.Account.Number)
		}
	}

	CheckUser(t, users2[0], users[0])

	users3, err := gorm.G[User](DB).Preload(UserCols.AccountRel.Preload(func(p gorm.PreloadQuery[Account]) gorm.PreloadQuery[Account] {
		return p.Table("accounts AS a").SelectRaw("a.*")
	})).Where(UserCols.ID.In(userIDs...)).Find(ctx)
	if err != nil {
		t.Errorf("failed to query, got error %v", err)
	}
	sort.Slice(users3, func(i, j int) bool {
		return users3[i].ID < users3[j].ID
	})

	for i, u := range users3 {
		CheckUser(t, u, users[i])
	}

	gorm.G[Account](DB).DeleteObj(ctx, &users3[0].Account)

	if user4, err := gorm.G[User](DB).PreloadAll().Where(UserCols.ID.Eq(users3[0].ID)).Take(ctx); err != nil || user4.Account.ID != 0 {
		t.Errorf("failed to query, got error %v, account: %#v", err, user4.Account)
	}

	unscopedAll := gorm.RelNamed[User, any](clause.Associations).Preload(func(p gorm.PreloadQuery[any]) gorm.PreloadQuery[any] {
		return p.Unscoped()
	})
	if user4, err := gorm.G[User](DB).Preload(unscopedAll).Where(UserCols.ID.Eq(users3[0].ID)).Take(ctx); err != nil || user4.Account.ID == 0 {
		t.Errorf("failed to query, got error %v, account: %#v", err, user4.Account)
	}
}

func TestNestedPreloadWithConds(t *testing.T) {
	users := []User{
		*GetUser("slice_nested_preload_1", Config{Pets: 2}),
		*GetUser("slice_nested_preload_2", Config{Pets: 0}),
		*GetUser("slice_nested_preload_3", Config{Pets: 3}),
	}

	for _, user := range users {
		for idx, pet := range user.Pets {
			pet.Toy = Toy{Name: user.Name + "_toy_nested_preload_" + strconv.Itoa(idx+1)}
		}
	}

	ctx := context.Background()
	if err := gorm.G[User](DB).CreateInBatches(ctx, &users, len(users)); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	var userIDs []uint
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	users2, _ := gorm.G[User](DB).Preload(gorm.Then(UserCols.PetsRel, PetCols.ToyRel).Preload(func(p gorm.PreloadQuery[Toy]) gorm.PreloadQuery[Toy] {
		return p.Where(gorm.Like(ToyCols.Name, `%preload_3`))
	})).Where(UserCols.ID.In(userIDs...)).Find(ctx)

	for idx, user := range users2[0:2] {
		for _, pet := range user.Pets {
			if pet.Toy.Name != "" {
				t.Errorf("No toy should for user %v's pet %v but got %v", idx+1, pet.Name, pet.Toy.Name)
			}
		}
	}

	if len(users2[2].Pets) != 3 {
		t.Errorf("Invalid pet toys found for user 3 got %v", len(users2[2].Pets))
	} else {
		sort.Slice(users2[2].Pets, func(i, j int) bool {
			return users2[2].Pets[i].ID < users2[2].Pets[j].ID
		})

		for _, pet := range users2[2].Pets[0:2] {
			if pet.Toy.Name != "" {
				t.Errorf("No toy should for user %v's pet %v but got %v", 3, pet.Name, pet.Toy.Name)
			}
		}

		CheckPet(t, *users2[2].Pets[2], *users[2].Pets[2])
	}
}

func TestPreloadEmptyData(t *testing.T) {
	user := *GetUser("user_without_associations", Config{})
	ctx := context.Background()
	gorm.G[User](DB).Create(ctx, &user)

	emptyPreloads := gorm.G[User](DB).Preload(UserCols.TeamRel.Preload(), UserCols.LanguagesRel.Preload(), UserCols.FriendsRel.Preload())
	user, _ = emptyPreloads.Where(UserCols.Name.Eq(user.Name)).First(ctx)

	if r, err := json.Marshal(&user); err != nil {
		t.Errorf("failed to marshal users, got error %v", err)
	} else if !regexp.MustCompile(`"Team":\[\],"Languages":\[\],"Friends":\[\]`).MatchString(string(r)) {
		t.Errorf("json marshal is not empty slice, got %v", string(r))
	}

	results, _ := emptyPreloads.Where(UserCols.Name.Eq(user.Name)).Find(ctx)

	if r, err := json.Marshal(&results); err != nil {
		t.Errorf("failed to marshal users, got error %v", err)
	} else if !regexp.MustCompile(`"Team":\[\],"Languages":\[\],"Friends":\[\]`).MatchString(string(r)) {
		t.Errorf("json marshal is not empty slice, got %v", string(r))
	}
}

func TestPreloadGoroutine(t *testing.T) {
	var wg sync.WaitGroup

	tx := gorm.G[User](DB).Where(UserCols.ID.Eq(1))
	wg.Add(10)
	for i := 0; i < 10; i++ {
		go func() {
			defer wg.Done()
			if _, err := tx.Preload(UserCols.TeamRel.Preload()).Find(context.Background()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}

func TestPreloadWithDiffModel(t *testing.T) {
	user := *GetUser("preload_with_diff_model", Config{Account: true})

	ctx := context.Background()
	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	type result struct {
		Something string
		User
	}

	results, _ := gorm.ScanAs[result](ctx, gorm.G[User](DB).Preload(UserCols.AccountRel.Preload(func(p gorm.PreloadQuery[Account]) gorm.PreloadQuery[Account] {
		return p.Where(AccountCols.Number.Eq(user.Account.Number))
	})).SelectRaw("users.*, 'yo' as something").Where(UserCols.Name.Eq(user.Name)).Order(UserCols.ID.Asc()).Limit(1))
	if len(results) != 1 {
		t.Fatalf("expected one result, got %d", len(results))
	}

	CheckUser(t, user, results[0].User)
}

func TestNestedPreloadWithUnscoped(t *testing.T) {
	user := *GetUser("nested_preload", Config{Pets: 1})
	pet := user.Pets[0]
	pet.Toy = Toy{Name: "toy_nested_preload_" + strconv.Itoa(1)}
	pet.Toy = Toy{Name: "toy_nested_preload_" + strconv.Itoa(2)}

	ctx := context.Background()
	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("errors happened when create: %v", err)
	}

	petsToy := gorm.Then(UserCols.PetsRel, PetCols.ToyRel).Preload()
	byID := gorm.G[User](DB).Where(UserCols.ID.Eq(user.ID))
	user2, _ := byID.Preload(petsToy).First(ctx)
	CheckUser(t, user2, user)

	gorm.G[Pet](DB).DeleteObj(ctx, pet)

	user3, _ := byID.Preload(preloadAllNested).First(ctx)
	if len(user3.Pets) != 0 {
		t.Fatalf("User.Pet[0] was deleted and should not exist.")
	}

	user4, _ := byID.Preload(petsToy).Find(ctx)
	if len(user4[0].Pets) != 0 {
		t.Fatalf("User.Pet[0] was deleted and should not exist.")
	}

	user5, _ := byID.Unscoped().Preload(preloadAllNested).First(ctx)
	CheckUserUnscoped(t, user5, user)

	user6, _ := byID.Unscoped().Preload(petsToy).Find(ctx)
	CheckUserUnscoped(t, user6[0], user)
}

func TestNestedPreloadWithNestedJoin(t *testing.T) {
	type (
		Preload struct {
			ID       uint
			Value    string
			NestedID uint
		}
		Join struct {
			ID       uint
			Value    string
			NestedID uint
		}
		Nested struct {
			ID       uint
			Preloads []*Preload
			Join     Join
			ValueID  uint
		}
		Value struct {
			ID     uint
			Name   string
			Nested Nested
		}
	)

	DB.Migrator().DropTable(&Preload{}, &Join{}, &Nested{}, &Value{})
	DB.Migrator().AutoMigrate(&Preload{}, &Join{}, &Nested{}, &Value{})

	value1 := Value{
		Name: "value",
		Nested: Nested{
			Preloads: []*Preload{
				{Value: "p1"}, {Value: "p2"},
			},
			Join: Join{Value: "j1"},
		},
	}
	value2 := Value{
		Name: "value2",
		Nested: Nested{
			Preloads: []*Preload{
				{Value: "p3"}, {Value: "p4"}, {Value: "p5"},
			},
			Join: Join{Value: "j2"},
		},
	}

	ctx := context.Background()
	for _, v := range []*Value{&value1, &value2} {
		if err := gorm.G[Value](DB).Create(ctx, v); err != nil {
			t.Errorf("failed to create value, got err: %v", err)
		}
	}

	nested := gorm.Rel(func(v *Value) *Nested { return &v.Nested })
	nestedJoin := gorm.Then(nested, gorm.Rel(func(n *Nested) *Join { return &n.Join }))
	nestedPreloads := gorm.Then(nested, gorm.RelManyPtr(func(n *Nested) *[]*Preload { return &n.Preloads }))

	find1, err := gorm.G[Value](DB).Join(nested.LeftJoin(), nestedJoin.LeftJoin()).Preload(nestedPreloads.Preload()).Where(gorm.PK[Value](value1.ID)).First(ctx)
	if err != nil {
		t.Errorf("failed to find value, got err: %v", err)
	}
	AssertEqual(t, find1, value1)

	// Joins will automatically add Nested queries.
	find2, err := gorm.G[Value](DB).Join(nestedJoin.LeftJoin()).Preload(nestedPreloads.Preload()).Where(gorm.PK[Value](value2.ID)).First(ctx)
	if err != nil {
		t.Errorf("failed to find value, got err: %v", err)
	}
	AssertEqual(t, find2, value2)

	finds, err := gorm.G[Value](DB).Join(nestedJoin.LeftJoin(), nested.LeftJoin()).Preload(nestedPreloads.Preload()).Find(ctx)
	if err != nil {
		t.Errorf("failed to find value, got err: %v", err)
	}
	AssertEqual(t, len(finds), 2)
	AssertEqual(t, finds[0], value1)
	AssertEqual(t, finds[1], value2)
}

func TestMergeNestedPreloadWithNestedJoin(t *testing.T) {
	users := []User{
		{
			Name: "TestMergeNestedPreloadWithNestedJoin-1",
			Manager: &User{
				Name: "Alexis Manager",
				Tools: []Tools{
					{Name: "Alexis Tool 1"},
					{Name: "Alexis Tool 2"},
				},
			},
		},
		{
			Name: "TestMergeNestedPreloadWithNestedJoin-2",
			Manager: &User{
				Name: "Jinzhu Manager",
				Tools: []Tools{
					{Name: "Jinzhu Tool 1"},
					{Name: "Jinzhu Tool 2"},
				},
			},
		},
	}

	ctx := context.Background()
	gorm.G[User](DB).CreateInBatches(ctx, &users, len(users))

	query := make([]string, 0)
	sess := DB.Session(&gorm.Session{Logger: Tracer{
		Logger: DB.Config.Logger,
		Test: func(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
			sql, _ := fc()
			query = append(query, sql)
		},
	}})

	result, err := gorm.G[User](sess).
		Join(UserCols.ManagerRel.LeftJoin()).
		Preload(gorm.Then(UserCols.ManagerRel, UserCols.ToolsRel).Preload()).
		WhereRaw("users.name Like ?", "TestMergeNestedPreloadWithNestedJoin%").
		Find(ctx)

	if err != nil {
		t.Fatalf("failed to preload and find users: %v", err)
	}

	AssertEqual(t, result, users)
	AssertEqual(t, len(query), 2) // Check preload queries are merged

	if !regexp.MustCompile(`SELECT \* FROM .*tools.* WHERE .*IN.*`).MatchString(query[0]) {
		t.Fatalf("Expected first query to preload manager tools, got: %s", query[0])
	}
}

func TestNestedPreloadWithPointerJoin(t *testing.T) {
	type (
		Preload struct {
			ID     uint
			Value  string
			JoinID uint
		}
		Join struct {
			ID       uint
			Value    string
			Preload  Preload
			NestedID uint
		}
		Nested struct {
			ID      uint
			Join    Join
			ValueID uint
		}
		Value struct {
			ID     uint
			Name   string
			Nested *Nested
		}
	)

	DB.Migrator().DropTable(&Preload{}, &Join{}, &Nested{}, &Value{})
	DB.Migrator().AutoMigrate(&Preload{}, &Join{}, &Nested{}, &Value{})

	value := Value{
		Name: "value",
		Nested: &Nested{
			Join: Join{
				Value: "j1",
				Preload: Preload{
					Value: "p1",
				},
			},
		},
	}

	ctx := context.Background()
	if err := gorm.G[Value](DB).Create(ctx, &value); err != nil {
		t.Errorf("failed to create value, got err: %v", err)
	}

	nested := gorm.RelPtr(func(v *Value) **Nested { return &v.Nested })
	nestedJoin := gorm.Then(nested, gorm.Rel(func(n *Nested) *Join { return &n.Join }))
	nestedJoinPreload := gorm.Then(nestedJoin, gorm.Rel(func(j *Join) *Preload { return &j.Preload }))
	find1, err := gorm.G[Value](DB).Table("values").Join(nested.LeftJoin(), nestedJoin.LeftJoin()).Preload(nestedJoinPreload.Preload()).First(ctx)
	if err != nil {
		t.Errorf("failed to find value, got err: %v", err)
	}
	AssertEqual(t, find1, value)
}

func TestEmbedPreload(t *testing.T) {
	type Country struct {
		ID   int `gorm:"primaryKey"`
		Name string
	}
	type EmbeddedAddress struct {
		ID        int
		Name      string
		CountryID *int
		Country   *Country
	}
	type NestedAddress struct {
		EmbeddedAddress
	}
	type Org struct {
		ID              int
		PostalAddress   EmbeddedAddress `gorm:"embedded;embeddedPrefix:postal_address_"`
		VisitingAddress EmbeddedAddress `gorm:"embedded;embeddedPrefix:visiting_address_"`
		AddressID       *int
		Address         *EmbeddedAddress
		NestedAddress   NestedAddress `gorm:"embedded;embeddedPrefix:nested_address_"`
	}

	DB.Migrator().DropTable(&Org{}, &EmbeddedAddress{}, &Country{})
	DB.AutoMigrate(&Org{}, &EmbeddedAddress{}, &Country{})

	org := Org{
		PostalAddress:   EmbeddedAddress{Name: "a1", Country: &Country{Name: "c1"}},
		VisitingAddress: EmbeddedAddress{Name: "a2", Country: &Country{Name: "c2"}},
		Address:         &EmbeddedAddress{Name: "a3", Country: &Country{Name: "c3"}},
		NestedAddress: NestedAddress{
			EmbeddedAddress: EmbeddedAddress{Name: "a4", Country: &Country{Name: "c4"}},
		},
	}
	ctx := context.Background()
	if err := gorm.G[Org](DB).Create(ctx, &org); err != nil {
		t.Errorf("failed to create org, got err: %v", err)
	}

	addressCountry := gorm.Then(gorm.RelPtr(func(o *Org) **EmbeddedAddress { return &o.Address }), gorm.RelPtr(func(a *EmbeddedAddress) **Country { return &a.Country }))
	postalAddressCountry := gorm.RelPtr(func(o *Org) **Country { return &o.PostalAddress.Country })
	nestedAddressCountry := gorm.RelPtr(func(o *Org) **Country { return &o.NestedAddress.Country })

	tests := []struct {
		name     string
		preloads []gorm.Preloader[Org]
		expect   Org
	}{
		{
			name:     "address country",
			preloads: []gorm.Preloader[Org]{addressCountry.Preload()},
			expect: Org{
				ID: org.ID,
				PostalAddress: EmbeddedAddress{
					ID:        org.PostalAddress.ID,
					Name:      org.PostalAddress.Name,
					CountryID: org.PostalAddress.CountryID,
					Country:   nil,
				},
				VisitingAddress: EmbeddedAddress{
					ID:        org.VisitingAddress.ID,
					Name:      org.VisitingAddress.Name,
					CountryID: org.VisitingAddress.CountryID,
					Country:   nil,
				},
				AddressID: org.AddressID,
				Address:   org.Address,
				NestedAddress: NestedAddress{EmbeddedAddress{
					ID:        org.NestedAddress.ID,
					Name:      org.NestedAddress.Name,
					CountryID: org.NestedAddress.CountryID,
					Country:   nil,
				}},
			},
		}, {
			name:     "postal address country",
			preloads: []gorm.Preloader[Org]{postalAddressCountry.Preload()},
			expect: Org{
				ID:            org.ID,
				PostalAddress: org.PostalAddress,
				VisitingAddress: EmbeddedAddress{
					ID:        org.VisitingAddress.ID,
					Name:      org.VisitingAddress.Name,
					CountryID: org.VisitingAddress.CountryID,
					Country:   nil,
				},
				AddressID: org.AddressID,
				Address:   nil,
				NestedAddress: NestedAddress{EmbeddedAddress{
					ID:        org.NestedAddress.ID,
					Name:      org.NestedAddress.Name,
					CountryID: org.NestedAddress.CountryID,
					Country:   nil,
				}},
			},
		}, {
			name:     "nested address country",
			preloads: []gorm.Preloader[Org]{nestedAddressCountry.Preload()},
			expect: Org{
				ID: org.ID,
				PostalAddress: EmbeddedAddress{
					ID:        org.PostalAddress.ID,
					Name:      org.PostalAddress.Name,
					CountryID: org.PostalAddress.CountryID,
					Country:   nil,
				},
				VisitingAddress: EmbeddedAddress{
					ID:        org.VisitingAddress.ID,
					Name:      org.VisitingAddress.Name,
					CountryID: org.VisitingAddress.CountryID,
					Country:   nil,
				},
				AddressID:     org.AddressID,
				Address:       nil,
				NestedAddress: org.NestedAddress,
			},
		}, {
			name: "associations",
			preloads: []gorm.Preloader[Org]{
				gorm.RelNamed[Org, any](clause.Associations).Preload(),
				// clause.Associations won’t preload nested associations
				addressCountry.Preload(),
			},
			expect: org,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual, err := gorm.G[Org](DB).WhereRaw("id = ?", org.ID).Preload(test.preloads...).Find(ctx)
			if err != nil {
				t.Errorf("failed to find org, got err: %v", err)
			}
			if len(actual) != 1 {
				t.Fatalf("expected one org, got %d", len(actual))
			}
			AssertEqual(t, actual[0], test.expect)
		})
	}
}
