package tests_test

import (
	"context"
	"testing"

	"gorm.io/driver/mysql"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func TestOpen(t *testing.T) {
	dsn := "gorm:gorm@tcp(localhost:9910)/gorm?loc=Asia%2FHongKong" // invalid loc
	_, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err == nil {
		t.Fatalf("should returns error but got nil")
	}
}

func TestReturningWithNullToZeroValues(t *testing.T) {
	ctx := context.Background()
	dialect := DB.Dialector.Name()
	switch dialect {
	case "mysql", "sqlserver":
		// these dialects do not support the "returning" clause
		return
	default:
		// This user struct will leverage the existing users table, but override
		// the Name field to default to null.
		type user struct {
			gorm.Model
			Name string `gorm:"default:null"`
		}
		u1 := user{}

		r := gorm.WithResult()
		if err := gorm.G[user](DB, r).Create(ctx, &u1); err != nil {
			t.Fatalf("errors happened on create: %v", err)
		} else if r.RowsAffected != 1 {
			t.Fatalf("rows affected expects: %v, got %v", 1, r.RowsAffected)
		} else if u1.ID == 0 {
			t.Fatalf("ID expects : not equal 0, got %v", u1.ID)
		}

		r = gorm.WithResult()
		got, err := gorm.G[user](DB, r).WhereRaw("id = ?", u1.ID).First(ctx)
		if err != nil {
			t.Fatalf("errors happened on first: %v", err)
		} else if r.RowsAffected != 1 {
			t.Fatalf("rows affected expects: %v, got %v", 1, r.RowsAffected)
		} else if got.ID != u1.ID {
			t.Fatalf("first expects: %v, got %v", u1, got)
		}

		r = gorm.WithResult()
		if gots, err := gorm.G[user](DB, r).Where(gorm.PK[user](got.ID)).SelectRaw("id, name").Find(ctx); err != nil {
			t.Fatalf("errors happened on first: %v", err)
		} else if r.RowsAffected != 1 {
			t.Fatalf("rows affected expects: %v, got %v", 1, r.RowsAffected)
		} else if gots[0].ID != u1.ID {
			t.Fatalf("select expects: %v, got %v", u1, gots[0])
		}

		u1.Name = "jinzhu"
		r = gorm.WithResult()
		if err := gorm.G[user](DB, r).Save(ctx, &u1); err != nil {
			t.Fatalf("errors happened on update: %v", err)
		} else if r.RowsAffected != 1 {
			t.Fatalf("rows affected expects: %v, got %v", 1, r.RowsAffected)
		}

		users := []user{{}, {}} // important to reinitialize this before creating it again
		db := DB.Session(&gorm.Session{CreateBatchSize: 10})

		r = gorm.WithResult()
		if err := gorm.G[user](db, r).CreateInBatches(ctx, &users, 10); err != nil {
			t.Fatalf("errors happened on create: %v", err)
		} else if r.RowsAffected != 2 {
			t.Fatalf("rows affected expects: %v, got %v", 1, r.RowsAffected)
		} else if users[0].ID == 0 {
			t.Fatalf("ID expects : not equal 0, got %v", users[0].ID)
		} else if users[1].ID == 0 {
			t.Fatalf("ID expects : not equal 0, got %v", users[1].ID)
		}
		u1, u2 := users[0], users[1]

		r = gorm.WithResult()
		gotUsers, err := gorm.G[user](DB, r).WhereRaw("id in (?, ?)", u1.ID, u2.ID).OrderRaw("id asc").SelectRaw("id, name").Find(ctx)
		if err != nil {
			t.Fatalf("errors happened on first: %v", err)
		} else if r.RowsAffected != 2 {
			t.Fatalf("rows affected expects: %v, got %v", 2, r.RowsAffected)
		} else if gotUsers[0].ID != u1.ID {
			t.Fatalf("select expects: %v, got %v", u1.ID, gotUsers[0].ID)
		} else if gotUsers[1].ID != u2.ID {
			t.Fatalf("select expects: %v, got %v", u2.ID, gotUsers[1].ID)
		}

		// Save has no slice form; OnConflict UpdateAll upserts every row, which is how a slice was saved.
		users[0].Name = "Jinzhu"
		users[1].Name = "Zhang"
		r = gorm.WithResult()
		if err := gorm.G[user](DB, r, clause.OnConflict{UpdateAll: true}).CreateInBatches(ctx, &users, len(users)); err != nil {
			t.Fatalf("errors happened on update: %v", err)
		} else if r.RowsAffected != 2 {
			t.Fatalf("rows affected expects: %v, got %v", 1, r.RowsAffected)
		}

	}
}
