package tests_test

import (
	"context"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Person struct {
	ID        int
	Name      string
	Addresses []Address `gorm:"many2many:person_addresses;"`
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

var personAddresses = gorm.RelMany(func(p *Person) *[]Address { return &p.Addresses })

func TestOverrideJoinTable(t *testing.T) {
	ctx := context.Background()
	DB.Migrator().DropTable(&Person{}, &Address{}, &PersonAddress{})

	if err := gorm.SetupJoinTable[Person, Address, PersonAddress](DB, personAddresses); err != nil {
		t.Fatalf("Failed to setup join table for person, got error %v", err)
	}

	if err := DB.AutoMigrate(&Person{}, &Address{}); err != nil {
		t.Fatalf("Failed to migrate, got %v", err)
	}

	address1 := Address{Name: "address 1"}
	address2 := Address{Name: "address 2"}
	person := Person{Name: "person", Addresses: []Address{address1, address2}}
	gorm.G[Person](DB).Create(ctx, &person)

	if addresses1, err := personAddresses.Of(DB, &person).Find(ctx); err != nil || len(addresses1) != 2 {
		t.Fatalf("Failed to find address, got error %v, length: %v", err, len(addresses1))
	}

	if err := personAddresses.Of(DB, &person).Delete(ctx, &person.Addresses[0]); err != nil {
		t.Fatalf("Failed to delete address, got error %v", err)
	}

	if len(person.Addresses) != 1 {
		t.Fatalf("Should have one address left")
	}

	if found, err := gorm.G[PersonAddress](DB).WhereRaw("person_id = ?", person.ID).Find(ctx); err != nil || len(found) != 1 {
		t.Fatalf("Should found one address")
	}

	if addresses2, err := personAddresses.Of(DB, &person).Find(ctx); err != nil || len(addresses2) != 1 {
		t.Fatalf("Failed to find address, got error %v, length: %v", err, len(addresses2))
	}

	if count, _ := personAddresses.Of(DB, &person).Count(ctx); count != 1 {
		t.Fatalf("Should found one address")
	}

	if addresses3, err := personAddresses.Of(DB, &person).Unscoped().Find(ctx); err != nil || len(addresses3) != 2 {
		t.Fatalf("Failed to find address, got error %v, length: %v", err, len(addresses3))
	}

	if found, err := gorm.G[PersonAddress](DB).Unscoped().WhereRaw("person_id = ?", person.ID).Find(ctx); err != nil || len(found) != 2 {
		t.Fatalf("Should found soft deleted addresses with unscoped")
	}

	if count, _ := personAddresses.Of(DB, &person).Unscoped().Count(ctx); count != 2 {
		t.Fatalf("Should found soft deleted addresses with unscoped")
	}

	personAddresses.Of(DB, &person).Clear(ctx)

	if count, _ := personAddresses.Of(DB, &person).Count(ctx); count != 0 {
		t.Fatalf("Should deleted all addresses")
	}

	if count, _ := personAddresses.Of(DB, &person).Unscoped().Count(ctx); count != 2 {
		t.Fatalf("Should found soft deleted addresses with unscoped")
	}

	personAddresses.Of(DB, &person).Unscoped().Clear(ctx)

	if count, _ := personAddresses.Of(DB, &person).Unscoped().Count(ctx); count != 0 {
		t.Fatalf("address should be deleted when clear with unscoped")
	}

	address2_1 := Address{Name: "address 2-1"}
	address2_2 := Address{Name: "address 2-2"}
	person2 := Person{Name: "person_2", Addresses: []Address{address2_1, address2_2}}
	gorm.G[Person](DB).Create(ctx, &person2)
	if _, err := gorm.G[Person](DB).SelectRaw(clause.Associations).DeleteObj(ctx, &person2); err != nil {
		t.Fatalf("failed to delete person, got error: %v", err)
	}

	if count, _ := personAddresses.Of(DB, &person2).Unscoped().Count(ctx); count != 2 {
		t.Errorf("person's addresses expects 2, got %v", count)
	}

	if count, _ := personAddresses.Of(DB, &person2).Count(ctx); count != 0 {
		t.Errorf("person's addresses expects 2, got %v", count)
	}
}
