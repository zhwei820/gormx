package tests_test

import (
	"context"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func TestScan(t *testing.T) {
	ctx := context.Background()
	user1 := User{Name: "ScanUser1", Age: 1}
	user2 := User{Name: "ScanUser2", Age: 10}
	user3 := User{Name: "ScanUser3", Age: 20}
	gorm.G[User](DB).Save(ctx, &user1)
	gorm.G[User](DB).Save(ctx, &user2)
	gorm.G[User](DB).Save(ctx, &user3)

	type result struct {
		ID   uint
		Name string
		Age  int
	}

	users := gorm.G[User](DB).Table("users").Select(UserCols.ID.Column, UserCols.Name.Column, UserCols.Age.Column)

	res, _ := gorm.ScanInto[result](ctx, users.Where(UserCols.ID.Eq(user3.ID)))
	if res.ID != user3.ID || res.Name != user3.Name || res.Age != int(user3.Age) {
		t.Fatalf("Scan into struct should work, got %#v, should %#v", res, user3)
	}

	if resPointer, err := gorm.ScanInto[*result](ctx, users.Where(UserCols.ID.Eq(user3.ID))); err != nil {
		t.Fatalf("Failed to query with pointer of value, got error %v", err)
	} else if resPointer.ID != user3.ID || resPointer.Name != user3.Name || resPointer.Age != int(user3.Age) {
		t.Fatalf("Scan into struct should work, got %#v, should %#v", res, user3)
	}

	res, _ = gorm.ScanInto[result](ctx, users.Where(UserCols.ID.Eq(user2.ID)))
	if res.ID != user2.ID || res.Name != user2.Name || res.Age != int(user2.Age) {
		t.Fatalf("Scan into struct should work, got %#v, should %#v", res, user2)
	}

	res, _ = gorm.ScanInto[result](ctx, gorm.G[User](DB).Where(gorm.PK[User](user3.ID)).Select(UserCols.ID.Column, UserCols.Name.Column, UserCols.Age.Column))
	if res.ID != user3.ID || res.Name != user3.Name || res.Age != int(user3.Age) {
		t.Fatalf("Scan into struct should work, got %#v, should %#v", res, user3)
	}

	doubleAgeRes, err := gorm.ScanInto[*result](ctx, gorm.G[User](DB).Table("users").SelectRaw("age + age as age").Where(UserCols.ID.Eq(user3.ID)))
	if err != nil {
		t.Errorf("Scan to pointer of pointer")
	}

	if doubleAgeRes.Age != int(res.Age)*2 {
		t.Errorf("Scan double age as age, expect: %v, got %v", res.Age*2, doubleAgeRes.Age)
	}

	results, _ := gorm.ScanInto[[]result](ctx, gorm.G[User](DB).Table("users").Select(UserCols.Name.Column, UserCols.Age.Column).Where(UserCols.ID.In(user2.ID, user3.ID)))

	sort.Slice(results, func(i, j int) bool {
		return strings.Compare(results[i].Name, results[j].Name) <= -1
	})

	if len(results) != 2 || results[0].Name != user2.Name || results[1].Name != user3.Name {
		t.Errorf("Scan into struct map, got %#v", results)
	}

	type ID uint64
	var id ID
	DB.Raw("select id from users where id = ?", user2.ID).Scan(&id)
	if uint(id) != user2.ID {
		t.Errorf("Failed to scan to customized data type")
	}
}

func TestScanRows(t *testing.T) {
	ctx := context.Background()
	user1 := User{Name: "ScanRowsUser1", Age: 1}
	user2 := User{Name: "ScanRowsUser2", Age: 10}
	user3 := User{Name: "ScanRowsUser3", Age: 20}
	gorm.G[User](DB).Save(ctx, &user1)
	gorm.G[User](DB).Save(ctx, &user2)
	gorm.G[User](DB).Save(ctx, &user3)

	user2Or3 := gorm.G[User](DB).Table("users").Where(gorm.Or(UserCols.Name.Eq(user2.Name), UserCols.Name.Eq(user3.Name)))

	rows, err := user2Or3.Select(UserCols.Name.Column, UserCols.Age.Column).Rows(ctx)
	if err != nil {
		t.Fatalf("No error should happen, got %v", err)
	}
	defer rows.Close()

	type Result struct {
		Name string
		Age  int
	}

	var results []Result
	for rows.Next() {
		var result Result
		if err := DB.ScanRows(rows, &result); err != nil {
			t.Errorf("should get no error, but got %v", err)
		}
		results = append(results, result)
	}

	sort.Slice(results, func(i, j int) bool {
		return strings.Compare(results[i].Name, results[j].Name) <= -1
	})

	if !reflect.DeepEqual(results, []Result{{Name: "ScanRowsUser2", Age: 10}, {Name: "ScanRowsUser3", Age: 20}}) {
		t.Errorf("Should find expected results, got %+v", results)
	}

	if ages, err := gorm.ScanInto[int](ctx, user2Or3.SelectRaw("SUM(age)")); err != nil || ages != 30 {
		t.Fatalf("failed to scan ages, got error %v, ages: %v", err, ages)
	}

	if name, err := gorm.ScanInto[string](ctx, gorm.G[User](DB).Table("users").Where(UserCols.Name.Eq(user2.Name)).Select(UserCols.Name.Column)); err != nil || name != user2.Name {
		t.Fatalf("failed to scan name, got error %v, name: %v", err, name)
	}
}

func TestScanRowsNullValuesScanToFieldDefault(t *testing.T) {
	ctx := context.Background()
	gorm.G[User](DB).Save(ctx, &User{})

	rows, err := gorm.G[User](DB).Table("users").
		SelectRaw(`
			NULL AS bool_field,
			NULL AS int_field,
			NULL AS int8_field,
			NULL AS int16_field,
			NULL AS int32_field,
			NULL AS int64_field,
			NULL AS uint_field,
			NULL AS uint8_field,
			NULL AS uint16_field,
			NULL AS uint32_field,
			NULL AS uint64_field,
			NULL AS float32_field,
			NULL AS float64_field,
			NULL AS string_field,
			NULL AS time_field,
			NULL AS time_ptr_field,
			NULL AS embedded_int_field,
			NULL AS nested_embedded_int_field,
			NULL AS embedded_ptr_int_field
        `).Rows(ctx)
	if err != nil {
		t.Fatalf("No error should happen, got %v", err)
	}
	defer rows.Close()

	type NestedEmbeddedStruct struct {
		NestedEmbeddedIntField            int
		NestedEmbeddedIntFieldWithDefault int `gorm:"default:2"`
	}

	type EmbeddedStruct struct {
		EmbeddedIntField     int
		NestedEmbeddedStruct `gorm:"embedded"`
	}

	type EmbeddedPtrStruct struct {
		EmbeddedPtrIntField   int
		*NestedEmbeddedStruct `gorm:"embedded"`
	}

	type Result struct {
		BoolField          bool
		IntField           int
		Int8Field          int8
		Int16Field         int16
		Int32Field         int32
		Int64Field         int64
		UIntField          uint
		UInt8Field         uint8
		UInt16Field        uint16
		UInt32Field        uint32
		UInt64Field        uint64
		Float32Field       float32
		Float64Field       float64
		StringField        string
		TimeField          time.Time
		TimePtrField       *time.Time
		EmbeddedStruct     `gorm:"embedded"`
		*EmbeddedPtrStruct `gorm:"embedded"`
	}

	currTime := time.Now()
	reusedVar := Result{
		BoolField:         true,
		IntField:          1,
		Int8Field:         1,
		Int16Field:        1,
		Int32Field:        1,
		Int64Field:        1,
		UIntField:         1,
		UInt8Field:        1,
		UInt16Field:       1,
		UInt32Field:       1,
		UInt64Field:       1,
		Float32Field:      1.1,
		Float64Field:      1.1,
		StringField:       "hello",
		TimeField:         currTime,
		TimePtrField:      &currTime,
		EmbeddedStruct:    EmbeddedStruct{EmbeddedIntField: 1, NestedEmbeddedStruct: NestedEmbeddedStruct{NestedEmbeddedIntField: 1, NestedEmbeddedIntFieldWithDefault: 2}},
		EmbeddedPtrStruct: &EmbeddedPtrStruct{EmbeddedPtrIntField: 1, NestedEmbeddedStruct: &NestedEmbeddedStruct{NestedEmbeddedIntField: 1, NestedEmbeddedIntFieldWithDefault: 2}},
	}

	for rows.Next() {
		if err := DB.ScanRows(rows, &reusedVar); err != nil {
			t.Errorf("should get no error, but got %v", err)
		}
	}

	if !reflect.DeepEqual(reusedVar, Result{}) {
		t.Errorf("Should find zero values in struct fields, got %+v\n", reusedVar)
	}
}

func TestScanToEmbedded(t *testing.T) {
	ctx := context.Background()
	// Same tables as the package-level Person, Address and PersonAddress of joins_table_test.go,
	// declared here so this test does not depend on that file or on it running first.
	type Person struct {
		ID        int
		Name      string
		DeletedAt gorm.DeletedAt
	}
	type Address struct {
		ID   uint
		Name string
	}
	type PersonAddress struct {
		PersonID  int
		AddressID int
		CreatedAt time.Time
		DeletedAt gorm.DeletedAt
	}
	type PersonAddressInfo struct {
		Person  *Person  `gorm:"embedded"`
		Address *Address `gorm:"embedded"`
	}
	if err := DB.AutoMigrate(&Person{}, &Address{}, &PersonAddress{}); err != nil {
		t.Fatalf("Failed to migrate, got %v", err)
	}

	person1 := Person{Name: "person 1"}
	person2 := Person{Name: "person 2"}
	gorm.G[Person](DB).Save(ctx, &person1)
	gorm.G[Person](DB).Save(ctx, &person2)

	address1 := Address{Name: "address 1"}
	address2 := Address{Name: "address 2"}
	gorm.G[Address](DB).Save(ctx, &address1)
	gorm.G[Address](DB).Save(ctx, &address2)

	gorm.G[PersonAddress](DB).Create(ctx, &PersonAddress{PersonID: person1.ID, AddressID: int(address1.ID)})
	gorm.G[PersonAddress](DB).Create(ctx, &PersonAddress{PersonID: person1.ID, AddressID: int(address2.ID)})
	gorm.G[PersonAddress](DB).Create(ctx, &PersonAddress{PersonID: person2.ID, AddressID: int(address1.ID)})

	personAddressInfoList, err := gorm.ScanAs[*PersonAddressInfo](ctx, gorm.G[PersonAddressInfo](DB).SelectRaw("people.*, addresses.*").
		Table("people").
		JoinRaw("inner join person_addresses on people.id = person_addresses.person_id").
		JoinRaw("inner join addresses on person_addresses.address_id = addresses.id"))
	if err != nil {
		t.Errorf("Failed to run join query, got error: %v", err)
	}

	personMatched := false
	addressMatched := false

	for _, info := range personAddressInfoList {
		if info.Person == nil {
			t.Fatalf("Failed, expected not nil, got person nil")
		}
		if info.Address == nil {
			t.Fatalf("Failed, expected not nil, got address nil")
		}
		if info.Person.ID == person1.ID {
			personMatched = true
			if info.Person.Name != person1.Name {
				t.Errorf("Failed, expected %v, got %v", person1.Name, info.Person.Name)
			}
		}
		if info.Address.ID == address1.ID {
			addressMatched = true
			if info.Address.Name != address1.Name {
				t.Errorf("Failed, expected %v, got %v", address1.Name, info.Address.Name)
			}
		}
	}

	if !personMatched {
		t.Errorf("Failed, no person matched")
	}
	if !addressMatched {
		t.Errorf("Failed, no address matched")
	}

	personDupField, err := gorm.G[Person](DB).SelectRaw("people.id, people.*").Where(gorm.PK[Person](person1.ID)).First(ctx)
	if err != nil {
		t.Errorf("Failed to run join query, got error: %v", err)
	}
	AssertEqual(t, person1, personDupField)

	user := User{
		Name: "TestScanToEmbedded_1",
		Manager: &User{
			Name:    "TestScanToEmbedded_1_m1",
			Manager: &User{Name: "TestScanToEmbedded_1_m1_m1"},
		},
	}
	gorm.G[User](DB).Create(ctx, &user)

	type UserScan struct {
		ID        uint
		Name      string
		ManagerID *uint
	}
	var user2 UserScan
	err = DB.Raw("SELECT * FROM users INNER JOIN users Manager ON users.manager_id = Manager.id WHERE users.id = ?", user.ID).Scan(&user2).Error
	AssertEqual(t, err, nil)
}
