package tests_test

import (
	"context"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
	. "gorm.io/gorm/utils/tests"
)

func TestInvalidAssociation(t *testing.T) {
	user := *GetUser("invalid", Config{Company: true, Manager: true})
	if _, err := gorm.RelNamed[User, Company]("Invalid").Of(DB, &user).Find(context.Background()); err == nil {
		t.Fatalf("should return errors for invalid association, but got nil")
	}
}

func TestAssociationNotNullClear(t *testing.T) {
	type Profile struct {
		gorm.Model
		Number   string
		MemberID uint `gorm:"not null"`
	}

	type Member struct {
		gorm.Model
		Profiles []Profile
	}

	memberProfiles := gorm.RelMany(func(m *Member) *[]Profile { return &m.Profiles })
	ctx := context.Background()

	DB.Migrator().DropTable(&Member{}, &Profile{})

	if err := DB.AutoMigrate(&Member{}, &Profile{}); err != nil {
		t.Fatalf("Failed to migrate, got error: %v", err)
	}

	member := &Member{
		Profiles: []Profile{{
			Number: "1",
		}, {
			Number: "2",
		}},
	}

	if err := gorm.G[Member](DB).Create(ctx, member); err != nil {
		t.Fatalf("Failed to create test data, got error: %v", err)
	}

	if err := memberProfiles.Of(DB, member).Clear(ctx); err == nil {
		t.Fatalf("No error occurred during clearind not null association")
	}
}

func TestForeignKeyConstraints(t *testing.T) {
	tidbSkip(t, "not support the foreign key feature")

	type Profile struct {
		ID       uint
		Name     string
		MemberID uint
	}

	type Member struct {
		ID      uint
		Refer   uint `gorm:"uniqueIndex"`
		Name    string
		Profile Profile `gorm:"Constraint:OnUpdate:CASCADE,OnDelete:CASCADE;FOREIGNKEY:MemberID;References:Refer"`
	}

	DB.Migrator().DropTable(&Profile{}, &Member{})

	if err := DB.AutoMigrate(&Profile{}, &Member{}); err != nil {
		t.Fatalf("Failed to migrate, got error: %v", err)
	}

	ctx := context.Background()
	member := Member{Refer: 1, Name: "foreign_key_constraints", Profile: Profile{Name: "my_profile"}}

	gorm.G[Member](DB).Create(ctx, &member)

	profile, err := gorm.G[Profile](DB).Where(gorm.PK[Profile](member.Profile.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to find profile, got error: %v", err)
	} else if profile.MemberID != member.ID {
		t.Fatalf("member id is not equal: expects: %v, got: %v", member.ID, profile.MemberID)
	}

	member.Profile = Profile{}
	gorm.G[Member](DB).UpdateObj(ctx, &member, gorm.Col(func(m *Member) *uint { return &m.Refer }).Set(100))

	profile2, err := gorm.G[Profile](DB).Where(gorm.PK[Profile](profile.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to find profile, got error: %v", err)
	} else if profile2.MemberID != 100 {
		t.Fatalf("member id is not equal: expects: %v, got: %v", 100, profile2.MemberID)
	}

	if rows, err := gorm.G[Member](DB).DeleteObj(ctx, &member); err != nil || rows != 1 {
		t.Fatalf("Should delete member, got error: %v, affected: %v", err, rows)
	}

	if _, err := gorm.G[Member](DB).Where(gorm.PK[Member](member.ID)).First(ctx); err == nil {
		t.Fatalf("Should not find deleted member")
	}

	if _, err := gorm.G[Profile](DB).Where(gorm.PK[Profile](profile.ID)).First(ctx); err == nil {
		t.Fatalf("Should not find deleted profile")
	}
}

func TestForeignKeyConstraintsBelongsTo(t *testing.T) {
	tidbSkip(t, "not support the foreign key feature")

	type Profile struct {
		ID    uint
		Name  string
		Refer uint `gorm:"uniqueIndex"`
	}

	type Member struct {
		ID        uint
		Name      string
		ProfileID uint
		Profile   Profile `gorm:"Constraint:OnUpdate:CASCADE,OnDelete:CASCADE;FOREIGNKEY:ProfileID;References:Refer"`
	}

	DB.Migrator().DropTable(&Profile{}, &Member{})

	if err := DB.AutoMigrate(&Profile{}, &Member{}); err != nil {
		t.Fatalf("Failed to migrate, got error: %v", err)
	}

	ctx := context.Background()
	member := Member{Name: "foreign_key_constraints_belongs_to", Profile: Profile{Name: "my_profile_belongs_to", Refer: 1}}

	gorm.G[Member](DB).Create(ctx, &member)

	profile, err := gorm.G[Profile](DB).Where(gorm.PK[Profile](member.Profile.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to find profile, got error: %v", err)
	} else if profile.Refer != member.ProfileID {
		t.Fatalf("member id is not equal: expects: %v, got: %v", profile.Refer, member.ProfileID)
	}

	gorm.G[Profile](DB).UpdateObj(ctx, &profile, gorm.Col(func(p *Profile) *uint { return &p.Refer }).Set(100))

	member2, err := gorm.G[Member](DB).Where(gorm.PK[Member](member.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to find member, got error: %v", err)
	} else if member2.ProfileID != 100 {
		t.Fatalf("member id is not equal: expects: %v, got: %v", 100, member2.ProfileID)
	}

	if rows, err := gorm.G[Profile](DB).DeleteObj(ctx, &profile); err != nil || rows != 1 {
		t.Fatalf("Should delete member, got error: %v, affected: %v", err, rows)
	}

	if _, err := gorm.G[Member](DB).Where(gorm.PK[Member](member.ID)).First(ctx); err == nil {
		t.Fatalf("Should not find deleted member")
	}

	if _, err := gorm.G[Profile](DB).Where(gorm.PK[Profile](profile.ID)).First(ctx); err == nil {
		t.Fatalf("Should not find deleted profile")
	}
}

func TestFullSaveAssociations(t *testing.T) {
	coupon := &Coupon{
		AppliesToProduct: []*CouponProduct{
			{ProductId: "full-save-association-product1"},
		},
		AmountOff:  10,
		PercentOff: 0.0,
	}

	ctx := context.Background()
	err := gorm.G[Coupon](DB.Session(&gorm.Session{FullSaveAssociations: true})).Create(ctx, coupon)
	if err != nil {
		t.Errorf("Failed, got error: %v", err)
	}

	if _, err := gorm.G[Coupon](DB).Where(CouponCols.ID.Eq(coupon.ID)).First(ctx); err != nil {
		t.Errorf("Failed to query saved coupon")
	}

	if _, err := gorm.G[CouponProduct](DB).Where(CouponProductCols.CouponId.Eq(coupon.ID), CouponProductCols.ProductId.Eq("full-save-association-product1")).First(ctx); err != nil {
		t.Errorf("Failed to query saved association")
	}

	orders := []Order{{Num: "order1", Coupon: coupon}, {Num: "order2", Coupon: coupon}}
	if err := gorm.G[Order](DB).CreateInBatches(ctx, &orders, len(orders)); err != nil {
		t.Errorf("failed to create orders, got %v", err)
	}

	coupon2 := Coupon{
		AppliesToProduct: []*CouponProduct{{Desc: "coupon-description"}},
	}

	gorm.G[Coupon](DB.Session(&gorm.Session{FullSaveAssociations: true})).Create(ctx, &coupon2)
	result, err := gorm.G[Coupon](DB).Preload(CouponCols.AppliesToProductRel.Preload()).Where(CouponCols.ID.Eq(coupon2.ID)).First(ctx)
	if err != nil {
		t.Errorf("Failed to create coupon w/o name, got error: %v", err)
	}

	if len(result.AppliesToProduct) != 1 {
		t.Errorf("Failed to preload AppliesToProduct")
	}
}

func TestSaveBelongsCircularReference(t *testing.T) {
	ctx := context.Background()
	parent := Parent{}
	gorm.G[Parent](DB).Create(ctx, &parent)

	child := Child{ParentID: &parent.ID, Parent: &parent}
	gorm.G[Child](DB).Create(ctx, &child)

	parent.FavChildID = child.ID
	parent.FavChild = &child
	gorm.G[Parent](DB).Save(ctx, &parent)

	parent1, _ := gorm.G[Parent](DB).Where(gorm.PK[Parent](parent.ID)).First(ctx)
	AssertObjEqual(t, parent, parent1, "ID", "FavChildID")

	// Save and Updates is the same
	gorm.G[Parent](DB).UpdateObj(ctx, &parent)
	parent1, _ = gorm.G[Parent](DB).Where(gorm.PK[Parent](parent.ID)).First(ctx)
	AssertObjEqual(t, parent, parent1, "ID", "FavChildID")
}

func TestSaveHasManyCircularReference(t *testing.T) {
	ctx := context.Background()
	parent := Parent{}
	gorm.G[Parent](DB).Create(ctx, &parent)

	child := Child{ParentID: &parent.ID, Parent: &parent, Name: "HasManyCircularReference"}
	child1 := Child{ParentID: &parent.ID, Parent: &parent, Name: "HasManyCircularReference1"}

	parent.Children = []*Child{&child, &child1}
	gorm.G[Parent](DB).Save(ctx, &parent)

	children, _ := gorm.G[Child](DB).Where(ChildCols.ParentID.Eq(&parent.ID)).Find(ctx)
	if len(children) != len(parent.Children) ||
		children[0].ID != parent.Children[0].ID ||
		children[1].ID != parent.Children[1].ID {
		t.Errorf("circular reference children save not equal children:%v parent.Children:%v",
			children, parent.Children)
	}
}

func TestAssociationError(t *testing.T) {
	user := *GetUser("TestAssociationError", Config{Pets: 2, Company: true, Account: true, Languages: 2})
	ctx := context.Background()
	gorm.G[User](DB).Create(ctx, &user)

	user1, _ := gorm.G[User](DB).Preload(
		UserCols.CompanyRel.Preload(),
		UserCols.PetsRel.Preload(),
		UserCols.AccountRel.Preload(),
		UserCols.LanguagesRel.Preload(),
	).First(ctx)

	var emptyUser User
	var err error
	// belongs to
	err = UserCols.CompanyRel.Of(DB, &emptyUser).Delete(ctx, &user1.Company)
	AssertEqual(t, err, gorm.ErrPrimaryKeyRequired)
	// has many
	err = UserCols.PetsRel.Of(DB, &emptyUser).Delete(ctx, user1.Pets...)
	AssertEqual(t, err, gorm.ErrPrimaryKeyRequired)
	// has one
	err = UserCols.AccountRel.Of(DB, &emptyUser).Delete(ctx, &user1.Account)
	AssertEqual(t, err, gorm.ErrPrimaryKeyRequired)
	// many to many
	err = UserCols.LanguagesRel.Of(DB, &emptyUser).Delete(ctx, elemPtrs(user1.Languages)...)
	AssertEqual(t, err, gorm.ErrPrimaryKeyRequired)
}

type (
	myType           string
	emptyQueryClause struct {
		Field *schema.Field
	}
)

func (myType) QueryClauses(f *schema.Field) []clause.Interface {
	return []clause.Interface{emptyQueryClause{Field: f}}
}

func (sd emptyQueryClause) Name() string {
	return "empty"
}

func (sd emptyQueryClause) Build(clause.Builder) {
}

func (sd emptyQueryClause) MergeClause(*clause.Clause) {
}

func (sd emptyQueryClause) ModifyStatement(stmt *gorm.Statement) {
	// do nothing
}

func TestAssociationEmptyQueryClause(t *testing.T) {
	type Organization struct {
		gorm.Model
		Name string
	}
	type Region struct {
		gorm.Model
		Name          string
		Organizations []Organization `gorm:"many2many:region_orgs;"`
	}
	type RegionOrg struct {
		RegionId       uint
		OrganizationId uint
		Empty          myType
	}
	ctx := context.Background()
	regionOrgs := gorm.RelMany(func(r *Region) *[]Organization { return &r.Organizations })
	if err := gorm.SetupJoinTable[Region, Organization, RegionOrg](DB, regionOrgs); err != nil {
		t.Fatalf("Failed to set up join table, got error: %s", err)
	}
	if err := DB.Migrator().DropTable(&Organization{}, &Region{}); err != nil {
		t.Fatalf("Failed to migrate, got error: %s", err)
	}
	if err := DB.AutoMigrate(&Organization{}, &Region{}); err != nil {
		t.Fatalf("Failed to migrate, got error: %v", err)
	}
	region := &Region{Name: "Region1"}
	if err := gorm.G[Region](DB).Create(ctx, region); err != nil {
		t.Fatalf("fail to create region %v", err)
	}

	if orgs, err := regionOrgs.Of(DB, &Region{}).Find(ctx); err != nil {
		t.Fatalf("fail to find region organizations %v", err)
	} else {
		AssertEqual(t, len(orgs), 0)
	}
}

type AssociationEmptyUser struct {
	ID   uint
	Name string
	Pets []AssociationEmptyPet
}

type AssociationEmptyPet struct {
	AssociationEmptyUserID *uint  `gorm:"uniqueIndex:uniq_user_id_name"`
	Name                   string `gorm:"uniqueIndex:uniq_user_id_name;size:256"`
}

func TestAssociationEmptyPrimaryKey(t *testing.T) {
	if DB.Dialector.Name() != "mysql" {
		t.Skip()
	}
	DB.Migrator().DropTable(&AssociationEmptyUser{}, &AssociationEmptyPet{})
	DB.AutoMigrate(&AssociationEmptyUser{}, &AssociationEmptyPet{})

	id := uint(100)
	user := AssociationEmptyUser{
		ID:   id,
		Name: "jinzhu",
		Pets: []AssociationEmptyPet{
			{AssociationEmptyUserID: &id, Name: "bar"},
			{AssociationEmptyUserID: &id, Name: "foo"},
		},
	}

	ctx := context.Background()
	err := gorm.G[AssociationEmptyUser](DB.Session(&gorm.Session{FullSaveAssociations: true})).Create(ctx, &user)
	if err != nil {
		t.Fatalf("Failed to create, got error: %v", err)
	}

	pets := gorm.RelMany(func(u *AssociationEmptyUser) *[]AssociationEmptyPet { return &u.Pets })
	result, err := gorm.G[AssociationEmptyUser](DB).Preload(pets.Preload()).Where(gorm.PK[AssociationEmptyUser](id)).First(ctx)
	if err != nil {
		t.Fatalf("Failed to find, got error: %v", err)
	}

	AssertEqual(t, result, user)
}

// Ensure appending many2many records built from column values (Relation.Create, which appends a map) works
func TestAssociationMany2ManyAppendMap(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("assoc_m2m_append_map", Config{})
	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	appendLanguage := func(code, name string) error {
		_, err := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).
			Set(UserCols.LanguagesRel.Create(LanguageCols.Code.Set(code), LanguageCols.Name.Set(name))).
			Update(ctx)
		return err
	}

	// Append single map
	if err := appendLanguage("am2m_map_1", "AppendMap1"); err != nil {
		t.Fatalf("append map: %v", err)
	}
	AssertAssociationCount(t, user, UserCols.LanguagesRel, 1, "after append 1 map")

	// Append more maps individually
	if err := appendLanguage("am2m_map_2", "AppendMap2"); err != nil {
		t.Fatalf("append map 2: %v", err)
	}
	if err := appendLanguage("am2m_map_3", "AppendMap3"); err != nil {
		t.Fatalf("append map 3: %v", err)
	}
	AssertAssociationCount(t, user, UserCols.LanguagesRel, 3, "after append 3 maps total")

	// Verify codes exist
	langs, err := UserCols.LanguagesRel.Of(DB, &user).Find(ctx)
	if err != nil {
		t.Fatalf("find languages: %v", err)
	}
	codeSet := map[string]bool{}
	for _, l := range langs {
		codeSet[l.Code] = true
	}
	for _, c := range []string{"am2m_map_1", "am2m_map_2", "am2m_map_3"} {
		if !codeSet[c] {
			t.Fatalf("expected language code %s present", c)
		}
	}
}

func TestAssociationMany2ManyReplaceMap(t *testing.T) {
	ctx := context.Background()
	user := *GetUser("assoc_m2m_replace_map", Config{})
	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	// Prime with one language
	if err := UserCols.LanguagesRel.Of(DB, &user).Append(ctx, &Language{Code: "prime", Name: "Prime"}); err != nil {
		t.Fatalf("prime append: %v", err)
	}
	AssertAssociationCount(t, user, UserCols.LanguagesRel, 1, "before replace")

	// Replace with a new map value
	if _, err := gorm.G[User](DB).Where(gorm.PK[User](user.ID)).
		Set(
			UserCols.LanguagesRel.Unlink(),
			UserCols.LanguagesRel.Create(LanguageCols.Code.Set("rm2m_map_1"), LanguageCols.Name.Set("ReplaceMap1")),
		).Update(ctx); err != nil {
		t.Fatalf("replace map: %v", err)
	}
	AssertAssociationCount(t, user, UserCols.LanguagesRel, 1, "after replace with 1 map")

	langs, err := UserCols.LanguagesRel.Of(DB, &user).Find(ctx)
	if err != nil {
		t.Fatalf("find languages after replace: %v", err)
	}
	if len(langs) != 1 || langs[0].Code != "rm2m_map_1" {
		t.Fatalf("expected only rm2m_map_1 after replace, got %+v", langs)
	}
}
