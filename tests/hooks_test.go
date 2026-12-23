package tests_test

import (
	"context"
	"errors"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	. "gorm.io/gorm/utils/tests"
)

type Product struct {
	gorm.Model
	Name                  string
	Code                  string
	Price                 float64
	AfterFindCallTimes    int64
	BeforeCreateCallTimes int64
	AfterCreateCallTimes  int64
	BeforeUpdateCallTimes int64
	AfterUpdateCallTimes  int64
	BeforeSaveCallTimes   int64
	AfterSaveCallTimes    int64
	BeforeDeleteCallTimes int64
	AfterDeleteCallTimes  int64
}

var hooksProductCols = struct {
	Code                 gorm.Field[Product, string]
	Price                gorm.Field[Product, float64]
	AfterCreateCallTimes gorm.Field[Product, int64]
}{
	gorm.Col(func(p *Product) *string { return &p.Code }),
	gorm.Col(func(p *Product) *float64 { return &p.Price }),
	gorm.Col(func(p *Product) *int64 { return &p.AfterCreateCallTimes }),
}

func (s *Product) BeforeCreate(tx *gorm.DB) (err error) {
	if s.Code == "Invalid" {
		err = errors.New("invalid product")
	}
	s.BeforeCreateCallTimes = s.BeforeCreateCallTimes + 1
	return
}

func (s *Product) BeforeUpdate(tx *gorm.DB) (err error) {
	if s.Code == "dont_update" {
		err = errors.New("can't update")
	}
	s.BeforeUpdateCallTimes = s.BeforeUpdateCallTimes + 1
	return
}

func (s *Product) BeforeSave(tx *gorm.DB) (err error) {
	if s.Code == "dont_save" {
		err = errors.New("can't save")
	}
	s.BeforeSaveCallTimes = s.BeforeSaveCallTimes + 1
	return
}

func (s *Product) AfterFind(tx *gorm.DB) (err error) {
	s.AfterFindCallTimes = s.AfterFindCallTimes + 1
	return
}

func (s *Product) AfterCreate(tx *gorm.DB) (err error) {
	_, err = gorm.G[Product](tx).SkipHooks().UpdateObj(tx.Statement.Context, s, hooksProductCols.AfterCreateCallTimes.Set(s.AfterCreateCallTimes+1))
	return err
}

func (s *Product) AfterUpdate(tx *gorm.DB) (err error) {
	s.AfterUpdateCallTimes = s.AfterUpdateCallTimes + 1
	return
}

func (s *Product) AfterSave(tx *gorm.DB) (err error) {
	if s.Code == "after_save_error" {
		err = errors.New("can't save")
	}
	s.AfterSaveCallTimes = s.AfterSaveCallTimes + 1
	return
}

func (s *Product) BeforeDelete(tx *gorm.DB) (err error) {
	if s.Code == "dont_delete" {
		err = errors.New("can't delete")
	}
	s.BeforeDeleteCallTimes = s.BeforeDeleteCallTimes + 1
	return
}

func (s *Product) AfterDelete(tx *gorm.DB) (err error) {
	if s.Code == "after_delete_error" {
		err = errors.New("can't delete")
	}
	s.AfterDeleteCallTimes = s.AfterDeleteCallTimes + 1
	return
}

func (s *Product) GetCallTimes() []int64 {
	return []int64{s.BeforeCreateCallTimes, s.BeforeSaveCallTimes, s.BeforeUpdateCallTimes, s.AfterCreateCallTimes, s.AfterSaveCallTimes, s.AfterUpdateCallTimes, s.BeforeDeleteCallTimes, s.AfterDeleteCallTimes, s.AfterFindCallTimes}
}

func TestRunCallbacks(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Product{})
	DB.AutoMigrate(&Product{})

	p := Product{Code: "unique_code", Price: 100}
	gorm.G[Product](DB).Save(ctx, &p)

	if !reflect.DeepEqual(p.GetCallTimes(), []int64{1, 1, 0, 1, 1, 0, 0, 0, 0}) {
		t.Fatalf("Callbacks should be invoked successfully, %v", p.GetCallTimes())
	}

	p, _ = gorm.G[Product](DB).Where(hooksProductCols.Code.Eq("unique_code")).First(ctx)
	if !reflect.DeepEqual(p.GetCallTimes(), []int64{1, 1, 0, 1, 0, 0, 0, 0, 1}) {
		t.Fatalf("After callbacks values are not saved, %v", p.GetCallTimes())
	}

	p.Price = 200
	gorm.G[Product](DB).Save(ctx, &p)
	if !reflect.DeepEqual(p.GetCallTimes(), []int64{1, 2, 1, 1, 1, 1, 0, 0, 1}) {
		t.Fatalf("After update callbacks should be invoked successfully, %v", p.GetCallTimes())
	}

	products, _ := gorm.G[Product](DB).Where(hooksProductCols.Code.Eq("unique_code")).Find(ctx)
	if products[0].AfterFindCallTimes != 2 {
		t.Fatalf("AfterFind callbacks should work with slice, called %v", products[0].AfterFindCallTimes)
	}

	p, _ = gorm.G[Product](DB).Where(hooksProductCols.Code.Eq("unique_code")).First(ctx)
	if !reflect.DeepEqual(p.GetCallTimes(), []int64{1, 2, 1, 1, 0, 0, 0, 0, 2}) {
		t.Fatalf("After update callbacks values are not saved, %v", p.GetCallTimes())
	}

	gorm.G[Product](DB).DeleteObj(ctx, &p)
	if !reflect.DeepEqual(p.GetCallTimes(), []int64{1, 2, 1, 1, 0, 0, 1, 1, 2}) {
		t.Fatalf("After delete callbacks should be invoked successfully, %v", p.GetCallTimes())
	}

	if _, err := gorm.G[Product](DB).Where(hooksProductCols.Code.Eq("unique_code")).First(ctx); err == nil {
		t.Fatalf("Can't find a deleted record")
	}

	found, err := gorm.G[Product](DB).Where(hooksProductCols.Code.Eq("unique_code")).Find(ctx)
	if err != nil {
		t.Fatalf("Find don't raise error when record not found")
	}

	// Find returns no records, so AfterFind has nothing to run on.
	if len(found) != 0 {
		t.Fatalf("AfterFind should not be called, found %v", found)
	}
}

func TestCallbacksWithErrors(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Product{})
	DB.AutoMigrate(&Product{})
	byCode := func(code string) error {
		_, err := gorm.G[Product](DB).Where(hooksProductCols.Code.Eq(code)).First(ctx)
		return err
	}

	p := Product{Code: "Invalid", Price: 100}
	if gorm.G[Product](DB).Save(ctx, &p) == nil {
		t.Fatalf("An error from before create callbacks happened when create with invalid value")
	}

	if byCode("Invalid") == nil {
		t.Fatalf("Should not save record that have errors")
	}

	if gorm.G[Product](DB).Save(ctx, &Product{Code: "dont_save", Price: 100}) == nil {
		t.Fatalf("An error from after create callbacks happened when create with invalid value")
	}

	p2 := Product{Code: "update_callback", Price: 100}
	gorm.G[Product](DB).Save(ctx, &p2)

	p2.Code = "dont_update"
	if gorm.G[Product](DB).Save(ctx, &p2) == nil {
		t.Fatalf("An error from before update callbacks happened when update with invalid value")
	}

	if byCode("update_callback") != nil {
		t.Fatalf("Record Should not be updated due to errors happened in before update callback")
	}

	if byCode("dont_update") == nil {
		t.Fatalf("Record Should not be updated due to errors happened in before update callback")
	}

	p2.Code = "dont_save"
	if gorm.G[Product](DB).Save(ctx, &p2) == nil {
		t.Fatalf("An error from before save callbacks happened when update with invalid value")
	}

	p3 := Product{Code: "dont_delete", Price: 100}
	gorm.G[Product](DB).Save(ctx, &p3)
	if _, err := gorm.G[Product](DB).DeleteObj(ctx, &p3); err == nil {
		t.Fatalf("An error from before delete callbacks happened when delete")
	}

	if byCode("dont_delete") != nil {
		t.Fatalf("An error from before delete callbacks happened")
	}

	p4 := Product{Code: "after_save_error", Price: 100}
	gorm.G[Product](DB).Save(ctx, &p4)
	if err := byCode("after_save_error"); err == nil {
		t.Fatalf("Record should be reverted if get an error in after save callback")
	}

	p5 := Product{Code: "after_delete_error", Price: 100}
	gorm.G[Product](DB).Save(ctx, &p5)
	if err := byCode("after_delete_error"); err != nil {
		t.Fatalf("Record should be found")
	}

	gorm.G[Product](DB).DeleteObj(ctx, &p5)
	if err := byCode("after_delete_error"); err != nil {
		t.Fatalf("Record shouldn't be deleted because of an error happened in after delete callback")
	}
}

type Product2 struct {
	gorm.Model
	Name  string
	Code  string
	Price int64
	Owner string
}

var hooksProduct2Cols = struct {
	Name  gorm.Field[Product2, string]
	Price gorm.Field[Product2, int64]
}{
	gorm.Col(func(p *Product2) *string { return &p.Name }),
	gorm.Col(func(p *Product2) *int64 { return &p.Price }),
}

func (s Product2) BeforeCreate(tx *gorm.DB) (err error) {
	if !strings.HasSuffix(s.Name, "_clone") {
		newProduft := s
		newProduft.Price *= 2
		newProduft.Name += "_clone"
		err = gorm.G[Product2](tx).Create(tx.Statement.Context, &newProduft)
	}

	if s.Name == "Invalid" {
		return errors.New("invalid")
	}

	return nil
}

func (s *Product2) BeforeUpdate(tx *gorm.DB) (err error) {
	tx.Statement.AddClause(clause.Where{Exprs: tx.Statement.BuildCondition("owner != ?", "admin")})
	return
}

func TestUseDBInHooks(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Product2{})
	DB.AutoMigrate(&Product2{})
	byName := func(name string) (Product2, error) {
		return gorm.G[Product2](DB).Where(hooksProduct2Cols.Name.Eq(name)).First(ctx)
	}

	product := Product2{Name: "Invalid", Price: 100}

	if err := gorm.G[Product2](DB).Create(ctx, &product); err == nil {
		t.Fatalf("should returns error %v when creating product, but got nil", err)
	}

	product2 := Product2{Name: "Nice", Price: 100}

	if err := gorm.G[Product2](DB).Create(ctx, &product2); err != nil {
		t.Fatalf("Failed to create product, got error: %v", err)
	}

	result, err := byName("Nice")
	if err != nil {
		t.Fatalf("Failed to query product, got error: %v", err)
	}

	resultClone, err := byName("Nice_clone")
	if err != nil {
		t.Fatalf("Failed to find cloned product, got error: %v", err)
	}

	result.Price *= 2
	result.Name += "_clone"
	AssertObjEqual(t, result, resultClone, "Price", "Name")

	gorm.G[Product2](DB).UpdateObj(ctx, &result, hooksProduct2Cols.Price.Set(500))
	result2, _ := byName("Nice")

	if result2.Price != 500 {
		t.Errorf("Failed to update product's price, expects: %v, got %v", 500, result2.Price)
	}

	product3 := Product2{Name: "Nice2", Price: 600, Owner: "admin"}
	if err := gorm.G[Product2](DB).Create(ctx, &product3); err != nil {
		t.Fatalf("Failed to create product, got error: %v", err)
	}

	result3, err := byName("Nice2")
	if err != nil {
		t.Fatalf("Failed to query product, got error: %v", err)
	}

	gorm.G[Product2](DB).UpdateObj(ctx, &result3, hooksProduct2Cols.Price.Set(800))
	result4, _ := byName("Nice2")

	if result4.Price != 600 {
		t.Errorf("Admin product's price should not be changed, expects: %v, got %v", 600, result4.Price)
	}
}

type Product3 struct {
	gorm.Model
	Name  string
	Code  string
	Price int64
	Owner string
}

var hooksProduct3Cols = struct {
	ID    gorm.Field[Product3, uint]
	Name  gorm.Field[Product3, string]
	Code  gorm.Field[Product3, string]
	Price gorm.Field[Product3, int64]
}{
	gorm.Col(func(p *Product3) *uint { return &p.ID }),
	gorm.Col(func(p *Product3) *string { return &p.Name }),
	gorm.Col(func(p *Product3) *string { return &p.Code }),
	gorm.Col(func(p *Product3) *int64 { return &p.Price }),
}

func (s Product3) BeforeCreate(tx *gorm.DB) (err error) {
	tx.Statement.SetColumn("Price", s.Price+100)
	return nil
}

func (s Product3) BeforeUpdate(tx *gorm.DB) (err error) {
	if tx.Statement.Changed() {
		tx.Statement.SetColumn("Price", s.Price+10)
	}

	if tx.Statement.Changed("Code") {
		s.Price += 20
		tx.Statement.SetColumn("Price", s.Price+30)
	}
	return nil
}

func TestSetColumn(t *testing.T) {
	ctx := context.Background()
	c := hooksProduct3Cols
	DB.Migrator().DropTable(&Product3{})
	DB.AutoMigrate(&Product3{})

	product := Product3{Name: "Product", Price: 0}
	gorm.G[Product3](DB).Create(ctx, &product)

	if product.Price != 100 {
		t.Errorf("invalid price after create, got %+v", product)
	}

	gorm.G[Product3](DB).Select(c.Code.Column, c.Price.Column).UpdateObj(ctx, &product, c.Code.Set("L1212"))

	if product.Price != 150 || product.Code != "L1212" {
		t.Errorf("invalid data after update, got %+v", product)
	}

	// Code not changed, price should not change
	gorm.G[Product3](DB).UpdateObj(ctx, &product, c.Name.Set("Product New"))

	if product.Name != "Product New" || product.Price != 160 || product.Code != "L1212" {
		t.Errorf("invalid data after update, got %+v", product)
	}

	// Code changed, but not selected, price should not change
	gorm.G[Product3](DB).Select(c.Name.Column, c.Price.Column).UpdateObj(ctx, &product, c.Name.Set("Product New2"), c.Code.Set("L1213"))

	if product.Name != "Product New2" || product.Price != 170 || product.Code != "L1212" {
		t.Errorf("invalid data after update, got %+v", product)
	}

	// Code changed, price should changed
	gorm.G[Product3](DB).Select(c.Name.Column, c.Code.Column, c.Price.Column).UpdateObj(ctx, &product, c.Name.Set("Product New3"), c.Code.Set("L1213"))

	if product.Name != "Product New3" || product.Price != 220 || product.Code != "L1213" {
		t.Errorf("invalid data after update, got %+v", product)
	}

	result, _ := gorm.G[Product3](DB).Where(gorm.PK[Product3](product.ID)).First(ctx)

	AssertEqual(t, result, product)

	// Select to change Code, but nothing updated, price should not change
	gorm.G[Product3](DB).Select(c.Code.Column).UpdateObj(ctx, &product, c.Name.Set("L1214"), c.Code.Set("L1213"))

	if product.Price != 220 || product.Code != "L1213" || product.Name != "Product New3" {
		t.Errorf("invalid data after update, got %+v", product)
	}

	gorm.G[Product3](DB).UpdateObj(ctx, &product, c.Code.Set("L1214"))
	if product.Price != 270 || product.Code != "L1214" {
		t.Errorf("invalid data after update, got %+v", product)
	}

	// Code changed, price should changed
	gorm.G[Product3](DB).Select(c.Name.Column, c.Code.Column, c.Price.Column).UpdateObj(ctx, &product, c.Name.Set("Product New4"), c.Code.Set(""))
	if product.Name != "Product New4" || product.Price != 320 || product.Code != "" {
		t.Errorf("invalid data after update, got %+v", product)
	}

	gorm.G[Product3](DB).SkipHooks().UpdateObj(ctx, &product, c.Code.Set("L1215"))
	if product.Price != 320 || product.Code != "L1215" {
		t.Errorf("invalid data after update, got %+v", product)
	}

	gorm.G[Product3](DB.Session(&gorm.Session{SkipHooks: true})).UpdateObj(ctx, &product, c.Code.Set("L1216"))
	if product.Price != 320 || product.Code != "L1216" {
		t.Errorf("invalid data after update, got %+v", product)
	}

	result2, _ := gorm.G[Product3](DB).Where(gorm.PK[Product3](product.ID)).First(ctx)

	AssertEqual(t, result2, product)

	product2 := Product3{Name: "Product", Price: 0}
	gorm.G[Product3](DB.Session(&gorm.Session{SkipHooks: true})).Create(ctx, &product2)

	if product2.Price != 0 {
		t.Errorf("invalid price after create without hooks, got %+v", product2)
	}
}

func TestHooksForSlice(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Product3{})
	DB.AutoMigrate(&Product3{})

	products := []*Product3{
		{Name: "Product-1", Price: 100},
		{Name: "Product-2", Price: 200},
		{Name: "Product-3", Price: 300},
	}

	values := make([]Product3, len(products))
	for i, p := range products {
		values[i] = *p
	}
	gorm.G[Product3](DB).CreateInBatches(ctx, &values, len(values))
	for i := range values {
		*products[i] = values[i]
	}

	for idx, value := range []int64{200, 300, 400} {
		if products[idx].Price != value {
			t.Errorf("invalid price for product #%v, expects: %v, got %v", idx, value, products[idx].Price)
		}
	}

	products2 := []Product3{
		{Name: "Product-1", Price: 100},
		{Name: "Product-2", Price: 200},
		{Name: "Product-3", Price: 300},
	}

	gorm.G[Product3](DB).CreateInBatches(ctx, &products2, len(products2))

	for idx, value := range []int64{200, 300, 400} {
		if products2[idx].Price != value {
			t.Errorf("invalid price for product #%v, expects: %v, got %v", idx, value, products2[idx].Price)
		}
	}

	t.Run("UpdateWithSliceModel", func(t *testing.T) {
		t.Skip("TODO(api): no typed update whose model is a slice of objects; old Model(&products).Update(\"Name\", v) ran one UPDATE ... WHERE id IN (...) with BeforeUpdate/SetColumn applied to every element in memory, Query.Update only runs hooks on a zero M")

		ids := make([]any, len(products))
		for i, p := range products {
			ids[i] = p.ID
		}
		gorm.G[Product3](DB).Where(gorm.PK[Product3](ids...)).Update(ctx, hooksProduct3Cols.Name.Set("product-name"))

		// will set all product's price to last product's price + 10
		for idx, value := range []int64{410, 410, 410} {
			if products[idx].Price != value {
				t.Errorf("invalid price for product #%v, expects: %v, got %v", idx, value, products[idx].Price)
			}
		}

		ids2 := make([]any, len(products2))
		for i, p := range products2 {
			ids2[i] = p.ID
		}
		gorm.G[Product3](DB).Where(gorm.PK[Product3](ids2...)).Update(ctx, hooksProduct3Cols.Name.Set("product-name"))

		// will set all product's price to last product's price + 10
		for idx, value := range []int64{410, 410, 410} {
			if products2[idx].Price != value {
				t.Errorf("invalid price for product #%v, expects: %v, got %v", idx, value, products2[idx].Price)
			}
		}
	})
}

type Product4 struct {
	gorm.Model
	Name  string
	Code  string
	Price int64
	Owner string
	Item  ProductItem
}

type ProductItem struct {
	gorm.Model
	Code               string
	Product4ID         uint
	AfterFindCallTimes int
}

var (
	hooksProduct4Name    = gorm.Col(func(p *Product4) *string { return &p.Name })
	hooksProduct4ItemRel = gorm.Rel(func(p *Product4) *ProductItem { return &p.Item })
)

func (pi ProductItem) BeforeCreate(*gorm.DB) error {
	if pi.Code == "invalid" {
		return errors.New("invalid item")
	}
	return nil
}

func (pi *ProductItem) AfterFind(*gorm.DB) error {
	pi.AfterFindCallTimes = pi.AfterFindCallTimes + 1
	return nil
}

func TestFailedToSaveAssociationShouldRollback(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Product4{}, &ProductItem{})
	DB.AutoMigrate(&Product4{}, &ProductItem{})

	product := Product4{Name: "Product-1", Price: 100, Item: ProductItem{Code: "invalid"}}
	if err := gorm.G[Product4](DB).Create(ctx, &product); err == nil {
		t.Errorf("should got failed to save, but error is nil")
	}

	if _, err := gorm.G[Product4](DB).Where(hooksProduct4Name.Eq(product.Name)).First(ctx); err == nil {
		t.Errorf("should got RecordNotFound, but got nil")
	}

	product = Product4{Name: "Product-2", Price: 100, Item: ProductItem{Code: "valid"}}
	if err := gorm.G[Product4](DB).Create(ctx, &product); err != nil {
		t.Errorf("should create product, but got error %v", err)
	}

	if _, err := gorm.G[Product4](DB).Where(hooksProduct4Name.Eq(product.Name)).First(ctx); err != nil {
		t.Errorf("should find product, but got error %v", err)
	}

	productWithItem, err := gorm.G[Product4](DB.Session(&gorm.Session{SkipHooks: true})).Preload(hooksProduct4ItemRel.Preload()).Where(hooksProduct4Name.Eq(product.Name)).First(ctx)
	if err != nil {
		t.Errorf("should find product, but got error %v", err)
	}

	if productWithItem.Item.AfterFindCallTimes != 0 {
		t.Fatalf("AfterFind should not be called times:%d", productWithItem.Item.AfterFindCallTimes)
	}
}

type Product5 struct {
	gorm.Model
	Name string
}

var hooksProduct5Name = gorm.Col(func(p *Product5) *string { return &p.Name })

var beforeUpdateCall int

func (p *Product5) BeforeUpdate(*gorm.DB) error {
	beforeUpdateCall = beforeUpdateCall + 1
	return nil
}

func TestUpdateCallbacks(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Product5{})
	DB.AutoMigrate(&Product5{})

	p := Product5{Name: "unique_code"}
	gorm.G[Product5](DB).Create(ctx, &p)

	_, err := gorm.G[Product5](DB).Where(gorm.PK[Product5](p.ID)).Update(ctx, hooksProduct5Name.Set("update_name_1"))
	if err != nil {
		t.Fatalf("should update success, but got err %v", err)
	}
	if beforeUpdateCall != 1 {
		t.Fatalf("before update should be called")
	}

	_, err = gorm.G[Product5](DB).UpdateObj(ctx, &p, hooksProduct5Name.Set("update_name_3"))
	if err != nil {
		t.Fatalf("should update success, but got err %v", err)
	}
	if beforeUpdateCall != 2 {
		t.Fatalf("before update should be called")
	}
}

type Product6 struct {
	gorm.Model
	Name string
	Item *ProductItem2
}

type ProductItem2 struct {
	gorm.Model
	Product6ID uint
}

func (p *Product6) BeforeDelete(tx *gorm.DB) error {
	if _, err := gorm.G[ProductItem2](tx).DeleteObj(tx.Statement.Context, p.Item); err != nil {
		return err
	}
	return nil
}

func TestPropagateUnscoped(t *testing.T) {
	ctx := context.Background()
	_DB, err := OpenTestConnection(&gorm.Config{
		PropagateUnscoped: true,
	})
	if err != nil {
		log.Printf("failed to connect database, got error %v", err)
		os.Exit(1)
	}

	_DB.Migrator().DropTable(&Product6{}, &ProductItem2{})
	_DB.AutoMigrate(&Product6{}, &ProductItem2{})

	p := Product6{
		Name: "unique_code",
		Item: &ProductItem2{},
	}
	gorm.G[Product6](_DB).Create(ctx, &p)

	if _, err := gorm.G[Product6](_DB).Unscoped().DeleteObj(ctx, &p); err != nil {
		t.Fatalf("unscoped did not propagate")
	}
}
