package tests_test

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	. "gorm.io/gorm/utils/tests"
)

type SerializerStruct struct {
	gorm.Model
	Name                   []byte                 `gorm:"json"`
	Roles                  Roles                  `gorm:"serializer:json"`
	Roles2                 *Roles                 `gorm:"serializer:json"`
	Roles3                 *Roles                 `gorm:"serializer:json;not null"`
	Contracts              map[string]interface{} `gorm:"serializer:json"`
	JobInfo                Job                    `gorm:"type:bytes;serializer:gob"`
	CreatedTime            int64                  `gorm:"serializer:unixtime;type:datetime"` // store time in db, use int as field type
	UpdatedTime            *int64                 `gorm:"serializer:unixtime;type:datetime"` // store time in db, use int as field type
	CustomSerializerString string                 `gorm:"serializer:custom"`
	EncryptedString        EncryptedString
}

type SerializerPostgresStruct struct {
	gorm.Model
	Name                   []byte                 `gorm:"json"`
	Roles                  Roles                  `gorm:"serializer:json"`
	Roles2                 *Roles                 `gorm:"serializer:json"`
	Roles3                 *Roles                 `gorm:"serializer:json;not null"`
	Contracts              map[string]interface{} `gorm:"serializer:json"`
	JobInfo                Job                    `gorm:"type:bytes;serializer:gob"`
	CreatedTime            int64                  `gorm:"serializer:unixtime;type:timestamptz"` // store time in db, use int as field type
	UpdatedTime            *int64                 `gorm:"serializer:unixtime;type:timestamptz"` // store time in db, use int as field type
	CustomSerializerString string                 `gorm:"serializer:custom"`
	EncryptedString        EncryptedString
}

func (*SerializerPostgresStruct) TableName() string { return "serializer_structs" }

func adaptorSerializerModel(s *SerializerStruct) interface{} {
	if DB.Dialector.Name() == "postgres" || DB.Dialector.Name() == "gaussdb" {
		sps := SerializerPostgresStruct(*s)
		return &sps
	}
	return s
}

type Roles []string

type Job struct {
	Title    string
	Number   int
	Location string
	IsIntern bool
}

type EncryptedString string

func (es *EncryptedString) Scan(ctx context.Context, field *schema.Field, dst reflect.Value, dbValue interface{}) (err error) {
	switch value := dbValue.(type) {
	case []byte:
		*es = EncryptedString(bytes.TrimPrefix(value, []byte("hello")))
	case string:
		*es = EncryptedString(strings.TrimPrefix(value, "hello"))
	default:
		return fmt.Errorf("unsupported data %#v", dbValue)
	}
	return nil
}

func (es EncryptedString) Value(ctx context.Context, field *schema.Field, dst reflect.Value, fieldValue interface{}) (interface{}, error) {
	return "hello" + string(es), nil
}

type CustomSerializer struct {
	prefix []byte
}

func NewCustomSerializer(prefix string) *CustomSerializer {
	return &CustomSerializer{prefix: []byte(prefix)}
}

func (c *CustomSerializer) Scan(ctx context.Context, field *schema.Field, dst reflect.Value, dbValue interface{}) (err error) {
	switch value := dbValue.(type) {
	case []byte:
		err = field.Set(ctx, dst, bytes.TrimPrefix(value, c.prefix))
	case string:
		err = field.Set(ctx, dst, strings.TrimPrefix(value, string(c.prefix)))
	default:
		err = fmt.Errorf("unsupported data %#v", dbValue)
	}
	return err
}

func (c *CustomSerializer) Value(ctx context.Context, field *schema.Field, dst reflect.Value, fieldValue interface{}) (interface{}, error) {
	return fmt.Sprintf("%s%s", c.prefix, fieldValue), nil
}

var (
	serializerName                   = gorm.Col(func(s *SerializerStruct) *[]byte { return &s.Name })
	serializerRoles                  = gorm.Col(func(s *SerializerStruct) *Roles { return &s.Roles })
	serializerContracts              = gorm.Col(func(s *SerializerStruct) *map[string]interface{} { return &s.Contracts })
	serializerJobInfo                = gorm.Col(func(s *SerializerStruct) *Job { return &s.JobInfo })
	serializerCreatedTime            = gorm.Col(func(s *SerializerStruct) *int64 { return &s.CreatedTime })
	serializerCustomSerializerString = gorm.Col(func(s *SerializerStruct) *string { return &s.CustomSerializerString })
	serializerEncryptedString        = gorm.Col(func(s *SerializerStruct) *EncryptedString { return &s.EncryptedString })
)

func TestSerializer(t *testing.T) {
	schema.RegisterSerializer("custom", NewCustomSerializer("hello"))
	DB.Migrator().DropTable(adaptorSerializerModel(&SerializerStruct{}))
	if err := DB.Migrator().AutoMigrate(adaptorSerializerModel(&SerializerStruct{})); err != nil {
		t.Fatalf("no error should happen when migrate scanner, valuer struct, got error %v", err)
	}

	createdAt := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Unix()

	data := SerializerStruct{
		Name:            []byte("jinzhu"),
		Roles:           []string{"r1", "r2"},
		Contracts:       map[string]interface{}{"name": "jinzhu", "age": 10},
		EncryptedString: EncryptedString("pass"),
		CreatedTime:     createdAt.Unix(),
		UpdatedTime:     &updatedAt,
		JobInfo: Job{
			Title:    "programmer",
			Number:   9920,
			Location: "Kenmawr",
			IsIntern: false,
		},
		CustomSerializerString: "world",
	}

	ctx := context.Background()
	if err := gorm.G[SerializerStruct](DB).Create(ctx, &data); err != nil {
		t.Fatalf("failed to create data, got error %v", err)
	}

	result, err := gorm.G[SerializerStruct](DB).WhereRaw("roles2 IS NULL AND roles3 = ?", "").Where(gorm.PK[SerializerStruct](data.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to query data, got error %v", err)
	}

	AssertEqual(t, result, data)

	if _, err := gorm.G[SerializerStruct](DB).UpdateObj(ctx, &result, serializerRoles.SetExpr("?", "")); err != nil {
		t.Fatalf("failed to update data's roles, got error %v", err)
	}

	if _, err := gorm.G[SerializerStruct](DB).Where(gorm.PK[SerializerStruct](data.ID)).First(ctx); err != nil {
		t.Fatalf("failed to query data, got error %v", err)
	}
}

func TestSerializerTypedConditionsAndSets(t *testing.T) {
	schema.RegisterSerializer("custom", NewCustomSerializer("hello"))
	DB.Migrator().DropTable(adaptorSerializerModel(&SerializerStruct{}))
	if err := DB.Migrator().AutoMigrate(adaptorSerializerModel(&SerializerStruct{})); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	ctx := context.Background()
	job := Job{Title: "programmer", Number: 9920, Location: "Kenmawr"}
	data := SerializerStruct{Name: []byte("typed"), EncryptedString: "pass", JobInfo: job, CustomSerializerString: "world"}
	if err := gorm.G[SerializerStruct](DB).Create(ctx, &data); err != nil {
		t.Fatalf("create: %v", err)
	}

	for name, cond := range map[string]gorm.Cond[SerializerStruct]{
		"Eq encrypted": serializerEncryptedString.Eq("pass"),
		"In encrypted": serializerEncryptedString.In("nope", "pass"),
		"Eq json":      serializerJobInfo.Eq(job),
		"Eq custom":    serializerCustomSerializerString.Eq("world"),
	} {
		if got, err := gorm.G[SerializerStruct](DB).Where(cond).First(ctx); err != nil || got.ID != data.ID {
			t.Errorf("%s: should find the row through the serialized value, got %v (err %v)", name, got.ID, err)
		}
	}

	job.Title = "manager"
	if _, err := gorm.G[SerializerStruct](DB).Where(gorm.PK[SerializerStruct](data.ID)).Update(ctx,
		serializerEncryptedString.Set("secret"), serializerJobInfo.Set(job)); err != nil {
		t.Fatalf("update: %v", err)
	}
	var raw string
	DB.Raw("SELECT encrypted_string FROM serializer_structs WHERE id = ?", data.ID).Scan(&raw)
	if raw != "hellosecret" {
		t.Errorf("Set should write the serialized value, got %q", raw)
	}
	got, err := gorm.G[SerializerStruct](DB).Where(gorm.PK[SerializerStruct](data.ID)).First(ctx)
	if err != nil || got.EncryptedString != "secret" || got.JobInfo.Title != "manager" {
		t.Errorf("should read back the updated values, got %+v (err %v)", got, err)
	}
}

func TestSerializerZeroValue(t *testing.T) {
	schema.RegisterSerializer("custom", NewCustomSerializer("hello"))
	DB.Migrator().DropTable(adaptorSerializerModel(&SerializerStruct{}))
	if err := DB.Migrator().AutoMigrate(adaptorSerializerModel(&SerializerStruct{})); err != nil {
		t.Fatalf("no error should happen when migrate scanner, valuer struct, got error %v", err)
	}

	data := SerializerStruct{}

	ctx := context.Background()
	if err := gorm.G[SerializerStruct](DB).Create(ctx, &data); err != nil {
		t.Fatalf("failed to create data, got error %v", err)
	}

	result, err := gorm.G[SerializerStruct](DB).Where(gorm.PK[SerializerStruct](data.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to query data, got error %v", err)
	}

	AssertEqual(t, result, data)

	if _, err := gorm.G[SerializerStruct](DB).UpdateObj(ctx, &result, serializerRoles.SetExpr("?", "")); err != nil {
		t.Fatalf("failed to update data's roles, got error %v", err)
	}

	if _, err := gorm.G[SerializerStruct](DB).Where(gorm.PK[SerializerStruct](data.ID)).First(ctx); err != nil {
		t.Fatalf("failed to query data, got error %v", err)
	}
}

func TestSerializerAssignFirstOrCreate(t *testing.T) {
	schema.RegisterSerializer("custom", NewCustomSerializer("hello"))
	DB.Migrator().DropTable(adaptorSerializerModel(&SerializerStruct{}))
	if err := DB.Migrator().AutoMigrate(adaptorSerializerModel(&SerializerStruct{})); err != nil {
		t.Fatalf("no error should happen when migrate scanner, valuer struct, got error %v", err)
	}

	createdAt := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	data := SerializerStruct{
		Name:            []byte("ag9920"),
		Roles:           []string{"r1", "r2"},
		Contracts:       map[string]interface{}{"name": "jing1", "age": 11},
		EncryptedString: EncryptedString("pass"),
		CreatedTime:     createdAt.Unix(),
		JobInfo: Job{
			Title:    "programmer",
			Number:   9920,
			Location: "Shadyside",
			IsIntern: false,
		},
		CustomSerializerString: "world",
	}

	// the non-zero fields of data, as the old Assign(data) used them
	assignData := func() []gorm.Assign[SerializerStruct] {
		return []gorm.Assign[SerializerStruct]{
			serializerName.Set(data.Name),
			serializerRoles.Set(data.Roles),
			serializerContracts.Set(data.Contracts),
			serializerJobInfo.Set(data.JobInfo),
			serializerCreatedTime.Set(data.CreatedTime),
			serializerCustomSerializerString.Set(data.CustomSerializerString),
			serializerEncryptedString.Set(data.EncryptedString),
		}
	}

	ctx := context.Background()
	// first time insert record
	out, err := gorm.G[SerializerStruct](DB).FirstOrCreate(ctx, nil, assignData())
	if err != nil {
		t.Fatalf("failed to FirstOrCreate Assigned data, got error %v", err)
	}

	result, err := gorm.G[SerializerStruct](DB).Where(gorm.PK[SerializerStruct](out.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to query data, got error %v", err)
	}
	AssertEqual(t, result, out)

	// update record
	data.Roles = append(data.Roles, "r3")
	data.JobInfo.Location = "Gates Hillman Complex"
	if out, err = gorm.G[SerializerStruct](DB).FirstOrCreate(ctx, nil, assignData()); err != nil {
		t.Fatalf("failed to FirstOrCreate Assigned data, got error %v", err)
	}
	if result, err = gorm.G[SerializerStruct](DB).Where(gorm.PK[SerializerStruct](out.ID)).First(ctx); err != nil {
		t.Fatalf("failed to query data, got error %v", err)
	}

	AssertEqual(t, result.Roles, data.Roles)
	AssertEqual(t, result.JobInfo.Location, data.JobInfo.Location)
}

// Test for: panic when serializer field with any type is nil
func TestSerializerWithAnyType(t *testing.T) {
	type ProductWithAny struct {
		gorm.Model
		Name string
		Data any `gorm:"serializer:json"`
	}

	DB.Migrator().DropTable(&ProductWithAny{})
	if err := DB.AutoMigrate(&ProductWithAny{}); err != nil {
		t.Fatalf("failed to migrate ProductWithAny, got error %v", err)
	}

	// Test creating record with nil any field
	ctx := context.Background()
	product := ProductWithAny{Name: "Product 1"}
	if err := gorm.G[ProductWithAny](DB).Create(ctx, &product); err != nil {
		t.Fatalf("failed to create product with nil any field, got error %v", err)
	}

	// Test updating/saving record with nil any field (should not panic)
	product.Name = "Product 1 (Updated)"
	if err := gorm.G[ProductWithAny](DB).Save(ctx, &product); err != nil {
		t.Fatalf("failed to save product with nil any field, got error %v", err)
	}

	// Verify the record was saved correctly
	result, err := gorm.G[ProductWithAny](DB).Where(gorm.PK[ProductWithAny](product.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to query product, got error %v", err)
	}

	if result.Name != "Product 1 (Updated)" {
		t.Errorf("expected name to be 'Product 1 (Updated)', got %s", result.Name)
	}

	if result.Data != nil {
		t.Errorf("expected Data to be nil, got %v", result.Data)
	}

	// Test with non-nil value
	dataValue := map[string]interface{}{"key": "value"}
	product2 := ProductWithAny{Name: "Product 2", Data: dataValue}
	if err := gorm.G[ProductWithAny](DB).Create(ctx, &product2); err != nil {
		t.Fatalf("failed to create product with non-nil any field, got error %v", err)
	}

	result2, err := gorm.G[ProductWithAny](DB).Where(gorm.PK[ProductWithAny](product2.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to query product2, got error %v", err)
	}

	if result2.Data == nil {
		t.Error("expected Data to be non-nil")
	}
}
