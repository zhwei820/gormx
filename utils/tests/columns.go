package tests

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// Typed columns and relations of the shared test models, for gorm.G queries.

var UserCols = struct {
	ID           gorm.Field[User, uint]
	CreatedAt    gorm.Field[User, time.Time]
	UpdatedAt    gorm.Field[User, time.Time]
	DeletedAt    gorm.Field[User, gorm.DeletedAt]
	Name         gorm.Field[User, string]
	Age          gorm.Field[User, uint]
	Birthday     gorm.Field[User, *time.Time]
	CompanyID    gorm.Field[User, *int]
	ManagerID    gorm.Field[User, *uint]
	Active       gorm.Field[User, bool]
	AccountRel   gorm.Relation[User, Account]
	PetsRel      gorm.Relation[User, Pet]
	NamedPetRel  gorm.Relation[User, Pet]
	ToysRel      gorm.Relation[User, Toy]
	ToolsRel     gorm.Relation[User, Tools]
	CompanyRel   gorm.Relation[User, Company]
	ManagerRel   gorm.Relation[User, User]
	TeamRel      gorm.Relation[User, User]
	LanguagesRel gorm.Relation[User, Language]
	FriendsRel   gorm.Relation[User, User]
}{
	gorm.Col(func(x *User) *uint { return &x.ID }),
	gorm.Col(func(x *User) *time.Time { return &x.CreatedAt }),
	gorm.Col(func(x *User) *time.Time { return &x.UpdatedAt }),
	gorm.Col(func(x *User) *gorm.DeletedAt { return &x.DeletedAt }),
	gorm.Col(func(x *User) *string { return &x.Name }),
	gorm.Col(func(x *User) *uint { return &x.Age }),
	gorm.Col(func(x *User) **time.Time { return &x.Birthday }),
	gorm.Col(func(x *User) **int { return &x.CompanyID }),
	gorm.Col(func(x *User) **uint { return &x.ManagerID }),
	gorm.Col(func(x *User) *bool { return &x.Active }),
	gorm.Rel(func(x *User) *Account { return &x.Account }),
	gorm.RelManyPtr(func(x *User) *[]*Pet { return &x.Pets }),
	gorm.RelPtr(func(x *User) **Pet { return &x.NamedPet }),
	gorm.RelMany(func(x *User) *[]Toy { return &x.Toys }),
	gorm.RelMany(func(x *User) *[]Tools { return &x.Tools }),
	gorm.Rel(func(x *User) *Company { return &x.Company }),
	gorm.RelPtr(func(x *User) **User { return &x.Manager }),
	gorm.RelMany(func(x *User) *[]User { return &x.Team }),
	gorm.RelMany(func(x *User) *[]Language { return &x.Languages }),
	gorm.RelManyPtr(func(x *User) *[]*User { return &x.Friends }),
}

var AccountCols = struct {
	ID     gorm.Field[Account, uint]
	UserID gorm.Field[Account, sql.NullInt64]
	Number gorm.Field[Account, string]
}{
	gorm.Col(func(x *Account) *uint { return &x.ID }),
	gorm.Col(func(x *Account) *sql.NullInt64 { return &x.UserID }),
	gorm.Col(func(x *Account) *string { return &x.Number }),
}

var PetCols = struct {
	ID     gorm.Field[Pet, uint]
	UserID gorm.Field[Pet, *uint]
	Name   gorm.Field[Pet, string]
	ToyRel gorm.Relation[Pet, Toy]
}{
	gorm.Col(func(x *Pet) *uint { return &x.ID }),
	gorm.Col(func(x *Pet) **uint { return &x.UserID }),
	gorm.Col(func(x *Pet) *string { return &x.Name }),
	gorm.Rel(func(x *Pet) *Toy { return &x.Toy }),
}

var ToyCols = struct {
	ID        gorm.Field[Toy, uint]
	Name      gorm.Field[Toy, string]
	OwnerID   gorm.Field[Toy, string]
	OwnerType gorm.Field[Toy, string]
}{
	gorm.Col(func(x *Toy) *uint { return &x.ID }),
	gorm.Col(func(x *Toy) *string { return &x.Name }),
	gorm.Col(func(x *Toy) *string { return &x.OwnerID }),
	gorm.Col(func(x *Toy) *string { return &x.OwnerType }),
}

var ToolsCols = struct {
	ID       gorm.Field[Tools, uint]
	Name     gorm.Field[Tools, string]
	CustomID gorm.Field[Tools, string]
	Type     gorm.Field[Tools, string]
}{
	gorm.Col(func(x *Tools) *uint { return &x.ID }),
	gorm.Col(func(x *Tools) *string { return &x.Name }),
	gorm.Col(func(x *Tools) *string { return &x.CustomID }),
	gorm.Col(func(x *Tools) *string { return &x.Type }),
}

var CompanyCols = struct {
	ID   gorm.Field[Company, int]
	Name gorm.Field[Company, string]
}{
	gorm.Col(func(x *Company) *int { return &x.ID }),
	gorm.Col(func(x *Company) *string { return &x.Name }),
}

var LanguageCols = struct {
	Code gorm.Field[Language, string]
	Name gorm.Field[Language, string]
}{
	gorm.Col(func(x *Language) *string { return &x.Code }),
	gorm.Col(func(x *Language) *string { return &x.Name }),
}

var CouponCols = struct {
	ID                  gorm.Field[Coupon, int]
	AmountOff           gorm.Field[Coupon, uint32]
	PercentOff          gorm.Field[Coupon, float32]
	AppliesToProductRel gorm.Relation[Coupon, CouponProduct]
}{
	gorm.Col(func(x *Coupon) *int { return &x.ID }),
	gorm.Col(func(x *Coupon) *uint32 { return &x.AmountOff }),
	gorm.Col(func(x *Coupon) *float32 { return &x.PercentOff }),
	gorm.RelManyPtr(func(x *Coupon) *[]*CouponProduct { return &x.AppliesToProduct }),
}

var CouponProductCols = struct {
	CouponId  gorm.Field[CouponProduct, int]
	ProductId gorm.Field[CouponProduct, string]
	Desc      gorm.Field[CouponProduct, string]
}{
	gorm.Col(func(x *CouponProduct) *int { return &x.CouponId }),
	gorm.Col(func(x *CouponProduct) *string { return &x.ProductId }),
	gorm.Col(func(x *CouponProduct) *string { return &x.Desc }),
}

var OrderCols = struct {
	ID        gorm.Field[Order, uint]
	Num       gorm.Field[Order, string]
	CouponID  gorm.Field[Order, string]
	CouponRel gorm.Relation[Order, Coupon]
}{
	gorm.Col(func(x *Order) *uint { return &x.ID }),
	gorm.Col(func(x *Order) *string { return &x.Num }),
	gorm.Col(func(x *Order) *string { return &x.CouponID }),
	gorm.RelPtr(func(x *Order) **Coupon { return &x.Coupon }),
}

var ParentCols = struct {
	ID          gorm.Field[Parent, uint]
	FavChildID  gorm.Field[Parent, uint]
	FavChildRel gorm.Relation[Parent, Child]
	ChildrenRel gorm.Relation[Parent, Child]
}{
	gorm.Col(func(x *Parent) *uint { return &x.ID }),
	gorm.Col(func(x *Parent) *uint { return &x.FavChildID }),
	gorm.RelPtr(func(x *Parent) **Child { return &x.FavChild }),
	gorm.RelManyPtr(func(x *Parent) *[]*Child { return &x.Children }),
}

var ChildCols = struct {
	ID        gorm.Field[Child, uint]
	Name      gorm.Field[Child, string]
	ParentID  gorm.Field[Child, *uint]
	ParentRel gorm.Relation[Child, Parent]
}{
	gorm.Col(func(x *Child) *uint { return &x.ID }),
	gorm.Col(func(x *Child) *string { return &x.Name }),
	gorm.Col(func(x *Child) **uint { return &x.ParentID }),
	gorm.RelPtr(func(x *Child) **Parent { return &x.Parent }),
}
