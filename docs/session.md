# 会话

GORM 提供了 `Session` 方法，这是一个 [`New Session Method`](method_chaining.md)，它允许创建带配置的新建会话模式。把 `Session` 返回的 `*gorm.DB` 传给 `gorm.G[M]`，之后的类型化操作就都使用这份配置：

```go
// Session 配置
type Session struct {
  DryRun                   bool
  PrepareStmt              bool
  NewDB                    bool
  Initialized              bool
  SkipHooks                bool
  SkipDefaultTransaction   bool
  DisableNestedTransaction bool
  AllowGlobalUpdate        bool
  FullSaveAssociations     bool
  PropagateUnscoped        bool
  QueryFields              bool
  Context                  context.Context
  Logger                   logger.Interface
  NowFunc                  func() time.Time
  CreateBatchSize          int
}
```

下文示例用到的列：

```go
var (
  UserName = gorm.Col(func(u *User) *string { return &u.Name })
  UserAge  = gorm.Col(func(u *User) *uint8 { return &u.Age })
  UserRole = gorm.Col(func(u *User) *string { return &u.Role })
)
```

## DryRun

生成 `SQL` 但不执行。 它可以用于准备或测试生成的 SQL。类型化 API 的查找方法只返回结果，不返回 `Statement`；要拿到 `Statement`，可以把 `DryRun` 和 `Initialized` 一起打开，查询会把 SQL 写进这个会话自己的 `Statement`：

```go
// 会话模式
tx := db.Session(&gorm.Session{DryRun: true, Initialized: true})
gorm.G[User](tx).Where(gorm.PK[User](1)).First(ctx)
stmt := tx.Statement
stmt.SQL.String() //=> SELECT * FROM `users` WHERE `users`.`id` = ? ORDER BY `users`.`id` LIMIT 1
stmt.Vars         //=> []interface{}{1}

// 全局 DryRun 模式
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{DryRun: true})

// 不同的数据库生成不同的 SQL
tx := db.Session(&gorm.Session{Initialized: true})
gorm.G[User](tx).Where(gorm.PK[User](1)).Find(ctx)
stmt := tx.Statement
stmt.SQL.String() //=> SELECT * FROM "users" WHERE "users"."id" = $1 // PostgreSQL
stmt.SQL.String() //=> SELECT * FROM `users` WHERE `users`.`id` = ?  // MySQL
stmt.Vars         //=> []interface{}{1}
```

你可以使用下面的代码生成最终的 SQL：

```go
// 注意：SQL 并不总是能安全地执行，GORM 仅将其用于日志，它可能导致会 SQL 注入
db.Dialector.Explain(stmt.SQL.String(), stmt.Vars...)
// SELECT * FROM `users` WHERE `users`.`id` = 1
```

只需要最终 SQL 时，也可以用 `ToSQL`：

```go
sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
  gorm.G[User](tx).Where(gorm.PK[User](1)).First(ctx)
  return tx
})
// SELECT * FROM `users` WHERE `users`.`id` = 1 ORDER BY `users`.`id` LIMIT 1
```

## 预编译

`PreparedStmt` 在执行任何 SQL 时都会创建一个 prepared statement 并将其缓存，以提高后续的效率，例如：

```go
// 全局模式，所有 DB 操作都会创建并缓存预编译语句
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  PrepareStmt: true,
})

// 会话模式
tx := db.Session(&gorm.Session{PrepareStmt: true})
user, err := gorm.G[User](tx).Where(gorm.PK[User](1)).First(ctx)
users, err := gorm.G[User](tx).Find(ctx)
gorm.G[User](tx).UpdateObj(ctx, &user, UserAge.Set(18))

// 返回预编译语句管理器
stmtManager, ok := tx.ConnPool.(*gorm.PreparedStmtDB)

// 当前数据库连接池（所有会话）缓存的预编译 SQL
stmtManager.Stmts.Keys() // => []string{"SELECT * FROM `users` ...", ...}

for _, sql := range stmtManager.Stmts.Keys() {
  stmt, _ := stmtManager.Stmts.Get(sql) // 预编译语句
  stmt.Close()                          // 关闭预编译语句
}

// 关闭并清空所有缓存的预编译语句
stmtManager.Close()
```

## NewDB

本 fork 的 `*gorm.DB` 上没有 `Where` 等条件方法，条件都写在 `gorm.G[M]` 返回的查询上。查询是不可变的，每个链式方法都返回新查询，因此不需要 `NewDB` 就能复用一个带条件的查询，或者从 `gorm.G[M](db)` 开始一个不带条件的新查询：

```go
base := gorm.G[User](db).Where(UserName.Eq("jinzhu"))

base.First(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" ORDER BY `users`.`id` LIMIT 1

gorm.G[User](db).First(ctx)
// SELECT * FROM `users` ORDER BY `users`.`id` LIMIT 1

gorm.G[User](db).Where(gorm.PK[User](10)).First(ctx)
// SELECT * FROM `users` WHERE `users`.`id` = 10 ORDER BY `users`.`id` LIMIT 1
```

注意：`gorm.G[M](db)` 执行时总是以 `NewDB` 方式开启新会话，`db` 上通过 `Clauses`、`Table`、`Limit`、`Scopes` 积累的条件不会带进类型化查询；这些条件请直接写在查询上（如 `gorm.G[User](db, clause.Locking{...})`、`.Table(...)`、`.Limit(...)`）。

## 初始化

创建一个已初始化的 DB，它不再是方法链安全、goroutine 安全的，参考 [方法链](method_chaining.md)

```go
tx := db.Session(&gorm.Session{Initialized: true})
```

## 跳过钩子

如果您想跳过 `钩子` 方法，您可以使用 `SkipHooks` 会话模式，例如：

```go
tx := db.Session(&gorm.Session{SkipHooks: true})

gorm.G[User](tx).Create(ctx, &user)

gorm.G[User](tx).CreateInBatches(ctx, &users, 100)

gorm.G[User](tx).Find(ctx)

gorm.G[User](tx).DeleteObj(ctx, &user)

gorm.G[User](tx).Where(UserAge.Gt(18)).Updates(ctx, user)
```

只对单个查询跳过钩子时，也可以用查询上的 `SkipHooks()`：`gorm.G[User](db).Where(UserAge.Gt(18)).SkipHooks().Updates(ctx, user)`。

## 禁用嵌套事务

在一个 DB 事务中使用 `Transaction` 方法，GORM 会使用 `SavePoint(savedPointName)`，`RollbackTo(savedPointName)` 为你提供嵌套事务支持。 你可以通过 `DisableNestedTransaction` 选项关闭它，例如：

```go
gorm.G[User](db.Session(&gorm.Session{
  DisableNestedTransaction: true,
})).CreateInBatches(ctx, &users, 100)
```

## AllowGlobalUpdate

GORM 默认不允许进行全局 update/delete，该操作会返回 `ErrMissingWhereClause` 错误。 您可以通过将一个选项设置为 true 来启用它，例如：

```go
gorm.G[User](db.Session(&gorm.Session{
  AllowGlobalUpdate: true,
})).Update(ctx, UserName.Set("jinzhu"))
// UPDATE `users` SET `name`="jinzhu"
```

## FullSaveAssociations

在创建、更新记录时，GORM 会通过 [Upsert](create.md#upsert) 自动保存关联及其引用记录。 如果您想要更新关联的数据，您应该使用 `FullSaveAssociations` 模式，例如：

```go
gorm.G[User](db.Session(&gorm.Session{FullSaveAssociations: true})).UpdateObj(ctx, &user)
// ...
// INSERT INTO "addresses" (address1) VALUES ("Billing Address - Address 1"), ("Shipping Address - Address 1") ON DUPLICATE KEY SET address1=VALUES(address1);
// INSERT INTO "users" (name,billing_address_id,shipping_address_id) VALUES ("jinzhu", 1, 2);
// INSERT INTO "emails" (user_id,email) VALUES (111, "jinzhu@example.com"), (111, "jinzhu-2@example.com") ON DUPLICATE KEY SET email=VALUES(email);
// ...
```

## Context

类型化 API 的每个执行方法都以 `context.Context` 作为第一个参数，SQL 操作使用的就是这个 `ctx`；它会覆盖通过 `Session` 的 `Context` 选项或 `WithContext` 设置的 Context：

```go
timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()

user, err := gorm.G[User](db).First(timeoutCtx)                    // 带有 context timeoutCtx 的查询操作
gorm.G[User](db).UpdateObj(timeoutCtx, &user, UserRole.Set("admin")) // 带有 context timeoutCtx 的更新操作
```

`Context` 选项对仍留在 `*gorm.DB` 上的方法（`Raw`、`Exec`、`Transaction`、`Begin`、`AutoMigrate` 等）生效：

```go
tx := db.Session(&gorm.Session{Context: timeoutCtx})
tx.Exec("UPDATE users SET role = ?", "admin") // 带有 context timeoutCtx 的原生 SQL
```

GORM 也提供了简写形式的方法 `WithContext`，其实现如下：

```go
func (db *DB) WithContext(ctx context.Context) *DB {
  return db.Session(&Session{Context: ctx})
}
```

## 自定义 Logger

Gorm 允许使用 `Logger` 选项自定义内建 Logger，例如：

```go
newLogger := logger.New(log.New(os.Stdout, "\r\n", log.LstdFlags),
              logger.Config{
                SlowThreshold: time.Second,
                LogLevel:      logger.Silent,
                Colorful:      false,
              })
db.Session(&gorm.Session{Logger: newLogger})

db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
```

查看 [Logger](logger.md) 获取更多信息.

## NowFunc

`NowFunc` 允许改变 GORM 获取当前时间的实现，例如：

```go
db.Session(&gorm.Session{
  NowFunc: func() time.Time {
    return time.Now().Local()
  },
})
```

## 调试

`Debug` 只是将会话的 `Logger` 修改为调试模式的简写形式，其实现如下：

```go
func (db *DB) Debug() (tx *DB) {
  tx = db.getInstance()
  return tx.Session(&Session{
    Logger:         db.Logger.LogMode(logger.Info),
  })
}
```

用法：`gorm.G[User](db.Debug()).Find(ctx)`。

## 查询字段

声明查询字段

```go
gorm.G[User](db.Session(&gorm.Session{QueryFields: true})).Find(ctx)
// SELECT `users`.`name`, `users`.`age`, ... FROM `users` // 有该选项
// SELECT * FROM `users` // 没有该选项
```

## CreateBatchSize

默认批量大小。类型化的 `Create` 一次只写一条记录，批量写入切片请用 `CreateInBatches` 并给出批量大小；`CreateBatchSize` 仍作用于随记录一起保存的关联数据：

```go
users = [5000]User{{Name: "jinzhu", Pets: []Pet{pet1, pet2, pet3}}...}

gorm.G[User](db.Session(&gorm.Session{CreateBatchSize: 1000})).CreateInBatches(ctx, &users, 1000)
// INSERT INTO users xxx (需 5 次)
// INSERT INTO pets xxx (需 15 次)
```
