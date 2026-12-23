package tests_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"sort"
	"sync/atomic"
	"testing"

	"gorm.io/gorm"
)

func toJSONString(v interface{}) []byte {
	r, _ := json.Marshal(v)
	return r
}

func preloadSuitPtrs[T any](values []T) []*T {
	ptrs := make([]*T, len(values))
	for i := range values {
		ptrs[i] = &values[i]
	}
	return ptrs
}

func TestNestedPreload1(t *testing.T) {
	type (
		Level1 struct {
			ID       uint
			Value    string
			Level2ID uint
		}
		Level2 struct {
			ID       uint
			Level1   Level1
			Level3ID uint
		}
		Level3 struct {
			ID     uint
			Name   string
			Level2 Level2
		}
	)
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	ctx := context.Background()
	level2 := gorm.Rel(func(l *Level3) *Level2 { return &l.Level2 })
	level2Level1 := gorm.Then(level2, gorm.Rel(func(l *Level2) *Level1 { return &l.Level1 }))

	want := Level3{Level2: Level2{Level1: Level1{Value: "value"}}}
	if err := gorm.G[Level3](DB).Create(ctx, &want); err != nil {
		t.Error(err)
	}

	got, err := gorm.G[Level3](DB).Preload(level2.Preload(), level2Level1.Preload()).First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}

	if _, err := gorm.G[Level3](DB).Preload(level2.Preload(), level2Level1.Preload()).WhereRaw("name = ?", "not_found").First(ctx); err != gorm.ErrRecordNotFound {
		t.Error(err)
	}
}

func TestNestedPreload2(t *testing.T) {
	type (
		Level1 struct {
			ID       uint
			Value    string
			Level2ID uint
		}
		Level2 struct {
			ID       uint
			Level1s  []*Level1
			Level3ID uint
		}
		Level3 struct {
			ID      uint
			Name    string
			Level2s []Level2
		}
	)
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := Level3{
		Level2s: []Level2{
			{
				Level1s: []*Level1{
					{Value: "value1"},
					{Value: "value2"},
				},
			},
			{
				Level1s: []*Level1{
					{Value: "value3"},
				},
			},
		},
	}
	ctx := context.Background()
	if err := gorm.G[Level3](DB).Create(ctx, &want); err != nil {
		t.Error(err)
	}

	level2sLevel1s := gorm.Then(gorm.RelMany(func(l *Level3) *[]Level2 { return &l.Level2s }), gorm.RelManyPtr(func(l *Level2) *[]*Level1 { return &l.Level1s }))
	got, err := gorm.G[Level3](DB).Preload(level2sLevel1s.Preload()).First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

func TestNestedPreload3(t *testing.T) {
	type (
		Level1 struct {
			ID       uint
			Value    string
			Level2ID uint
		}
		Level2 struct {
			ID       uint
			Level1   Level1
			Level3ID uint
		}
		Level3 struct {
			Name    string
			ID      uint
			Level2s []Level2
		}
	)
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := Level3{
		Level2s: []Level2{
			{Level1: Level1{Value: "value1"}},
			{Level1: Level1{Value: "value2"}},
		},
	}
	ctx := context.Background()
	if err := gorm.G[Level3](DB).Create(ctx, &want); err != nil {
		t.Error(err)
	}

	level2sLevel1 := gorm.Then(gorm.RelMany(func(l *Level3) *[]Level2 { return &l.Level2s }), gorm.Rel(func(l *Level2) *Level1 { return &l.Level1 }))
	got, err := gorm.G[Level3](DB).Preload(level2sLevel1.Preload()).First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

func TestNestedPreload4(t *testing.T) {
	type (
		Level1 struct {
			ID       uint
			Value    string
			Level2ID uint
		}
		Level2 struct {
			ID       uint
			Level1s  []Level1
			Level3ID uint
		}
		Level3 struct {
			ID     uint
			Name   string
			Level2 Level2
		}
	)
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := Level3{
		Level2: Level2{
			Level1s: []Level1{
				{Value: "value1"},
				{Value: "value2"},
			},
		},
	}
	ctx := context.Background()
	if err := gorm.G[Level3](DB).Create(ctx, &want); err != nil {
		t.Error(err)
	}

	level2Level1s := gorm.Then(gorm.Rel(func(l *Level3) *Level2 { return &l.Level2 }), gorm.RelMany(func(l *Level2) *[]Level1 { return &l.Level1s }))
	got, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload()).First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

// Slice: []Level3
func TestNestedPreload5(t *testing.T) {
	type (
		Level1 struct {
			ID       uint
			Value    string
			Level2ID uint
		}
		Level2 struct {
			ID       uint
			Level1   Level1
			Level3ID uint
		}
		Level3 struct {
			ID     uint
			Name   string
			Level2 Level2
		}
	)
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := make([]Level3, 2)
	want[0] = Level3{Level2: Level2{Level1: Level1{Value: "value"}}}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[0]); err != nil {
		t.Error(err)
	}
	want[1] = Level3{Level2: Level2{Level1: Level1{Value: "value2"}}}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[1]); err != nil {
		t.Error(err)
	}

	level2 := gorm.Rel(func(l *Level3) *Level2 { return &l.Level2 })
	level2Level1 := gorm.Then(level2, gorm.Rel(func(l *Level2) *Level1 { return &l.Level1 }))
	got, err := gorm.G[Level3](DB).Preload(level2.Preload(), level2Level1.Preload()).Find(context.Background())
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

func TestNestedPreload6(t *testing.T) {
	type (
		Level1 struct {
			ID       uint
			Value    string
			Level2ID uint
		}
		Level2 struct {
			ID       uint
			Level1s  []Level1
			Level3ID uint
		}
		Level3 struct {
			ID      uint
			Name    string
			Level2s []Level2
		}
	)
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := make([]Level3, 2)
	want[0] = Level3{
		Level2s: []Level2{
			{
				Level1s: []Level1{
					{Value: "value1"},
					{Value: "value2"},
				},
			},
			{
				Level1s: []Level1{
					{Value: "value3"},
				},
			},
		},
	}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[0]); err != nil {
		t.Error(err)
	}

	want[1] = Level3{
		Level2s: []Level2{
			{
				Level1s: []Level1{
					{Value: "value3"},
					{Value: "value4"},
				},
			},
			{
				Level1s: []Level1{
					{Value: "value5"},
				},
			},
		},
	}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[1]); err != nil {
		t.Error(err)
	}

	level2sLevel1s := gorm.Then(gorm.RelMany(func(l *Level3) *[]Level2 { return &l.Level2s }), gorm.RelMany(func(l *Level2) *[]Level1 { return &l.Level1s }))
	got, err := gorm.G[Level3](DB).Preload(level2sLevel1s.Preload()).Find(context.Background())
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

func TestNestedPreload7(t *testing.T) {
	type (
		Level1 struct {
			ID       uint
			Value    string
			Level2ID uint
		}
		Level2 struct {
			ID       uint
			Level1   Level1
			Level3ID uint
		}
		Level3 struct {
			ID      uint
			Name    string
			Level2s []Level2
		}
	)
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := make([]Level3, 2)
	want[0] = Level3{
		Level2s: []Level2{
			{Level1: Level1{Value: "value1"}},
			{Level1: Level1{Value: "value2"}},
		},
	}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[0]); err != nil {
		t.Error(err)
	}

	want[1] = Level3{
		Level2s: []Level2{
			{Level1: Level1{Value: "value3"}},
			{Level1: Level1{Value: "value4"}},
		},
	}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[1]); err != nil {
		t.Error(err)
	}

	level2sLevel1 := gorm.Then(gorm.RelMany(func(l *Level3) *[]Level2 { return &l.Level2s }), gorm.Rel(func(l *Level2) *Level1 { return &l.Level1 }))
	got, err := gorm.G[Level3](DB).Preload(level2sLevel1.Preload()).Find(context.Background())
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

func TestNestedPreload8(t *testing.T) {
	type (
		Level1 struct {
			ID       uint
			Value    string
			Level2ID uint
		}
		Level2 struct {
			ID       uint
			Level1s  []Level1
			Level3ID uint
		}
		Level3 struct {
			ID     uint
			Name   string
			Level2 Level2
		}
	)
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := make([]Level3, 2)
	want[0] = Level3{
		Level2: Level2{
			Level1s: []Level1{
				{Value: "value1"},
				{Value: "value2"},
			},
		},
	}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[0]); err != nil {
		t.Error(err)
	}
	want[1] = Level3{
		Level2: Level2{
			Level1s: []Level1{
				{Value: "value3"},
				{Value: "value4"},
			},
		},
	}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[1]); err != nil {
		t.Error(err)
	}

	level2Level1s := gorm.Then(gorm.Rel(func(l *Level3) *Level2 { return &l.Level2 }), gorm.RelMany(func(l *Level2) *[]Level1 { return &l.Level1s }))
	got, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload()).Find(context.Background())
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

func TestNestedPreload9(t *testing.T) {
	type (
		Level0 struct {
			ID       uint
			Value    string
			Level1ID uint
		}
		Level1 struct {
			ID         uint
			Value      string
			Level2ID   *uint
			Level2_1ID *uint
			Level0s    []Level0 `json:",omitempty"`
		}
		Level2 struct {
			ID       uint
			Level1s  []Level1
			Level3ID uint
		}
		Level2_1 struct {
			ID       uint
			Level1s  []Level1 `json:",omitempty"`
			Level3ID uint
		}
		Level3 struct {
			ID       uint
			Name     string
			Level2   Level2
			Level2_1 Level2_1
		}
	)
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{}, &Level2_1{}, &Level0{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}, &Level2_1{}, &Level0{}); err != nil {
		t.Error(err)
	}

	want := make([]Level3, 2)
	want[0] = Level3{
		Level2: Level2{
			Level1s: []Level1{
				{Value: "value1"},
				{Value: "value2"},
			},
		},
		Level2_1: Level2_1{
			Level1s: []Level1{
				{
					Value:   "value1-1",
					Level0s: []Level0{{Value: "Level0-1"}},
				},
				{
					Value:   "value2-2",
					Level0s: []Level0{{Value: "Level0-2"}},
				},
			},
		},
	}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[0]); err != nil {
		t.Error(err)
	}
	want[1] = Level3{
		Level2: Level2{
			Level1s: []Level1{
				{Value: "value3"},
				{Value: "value4"},
			},
		},
		Level2_1: Level2_1{
			Level1s: []Level1{
				{
					Value:   "value3-3",
					Level0s: []Level0{},
				},
				{
					Value:   "value4-4",
					Level0s: []Level0{},
				},
			},
		},
	}
	if err := gorm.G[Level3](DB).Create(context.Background(), &want[1]); err != nil {
		t.Error(err)
	}

	level2 := gorm.Rel(func(l *Level3) *Level2 { return &l.Level2 })
	level2_1 := gorm.Rel(func(l *Level3) *Level2_1 { return &l.Level2_1 })
	level2_1Level1s := gorm.Then(level2_1, gorm.RelMany(func(l *Level2_1) *[]Level1 { return &l.Level1s }))
	got, err := gorm.G[Level3](DB).Preload(
		level2.Preload(),
		gorm.Then(level2, gorm.RelMany(func(l *Level2) *[]Level1 { return &l.Level1s })).Preload(),
		level2_1.Preload(),
		level2_1Level1s.Preload(),
		gorm.Then(level2_1Level1s, gorm.RelMany(func(l *Level1) *[]Level0 { return &l.Level0s })).Preload(),
	).Find(context.Background())
	if err != nil {
		t.Error(err)
	}

	if string(toJSONString(got)) != string(toJSONString(want)) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

type LevelA1 struct {
	ID    uint
	Value string
}

type LevelA2 struct {
	ID       uint
	Value    string
	LevelA3s []*LevelA3 `json:",omitempty"`
}

type LevelA3 struct {
	ID        uint
	Value     string
	LevelA1ID sql.NullInt64
	LevelA1   *LevelA1
	LevelA2ID sql.NullInt64
	LevelA2   *LevelA2
}

func TestNestedPreload10(t *testing.T) {
	DB.Migrator().DropTable(&LevelA3{}, &LevelA2{}, &LevelA1{})
	if err := DB.AutoMigrate(&LevelA1{}, &LevelA2{}, &LevelA3{}); err != nil {
		t.Error(err)
	}

	ctx := context.Background()
	levelA1 := &LevelA1{Value: "foo"}
	if err := gorm.G[LevelA1](DB).Save(ctx, levelA1); err != nil {
		t.Error(err)
	}

	want := []*LevelA2{
		{
			Value: "bar",
			LevelA3s: []*LevelA3{
				{
					Value:   "qux",
					LevelA1: levelA1,
				},
			},
		},
		{
			Value:    "bar 2",
			LevelA3s: []*LevelA3{},
		},
	}
	for _, levelA2 := range want {
		if err := gorm.G[LevelA2](DB).Save(ctx, levelA2); err != nil {
			t.Error(err)
		}
	}

	levelA3sLevelA1 := gorm.Then(gorm.RelManyPtr(func(l *LevelA2) *[]*LevelA3 { return &l.LevelA3s }), gorm.RelPtr(func(l *LevelA3) **LevelA1 { return &l.LevelA1 }))
	found, err := gorm.G[LevelA2](DB).Preload(levelA3sLevelA1.Preload()).Find(ctx)
	if err != nil {
		t.Error(err)
	}
	got := preloadSuitPtrs(found)

	if !reflect.DeepEqual(toJSONString(got), toJSONString(want)) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

type LevelB1 struct {
	ID       uint
	Value    string
	LevelB3s []*LevelB3
}

type LevelB2 struct {
	ID    uint
	Value string
}

type LevelB3 struct {
	ID        uint
	Value     string
	LevelB1ID sql.NullInt64
	LevelB1   *LevelB1
	LevelB2s  []*LevelB2 `gorm:"many2many:levelb1_levelb3_levelb2s" json:",omitempty"`
}

func TestNestedPreload11(t *testing.T) {
	DB.Migrator().DropTable(&LevelB3{}, &LevelB2{}, &LevelB1{})
	if err := DB.AutoMigrate(&LevelB1{}, &LevelB2{}, &LevelB3{}); err != nil {
		t.Error(err)
	}

	ctx := context.Background()
	levelB1 := &LevelB1{Value: "foo"}
	if err := gorm.G[LevelB1](DB).Create(ctx, levelB1); err != nil {
		t.Error(err)
	}

	levelB3 := &LevelB3{
		Value:     "bar",
		LevelB1ID: sql.NullInt64{Valid: true, Int64: int64(levelB1.ID)},
		LevelB2s:  []*LevelB2{},
	}
	if err := gorm.G[LevelB3](DB).Create(ctx, levelB3); err != nil {
		t.Error(err)
	}
	levelB1.LevelB3s = []*LevelB3{levelB3}

	want := []*LevelB1{levelB1}
	levelB3sLevelB2s := gorm.Then(gorm.RelManyPtr(func(l *LevelB1) *[]*LevelB3 { return &l.LevelB3s }), gorm.RelManyPtr(func(l *LevelB3) *[]*LevelB2 { return &l.LevelB2s }))
	found, err := gorm.G[LevelB1](DB).Preload(levelB3sLevelB2s.Preload()).Find(ctx)
	if err != nil {
		t.Error(err)
	}
	got := preloadSuitPtrs(found)

	if !reflect.DeepEqual(toJSONString(got), toJSONString(want)) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

type LevelC1 struct {
	ID        uint
	Value     string
	LevelC2ID uint
}

type LevelC2 struct {
	ID      uint
	Value   string
	LevelC1 LevelC1
}

type LevelC3 struct {
	ID        uint
	Value     string
	LevelC2ID uint
	LevelC2   LevelC2
}

func TestNestedPreload12(t *testing.T) {
	DB.Migrator().DropTable(&LevelC3{}, &LevelC2{}, &LevelC1{})
	if err := DB.AutoMigrate(&LevelC1{}, &LevelC2{}, &LevelC3{}); err != nil {
		t.Error(err)
	}

	level2 := LevelC2{
		Value: "c2",
		LevelC1: LevelC1{
			Value: "c1",
		},
	}
	ctx := context.Background()
	gorm.G[LevelC2](DB).Create(ctx, &level2)

	want := []LevelC3{
		{
			Value:   "c3-1",
			LevelC2: level2,
		}, {
			Value:   "c3-2",
			LevelC2: level2,
		},
	}

	for i := range want {
		if err := gorm.G[LevelC3](DB).Create(ctx, &want[i]); err != nil {
			t.Error(err)
		}
	}

	levelC2 := gorm.Rel(func(l *LevelC3) *LevelC2 { return &l.LevelC2 })
	levelC2LevelC1 := gorm.Then(levelC2, gorm.Rel(func(l *LevelC2) *LevelC1 { return &l.LevelC1 }))
	got, err := gorm.G[LevelC3](DB).Preload(levelC2.Preload(), levelC2LevelC1.Preload()).Find(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

func TestManyToManyPreloadWithMultiPrimaryKeys(t *testing.T) {
	if name := DB.Dialector.Name(); name == "sqlite" || name == "sqlserver" {
		t.Skip("skip sqlite, sqlserver due to it doesn't support multiple primary keys with auto increment")
	}

	if name := DB.Dialector.Name(); name == "mysql" {
		t.Skip("skip mysql due to it only allow unique constraint matching given keys")
	}

	type (
		Level1 struct {
			ID           uint   `gorm:"primary_key;"`
			LanguageCode string `gorm:"primary_key"`
			Value        string
		}
		Level2 struct {
			ID           uint   `gorm:"primary_key;"`
			LanguageCode string `gorm:"primary_key"`
			Value        string
			Level1s      []Level1 `gorm:"many2many:levels;"`
		}
	)

	DB.Migrator().DropTable(&Level2{}, &Level1{})
	DB.Migrator().DropTable("levels")

	if err := DB.AutoMigrate(&Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := Level2{Value: "Bob", LanguageCode: "ru", Level1s: []Level1{
		{Value: "ru", LanguageCode: "ru"},
		{Value: "en", LanguageCode: "en"},
	}}
	ctx := context.Background()
	if err := gorm.G[Level2](DB).Save(ctx, &want); err != nil {
		t.Error(err)
	}

	want2 := Level2{Value: "Tom", LanguageCode: "zh", Level1s: []Level1{
		{Value: "zh", LanguageCode: "zh"},
		{Value: "de", LanguageCode: "de"},
	}}
	if err := gorm.G[Level2](DB).Save(ctx, &want2); err != nil {
		t.Error(err)
	}

	level1s := gorm.RelMany(func(l *Level2) *[]Level1 { return &l.Level1s })
	got, err := gorm.G[Level2](DB).Preload(level1s.Preload()).WhereRaw("value = ?", "Bob").First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}

	got2, err := gorm.G[Level2](DB).Preload(level1s.Preload()).WhereRaw("value = ?", "Tom").First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got2, want2) {
		t.Errorf("got %s; want %s", toJSONString(got2), toJSONString(want2))
	}

	got3, err := gorm.G[Level2](DB).Preload(level1s.Preload()).WhereRaw("value IN (?)", []string{"Bob", "Tom"}).Find(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got3, []Level2{got, got2}) {
		t.Errorf("got %s; want %s", toJSONString(got3), toJSONString([]Level2{got, got2}))
	}

	got4, err := gorm.G[Level2](DB).Preload(level1s.Preload(func(p gorm.PreloadQuery[Level1]) gorm.PreloadQuery[Level1] {
		return p.WhereRaw("value IN (?)", []string{"zh", "ru"})
	})).WhereRaw("value IN (?)", []string{"Bob", "Tom"}).Find(ctx)
	if err != nil {
		t.Error(err)
	}

	ruLevel1, _ := gorm.G[Level1](DB).WhereRaw("value = ?", "ru").First(ctx)
	zhLevel1, _ := gorm.G[Level1](DB).WhereRaw("value = ?", "zh").First(ctx)

	got.Level1s = []Level1{ruLevel1}
	got2.Level1s = []Level1{zhLevel1}
	if !reflect.DeepEqual(got4, []Level2{got, got2}) {
		t.Errorf("got %s; want %s", toJSONString(got4), toJSONString([]Level2{got, got2}))
	}

	if _, err := gorm.G[Level2](DB).Preload(level1s.Preload()).WhereRaw("value IN (?)", []string{"non-existing"}).Find(ctx); err != nil {
		t.Error(err)
	}
}

func TestManyToManyPreloadForNestedPointer(t *testing.T) {
	type (
		Level1 struct {
			ID    uint
			Value string
		}
		Level2 struct {
			ID      uint
			Value   string
			Level1s []*Level1 `gorm:"many2many:levels;"`
		}
		Level3 struct {
			ID       uint
			Value    string
			Level2ID sql.NullInt64
			Level2   *Level2
		}
	)

	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	DB.Migrator().DropTable("levels")

	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := Level3{
		Value: "Bob",
		Level2: &Level2{
			Value: "Foo",
			Level1s: []*Level1{
				{Value: "ru"},
				{Value: "en"},
			},
		},
	}
	ctx := context.Background()
	if err := gorm.G[Level3](DB).Save(ctx, &want); err != nil {
		t.Error(err)
	}

	want2 := Level3{
		Value: "Tom",
		Level2: &Level2{
			Value: "Bar",
			Level1s: []*Level1{
				{Value: "zh"},
				{Value: "de"},
			},
		},
	}
	if err := gorm.G[Level3](DB).Save(ctx, &want2); err != nil {
		t.Error(err)
	}

	level2Level1s := gorm.Then(gorm.RelPtr(func(l *Level3) **Level2 { return &l.Level2 }), gorm.RelManyPtr(func(l *Level2) *[]*Level1 { return &l.Level1s }))
	got, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload()).WhereRaw("value = ?", "Bob").First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}

	got2, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload()).WhereRaw("value = ?", "Tom").First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got2, want2) {
		t.Errorf("got %s; want %s", toJSONString(got2), toJSONString(want2))
	}

	got3, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload()).WhereRaw("value IN (?)", []string{"Bob", "Tom"}).Find(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got3, []Level3{got, got2}) {
		t.Errorf("got %s; want %s", toJSONString(got3), toJSONString([]Level3{got, got2}))
	}

	got4, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload(func(p gorm.PreloadQuery[Level1]) gorm.PreloadQuery[Level1] {
		return p.WhereRaw("value IN (?)", []string{"zh", "ru"})
	})).WhereRaw("value IN (?)", []string{"Bob", "Tom"}).Find(ctx)
	if err != nil {
		t.Error(err)
	}

	gorm.G[Level3](DB).Preload(level2Level1s.Preload()).WhereRaw("value = ?", "bogus").Find(ctx)

	ruLevel1, _ := gorm.G[Level1](DB).WhereRaw("value = ?", "ru").First(ctx)
	zhLevel1, _ := gorm.G[Level1](DB).WhereRaw("value = ?", "zh").First(ctx)

	got.Level2.Level1s = []*Level1{&ruLevel1}
	got2.Level2.Level1s = []*Level1{&zhLevel1}
	if !reflect.DeepEqual(got4, []Level3{got, got2}) {
		t.Errorf("got %s; want %s", toJSONString(got4), toJSONString([]Level3{got, got2}))
	}
}

func TestNestedManyToManyPreload(t *testing.T) {
	type (
		Level1 struct {
			ID    uint
			Value string
		}
		Level2 struct {
			ID      uint
			Value   string
			Level1s []*Level1 `gorm:"many2many:level1_level2;"`
		}
		Level3 struct {
			ID      uint
			Value   string
			Level2s []Level2 `gorm:"many2many:level2_level3;"`
		}
	)

	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{}, "level1_level2", "level2_level3")

	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := Level3{
		Value: "Level3",
		Level2s: []Level2{
			{
				Value: "Bob",
				Level1s: []*Level1{
					{Value: "ru"},
					{Value: "en"},
				},
			}, {
				Value: "Tom",
				Level1s: []*Level1{
					{Value: "zh"},
					{Value: "de"},
				},
			},
		},
	}

	ctx := context.Background()
	if err := gorm.G[Level3](DB).Save(ctx, &want); err != nil {
		t.Error(err)
	}

	level2s := gorm.RelMany(func(l *Level3) *[]Level2 { return &l.Level2s })
	level2sLevel1s := gorm.Then(level2s, gorm.RelManyPtr(func(l *Level2) *[]*Level1 { return &l.Level1s }))
	got, err := gorm.G[Level3](DB).Preload(level2s.Preload(), level2sLevel1s.Preload()).WhereRaw("value = ?", "Level3").First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}

	if _, err := gorm.G[Level3](DB).Preload(level2sLevel1s.Preload()).WhereRaw("value = ?", "not_found").First(ctx); err != gorm.ErrRecordNotFound {
		t.Error(err)
	}
}

func TestNestedManyToManyPreload2(t *testing.T) {
	type (
		Level1 struct {
			ID    uint
			Value string
		}
		Level2 struct {
			ID      uint
			Value   string
			Level1s []*Level1 `gorm:"many2many:level1_level2;"`
		}
		Level3 struct {
			ID       uint
			Value    string
			Level2ID sql.NullInt64
			Level2   *Level2
		}
	)

	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	DB.Migrator().DropTable("level1_level2")

	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := Level3{
		Value: "Level3",
		Level2: &Level2{
			Value: "Bob",
			Level1s: []*Level1{
				{Value: "ru"},
				{Value: "en"},
			},
		},
	}

	ctx := context.Background()
	if err := gorm.G[Level3](DB).Save(ctx, &want); err != nil {
		t.Error(err)
	}

	level2Level1s := gorm.Then(gorm.RelPtr(func(l *Level3) **Level2 { return &l.Level2 }), gorm.RelManyPtr(func(l *Level2) *[]*Level1 { return &l.Level1s }))
	got, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload()).WhereRaw("value = ?", "Level3").First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}

	if _, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload()).WhereRaw("value = ?", "not_found").First(ctx); err != gorm.ErrRecordNotFound {
		t.Error(err)
	}
}

func TestNestedManyToManyPreload3(t *testing.T) {
	type (
		Level1 struct {
			ID    uint
			Value string
		}
		Level2 struct {
			ID      uint
			Value   string
			Level1s []*Level1 `gorm:"many2many:level1_level2;"`
		}
		Level3 struct {
			ID       uint
			Value    string
			Level2ID sql.NullInt64
			Level2   *Level2
		}
	)

	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{}, "level1_level2")

	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	level1Zh := &Level1{Value: "zh"}
	level1Ru := &Level1{Value: "ru"}
	level1En := &Level1{Value: "en"}

	level21 := &Level2{
		Value:   "Level2-1",
		Level1s: []*Level1{level1Zh, level1Ru},
	}

	level22 := &Level2{
		Value:   "Level2-2",
		Level1s: []*Level1{level1Zh, level1En},
	}

	wants := []*Level3{
		{
			Value:  "Level3-1",
			Level2: level21,
		},
		{
			Value:  "Level3-2",
			Level2: level22,
		},
		{
			Value:  "Level3-3",
			Level2: level21,
		},
	}

	ctx := context.Background()
	for _, want := range wants {
		if err := gorm.G[Level3](DB).Save(ctx, want); err != nil {
			t.Error(err)
		}
	}

	level2Level1s := gorm.Then(gorm.RelPtr(func(l *Level3) **Level2 { return &l.Level2 }), gorm.RelManyPtr(func(l *Level2) *[]*Level1 { return &l.Level1s }))
	found, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload(func(p gorm.PreloadQuery[Level1]) gorm.PreloadQuery[Level1] {
		return p.OrderRaw("level1.id ASC")
	})).Find(ctx)
	if err != nil {
		t.Error(err)
	}
	gots := preloadSuitPtrs(found)

	if !reflect.DeepEqual(gots, wants) {
		t.Errorf("got %s; want %s", toJSONString(gots), toJSONString(wants))
	}
}

func TestNestedManyToManyPreload3ForStruct(t *testing.T) {
	type (
		Level1 struct {
			ID    uint
			Value string
		}
		Level2 struct {
			ID      uint
			Value   string
			Level1s []Level1 `gorm:"many2many:level1_level2;"`
		}
		Level3 struct {
			ID       uint
			Value    string
			Level2ID sql.NullInt64
			Level2   Level2
		}
	)

	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	DB.Migrator().DropTable("level1_level2")

	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	level1Zh := Level1{Value: "zh"}
	level1Ru := Level1{Value: "ru"}
	level1En := Level1{Value: "en"}

	level21 := Level2{
		Value:   "Level2-1",
		Level1s: []Level1{level1Zh, level1Ru},
	}

	level22 := Level2{
		Value:   "Level2-2",
		Level1s: []Level1{level1Zh, level1En},
	}

	wants := []*Level3{
		{
			Value:  "Level3-1",
			Level2: level21,
		},
		{
			Value:  "Level3-2",
			Level2: level22,
		},
		{
			Value:  "Level3-3",
			Level2: level21,
		},
	}

	ctx := context.Background()
	for _, want := range wants {
		if err := gorm.G[Level3](DB).Save(ctx, want); err != nil {
			t.Error(err)
		}
	}

	level2Level1s := gorm.Then(gorm.Rel(func(l *Level3) *Level2 { return &l.Level2 }), gorm.RelMany(func(l *Level2) *[]Level1 { return &l.Level1s }))
	found, err := gorm.G[Level3](DB).Preload(level2Level1s.Preload(func(p gorm.PreloadQuery[Level1]) gorm.PreloadQuery[Level1] {
		return p.OrderRaw("level1.id ASC")
	})).Find(ctx)
	if err != nil {
		t.Error(err)
	}
	gots := preloadSuitPtrs(found)

	if !reflect.DeepEqual(gots, wants) {
		t.Errorf("got %s; want %s", toJSONString(gots), toJSONString(wants))
	}
}

func TestNestedManyToManyPreload4(t *testing.T) {
	type (
		Level4 struct {
			ID       uint
			Value    string
			Level3ID uint
		}
		Level3 struct {
			ID      uint
			Value   string
			Level4s []*Level4
		}
		Level2 struct {
			ID      uint
			Value   string
			Level3s []*Level3 `gorm:"many2many:level2_level3;"`
		}
		Level1 struct {
			ID      uint
			Value   string
			Level2s []*Level2 `gorm:"many2many:level1_level2;"`
		}
	)

	DB.Migrator().DropTable("level1_level2", "level2_level3")
	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{}, &Level4{})

	dummy := Level1{
		Value: "Level1",
		Level2s: []*Level2{{
			Value: "Level2",
			Level3s: []*Level3{{
				Value: "Level3",
				Level4s: []*Level4{{
					Value: "Level4",
				}},
			}},
		}},
	}

	if err := DB.AutoMigrate(&Level4{}, &Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	ctx := context.Background()
	if err := gorm.G[Level1](DB).Save(ctx, &dummy); err != nil {
		t.Error(err)
	}

	level2s := gorm.RelManyPtr(func(l *Level1) *[]*Level2 { return &l.Level2s })
	level2sLevel3s := gorm.Then(level2s, gorm.RelManyPtr(func(l *Level2) *[]*Level3 { return &l.Level3s }))
	level2sLevel3sLevel4s := gorm.Then(level2sLevel3s, gorm.RelManyPtr(func(l *Level3) *[]*Level4 { return &l.Level4s }))
	if _, err := gorm.G[Level1](DB).Preload(level2s.Preload(), level2sLevel3s.Preload(), level2sLevel3sLevel4s.Preload()).First(ctx); err != nil {
		t.Error(err)
	}
}

func TestManyToManyPreloadForPointer(t *testing.T) {
	type (
		Level1 struct {
			ID    uint
			Value string
		}
		Level2 struct {
			ID      uint
			Value   string
			Level1s []*Level1 `gorm:"many2many:levels;"`
		}
	)

	DB.Migrator().DropTable("levels", &Level2{}, &Level1{})

	if err := DB.AutoMigrate(&Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := Level2{Value: "Bob", Level1s: []*Level1{
		{Value: "ru"},
		{Value: "en"},
	}}
	ctx := context.Background()
	if err := gorm.G[Level2](DB).Save(ctx, &want); err != nil {
		t.Error(err)
	}

	want2 := Level2{Value: "Tom", Level1s: []*Level1{
		{Value: "zh"},
		{Value: "de"},
	}}
	if err := gorm.G[Level2](DB).Save(ctx, &want2); err != nil {
		t.Error(err)
	}

	level1s := gorm.RelManyPtr(func(l *Level2) *[]*Level1 { return &l.Level1s })
	got, err := gorm.G[Level2](DB).Preload(level1s.Preload()).WhereRaw("value = ?", "Bob").First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}

	got2, err := gorm.G[Level2](DB).Preload(level1s.Preload()).WhereRaw("value = ?", "Tom").First(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got2, want2) {
		t.Errorf("got %s; want %s", toJSONString(got2), toJSONString(want2))
	}

	got3, err := gorm.G[Level2](DB).Preload(level1s.Preload()).WhereRaw("value IN (?)", []string{"Bob", "Tom"}).Find(ctx)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(got3, []Level2{got, got2}) {
		t.Errorf("got %s; want %s", toJSONString(got3), toJSONString([]Level2{got, got2}))
	}

	got4, err := gorm.G[Level2](DB).Preload(level1s.Preload(func(p gorm.PreloadQuery[Level1]) gorm.PreloadQuery[Level1] {
		return p.WhereRaw("value IN (?)", []string{"zh", "ru"})
	})).WhereRaw("value IN (?)", []string{"Bob", "Tom"}).Find(ctx)
	if err != nil {
		t.Error(err)
	}

	gorm.G[Level2](DB).Preload(level1s.Preload()).WhereRaw("value = ?", "bogus").First(ctx)

	ruLevel1, _ := gorm.G[Level1](DB).WhereRaw("value = ?", "ru").First(ctx)
	zhLevel1, _ := gorm.G[Level1](DB).WhereRaw("value = ?", "zh").First(ctx)

	got.Level1s = []*Level1{&ruLevel1}
	got2.Level1s = []*Level1{&zhLevel1}
	if !reflect.DeepEqual(got4, []Level2{got, got2}) {
		t.Errorf("got %s; want %s", toJSONString(got4), toJSONString([]Level2{got, got2}))
	}
}

func TestNilPointerSlice(t *testing.T) {
	type (
		Level3 struct {
			ID    uint
			Value string
		}
		Level2 struct {
			ID       uint
			Value    string
			Level3ID uint
			Level3   *Level3
		}
		Level1 struct {
			ID       uint
			Value    string
			Level2ID *uint
			Level2   *Level2
		}
	)

	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{})
	if err := DB.AutoMigrate(&Level3{}, &Level2{}, &Level1{}); err != nil {
		t.Error(err)
	}

	want := Level1{
		Value: "Bob",
		Level2: &Level2{
			Value: "en",
			Level3: &Level3{
				Value: "native",
			},
		},
	}
	ctx := context.Background()
	if err := gorm.G[Level1](DB).Save(ctx, &want); err != nil {
		t.Error(err)
	}

	want2 := Level1{
		Value:  "Tom",
		Level2: nil,
	}
	if err := gorm.G[Level1](DB).Save(ctx, &want2); err != nil {
		t.Fatalf("Got error %v", err)
	}

	level2 := gorm.RelPtr(func(l *Level1) **Level2 { return &l.Level2 })
	level2Level3 := gorm.Then(level2, gorm.RelPtr(func(l *Level2) **Level3 { return &l.Level3 }))
	got, err := gorm.G[Level1](DB).Preload(level2.Preload(), level2Level3.Preload()).Find(ctx)
	if err != nil {
		t.Error(err)
	}

	if len(got) != 2 {
		t.Errorf("got %v items, expected 2", len(got))
	}

	if !reflect.DeepEqual(got[0], want) && !reflect.DeepEqual(got[1], want) {
		t.Fatalf("got %s; want array containing %s", toJSONString(got), toJSONString(want))
	}

	if !reflect.DeepEqual(got[0], want2) && !reflect.DeepEqual(got[1], want2) {
		t.Errorf("got %s; want array containing %s", toJSONString(got), toJSONString(want2))
	}
}

func TestNilPointerSlice2(t *testing.T) {
	type (
		Level4 struct {
			ID uint
		}
		Level3 struct {
			ID       uint
			Level4ID sql.NullInt64 `sql:"index"`
			Level4   *Level4
		}
		Level2 struct {
			ID      uint
			Level3s []*Level3 `gorm:"many2many:level2_level3s"`
		}
		Level1 struct {
			ID       uint
			Level2ID sql.NullInt64 `sql:"index"`
			Level2   *Level2
		}
	)

	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{}, &Level4{})

	if err := DB.AutoMigrate(new(Level4), new(Level3), new(Level2), new(Level1)); err != nil {
		t.Error(err)
	}

	want := new(Level1)
	ctx := context.Background()
	if err := gorm.G[Level1](DB).Save(ctx, want); err != nil {
		t.Error(err)
	}

	level2Level3s := gorm.Then(gorm.RelPtr(func(l *Level1) **Level2 { return &l.Level2 }), gorm.RelManyPtr(func(l *Level2) *[]*Level3 { return &l.Level3s }))
	level2Level3sLevel4 := gorm.Then(level2Level3s, gorm.RelPtr(func(l *Level3) **Level4 { return &l.Level4 }))
	last, err := gorm.G[Level1](DB).Preload(level2Level3sLevel4.Preload()).Last(ctx)
	if err != nil {
		t.Error(err)
	}
	got := &last

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

func TestPrefixedPreloadDuplication(t *testing.T) {
	type (
		Level4 struct {
			ID       uint
			Name     string
			Level3ID uint
		}
		Level3 struct {
			ID      uint
			Name    string
			Level4s []*Level4 `json:",omitempty"`
		}
		Level2 struct {
			ID       uint
			Name     string
			Level3ID sql.NullInt64 `sql:"index"`
			Level3   *Level3
		}
		Level1 struct {
			ID       uint
			Name     string
			Level2ID sql.NullInt64 `sql:"index"`
			Level2   *Level2
		}
	)

	DB.Migrator().DropTable(&Level3{}, &Level2{}, &Level1{}, &Level4{})

	if err := DB.AutoMigrate(new(Level3), new(Level4), new(Level2), new(Level1)); err != nil {
		t.Error(err)
	}

	ctx := context.Background()
	lvl := &Level3{}
	if err := gorm.G[Level3](DB).Save(ctx, lvl); err != nil {
		t.Error(err)
	}

	sublvl1 := &Level4{Level3ID: lvl.ID}
	if err := gorm.G[Level4](DB).Save(ctx, sublvl1); err != nil {
		t.Error(err)
	}
	sublvl2 := &Level4{Level3ID: lvl.ID}
	if err := gorm.G[Level4](DB).Save(ctx, sublvl2); err != nil {
		t.Error(err)
	}

	lvl.Level4s = []*Level4{sublvl1, sublvl2}

	want1 := Level1{
		Level2: &Level2{
			Level3: lvl,
		},
	}
	if err := gorm.G[Level1](DB).Save(ctx, &want1); err != nil {
		t.Error(err)
	}

	want2 := Level1{
		Level2: &Level2{
			Level3: lvl,
		},
	}
	if err := gorm.G[Level1](DB).Save(ctx, &want2); err != nil {
		t.Error(err)
	}

	want := []Level1{want1, want2}

	level2Level3 := gorm.Then(gorm.RelPtr(func(l *Level1) **Level2 { return &l.Level2 }), gorm.RelPtr(func(l *Level2) **Level3 { return &l.Level3 }))
	level2Level3Level4s := gorm.Then(level2Level3, gorm.RelManyPtr(func(l *Level3) *[]*Level4 { return &l.Level4s }))
	got, err := gorm.G[Level1](DB).Preload(level2Level3Level4s.Preload()).Find(ctx)
	if err != nil {
		t.Error(err)
	}

	for _, level1 := range append(got, want...) {
		sort.Slice(level1.Level2.Level3.Level4s, func(i, j int) bool {
			return level1.Level2.Level3.Level4s[i].ID > level1.Level2.Level3.Level4s[j].ID
		})
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s; want %s", toJSONString(got), toJSONString(want))
	}
}

func TestPreloadManyToManyCallbacks(t *testing.T) {
	type (
		Level2 struct {
			ID   uint
			Name string
		}
		Level1 struct {
			ID      uint
			Name    string
			Level2s []Level2 `gorm:"many2many:level1_level2s"`
		}
	)

	DB.Migrator().DropTable("level1_level2s", &Level2{}, &Level1{})

	if err := DB.AutoMigrate(new(Level1), new(Level2)); err != nil {
		t.Error(err)
	}

	lvl := Level1{
		Name: "l1",
		Level2s: []Level2{
			{Name: "l2-1"}, {Name: "l2-2"},
		},
	}
	ctx := context.Background()
	gorm.G[Level1](DB).Save(ctx, &lvl)

	var called int64
	DB.Callback().Query().After("gorm:query").Register("TestPreloadManyToManyCallbacks", func(_ *gorm.DB) {
		atomic.AddInt64(&called, 1)
	})

	gorm.G[Level1](DB).Preload(gorm.RelMany(func(l *Level1) *[]Level2 { return &l.Level2s }).Preload()).WhereRaw("id = ?", lvl.ID).First(ctx)

	if called != 3 {
		t.Errorf("Wanted callback to be called 3 times but got %d", called)
	}
}
