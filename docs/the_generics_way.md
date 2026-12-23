# The Generics Way to Use GORM

上游 GORM 从 `v1.30.0` 起引入了泛型接口 `gorm.G[T]`，与传统的 `*gorm.DB` 链式 API 并存。本 fork 更进一步：**`*gorm.DB` 上的查询和写入方法已从公开 API 中下线，类型化的泛型 API 是唯一的查询 API。** `*gorm.DB` 仍然负责连接、会话、事务、迁移、原生 SQL 和插件（见下文 [原生 SQL 出口](#raw)）。

与上游泛型接口相比，本 fork 的 API 有两处根本区别：

* 列不再是字符串，而是绑定了模型类型和值类型的 `gorm.Field[M, V]`。列是否属于模型 `M`、值的类型是否与列一致，都在编译期检查。
* 查询对象是不可变的值，可以随意复用和在 goroutine 间共享，不存在上游 `*gorm.DB` 「复用 Statement 导致条件串用」的问题。

本页介绍 API 的设计；每类操作的完整用法见 [创建](create.md)、[查询](query.md)、[更新](update.md)、[删除](delete.md)、[关联](associations.md)、[预加载](preload.md)。

## 泛型 API

本页的示例使用以下模型和列：

```go
type Company struct {
  ID   int
  Name string
}

type Pet struct {
  ID     uint
  UserID uint
  Name   string
}

type User struct {
  ID        uint
  Name      string
  Age       int
  CompanyID int
  Company   Company
  Pets      []Pet
  Friends   []*User `gorm:"many2many:user_friends"`
}

var (
  UserID      = gorm.Col(func(u *User) *uint { return &u.ID })
  UserName    = gorm.Col(func(u *User) *string { return &u.Name })
  UserAge     = gorm.Col(func(u *User) *int { return &u.Age })
  UserCompany = gorm.Rel(func(u *User) *Company { return &u.Company })
  UserPets    = gorm.RelMany(func(u *User) *[]Pet { return &u.Pets })
  UserFriends = gorm.RelManyPtr(func(u *User) *[]*User { return &u.Friends })

  CompanyID   = gorm.Col(func(c *Company) *int { return &c.ID })
  CompanyName = gorm.Col(func(c *Company) *string { return &c.Name })
  PetName     = gorm.Col(func(p *Pet) *string { return &p.Name })
)
```

最常用的操作：

```go
ctx := context.Background()

// 创建记录
gorm.G[User](db).Create(ctx, &User{Name: "Alice"})
gorm.G[User](db).CreateInBatches(ctx, &users, 10)

// 查询记录
user, err := gorm.G[User](db).Where(UserName.Eq("Jinzhu")).First(ctx)
users, err := gorm.G[User](db).Where(UserAge.Lte(18)).Find(ctx)

// 更新记录
gorm.G[User](db).Where(UserID.Eq(u.ID)).Update(ctx, UserAge.Set(18))
gorm.G[User](db).Where(UserID.Eq(u.ID)).Updates(ctx, User{Name: "Jinzhu", Age: 18})

// 删除记录
gorm.G[User](db).Where(UserID.Eq(u.ID)).Delete(ctx)
```

## 设计

### `G[M]`、`Entry[M]` 与 `Query[M]`

`gorm.G[M](db, opts...)` 是所有操作的入口，返回 `Entry[M]`。`Entry[M]` 内嵌 `Query[M]`，因此能做 `Query[M]` 能做的一切，另外还能写入新行：`Create`、`CreateInBatches`、`Save`、`Set(...).Create`，以及执行原生 SQL 的 `Raw`、`Exec`。

一旦调用 `Where`、`Order`、`Join` 等链式方法，得到的就是 `Query[M]`，它只能查询、更新和删除。「带条件的 Create」这类没有意义的组合在编译期就会被拒绝：

```go
// Entry 能写入
err := gorm.G[User](db).Omit(UserAge.Column).Create(ctx, &User{Name: "jinzhu"})
err = gorm.G[User](db).Set(UserName.Set("jinzhu"), UserAge.Set(18)).Create(ctx)
// INSERT INTO `users` (`age`,`name`) VALUES (18,"jinzhu")

// Where 之后是 Query，只能查询、更新、删除
q := gorm.G[User](db).Where(UserAge.Gt(18))
// q.Create(ctx, &u) // 编译错误：Query[User] 没有 Create
```

`Query[M]` 是不可变的值：每个链式方法都返回新的 `Query[M]`，原来的不受影响；SQL 在调用 `Find`、`First`、`Update` 等结束方法时才基于一个新的 Session 构建。所以一个查询可以作为公共前缀反复派生，也可以在多个 goroutine 中同时使用：

```go
named := gorm.G[User](db).Where(UserName.Eq("jinzhu"))
adults := named.Where(UserAge.Gte(18)) // named 本身不变
kids := named.Where(UserAge.Lt(18))

adults.Find(ctx) // SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` >= 18
kids.Find(ctx)   // SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` < 18
named.Count(ctx) // SELECT count(*) FROM `users` WHERE `users`.`name` = "jinzhu"
```

需要 `Query[M]` 类型的值（例如作为子查询或传给 `gorm.Pluck`）时，`Entry[M]` 用 `.Query` 取出内嵌的查询。`Query[M]` 实现了 `clause.Expression`，可以直接作为 SQL 参数，例如 `WhereRaw("amount > (?)", sub)`。

### 类型化的列：`Col`

列在包级别用 `gorm.Col` 声明一次。`gorm.Col` 对零值 `M` 调用选择器，根据返回指针的偏移和类型找到对应字段，得到 `Field[M, V]`：

```go
UserAge = gorm.Col(func(u *User) *int { return &u.Age }) // gorm.Field[User, int]
```

* 选择器返回的不是 `M` 的字段时，`gorm.Col` 直接 panic，语义同 `regexp.MustCompile`，所以只在包级变量初始化时调用。
* 只能经由嵌入的**指针**结构体访问的字段，选择器会对 nil 解引用，改用 `gorm.ColNamed[M, V]("Embedded.Field")`；它在构造时用反射校验字段存在且类型是 `V`。
* 数据库列名延迟到构建 SQL 时按 `column` 标签和命名策略解析，同一组列可用于不同配置的 `*gorm.DB`。
* `Field[M, V]` 内嵌去掉了值类型的 `Column[M]`。`Select`、`Omit`、`Group`、`Distinct` 只关心「哪一列」，接收的是 `Column[M]`，写作 `UserAge.Column`。

不做代码生成；列声明是手写的普通 Go 代码。

### 条件、排序、赋值

列上的方法产生三种值，都只能用于同一个模型 `M`：

| 类型 | 构造 | 用于 |
|---|---|---|
| `Cond[M]` | `Eq`、`Neq`、`Gt`、`Gte`、`Lt`、`Lte`、`Between`、`In`、`NotIn`、`IsNull`、`IsNotNull`；组合用 `gorm.And`、`gorm.Or`、`gorm.Not`；另有 `gorm.Like`、`gorm.EqCol`、`gorm.Match`、`gorm.PK`、`gorm.SQL` | `Where`、`Having`、Join / Preload 的条件 |
| `Order[M]` | `Asc()`、`Desc()` | `Order` |
| `Assign[M]` | `Set(v)`、`SetExpr(sql, args...)`；关联操作见下文 | `Update`、`UpdateObj`、`Set`、`FirstOrInit` / `FirstOrCreate` |

```go
gorm.G[User](db).Where(
  gorm.Or(UserName.Eq("jinzhu"), gorm.And(UserAge.Gt(18), UserAge.Lte(30))),
  gorm.Not(UserID.In(1, 2, 3)),
  gorm.Like(UserName, "jin%"),
).Order(UserAge.Desc(), UserName.Asc()).Find(ctx)
// SELECT * FROM `users` WHERE (`users`.`name` = "jinzhu" OR (`users`.`age` > 18 AND `users`.`age` <= 30))
// AND `users`.`id` NOT IN (1,2,3) AND `users`.`name` LIKE "jin%" ORDER BY `users`.`age` DESC,`users`.`name`

gorm.G[User](db).Where(UserID.Eq(1)).Update(ctx, UserName.Set("hello"), UserAge.SetExpr("age + ?", 1))
// UPDATE `users` SET `age`=age + 1,`name`="hello" WHERE `users`.`id` = 1

// gorm.G[User](db).Where(UserAge.Eq("18"))      // 编译错误：值类型不符
// gorm.G[User](db).Where(CompanyName.Eq("abc")) // 编译错误：Cond[Company] 不能用于 Query[User]
```

上游的 `Where(query interface{}, args...)` 要在运行期猜参数是字符串、map、结构体还是主键列表；这里拆成了各自独立的构造：结构体条件用 `gorm.Match(obj, cols...)`，主键用 `gorm.PK[M](ids...)`，原生 SQL 用 `WhereRaw`。

### 关联：`Relation` 与 `Assoc`

关联字段用 `gorm.Rel`（字段类型 `R`）、`gorm.RelPtr`（`*R`）、`gorm.RelMany`（`[]R`）、`gorm.RelManyPtr`（`[]*R`）声明为 `Relation[M, R]`，嵌套路径用 `gorm.Then(a, b)` 拼接，例如 `gorm.Then(UserFriends, UserPets)` 就是 `Friends.Pets`。同一个 `Relation` 用在四个地方：

* `Join`：`UserCompany.InnerJoin(...)` / `LeftJoin(...)`；
* `Preload`：`UserPets.Preload(...)`；
* 关联模式：`UserPets.Of(db, &user)` 返回 `Assoc[User, Pet]`，提供 `Find`、`Append`、`Replace`、`Delete`、`Clear`、`Count`；多个 owner 用 `OfAll` / `OfAllPtr`；
* 批量关联操作：作为 `Assign[M]` 传给 `Set`，如 `UserPets.Create(...)`、`CreateValues`、`Unlink`、`Delete`、`Update`。

```go
pets, err := UserPets.Of(db, &user).Find(ctx, PetName.Neq(""))
err = UserPets.Of(db, &user).Append(ctx, &Pet{Name: "pet1"})
count, err := UserPets.Of(db, &user).Count(ctx)

// 给所有成年用户各建一只宠物
_, err = gorm.G[User](db).Where(UserAge.Gte(18)).Set(UserPets.Create(PetName.Set("pet"))).Update(ctx)
```

### <span id="raw">原生 SQL 出口</span>

类型化 API 表达不了的部分，用带 `Raw` 后缀的方法或 `*gorm.DB` 上保留的方法写原生 SQL。只有这些入口接收 `any`：

| 用途 | 方法 |
|---|---|
| 条件 | `WhereRaw`、`HavingRaw`；`gorm.SQL[M](sql, args...)` 是可以放进 `gorm.Or` / `gorm.And` / `gorm.Not` 的原生条件 |
| 列与排序 | `SelectRaw`、`OmitRaw`、`DistinctRaw`、`GroupRaw`、`OrderRaw` |
| 表与 Join | `Table`、`TableExpr`、`JoinRaw` |
| 子句 | `gorm.G[M](db, clause...)`、`Clauses(...)` |
| 整条 SQL | `gorm.G[M](db).Raw(...)`、`gorm.G[M](db).Exec(...)`；`*gorm.DB` 的 `Raw`、`Exec`、`Row`、`Rows`、`Scan`、`ScanRows` |

```go
gorm.G[User](db).Where(UserAge.Gt(18)).WhereRaw("name LIKE ? OR nickname LIKE ?", "jin%", "jin%").Find(ctx)
// SELECT * FROM `users` WHERE `users`.`age` > 18 AND (name LIKE "jin%" OR nickname LIKE "jin%")

gorm.G[User](db).Where(gorm.Or(UserAge.Gt(18), gorm.SQL[User]("name = ?", "jinzhu"))).Find(ctx)
// SELECT * FROM `users` WHERE (`users`.`age` > 18 OR name = "jinzhu")
```

`*gorm.DB` 上仍然公开的方法：`Session`、`WithContext`、`Debug`、`Transaction`、`Begin`、`Commit`、`Rollback`、`SavePoint`、`RollbackTo`、`Connection`、`Set`、`Get`、`InstanceSet`、`InstanceGet`、`Callback`、`AddError`、`DB`、`Use`、`ToSQL`、`Migrator`、`AutoMigrate`、`Clauses`、`Raw`、`Exec`、`Row`、`Rows`、`Scan`、`ScanRows`、`Table`、`Limit`、`Scopes`。`Model`、`Where`、`Find`、`Create`、`Update`、`Delete`、`Association` 等查询和写入方法都已下线。

### 为什么有些操作是顶层函数

Go 的方法不能带自己的类型参数，`q.Scan[R]()` 写不出来。凡是需要 `M` 之外的第二个类型的操作，都只能写成顶层函数：

| 函数 | 额外的类型 |
|---|---|
| `gorm.ScanAs[R](ctx, q)`、`gorm.ScanInto[R](ctx, q)` | 结果类型 `R` |
| `gorm.Pluck(ctx, q, field)` | 列的值类型 `V` |
| `gorm.Like(field, pattern)`、`gorm.NotLike` | 约束 `V ~string`（方法不能给 `V` 追加约束） |
| `gorm.EqCol(a, b)`、`NeqCol`、`GtCol`、`LtCol` | 要求两列的 `V` 相同 |
| `gorm.On(a, b)` | 被 join 的模型 `J` |
| `gorm.Then(a, b)` | 嵌套关联的目标 `S` |
| `gorm.SetupJoinTable[M, R, JT](db, rel)` | 连接表模型 `JT` |

```go
type Result struct {
  Name  string
  Total int
}

q := gorm.G[User](db).Where(UserAge.Gt(18))
names, err := gorm.Pluck(ctx, q, UserName) // []string
// SELECT `name` FROM `users` WHERE `users`.`age` > 18
results, err := gorm.ScanAs[Result](ctx, q.SelectRaw("name, sum(age) AS total").Group(UserName.Column))
// SELECT name, sum(age) AS total FROM `users` WHERE `users`.`age` > 18 GROUP BY `users`.`name`
```

## 子句与插件

泛型 API 完整支持 GORM 的高级特性：通过 `gorm.G` 的可选参数传入子句(clause)或插件(plugin)扩展，以支持 Upsert、执行计划、读写分离等功能：

```go
// OnConflict：插入冲突时的处理
err := gorm.G[Language](db, clause.OnConflict{DoNothing: true}).Create(ctx, &lang)
err = gorm.G[Language](db, clause.OnConflict{
  Columns:   []clause.Column{{Name: "id"}},
  DoUpdates: clause.Assignments(map[string]interface{}{"count": gorm.Expr("GREATEST(count, VALUES(count))")}),
}).Create(ctx, &lang)

// Hints 执行计划
users, err := gorm.G[User](db,
  hints.New("MAX_EXECUTION_TIME(100)"),
  hints.New("USE_INDEX(t1, idx1)"),
).Find(ctx)
// SELECT /*+ MAX_EXECUTION_TIME(100) USE_INDEX(t1, idx1) */ * FROM `users`

// 读写分离，强制使用写库进行读操作
users, err = gorm.G[User](db, dbresolver.Write).Find(ctx)

// 获取原始执行结果信息
result := gorm.WithResult()
err = gorm.G[User](db, result).CreateInBatches(ctx, &users, 2)
// result.RowsAffected
// result.Result.LastInsertId()
```

## Join / Preload

- **Join**：`Relation` 上的 `InnerJoin` / `LeftJoin` 选择 Join 类型，并把关联数据加载进模型；可选的配置函数接收 `JoinQuery[R]`，用 `Where` 给 ON 子句追加条件，用 `Select` / `Omit` 选列，用 `As` 指定别名，用 `From` 改为 join 子查询。只按列关联、不加载数据的 join 用 `gorm.On(a, b)`。

```go
// 只加载拥有公司信息的用户
users, err := gorm.G[User](db).Join(UserCompany.InnerJoin()).Find(ctx)
// SELECT `users`.`id`,`users`.`name`,`users`.`age`,`users`.`company_id`,`Company`.`id` AS `Company__id`,`Company`.`name` AS `Company__name`
// FROM `users` INNER JOIN `companies` `Company` ON `users`.`company_id` = `Company`.`id`

// 使用 Left Join 并自定义关联表的过滤条件
user, err := gorm.G[User](db).Join(UserCompany.LeftJoin(func(j gorm.JoinQuery[Company]) gorm.JoinQuery[Company] {
  return j.Where(CompanyName.Eq(company.Name))
})).Where(UserName.Eq(u.Name)).First(ctx)
// ... LEFT JOIN `companies` `Company` ON `users`.`company_id` = `Company`.`id` AND `Company`.`name` = "c"
// WHERE `users`.`name` = "jinzhu" ORDER BY `users`.`id` LIMIT 1

// 从子查询构建 Join
users, err = gorm.G[User](db).Join(UserCompany.LeftJoin(func(j gorm.JoinQuery[Company]) gorm.JoinQuery[Company] {
  return j.From(gorm.G[Company](db).Select(CompanyID.Column, CompanyName.Column).Query).As("t").
    Where(CompanyName.Eq(u.Company.Name))
})).Find(ctx)
// ... LEFT JOIN (SELECT `id`,`name` FROM `companies`) AS `t` ON `t`.`name` = "c"
```

`From` 子查询 join 的 ON 子句只包含 `Where` 给出的条件，不会自动加上外键关联条件。

- **Preload**：配置函数接收 `PreloadQuery[R]`，支持 `Where`、`Select`、`Order`、`Limit` 等；`LimitPerRecord` 选项在预加载集合关联时为每条主记录限制关联数量（many2many 关联不支持）。

```go
// 带条件的关联加载
users, err := gorm.G[User](db).Preload(UserFriends.Preload(func(p gorm.PreloadQuery[User]) gorm.PreloadQuery[User] {
  return p.Where(UserAge.Gt(14))
})).Where(UserAge.Gt(18)).Find(ctx)

// 预加载朋友及其宠物
users, err = gorm.G[User](db).Preload(gorm.Then(UserFriends, UserPets).Preload()).Where(UserAge.Gt(18)).Find(ctx)

// 预加载朋友及其宠物信息，朋友按年龄从大到小排序，每个朋友最多预加载 2 个宠物
users, err = gorm.G[User](db).Preload(UserFriends.Preload(func(p gorm.PreloadQuery[User]) gorm.PreloadQuery[User] {
  return p.Select(UserID.Column, UserName.Column).Order(UserAge.Desc())
})).Preload(gorm.Then(UserFriends, UserPets).Preload(func(p gorm.PreloadQuery[Pet]) gorm.PreloadQuery[Pet] {
  return p.LimitPerRecord(2)
})).Find(ctx)
```

## 复杂 Raw SQL 支持

`Raw` 方法执行原始 SQL 查询，结果按模型 `M` 扫描，适用于某些非常规或复杂语句的场景：

```go
users, err := gorm.G[User](db).Raw("SELECT name FROM users WHERE id = ?", user.ID).Find(ctx)
```

结果不是模型 `M` 时，用 `gorm.ScanAs[R](ctx, gorm.G[User](db).Raw(...))`。

上游推荐用 [gorm CLI](https://gorm.io/cli/index.html) 从带 SQL 模板注释的 interface 生成类型安全的查询代码。生成的代码基于上游的泛型接口（`gorm.Interface[T]`、`gorm.ChainInterface[T]` 等），这些接口在本 fork 中已删除，因此**本 fork 不支持 gorm CLI 生成的代码**；需要原生查询时直接使用 `Raw` / `WhereRaw`，参数一律通过 `?` 或 `@name` 占位符传入，不要拼接字符串（见 [安全](security.md)）。

## 小结

本 fork 把上游的「泛型接口与传统接口并存」收敛为只有一套类型化 API：列与值的类型错误在编译期暴露，查询对象不可变、可安全复用，原生 SQL 只在名字带 `Raw` 的入口出现，便于审查。代价是需要为每个模型手写列声明，以及少数需要额外类型参数的操作以顶层函数的形式出现。

从上游代码迁移时，新旧写法的对照见各 CRUD 页面以及 [更新日志](changelog.md)。
