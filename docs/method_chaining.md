# 链式方法

GORM 的链式方法特性可让编码更加流畅自然。本页示例使用下面的模型和列：

```go
type User struct {
  ID   uint
  Name string
  Age  uint8
}

var (
  UserName = gorm.Col(func(u *User) *string { return &u.Name })
  UserAge  = gorm.Col(func(u *User) *uint8 { return &u.Age })
)
```

```go
ctx := context.Background()
user, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).Where(UserAge.Eq(18)).First(ctx)
```

本 fork 只提供类型化的泛型 API：查询从 `gorm.G[M](db)` 开始，操作方法直接返回结果和错误。

## 方法分类

GORM 将方法分为三大类： `链式方法`、`Finisher 方法` 和 `新会话方法`。前两类在 `gorm.G[M]` 返回的 `Query[M]` 上，新会话方法在 `*gorm.DB` 上。

### 链式方法

用于修改或追加当前查询的 `Clauses`。 一些常见的链式方法包括：

- `Where` / `WhereRaw`
- `Select` / `SelectRaw`
- `Omit`
- `Join` / `JoinRaw`
- `Scopes`
- `Preload`
- `Raw` (提示：`Raw` 不能与其他链式方法结合使用来构建 SQL，`Raw` 之后追加的链式方法不会生效）

完整列表，请查看 [generics.go](../generics.go)。 另外， [SQL Builder](sql_builder.md) 文档提供了更多关于 `Clauses` 的详细信息。

### Finisher 方法

终结方法是即时的，执行生成和运行 SQL 命令的注册回调。 此类别包括方法：

- `Create`
- `First`
- `Find`
- `Take`
- `Save`
- `Update`
- `Delete`
- `Count`
- `Row`
- `Rows`

以及包级函数 `gorm.ScanAs`、`gorm.ScanInto`、`gorm.Pluck`。完整列表, 参考 [generics.go](../generics.go)。

### 新会话方法

GORM 将 `Session`、`WithContext` 和 `Debug` 等方法定义为“新会话方法”，它们对于创建可共享和可复用的 `*gorm.DB` 实例非常重要。把它们返回的 `*gorm.DB` 传给 `gorm.G` 即可，例如 `gorm.G[User](db.Debug())`。 更多详情，请参阅 [Session](session.md) 文档。

不要先在 `*gorm.DB` 上调用仍然公开的 `Table`、`Limit`、`Scopes`、`Clauses` 等链式方法再传给 `gorm.G`：执行时它们会被丢弃。请在 `Query` 上调用对应的方法；子句也可以作为 `gorm.G` 的参数传入，例如 `gorm.G[User](db, clause.Locking{Strength: "UPDATE"})`。

## 可复用性与安全性

`Query[M]` 是不可变的：每个链式方法都返回一个新的 `Query`，不会修改原来的查询；`context` 在执行时传给 Finisher 方法，错误由 Finisher 方法直接返回。因此一个查询可以作为公共基础，安全地派生出多个查询，不会出现条件相互污染：

```go
ctx := context.Background()

// 定义一个可复用的查询基础
queryDB := gorm.G[User](db).Where(UserName.Eq("jinzhu"))

// 第一次查询
user1, err1 := queryDB.Where(UserAge.Gt(10)).First(ctx)
// SQL: SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` > 10 ORDER BY `users`.`id` LIMIT 1

// 第二次查询，没有条件污染
user2, err2 := queryDB.Where(UserAge.Gt(20)).First(ctx)
// SQL: SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` > 20 ORDER BY `users`.`id` LIMIT 1
```

## 清晰示例

- **例子1：每条链都是独立的**

```go
db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
// 'db' 是新初始化的 `*gorm.DB`，可以安全复用。

users, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).Where(UserAge.Eq(18)).Find(ctx)
// `gorm.G[User](db)` 开始一个新的查询，两个 `Where` 依次追加条件。
// `Find(ctx)` 是 Finisher 方法，执行注册的查询回调，生成并运行：
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` = 18

users, err = gorm.G[User](db).Where(UserName.Eq("jinzhu2")).Where(UserAge.Eq(20)).Find(ctx)
// 这里又从 `gorm.G[User](db)` 开始了一个新的查询，生成并运行：
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu2" AND `users`.`age` = 20

users, err = gorm.G[User](db).Find(ctx)
// 不带任何 `Where` 直接调用 `Find(ctx)`，执行：
// SELECT * FROM `users`
```

在这个例子中，每个方法调用链都是独立的，确保干净、无污染的 SQL 查询。

- **例子2：复用中间查询**

```go
tx := gorm.G[User](db).Where(UserName.Eq("jinzhu"))
// `tx` 是一个不可变的查询，可以作为多个逻辑操作的公共基础。

users, err := tx.Where(UserAge.Eq(18)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` = 18

users, err = tx.Where(UserAge.Eq(28)).Find(ctx)
// 第一次查询追加的条件不会留在 `tx` 上：
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` = 28
```

- **例子3：配合新会话方法**

```go
users, err := gorm.G[User](db.Debug()).Where(UserName.Eq("jinzhu")).Find(ctx)
users, err := gorm.G[User](db.Session(&gorm.Session{PrepareStmt: true})).Where(UserName.Eq("jinzhu")).Find(ctx)
// `Session`、`Debug` 返回的 `*gorm.DB` 携带的是会话配置（日志、预编译等），
// 每个 `gorm.G` 查询都基于它重新开始一个 `*gorm.Statement`。
// context 由 Finisher 方法的 ctx 参数提供，不需要再调用 `WithContext`。

// 原生 SQL
users, err := gorm.G[User](db).Raw("SELECT * FROM users WHERE name = ? AND age > ?", "jinzhu", 18).Find(ctx)
// SELECT * FROM users WHERE name = "jinzhu" AND age > 18
```

总的来说，这些示例说明了理解 GORM 链式方法和实例管理行为的重要性，以确保数据库查询准确而高效。
