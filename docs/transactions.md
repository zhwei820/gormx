# 事务

## 禁用默认事务

为了确保数据一致性，GORM 会在事务里执行写入操作（创建、更新、删除）。如果没有这方面的要求，您可以在初始化时禁用它，这将获得大约 30%+ 性能提升。

```go
// 全局禁用
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  SkipDefaultTransaction: true,
})

// 持续会话模式
tx := db.Session(&gorm.Session{SkipDefaultTransaction: true})
user, err := gorm.G[User](tx).Where(gorm.PK[User](1)).First(ctx)
users, err := gorm.G[User](tx).Find(ctx)
gorm.G[User](tx).UpdateObj(ctx, &user, UserAge.Set(18))
```

其中 `UserAge` 是列声明：`var UserAge = gorm.Col(func(u *User) *uint8 { return &u.Age })`。

## 事务

要在事务中执行一系列操作，一般流程如下：

```go
ctx := context.Background()

err := db.Transaction(func(tx *gorm.DB) error {
  // 在事务中执行一些 db 操作（从这里开始，您应该使用 'tx' 而不是 'db'）
  if err := gorm.G[Animal](tx).Create(ctx, &Animal{Name: "Giraffe"}); err != nil {
    // 返回任何错误都会回滚事务
    return err
  }

  if err := gorm.G[Animal](tx).Create(ctx, &Animal{Name: "Lion"}); err != nil {
    return err
  }

  // 返回 nil 提交事务
  return nil
})
```

### 嵌套事务

GORM 支持嵌套事务，您可以回滚较大事务内执行的一部分操作，例如：

```go
db.Transaction(func(tx *gorm.DB) error {
  gorm.G[User](tx).Create(ctx, &user1)

  tx.Transaction(func(tx2 *gorm.DB) error {
    gorm.G[User](tx2).Create(ctx, &user2)
    return errors.New("rollback user2") // 回滚 user2
  })

  tx.Transaction(func(tx3 *gorm.DB) error {
    gorm.G[User](tx3).Create(ctx, &user3)
    return nil
  })

  return nil
})

// 提交 user1, user3
```

## 手动事务

Gorm 支持直接调用事务控制方法（commit、rollback），例如：

```go
// 开始事务
tx := db.Begin()

// 在事务中执行一些 db 操作（从这里开始，您应该使用 'tx' 而不是 'db'）
gorm.G[User](tx).Create(ctx, ...)

// ...

// 遇到错误时回滚事务
tx.Rollback()

// 否则，提交事务
tx.Commit()
```

### 一个特殊的示例

```go
func CreateAnimals(ctx context.Context, db *gorm.DB) error {
  // 再唠叨一下，事务一旦开始，你就应该使用 tx 处理数据
  tx := db.Begin()
  defer func() {
    if r := recover(); r != nil {
      tx.Rollback()
    }
  }()

  if err := tx.Error; err != nil {
    return err
  }

  if err := gorm.G[Animal](tx).Create(ctx, &Animal{Name: "Giraffe"}); err != nil {
     tx.Rollback()
     return err
  }

  if err := gorm.G[Animal](tx).Create(ctx, &Animal{Name: "Lion"}); err != nil {
     tx.Rollback()
     return err
  }

  return tx.Commit().Error
}
```

## SavePoint、RollbackTo

GORM 提供了 `SavePoint`、`RollbackTo` 方法，来提供保存点以及回滚至保存点功能，例如：

```go
tx := db.Begin()
gorm.G[User](tx).Create(ctx, &user1)

tx.SavePoint("sp1")
gorm.G[User](tx).Create(ctx, &user2)
tx.RollbackTo("sp1") // 回滚 user2

tx.Commit() // 提交 user1
```
