package tests_test

import (
	"context"
	"fmt"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

func BenchmarkCreate(b *testing.B) {
	ctx := context.Background()
	user := *GetUser("bench", Config{})

	for x := 0; x < b.N; x++ {
		user.ID = 0
		gorm.G[User](DB).Create(ctx, &user)
	}
}

func BenchmarkFind(b *testing.B) {
	ctx := context.Background()
	user := *GetUser("find", Config{})
	gorm.G[User](DB).Create(ctx, &user)

	for x := 0; x < b.N; x++ {
		gorm.G[User](DB).WhereRaw("id = ?", user.ID).Find(ctx)
	}
}

func BenchmarkScan(b *testing.B) {
	ctx := context.Background()
	user := *GetUser("scan", Config{})
	gorm.G[User](DB).Create(ctx, &user)

	b.ResetTimer()
	for x := 0; x < b.N; x++ {
		gorm.ScanInto[User](ctx, gorm.G[User](DB).Raw("select * from users where id = ?", user.ID))
	}
}

func BenchmarkScanSlice(b *testing.B) {
	ctx := context.Background()
	DB.Exec("delete from users")
	for i := 0; i < 10_000; i++ {
		user := *GetUser(fmt.Sprintf("scan-%d", i), Config{})
		gorm.G[User](DB).Create(ctx, &user)
	}

	b.ResetTimer()
	for x := 0; x < b.N; x++ {
		gorm.ScanInto[[]User](ctx, gorm.G[User](DB).Raw("select * from users"))
	}
}

func BenchmarkScanSlicePointer(b *testing.B) {
	ctx := context.Background()
	DB.Exec("delete from users")
	for i := 0; i < 10_000; i++ {
		user := *GetUser(fmt.Sprintf("scan-%d", i), Config{})
		gorm.G[User](DB).Create(ctx, &user)
	}

	b.ResetTimer()
	for x := 0; x < b.N; x++ {
		gorm.ScanInto[[]*User](ctx, gorm.G[User](DB).Raw("select * from users"))
	}
}

func BenchmarkUpdate(b *testing.B) {
	ctx := context.Background()
	user := *GetUser("find", Config{})
	gorm.G[User](DB).Create(ctx, &user)

	for x := 0; x < b.N; x++ {
		gorm.G[User](DB).UpdateObj(ctx, &user, UserCols.Age.Set(uint(x)))
	}
}

func BenchmarkDelete(b *testing.B) {
	ctx := context.Background()
	user := *GetUser("find", Config{})

	for x := 0; x < b.N; x++ {
		user.ID = 0
		gorm.G[User](DB).Create(ctx, &user)
		gorm.G[User](DB).DeleteObj(ctx, &user)
	}
}
