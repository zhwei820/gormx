# 查询

本页示例使用下面的模型和列：

```go
type User struct {
  ID        uint
  Name      string
  Age       uint8
  Role      string
  CompanyID int
  Company   Company
  CreatedAt time.Time
  UpdatedAt time.Time
}

type Company struct {
  ID    int
  Name  string
  Alive bool
}

type Order struct {
  ID        uint
  Amount    int
  CreatedAt time.Time
}

var (
  UserID        = gorm.Col(func(u *User) *uint { return &u.ID })
  UserName      = gorm.Col(func(u *User) *string { return &u.Name })
  UserAge       = gorm.Col(func(u *User) *uint8 { return &u.Age })
  UserRole      = gorm.Col(func(u *User) *string { return &u.Role })
  UserCreatedAt = gorm.Col(func(u *User) *time.Time { return &u.CreatedAt })
  UserUpdatedAt = gorm.Col(func(u *User) *time.Time { return &u.UpdatedAt })
  UserCompany   = gorm.Rel(func(u *User) *Company { return &u.Company })

  CompanyID    = gorm.Col(func(c *Company) *int { return &c.ID })
  CompanyName  = gorm.Col(func(c *Company) *string { return &c.Name })
  CompanyAlive = gorm.Col(func(c *Company) *bool { return &c.Alive })
)

ctx := context.Background()
```

## 检索单个对象

GORM 提供了 `First`、`Take`、`Last` 方法，以便从数据库中检索单个对象。当查询数据库时它添加了 `LIMIT 1` 条件，且没有找到记录时，它会返回 `ErrRecordNotFound` 错误

```go
// 获取第一条记录（主键升序）
user, err := gorm.G[User](db).First(ctx)
// SELECT * FROM `users` ORDER BY `users`.`id` LIMIT 1

// 获取一条记录，没有指定排序字段
user, err := gorm.G[User](db).Take(ctx)
// SELECT * FROM `users` LIMIT 1

// 获取最后一条记录（主键降序）
user, err := gorm.G[User](db).Last(ctx)
// SELECT * FROM `users` ORDER BY `users`.`id` DESC LIMIT 1

// 检查 ErrRecordNotFound 错误
errors.Is(err, gorm.ErrRecordNotFound)
```

需要找到的记录数时，把 `gorm.WithResult()` 传给 `G`：

```go
result := gorm.WithResult()
user, err := gorm.G[User](db, result).First(ctx)
result.RowsAffected // 返回找到的记录数
```

> **注意** 如果你想避免 `ErrRecordNotFound` 错误，可以使用 `Find`，比如 `gorm.G[User](db).Limit(1).Find(ctx)`，它返回一个切片，没有记录时切片为空。

> **注意** 只取单个对象时使用不带 `Limit` 的 `Find` 会查询整张表，再只用第一条结果，结果不确定且性能差。

`First` 和 `Last` 方法会按主键排序，分别找到第一条和最后一条记录。排序依据的是 `G[M]` 的类型参数 `M` 的主键；如果 `M` 没有定义主键，那么将按 `M` 的第一个字段进行排序。例如：

```go
// 可以：M 是 User
user, err := gorm.G[User](db).First(ctx)
// SELECT * FROM `users` ORDER BY `users`.`id` LIMIT 1

// 不行：map 没有主键，返回 "model value required" 错误
result, err := gorm.G[map[string]any](db).Table("users").First(ctx)

// 改用 Take
result, err := gorm.G[map[string]any](db).Table("users").Take(ctx)

// 使用带别名的 Table、Joins 或自定义投影时，First 和 Last 仍然按当前表的主键追加排序
type Result struct {
  ID   int
  Name string
}
joinResult, err := gorm.G[Result](db).Table("user_languages ul").
  SelectRaw("l.id, l.name").
  JoinRaw("JOIN languages l ON l.code = ul.language_code").
  OrderRaw("l.name DESC").
  First(ctx)
// SELECT l.id, l.name FROM user_languages ul JOIN languages l ON l.code = ul.language_code ORDER BY l.name DESC,`ul`.`id` LIMIT 1

// 自己指定了排序时使用 Take
joinResult, err := gorm.G[Result](db).Table("user_languages ul").
  SelectRaw("l.id, l.name").
  JoinRaw("JOIN languages l ON l.code = ul.language_code").
  OrderRaw("l.name DESC").
  Take(ctx)
// SELECT l.id, l.name FROM user_languages ul JOIN languages l ON l.code = ul.language_code ORDER BY l.name DESC LIMIT 1

// 没有定义主键，按第一个字段（即 `Code`）排序
type Language struct {
  Code string
  Name string
}
language, err := gorm.G[Language](db).First(ctx)
// SELECT * FROM `languages` ORDER BY `languages`.`code` LIMIT 1
```

### 根据主键检索

使用 `gorm.PK` 条件按主键检索对象，它对数字和字符串主键都适用，参数会作为绑定变量传给数据库。如果要用原生 SQL 拼接字符串条件，需要额外注意避免 SQL 注入；查看 [Security](security.md) 部分来了解详情。

```go
user, err := gorm.G[User](db).Where(gorm.PK[User](10)).First(ctx)
// SELECT * FROM `users` WHERE `users`.`id` = 10 ORDER BY `users`.`id` LIMIT 1

user, err := gorm.G[User](db).Where(gorm.PK[User]("10")).First(ctx)
// SELECT * FROM `users` WHERE `users`.`id` = "10" ORDER BY `users`.`id` LIMIT 1

// 多个主键
users, err := gorm.G[User](db).Where(gorm.PK[User](1, 2, 3)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`id` IN (1,2,3)

// 也可以使用主键列
user, err := gorm.G[User](db).Where(UserID.Eq(10)).First(ctx)
// SELECT * FROM `users` WHERE `users`.`id` = 10 ORDER BY `users`.`id` LIMIT 1
```

如果主键是字符串(例如像uuid)，查询写法相同：

```go
user, err := gorm.G[User](db).Where(gorm.PK[User]("1b74413f-f3b8-409f-ac47-e8c062e3472a")).First(ctx)
// SELECT * FROM `users` WHERE `users`.`id` = "1b74413f-f3b8-409f-ac47-e8c062e3472a" ORDER BY `users`.`id` LIMIT 1
```

查询方法不接收目标对象，而是返回新的值，所以不会再像旧 API 那样用目标对象上已有的主键值构建条件；按主键查询请显式写 `gorm.PK` 条件。

> **注意** 如果您使用 gorm 的特定字段类型（例如 `gorm.DeletedAt`），它将运行不同的查询来检索对象。

```go
type User struct {
  ID           string `gorm:"primarykey;size:16"`
  Name         string `gorm:"size:24"`
  DeletedAt    gorm.DeletedAt `gorm:"index"`
}

user, err := gorm.G[User](db).Where(gorm.PK[User]("15")).First(ctx)
// SELECT * FROM `users` WHERE `users`.`id` = "15" AND `users`.`deleted_at` IS NULL ORDER BY `users`.`id` LIMIT 1
```

## 检索全部对象

```go
// 获取全部记录
result := gorm.WithResult()
users, err := gorm.G[User](db, result).Find(ctx)
// SELECT * FROM `users`

result.RowsAffected // 返回找到的记录数，等于 `len(users)`
err                 // 返回错误
```

## 条件

### 类型化条件

列上的方法（`Eq`、`Neq`、`Gt`、`Gte`、`Lt`、`Lte`、`Between`、`In`、`NotIn`、`IsNull`、`IsNotNull`）和包级函数（`gorm.Like`、`gorm.NotLike`、`gorm.EqCol` 等）生成 `Cond[M]`，`Where` 的多个条件之间用 AND 连接：

```go
// 获取第一条匹配的记录
user, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).First(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" ORDER BY `users`.`id` LIMIT 1

// 获取全部匹配的记录
users, err := gorm.G[User](db).Where(UserName.Neq("jinzhu")).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` <> "jinzhu"

// IN
users, err := gorm.G[User](db).Where(UserName.In("jinzhu", "jinzhu 2")).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` IN ("jinzhu","jinzhu 2")

// LIKE
users, err := gorm.G[User](db).Where(gorm.Like(UserName, "%jin%")).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` LIKE "%jin%"

// AND
users, err := gorm.G[User](db).Where(UserName.Eq("jinzhu"), UserAge.Gte(22)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` >= 22

// Time
users, err := gorm.G[User](db).Where(UserUpdatedAt.Gt(lastWeek)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`updated_at` > "2000-01-01 00:00:00"

// BETWEEN
users, err := gorm.G[User](db).Where(UserCreatedAt.Between(lastWeek, today)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`created_at` BETWEEN "2000-01-01 00:00:00" AND "2000-01-08 00:00:00"
```

### String 条件

列方法表达不了的条件用 `WhereRaw` 写原生 SQL；需要放进 `gorm.Or` / `gorm.And` / `gorm.Not` 时，用 `gorm.SQL[M](...)` 得到一个原生 SQL 的 `Cond[M]`：

```go
user, err := gorm.G[User](db).WhereRaw("name = ?", "jinzhu").First(ctx)
// SELECT * FROM `users` WHERE name = "jinzhu" ORDER BY `users`.`id` LIMIT 1

users, err := gorm.G[User](db).WhereRaw("name IN ?", []string{"jinzhu", "jinzhu 2"}).Find(ctx)
// SELECT * FROM `users` WHERE name IN ("jinzhu","jinzhu 2")

users, err := gorm.G[User](db).WhereRaw("name = ? AND age >= ?", "jinzhu", "22").Find(ctx)
// SELECT * FROM `users` WHERE name = "jinzhu" AND age >= "22"
```

### Struct 条件

`gorm.Match` 用结构体的非零字段构建条件；按主键列表查询使用 `gorm.PK`。本 fork 不提供 map 条件，请改为逐列写 `Eq`。

```go
// Struct
user, err := gorm.G[User](db).Where(gorm.Match(User{Name: "jinzhu", Age: 20})).First(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` = 20 ORDER BY `users`.`id` LIMIT 1

// 原来的 map 条件
users, err := gorm.G[User](db).Where(UserName.Eq("jinzhu"), UserAge.Eq(20)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` = 20

// 主键切片
users, err := gorm.G[User](db).Where(gorm.PK[User](20, 21, 22)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`id` IN (20,21,22)
```

> **注意** 使用结构体查询时，GORM 只会用非零字段构建条件，也就是说如果字段的值为 `0`、`''`、`false` 或其他[零值](https://tour.golang.org/basics/12)，就不会用来构建查询条件，例如：

```go
users, err := gorm.G[User](db).Where(gorm.Match(User{Name: "jinzhu", Age: 0})).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu"
```

要在查询条件中包含零值，可以直接用列条件，或者用 `gorm.Match` 指定列（见下节）：

```go
users, err := gorm.G[User](db).Where(UserName.Eq("jinzhu"), UserAge.Eq(0)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` = 0
```

### <span id="specify_search_fields">指定结构体查询字段</span>

使用结构体查询时，可以把列传给 `gorm.Match`，只用这些列的值（包括零值）构建条件，例如：

```go
users, err := gorm.G[User](db).Where(gorm.Match(User{Name: "jinzhu"}, UserName.Column, UserAge.Column)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" AND `users`.`age` = 0

users, err := gorm.G[User](db).Where(gorm.Match(User{Name: "jinzhu"}, UserAge.Column)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`age` = 0
```

### <span id="inline_conditions">内联条件</span>

本 fork 不提供内联条件：`First`、`Find` 等方法只接收 `ctx`，条件一律写在 `Where` / `WhereRaw` 里。

```go
users, err := gorm.G[User](db).WhereRaw("name <> ? AND age > ?", "jinzhu", 20).Find(ctx)
// SELECT * FROM `users` WHERE name <> "jinzhu" AND age > 20
```

### Not 条件

用 `gorm.Not` 构建 NOT 条件，它可以包住任意条件

```go
user, err := gorm.G[User](db).Where(gorm.Not(UserName.Eq("jinzhu"))).First(ctx)
// SELECT * FROM `users` WHERE `users`.`name` <> "jinzhu" ORDER BY `users`.`id` LIMIT 1

// Not In
users, err := gorm.G[User](db).Where(UserName.NotIn("jinzhu", "jinzhu 2")).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`name` NOT IN ("jinzhu","jinzhu 2")

// Struct
user, err := gorm.G[User](db).Where(gorm.Not(gorm.Match(User{Name: "jinzhu", Age: 18}))).First(ctx)
// SELECT * FROM `users` WHERE NOT (`users`.`name` = "jinzhu" AND `users`.`age` = 18) ORDER BY `users`.`id` LIMIT 1

// 不在主键切片中
user, err := gorm.G[User](db).Where(gorm.Not(gorm.PK[User](1, 2, 3))).First(ctx)
// SELECT * FROM `users` WHERE `users`.`id` NOT IN (1,2,3) ORDER BY `users`.`id` LIMIT 1
```

### Or 条件

查询上没有 `Or` 方法，用 `gorm.Or` 把条件组合起来：

```go
users, err := gorm.G[User](db).Where(gorm.Or(UserRole.Eq("admin"), UserRole.Eq("super_admin"))).Find(ctx)
// SELECT * FROM `users` WHERE (`users`.`role` = "admin" OR `users`.`role` = "super_admin")

// Struct
users, err := gorm.G[User](db).Where(gorm.Or(UserName.Eq("jinzhu"), gorm.Match(User{Name: "jinzhu 2", Age: 18}))).Find(ctx)
// SELECT * FROM `users` WHERE (`users`.`name` = "jinzhu" OR (`users`.`name` = "jinzhu 2" AND `users`.`age` = 18))

// 多个列条件
users, err := gorm.G[User](db).Where(gorm.Or(UserName.Eq("jinzhu"), gorm.And(UserName.Eq("jinzhu 2"), UserAge.Eq(18)))).Find(ctx)
// SELECT * FROM `users` WHERE (`users`.`name` = "jinzhu" OR (`users`.`name` = "jinzhu 2" AND `users`.`age` = 18))
```

更复杂的 SQL 查询，请参考 [高级查询中的 Group 条件](advanced_query.md#group_conditions)。

## 选择特定字段

`Select` 允许您指定要从数据库中检索的字段。否则，GORM 默认会选择所有字段。

```go
users, err := gorm.G[User](db).Select(UserName.Column, UserAge.Column).Find(ctx)
// SELECT `name`,`age` FROM `users`

rows, err := gorm.G[User](db).SelectRaw("COALESCE(age,?)", 42).Rows(ctx)
// SELECT COALESCE(age,42) FROM `users`
```

另请参阅 [智能选择字段](advanced_query.md#smart_select)

## 排序

指定从数据库检索记录时的排序方式

```go
users, err := gorm.G[User](db).Order(UserAge.Desc(), UserName.Asc()).Find(ctx)
// SELECT * FROM `users` ORDER BY `users`.`age` DESC,`users`.`name`

// 多次 Order
users, err := gorm.G[User](db).Order(UserAge.Desc()).Order(UserName.Asc()).Find(ctx)
// SELECT * FROM `users` ORDER BY `users`.`age` DESC,`users`.`name`

// 原生 SQL
users, err := gorm.G[User](db).OrderRaw("age desc, name").Find(ctx)
// SELECT * FROM `users` ORDER BY age desc, name

users, err := gorm.G[User](db).OrderRaw("FIELD(id,?)", []int{1, 2, 3}).Find(ctx)
// SELECT * FROM `users` ORDER BY FIELD(id,1,2,3)
```

## Limit & Offset

`Limit` 指定要检索的最大记录数；`Offset` 指定开始返回记录前要跳过的记录数

```go
users, err := gorm.G[User](db).Limit(3).Find(ctx)
// SELECT * FROM `users` LIMIT 3

// 用 -1 取消 Limit 条件
q := gorm.G[User](db).Limit(10)
users1, err := q.Find(ctx)
// SELECT * FROM `users` LIMIT 10 (users1)
users2, err := q.Limit(-1).Find(ctx)
// SELECT * FROM `users` (users2)

users, err := gorm.G[User](db).Offset(3).Find(ctx)
// SELECT * FROM `users` OFFSET 3

users, err := gorm.G[User](db).Limit(10).Offset(5).Find(ctx)
// SELECT * FROM `users` LIMIT 10 OFFSET 5

// 用 -1 取消 Offset 条件
q := gorm.G[User](db).Offset(10)
users1, err := q.Find(ctx)
// SELECT * FROM `users` OFFSET 10 (users1)
users2, err := q.Offset(-1).Find(ctx)
// SELECT * FROM `users` (users2)
```

如何实现分页器，请参考 [分页](scopes.md#pagination)

## Group By & Having

结果不是模型本身时，用 `gorm.ScanAs`（多行）或 `gorm.ScanInto`（单行，没有记录时不报错）扫描到自定义结构体：

```go
type result struct {
  Name  string
  Total int
}

r, err := gorm.ScanInto[result](ctx, gorm.G[User](db).SelectRaw("name, sum(age) as total").Where(gorm.Like(UserName, "group%")).Group(UserName.Column).Limit(1))
// SELECT name, sum(age) as total FROM `users` WHERE `users`.`name` LIKE "group%" GROUP BY `users`.`name` LIMIT 1

rs, err := gorm.ScanAs[result](ctx, gorm.G[User](db).SelectRaw("name, sum(age) as total").Group(UserName.Column).Having(UserName.Eq("group")))
// SELECT name, sum(age) as total FROM `users` GROUP BY `users`.`name` HAVING `users`.`name` = "group"

rows, err := gorm.G[Order](db).SelectRaw("date(created_at) as date, sum(amount) as total").GroupRaw("date(created_at)").Rows(ctx)
defer rows.Close()
for rows.Next() {
  ...
}

rows, err := gorm.G[Order](db).SelectRaw("date(created_at) as date, sum(amount) as total").GroupRaw("date(created_at)").HavingRaw("sum(amount) > ?", 100).Rows(ctx)
defer rows.Close()
for rows.Next() {
  ...
}

type Result struct {
  Date  time.Time
  Total int64
}
results, err := gorm.ScanAs[Result](ctx, gorm.G[Order](db).SelectRaw("date(created_at) as date, sum(amount) as total").GroupRaw("date(created_at)").HavingRaw("sum(amount) > ?", 100))
// SELECT date(created_at) as date, sum(amount) as total FROM `orders` GROUP BY date(created_at) HAVING sum(amount) > 100
```

## Distinct

从模型中选择不同的值

```go
users, err := gorm.G[User](db).Distinct(UserName.Column, UserAge.Column).Order(UserName.Asc(), UserAge.Desc()).Find(ctx)
// SELECT DISTINCT `name`,`age` FROM `users` ORDER BY `users`.`name`,`users`.`age` DESC
```

`Distinct` 也可以配合 [`Pluck`](advanced_query.md#pluck) 和 [`Count`](advanced_query.md#count) 使用

## Joins

### 关联 Join

`Join` 接收由关联（`gorm.Rel` 等声明的 `Relation`）构建的 join：`InnerJoin` / `LeftJoin` 指定 join 类型，可选的函数参数在 `JoinQuery` 上追加 ON 条件、选择列、指定别名或改用子查询。关联 join 会把关联对象加载进结果，只用一条 SQL 完成预加载：

```go
users, err := gorm.G[User](db).Join(UserCompany.LeftJoin()).Find(ctx)
// SELECT `users`.`id`,`users`.`name`,`users`.`age`,...,`Company`.`id` AS `Company__id`,`Company`.`name` AS `Company__name`,`Company`.`alive` AS `Company__alive` FROM `users` LEFT JOIN `companies` `Company` ON `users`.`company_id` = `Company`.`id`

// inner join：只加载有 company 的用户
users, err := gorm.G[User](db).Join(UserCompany.InnerJoin()).Find(ctx)
// SELECT `users`.`id`,`users`.`name`,`users`.`age`,...,`Company`.`id` AS `Company__id`,`Company`.`name` AS `Company__name`,`Company`.`alive` AS `Company__alive` FROM `users` INNER JOIN `companies` `Company` ON `users`.`company_id` = `Company`.`id`
```

带条件的 Join

```go
users, err := gorm.G[User](db).Join(UserCompany.LeftJoin(func(j gorm.JoinQuery[Company]) gorm.JoinQuery[Company] {
  return j.Where(CompanyAlive.Eq(true))
})).Find(ctx)
// SELECT `users`.`id`,`users`.`name`,`users`.`age`,...,`Company`.`id` AS `Company__id`,`Company`.`name` AS `Company__name`,`Company`.`alive` AS `Company__alive` FROM `users` LEFT JOIN `companies` `Company` ON `users`.`company_id` = `Company`.`id` AND `Company`.`alive` = true
```

用子查询代替关联表时，ON 子句只包含 `Where` 里给出的条件，关联键要自己写：

```go
users, err := gorm.G[User](db).Join(UserCompany.LeftJoin(func(j gorm.JoinQuery[Company]) gorm.JoinQuery[Company] {
  return j.From(gorm.G[Company](db).Select(CompanyID.Column, CompanyName.Column).Query).As("t").
    Where(gorm.SQL[Company]("t.id = users.company_id"), CompanyName.Eq("abc"))
})).Find(ctx)
// SELECT `users`.`id`,...,`t`.`id` AS `t__id`,`t`.`name` AS `t__name` FROM `users` LEFT JOIN (SELECT `id`,`name` FROM `companies`) AS `t` ON (t.id = users.company_id AND `t`.`name` = "abc")
```

更多详情请参考 [预加载（Eager Loading）](preload.md)。

### 原生 Join

`JoinRaw` 写原生的 JOIN 子句：

```go
type result struct {
  Name  string
  Email string
}

results, err := gorm.ScanAs[result](ctx, gorm.G[User](db).SelectRaw("users.name, emails.email").JoinRaw("left join emails on emails.user_id = users.id"))
// SELECT users.name, emails.email FROM `users` left join emails on emails.user_id = users.id

rows, err := gorm.G[User](db).SelectRaw("users.name, emails.email").JoinRaw("left join emails on emails.user_id = users.id").Rows(ctx)
for rows.Next() {
  ...
}

// 带参数的多个 join
user, err := gorm.G[User](db).
  JoinRaw("JOIN emails ON emails.user_id = users.id AND emails.email = ?", "jinzhu@example.org").
  JoinRaw("JOIN credit_cards ON credit_cards.user_id = users.id").
  WhereRaw("credit_cards.number = ?", "411111111111").
  First(ctx)
```

两张表之间没有声明关联、只想按列相等 join 而不加载对方时，可以用 `gorm.On`：

```go
type Email struct {
  ID     uint
  UserID uint
  Email  string
}

var (
  EmailUserID = gorm.Col(func(e *Email) *uint { return &e.UserID })
  EmailEmail  = gorm.Col(func(e *Email) *string { return &e.Email })
)

users, err := gorm.G[User](db).Join(gorm.On(UserID, EmailUserID).Where(EmailEmail.Eq("jinzhu@example.org")).Inner()).Find(ctx)
// SELECT `users`.`id`,`users`.`name`,... FROM `users` INNER JOIN `emails` ON (`users`.`id` = `emails`.`user_id` AND `emails`.`email` = "jinzhu@example.org")
```

#### Joins 一个衍生表

你也可以使用 `JoinRaw` 来 join 一个衍生表，查询本身可以作为参数传入。

```go
type User struct {
  Id  int
  Age int
}

type Order struct {
  UserId     int
  FinishedAt *time.Time
}

query := gorm.G[Order](db).Table("order").SelectRaw("MAX(order.finished_at) as latest").JoinRaw("left join user user on order.user_id = user.id").WhereRaw("user.age > ?", 18).GroupRaw("order.user_id")
orders, err := gorm.G[Order](db).Table("order").JoinRaw("join (?) q on order.finished_at = q.latest", query).Find(ctx)
// SELECT `order`.`user_id`,`order`.`finished_at` FROM `order` join (SELECT MAX(order.finished_at) as latest FROM `order` left join user user on order.user_id = user.id WHERE user.age > 18 GROUP BY `order`.`user_id`) q on order.finished_at = q.latest
```

## <span id="scan">Scan</span>

把结果扫描进其他结构体，用法和 `Find` 类似

```go
type Result struct {
  Name string
  Age  int
}

result, err := gorm.ScanInto[Result](ctx, gorm.G[User](db).Select(UserName.Column, UserAge.Column).Where(UserName.Eq("Antonio")))
// SELECT `name`,`age` FROM `users` WHERE `users`.`name` = "Antonio"

// 原生 SQL
result, err := gorm.ScanInto[Result](ctx, gorm.G[User](db).Raw("SELECT name, age FROM users WHERE name = ?", "Antonio"))
// SELECT name, age FROM users WHERE name = "Antonio"
```
