package tests_test

import (
	"context"
	"regexp"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	. "gorm.io/gorm/utils/tests"
)

func TestUpsert(t *testing.T) {
	ctx := context.Background()
	lang := Language{Code: "upsert", Name: "Upsert"}
	if err := gorm.G[Language](DB, clause.OnConflict{DoNothing: true}).Create(ctx, &lang); err != nil {
		t.Fatalf("failed to upsert, got %v", err)
	}

	lang2 := Language{Code: "upsert", Name: "Upsert"}
	if err := gorm.G[Language](DB, clause.OnConflict{DoNothing: true}).Create(ctx, &lang2); err != nil {
		t.Fatalf("failed to upsert, got %v", err)
	}

	langs, err := gorm.G[Language](DB).Where(LanguageCols.Code.Eq(lang.Code)).Find(ctx)
	if err != nil {
		t.Errorf("no error should happen when find languages with code, but got %v", err)
	} else if len(langs) != 1 {
		t.Errorf("should only find only 1 languages, but got %+v", langs)
	}

	lang3 := Language{Code: "upsert", Name: "Upsert"}
	if err := gorm.G[Language](DB, clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.Assignments(map[string]interface{}{"name": "upsert-new"}),
	}).Create(ctx, &lang3); err != nil {
		t.Fatalf("failed to upsert, got %v", err)
	}

	if langs, err := gorm.G[Language](DB).Where(LanguageCols.Code.Eq(lang.Code)).Find(ctx); err != nil {
		t.Errorf("no error should happen when find languages with code, but got %v", err)
	} else if len(langs) != 1 {
		t.Errorf("should only find only 1 languages, but got %+v", langs)
	} else if langs[0].Name != "upsert-new" {
		t.Errorf("should update name on conflict, but got name %+v", langs[0].Name)
	}

	lang = Language{Code: "upsert", Name: "Upsert-Newname"}
	if err := gorm.G[Language](DB, clause.OnConflict{UpdateAll: true}).Create(ctx, &lang); err != nil {
		t.Fatalf("failed to upsert, got %v", err)
	}

	if result, err := gorm.G[Language](DB).Where(LanguageCols.Code.Eq(lang.Code)).First(ctx); err != nil || result.Name != lang.Name {
		t.Fatalf("failed to upsert, got name %v", result.Name)
	}

	if name := DB.Dialector.Name(); name != "sqlserver" {
		type RestrictedLanguage struct {
			Code string `gorm:"primarykey"`
			Name string
			Lang string `gorm:"<-:create"`
		}

		sql := createDryRunSQL(func(tx *gorm.DB) {
			gorm.G[RestrictedLanguage](tx, clause.OnConflict{UpdateAll: true}).Create(ctx, &RestrictedLanguage{Code: "upsert_code", Name: "upsert_name", Lang: "upsert_lang"})
		})
		if !regexp.MustCompile(`INTO .restricted_languages. .*\(.code.,.name.,.lang.\) .* (SET|UPDATE) .name.=.*.name.\W*$`).MatchString(sql) {
			t.Errorf("Table with escape character, got %v", sql)
		}
	}

	user := *GetUser("upsert_on_conflict", Config{})
	user.Age = 20
	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Errorf("failed to create user, got error %v", err)
	}

	user2, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)
	user2.Age = 30
	time.Sleep(time.Second)
	if err := gorm.G[User](DB, clause.OnConflict{UpdateAll: true}).Create(ctx, &user2); err != nil {
		t.Fatalf("failed to onconflict create user, got error %v", err)
	} else {
		user3, _ := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).First(ctx)
		if user3.UpdatedAt.UnixNano() == user2.UpdatedAt.UnixNano() {
			t.Fatalf("failed to update user's updated_at, old: %v, new: %v", user2.UpdatedAt, user3.UpdatedAt)
		}
	}
}

func TestUpsertSlice(t *testing.T) {
	ctx := context.Background()
	langs := []Language{
		{Code: "upsert-slice1", Name: "Upsert-slice1"},
		{Code: "upsert-slice2", Name: "Upsert-slice2"},
		{Code: "upsert-slice3", Name: "Upsert-slice3"},
	}
	gorm.G[Language](DB, clause.OnConflict{DoNothing: true}).CreateInBatches(ctx, &langs, len(langs))

	if langs2, err := gorm.G[Language](DB).Where(gorm.Like(LanguageCols.Code, "upsert-slice%")).Find(ctx); err != nil {
		t.Errorf("no error should happen when find languages with code, but got %v", err)
	} else if len(langs2) != 3 {
		t.Errorf("should only find only 3 languages, but got %+v", langs2)
	}

	gorm.G[Language](DB, clause.OnConflict{DoNothing: true}).CreateInBatches(ctx, &langs, len(langs))
	if langs3, err := gorm.G[Language](DB).Where(gorm.Like(LanguageCols.Code, "upsert-slice%")).Find(ctx); err != nil {
		t.Errorf("no error should happen when find languages with code, but got %v", err)
	} else if len(langs3) != 3 {
		t.Errorf("should only find only 3 languages, but got %+v", langs3)
	}

	for idx, lang := range langs {
		lang.Name = lang.Name + "_new"
		langs[idx] = lang
	}

	if err := gorm.G[Language](DB, clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"name"}),
	}).CreateInBatches(ctx, &langs, len(langs)); err != nil {
		t.Fatalf("failed to upsert, got %v", err)
	}

	for _, lang := range langs {
		if results, err := gorm.G[Language](DB).Where(LanguageCols.Code.Eq(lang.Code)).Find(ctx); err != nil {
			t.Errorf("no error should happen when find languages with code, but got %v", err)
		} else if len(results) != 1 {
			t.Errorf("should only find only 1 languages, but got %+v", langs)
		} else if results[0].Name != lang.Name {
			t.Errorf("should update name on conflict, but got name %+v", results[0].Name)
		}
	}
}

func TestUpsertSliceWithReturning(t *testing.T) {
	ctx := context.Background()
	langs := []Language{
		{Code: "upsert-slice1", Name: "Upsert-slice1"},
		{Code: "upsert-slice2", Name: "Upsert-slice2"},
		{Code: "upsert-slice3", Name: "Upsert-slice3"},
	}
	gorm.G[Language](DB, clause.OnConflict{DoNothing: true}).CreateInBatches(ctx, &langs, len(langs))

	if langs2, err := gorm.G[Language](DB).Where(gorm.Like(LanguageCols.Code, "upsert-slice%")).Find(ctx); err != nil {
		t.Errorf("no error should happen when find languages with code, but got %v", err)
	} else if len(langs2) != 3 {
		t.Errorf("should only find only 3 languages, but got %+v", langs2)
	}

	gorm.G[Language](DB, clause.OnConflict{DoNothing: true}).CreateInBatches(ctx, &langs, len(langs))
	if langs3, err := gorm.G[Language](DB).Where(gorm.Like(LanguageCols.Code, "upsert-slice%")).Find(ctx); err != nil {
		t.Errorf("no error should happen when find languages with code, but got %v", err)
	} else if len(langs3) != 3 {
		t.Errorf("should only find only 3 languages, but got %+v", langs3)
	}

	for idx, lang := range langs {
		lang.Name = lang.Name + "_new"
		langs[idx] = lang
	}

	if err := gorm.G[Language](DB, clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"name"}),
	}, clause.Returning{}).CreateInBatches(ctx, &langs, len(langs)); err != nil {
		t.Fatalf("failed to upsert, got %v", err)
	}

	for _, lang := range langs {
		if results, err := gorm.G[Language](DB).Where(LanguageCols.Code.Eq(lang.Code)).Find(ctx); err != nil {
			t.Errorf("no error should happen when find languages with code, but got %v", err)
		} else if len(results) != 1 {
			t.Errorf("should only find only 1 languages, but got %+v", langs)
		} else if results[0].Name != lang.Name {
			t.Errorf("should update name on conflict, but got name %+v", results[0].Name)
		}
	}
}

func TestUpsertWithSave(t *testing.T) {
	ctx := context.Background()
	langs := []Language{
		{Code: "upsert-save-1", Name: "Upsert-save-1"},
		{Code: "upsert-save-2", Name: "Upsert-save-2"},
	}

	// Save takes one record; the old Save(&slice) is done record by record.
	for i := range langs {
		if err := gorm.G[Language](DB).Save(ctx, &langs[i]); err != nil {
			t.Errorf("Failed to create, got error %v", err)
		}
	}

	for _, lang := range langs {
		if result, err := gorm.G[Language](DB).Where(LanguageCols.Code.Eq(lang.Code)).First(ctx); err != nil {
			t.Errorf("Failed to query lang, got error %v", err)
		} else {
			AssertEqual(t, result, lang)
		}
	}

	for idx, lang := range langs {
		lang.Name += "_new"
		langs[idx] = lang
	}

	for i := range langs {
		if err := gorm.G[Language](DB).Save(ctx, &langs[i]); err != nil {
			t.Errorf("Failed to upsert, got error %v", err)
		}
	}

	for _, lang := range langs {
		if result, err := gorm.G[Language](DB).Where(LanguageCols.Code.Eq(lang.Code)).First(ctx); err != nil {
			t.Errorf("Failed to query lang, got error %v", err)
		} else {
			AssertEqual(t, result, lang)
		}
	}

	lang := Language{Code: "upsert-save-3", Name: "Upsert-save-3"}
	if err := gorm.G[Language](DB).Save(ctx, &lang); err != nil {
		t.Errorf("Failed to create, got error %v", err)
	}

	if result, err := gorm.G[Language](DB).Where(LanguageCols.Code.Eq(lang.Code)).First(ctx); err != nil {
		t.Errorf("Failed to query lang, got error %v", err)
	} else {
		AssertEqual(t, result, lang)
	}

	lang.Name += "_new"
	if err := gorm.G[Language](DB).Save(ctx, &lang); err != nil {
		t.Errorf("Failed to create, got error %v", err)
	}

	if result2, err := gorm.G[Language](DB).Where(LanguageCols.Code.Eq(lang.Code)).First(ctx); err != nil {
		t.Errorf("Failed to query lang, got error %v", err)
	} else {
		AssertEqual(t, result2, lang)
	}
}

func TestFindOrInitialize(t *testing.T) {
	ctx := context.Background()
	age := func(v uint) []gorm.Assign[User] { return []gorm.Assign[User]{UserCols.Age.Set(v)} }

	user1, err := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or init", Age: 33})).FirstOrInit(ctx, nil, nil)
	if err != nil {
		t.Errorf("no error should happen when FirstOrInit, but got %v", err)
	}

	if user1.Name != "find or init" || user1.ID != 0 || user1.Age != 33 {
		t.Errorf("user should be initialized with search value")
	}

	user2, _ := gorm.G[User](DB).Where(UserCols.Name.Eq("find or init"), UserCols.Age.Eq(33)).FirstOrInit(ctx, nil, nil)
	if user2.Name != "find or init" || user2.ID != 0 || user2.Age != 33 {
		t.Errorf("user should be initialized with search value")
	}

	user3, _ := gorm.G[User](DB).Where(UserCols.Name.Eq("find or init 2")).FirstOrInit(ctx, nil, nil)
	if user3.Name != "find or init 2" || user3.ID != 0 {
		t.Errorf("user should be initialized with inline search value")
	}

	user4, _ := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or init"})).FirstOrInit(ctx, age(44), nil)
	if user4.Name != "find or init" || user4.ID != 0 || user4.Age != 44 {
		t.Errorf("user should be initialized with search value and attrs")
	}

	user4, _ = gorm.G[User](DB).Where(gorm.Match(User{Name: "find or init"})).FirstOrInit(ctx, nil, age(44))
	if user4.Name != "find or init" || user4.ID != 0 || user4.Age != 44 {
		t.Errorf("user should be initialized with search value and assign attrs")
	}

	gorm.G[User](DB).Save(ctx, &User{Name: "find or init", Age: 33})
	user5, _ := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or init"})).FirstOrInit(ctx, age(44), nil)
	if user5.Name != "find or init" || user5.ID == 0 || user5.Age != 33 {
		t.Errorf("user should be found and not initialized by Attrs")
	}

	user6, _ := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or init", Age: 33})).FirstOrInit(ctx, nil, nil)
	if user6.Name != "find or init" || user6.ID == 0 || user6.Age != 33 {
		t.Errorf("user should be found with FirstOrInit")
	}

	user6, _ = gorm.G[User](DB).Where(gorm.Match(User{Name: "find or init"})).FirstOrInit(ctx, nil, age(44))
	if user6.Name != "find or init" || user6.ID == 0 || user6.Age != 44 {
		t.Errorf("user should be found and updated with assigned attrs")
	}
}

func TestFindOrCreate(t *testing.T) {
	ctx := context.Background()
	age := func(v uint) []gorm.Assign[User] { return []gorm.Assign[User]{UserCols.Age.Set(v)} }

	user1, err := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or create", Age: 33})).FirstOrCreate(ctx, nil, nil)
	if err != nil {
		t.Errorf("no error should happen when FirstOrInit, but got %v", err)
	}

	if user1.Name != "find or create" || user1.ID == 0 || user1.Age != 33 {
		t.Errorf("user should be created with search value")
	}

	user2, _ := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or create", Age: 33})).FirstOrCreate(ctx, nil, nil)
	if user1.ID != user2.ID || user2.Name != "find or create" || user2.ID == 0 || user2.Age != 33 {
		t.Errorf("user should be created with search value")
	}

	user3, _ := gorm.G[User](DB).Where(UserCols.Name.Eq("find or create 2")).FirstOrCreate(ctx, nil, nil)
	if user3.Name != "find or create 2" || user3.ID == 0 {
		t.Errorf("user should be created with inline search value")
	}

	user4, _ := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or create 3"})).FirstOrCreate(ctx, age(44), nil)
	if user4.Name != "find or create 3" || user4.ID == 0 || user4.Age != 44 {
		t.Errorf("user should be created with search value and attrs")
	}

	updatedAt1 := user4.UpdatedAt
	user4, _ = gorm.G[User](DB).Where(gorm.Match(User{Name: "find or create 3"})).FirstOrCreate(ctx, nil, age(55))

	if user4.Age != 55 {
		t.Errorf("Failed to set change to 55, got %v", user4.Age)
	}

	if updatedAt1.Format(time.RFC3339Nano) == user4.UpdatedAt.Format(time.RFC3339Nano) {
		t.Errorf("UpdateAt should be changed when update values with assign")
	}

	user4, _ = gorm.G[User](DB).Where(gorm.Match(User{Name: "find or create 4"})).FirstOrCreate(ctx, nil, age(44))
	if user4.Name != "find or create 4" || user4.ID == 0 || user4.Age != 44 {
		t.Errorf("user should be created with search value and assigned attrs")
	}

	user5, _ := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or create"})).FirstOrInit(ctx, age(44), nil)
	if user5.Name != "find or create" || user5.ID == 0 || user5.Age != 33 {
		t.Errorf("user should be found and not initialized by Attrs")
	}

	user6, _ := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or create"})).FirstOrCreate(ctx, nil, age(44))
	if user6.Name != "find or create" || user6.ID == 0 || user6.Age != 44 {
		t.Errorf("user should be found and updated with assigned attrs")
	}

	user7, _ := gorm.G[User](DB).Where(gorm.Match(User{Name: "find or create"})).First(ctx)
	if user7.Name != "find or create" || user7.ID == 0 || user7.Age != 44 {
		t.Errorf("user should be found and updated with assigned attrs")
	}

	t.Run("AssignAssociations", func(t *testing.T) {
		t.Skip("TODO(api): FirstOrCreate assigns take only column sets; association operations (UserCols.AccountRel/PetsRel.CreateValues) are silently dropped by firstOr, so the old Assign(User{Account: ..., Pets: ...}).FirstOrCreate that saved associations has no typed equivalent")

		gorm.G[User](DB).Where(gorm.Match(User{Name: "find or create embedded struct"})).FirstOrCreate(ctx, nil, []gorm.Assign[User]{
			UserCols.Age.Set(44),
			UserCols.AccountRel.CreateValues(Account{Number: "1231231231"}),
			UserCols.PetsRel.CreateValues(Pet{Name: "first_or_create_pet1"}, Pet{Name: "first_or_create_pet2"}),
		})
		if _, err := gorm.G[Pet](DB).Where(PetCols.Name.Eq("first_or_create_pet1")).First(ctx); err != nil {
			t.Errorf("has many association should be saved")
		}

		if _, err := gorm.G[Account](DB).Where(AccountCols.Number.Eq("1231231231")).First(ctx); err != nil {
			t.Errorf("belongs to association should be saved")
		}
	})
}

func TestUpdateWithMissWhere(t *testing.T) {
	type User struct {
		ID   uint   `gorm:"column:id;<-:create"`
		Name string `gorm:"column:name"`
	}
	user := User{ID: 1, Name: "king"}
	var err error
	sql := createDryRunSQL(func(tx *gorm.DB) {
		err = gorm.G[User](tx).Save(context.Background(), &user)
	})

	if err != nil {
		t.Fatalf("failed to update user,missing where condition,err=%+v", err)
	}

	if !regexp.MustCompile("WHERE .id. = [^ ]+$").MatchString(sql) {
		t.Fatalf("invalid updating SQL, got %v", sql)
	}
}
