# 高级查询

本页示例使用下面的模型和列：

```go
type User struct {
  ID        uint
  Name      string
  Age       int
  Gender    string
  Role      string
  Processed bool
  // 很多很多字段
}

type Pet struct {
  ID   uint
  Name string
}

type Order struct {
  ID          uint
  Amount      int
  PayModeSign string
  Status      string
}

type Pizza struct {
  ID    uint
  Pizza string
  Size  string
}

var (
  UserID        = gorm.Col(func(u *User) *uint { return &u.ID })
  UserName      = gorm.Col(func(u *User) *string { return &u.Name })
  UserAge       = gorm.Col(func(u *User) *int { return &u.Age })
  UserProcessed = gorm.Col(func(u *User) *bool { return &u.Processed })

  PetName = gorm.Col(func(p *Pet) *string { return &p.Name })

  OrderAmount      = gorm.Col(func(o *Order) *int { return &o.Amount })
  OrderPayModeSign = gorm.Col(func(o *Order) *string { return &o.PayModeSign })
  OrderStatusCol   = gorm.Col(func(o *Order) *string { return &o.Status })

  PizzaPizza = gorm.Col(func(p *Pizza) *string { return &p.Pizza })
  PizzaSize  = gorm.Col(func(p *Pizza) *string { return &p.Size })
)

ctx := context.Background()
```

## <span id="smart_select">智能选择字段</span>

在 GORM 中，您可以使用 [`Select`](query.md) 方法有效地选择特定字段。 这在Model字段较多但只需要其中部分的时候尤其有用，比如编写API响应。

```go
type APIUser struct {
  ID   uint
  Name string
}

// 查询时会自动选择 `id`、`name` 字段
apiUsers, err := gorm.ScanAs[APIUser](ctx, gorm.G[User](db).Limit(10))
// SQL: SELECT `users`.`id`,`users`.`name` FROM `users` LIMIT 10
```

> **注意** 在 `QueryFields` 模式中, 所有的模型字段（model fields）都会被根据他们的名字选择。

```go
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  QueryFields: true,
})

// QueryFields 为 true 时的默认行为
users, err := gorm.G[User](db).Find(ctx)
// SQL: SELECT `users`.`id`, `users`.`name`, `users`.`age`, ... FROM `users`

// 在会话模式中使用 QueryFields
users, err := gorm.G[User](db.Session(&gorm.Session{QueryFields: true})).Find(ctx)
// SQL: SELECT `users`.`id`, `users`.`name`, `users`.`age`, ... FROM `users`
```

## 锁

GORM 支持多种类型的锁，例如：

```go
// 基本的 FOR UPDATE 锁
users, err := gorm.G[User](db).Clauses(clause.Locking{Strength: "UPDATE"}).Find(ctx)
// SQL: SELECT * FROM `users` FOR UPDATE
```

上述语句将会在事务（transaction）中锁定选中行（selected rows）。 可以被用于以下场景：当你准备在事务（transaction）中更新（update）一些行（rows）时，并且想要在本事务完成前，阻止（prevent）其他的事务（other transactions）修改你准备更新的选中行。

`Strength` 也可以被设置为 `SHARE` ，这种锁只允许其他事务读取（read）被锁定的内容，而无法修改（update）或者删除（delete）。

```go
users, err := gorm.G[User](db).Clauses(clause.Locking{
  Strength: "SHARE",
  Table:    clause.Table{Name: clause.CurrentTable},
}).Find(ctx)
// SQL: SELECT * FROM `users` FOR SHARE OF `users`
```

`Table`选项用于指定将要被锁定的表。 这在你想要 join 多个表，并且锁定其一时非常有用。

你也可以提供如 `NOWAIT` 的Options，这将尝试获取一个锁，如果锁不可用，导致了获取失败，函数将会立即返回一个error。 当一个事务等待其他事务释放它们的锁时，此Options（Nowait）可以阻止这种行为

```go
users, err := gorm.G[User](db).Clauses(clause.Locking{
  Strength: "UPDATE",
  Options:  "NOWAIT",
}).Find(ctx)
// SQL: SELECT * FROM `users` FOR UPDATE NOWAIT
```

Options也可以是`SKIP LOCKED`，设置后将跳过所有已经被其他事务锁定的行（any rows that are already locked by other transactions.）。 这在高并发情况下非常有用：那时你可能会想要对未经其他事务锁定的行进行操作（process ）。

想了解更多高级的锁策略，请参阅 [Raw SQL and SQL Builder](sql_builder.md)。

## 子查询

子查询（Subquery）是SQL中非常强大的功能，它允许嵌套查询。 把一个查询（`gorm.G[...]` 链出来的 `Query` 或 `Entry`）作为参数传入时，GORM 会自动生成子查询。

```go
// 简单子查询
orders, err := gorm.G[Order](db).WhereRaw("amount > (?)", gorm.G[Order](db).SelectRaw("AVG(amount)")).Find(ctx)
// SQL: SELECT * FROM `orders` WHERE amount > (SELECT AVG(amount) FROM `orders`)

// 嵌套子查询
type Result struct {
  Avgage float64
}
subQuery := gorm.G[User](db).SelectRaw("AVG(age)").Where(gorm.Like(UserName, "name%"))
results, err := gorm.ScanAs[Result](ctx, gorm.G[User](db).SelectRaw("AVG(age) as avgage").Group(UserName.Column).HavingRaw("AVG(age) > (?)", subQuery))
// SQL: SELECT AVG(age) as avgage FROM `users` GROUP BY `users`.`name` HAVING AVG(age) > (SELECT AVG(age) FROM `users` WHERE `users`.`name` LIKE "name%")
```

### <span id="from_subquery">From 子查询</span>

GORM 允许通过 `TableExpr` 在 FROM 子句中使用子查询，从而支持复杂的查询和数据组织。

```go
// 在 FROM 子句中使用子查询
users, err := gorm.G[User](db).TableExpr("(?) as u", gorm.G[User](db).Select(UserName.Column, UserAge.Column)).Where(UserAge.Eq(18)).Find(ctx)
// SQL: SELECT * FROM (SELECT `name`,`age` FROM `users`) as u WHERE `u`.`age` = 18

// 在 FROM 子句中组合多个子查询
subQuery1 := gorm.G[User](db).Select(UserName.Column)
subQuery2 := gorm.G[Pet](db).Select(PetName.Column)
users, err := gorm.G[User](db).TableExpr("(?) as u, (?) as p", subQuery1, subQuery2).Find(ctx)
// SQL: SELECT * FROM (SELECT `name` FROM `users`) as u, (SELECT `name` FROM `pets`) as p
```

## <span id="group_conditions">Group 条件</span>

GORM 中的Group条件（Group Conditions）提供了一种可读性更强，操作性更强的方法来写复杂的，涉及多个条件的 SQL 查询：用 `gorm.And`、`gorm.Or` 嵌套组合条件。

```go
// 使用 Group 条件的复杂 SQL 查询
pizzas, err := gorm.G[Pizza](db).Where(gorm.Or(
  gorm.And(PizzaPizza.Eq("pepperoni"), gorm.Or(PizzaSize.Eq("small"), PizzaSize.Eq("medium"))),
  gorm.And(PizzaPizza.Eq("hawaiian"), PizzaSize.Eq("xlarge")),
)).Find(ctx)
// SQL: SELECT * FROM `pizzas` WHERE ((`pizzas`.`pizza` = "pepperoni" AND (`pizzas`.`size` = "small" OR `pizzas`.`size` = "medium")) OR (`pizzas`.`pizza` = "hawaiian" AND `pizzas`.`size` = "xlarge"))
```

## 带多个列的 In

GORM 支持多列的 IN 子句（the IN clause with multiple columns），允许你在单次查询里基于多个字段值筛选数据。类型化条件没有多列 IN，用 `WhereRaw`：

```go
// 多列 IN
users, err := gorm.G[User](db).WhereRaw("(name, age, role) IN ?", [][]any{{"jinzhu", 18, "admin"}, {"jinzhu2", 19, "user"}}).Find(ctx)
// SQL: SELECT * FROM `users` WHERE (name, age, role) IN (("jinzhu",18,"admin"),("jinzhu2",19,"user"))
```

## 命名参数

GORM 支持命名的参数，提高SQL 查询的可读性和可维护性。 此功能使查询结构更加清晰、更加有条理，尤其是在有多个参数的复杂查询中。 `WhereRaw`、`gorm.SQL` 等原生 SQL 方法的命名参数可以使用 [`sql.NamedArg`](https://tip.golang.org/pkg/database/sql/#NamedArg) 或 `map[string]any{}`，你可以根据你的查询结构灵活提供。

```go
// 使用 sql.NamedArg 的命名参数
users, err := gorm.G[User](db).WhereRaw("name1 = @name OR name2 = @name", sql.Named("name", "jinzhu")).Find(ctx)
// SQL: SELECT * FROM `users` WHERE name1 = "jinzhu" OR name2 = "jinzhu"

// 使用 map 的命名参数
user, err := gorm.G[User](db).WhereRaw("name1 = @name OR name2 = @name", map[string]any{"name": "jinzhu"}).First(ctx)
// SQL: SELECT * FROM `users` WHERE name1 = "jinzhu" OR name2 = "jinzhu" ORDER BY `users`.`id` LIMIT 1
```

欲了解更多示例和详细信息，请参阅 [Raw SQL 和 SQL Builder](sql_builder.md#named_argument)

## Find 至 map

GORM 提供了灵活的数据查询，允许将结果扫描进（scanned into）`map[string]any` 或 `[]map[string]any`，这对动态数据结构非常有用。

以 `map[string]any` 作为 `G` 的类型参数时，一定要用 `Table` 显式地指定表名；也可以查询模型，再用 `gorm.ScanInto` / `gorm.ScanAs` 扫描进 map。

```go
// 用 Table 把单条结果扫描进 map（map 没有主键，用 Take 而不是 First）
result, err := gorm.G[map[string]any](db).Table("users").WhereRaw("id = ?", 1).Take(ctx)
// SQL: SELECT * FROM `users` WHERE id = 1 LIMIT 1

// 用 Table 把多条结果扫描进 map 切片
results, err := gorm.G[map[string]any](db).Table("users").Find(ctx)
// SQL: SELECT * FROM `users`

// 查询模型，扫描进 map
result, err := gorm.ScanInto[map[string]any](ctx, gorm.G[User](db).Where(UserID.Eq(1)))
// SQL: SELECT * FROM `users` WHERE `users`.`id` = 1
```

## FirstOrInit

GORM 的 `FirstOrInit` 方法用于获取与特定条件匹配的第一条记录，如果没有成功获取，就用 `Where` 中的等值条件初始化一个新实例。 它的两个参数分别对应旧 API 的 `Attrs` 和 `Assign`（都是 `[]gorm.Assign[M]`，不需要时传 `nil`），提供了更多的灵活性。

```go
// 如果没有找到 name 为 "non_existing" 的 User，就初始化一个新 User
user, err := gorm.G[User](db).Where(UserName.Eq("non_existing")).FirstOrInit(ctx, nil, nil)
// user -> User{Name: "non_existing"} if not found

// 检索名为 "jinzhu" 的 User
user, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).FirstOrInit(ctx, nil, nil)
// user -> User{ID: 111, Name: "jinzhu", Age: 18} if found

// 用结构体指定查询条件
user, err := gorm.G[User](db).Where(gorm.Match(User{Name: "jinzhu"})).FirstOrInit(ctx, nil, nil)
// user -> User{ID: 111, Name: "jinzhu", Age: 18} if found
```

### 使用 `Attrs` 进行初始化

当记录未找到，你可以通过第一个参数（attrs）用额外属性初始化结构体。 这些属性包含在新结构中，但不在 SQL 查询中使用。

```go
// 如果没有找到 User，用给定的条件和额外属性初始化
user, err := gorm.G[User](db).Where(UserName.Eq("non_existing")).FirstOrInit(ctx, []gorm.Assign[User]{UserAge.Set(20)}, nil)
// SQL: SELECT * FROM `users` WHERE `users`.`name` = "non_existing" ORDER BY `users`.`id` LIMIT 1
// user -> User{Name: "non_existing", Age: 20} if not found

// 如果找到了名为 "jinzhu" 的 User，attrs 会被忽略
user, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).FirstOrInit(ctx, []gorm.Assign[User]{UserAge.Set(20)}, nil)
// SQL: SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" ORDER BY `users`.`id` LIMIT 1
// user -> User{ID: 111, Name: "jinzhu", Age: 18} if found
```

### 为属性使用 `Assign`

第二个参数（assigns）允许您在结构上设置属性，不管是否找到记录。 这些属性设定在结构上，但不用于生成 SQL 查询，最终数据不会被保存到数据库。

```go
// 不管记录是否存在，都用给定的条件初始化并设置 assigns
user, err := gorm.G[User](db).Where(UserName.Eq("non_existing")).FirstOrInit(ctx, nil, []gorm.Assign[User]{UserAge.Set(20)})
// user -> User{Name: "non_existing", Age: 20} if not found

// 如果找到了名为 "jinzhu" 的 User，用 assigns 更新结构体
user, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).FirstOrInit(ctx, nil, []gorm.Assign[User]{UserAge.Set(20)})
// SQL: SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" ORDER BY `users`.`id` LIMIT 1
// user -> User{ID: 111, Name: "jinzhu", Age: 20} if found
```

`FirstOrInit` 以及它的 attrs 和 assigns, 提供了一种强大和灵活的方法来确保记录的存在，并且在一个步骤中以特定的属性初始化或更新。

## FirstOrCreate

`FirstOrCreate` 用于获取与特定条件匹配的第一条记录，或者如果没有找到匹配的记录，创建一个新的记录。 和 `FirstOrInit` 一样，条件写在 `Where` 里，两个参数分别对应 attrs 和 assigns。

本 fork 不能可靠地判断记录是新建的还是查到的：传入 `gorm.WithResult()` 得到的 `RowsAffected` 在两种情况下都是 1（查到时是查询返回的行数）。需要区分时，先用 `First` 查询，再按 `ErrRecordNotFound` 决定是否 `Create`。

```go
// 未找到时创建新记录
user, err := gorm.G[User](db).Where(UserName.Eq("non_existing")).FirstOrCreate(ctx, nil, nil)
// SQL: INSERT INTO `users` (`name`,...) VALUES ("non_existing",...);
// user -> User{ID: 112, Name: "non_existing"}

// 找到了就不会创建新记录
user, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).FirstOrCreate(ctx, nil, nil)
// user -> User{ID: 111, Name: "jinzhu", Age: 18}
```

### 配合 `Attrs` 使用 FirstOrCreate

attrs 可以用于指定新记录的附加属性。 这些属性用于创建，但不在初始搜索查询中。

```go
// 未找到时，用额外属性创建新记录
user, err := gorm.G[User](db).Where(UserName.Eq("non_existing")).FirstOrCreate(ctx, []gorm.Assign[User]{UserAge.Set(20)}, nil)
// SQL: SELECT * FROM `users` WHERE `users`.`name` = "non_existing" ORDER BY `users`.`id` LIMIT 1;
// SQL: INSERT INTO `users` (`name`,`age`,...) VALUES ("non_existing",20,...);
// user -> User{ID: 112, Name: "non_existing", Age: 20}

// 找到了 User，attrs 会被忽略
user, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).FirstOrCreate(ctx, []gorm.Assign[User]{UserAge.Set(20)}, nil)
// SQL: SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" ORDER BY `users`.`id` LIMIT 1;
// user -> User{ID: 111, Name: "jinzhu", Age: 18}
```

### 配合 `Assign` 使用 FirstOrCreate

不管记录是否被找到，assigns 都会设置记录中的属性。 并且这些属性被保存到数据库。

```go
// 未找到时，用 assigns 初始化并保存新记录
user, err := gorm.G[User](db).Where(UserName.Eq("non_existing")).FirstOrCreate(ctx, nil, []gorm.Assign[User]{UserAge.Set(20)})
// SQL: SELECT * FROM `users` WHERE `users`.`name` = "non_existing" ORDER BY `users`.`id` LIMIT 1;
// SQL: INSERT INTO `users` (`name`,`age`,...) VALUES ("non_existing",20,...);
// user -> User{ID: 112, Name: "non_existing", Age: 20}

// 用 assigns 更新找到的记录
user, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).FirstOrCreate(ctx, nil, []gorm.Assign[User]{UserAge.Set(20)})
// SQL: SELECT * FROM `users` WHERE `users`.`name` = "jinzhu" ORDER BY `users`.`id` LIMIT 1;
// SQL: UPDATE `users` SET `age`=20 WHERE `users`.`name` = "jinzhu" AND `id` = 111;
// user -> User{ID: 111, Name: "jinzhu", Age: 20}
```

## 优化器、索引提示

GORM 包括对优化器和索引提示的支持, 允许您影响查询优化器的执行计划。 这对于优化查询性能或处理复杂查询尤其有用。

优化器提示是说明数据库查询优化器应如何执行查询的指令。 GORM 通过 gorm.io/hints 包简化了优化器提示的使用。提示是 clause 表达式，可以传给 `G` 或 `Clauses`。

```go
import "gorm.io/hints"

// 使用优化器提示设置最大执行时间
users, err := gorm.G[User](db, hints.New("MAX_EXECUTION_TIME(10000)")).Find(ctx)
// SQL: SELECT /*+ MAX_EXECUTION_TIME(10000) */ * FROM `users`
```

### 索引提示

索引提示为数据库提供关于使用哪些索引的指导。 如果查询规划者没有为查询选择最有效的索引，它们（索引提示）将是有好处的。

```go
import "gorm.io/hints"

// 建议使用特定的索引
users, err := gorm.G[User](db).Clauses(hints.UseIndex("idx_user_name")).Find(ctx)
// SQL: SELECT * FROM `users` USE INDEX (`idx_user_name`)

// 对 JOIN 操作强制使用某些索引
users, err := gorm.G[User](db).Clauses(hints.ForceIndex("idx_user_name", "idx_user_id").ForJoin()).Find(ctx)
// SQL: SELECT * FROM `users` FORCE INDEX FOR JOIN (`idx_user_name`,`idx_user_id`)
```

这些提示会对查询性能和行为产生显著影响（significantly impact），特别是在大型数据库或复杂的数据模型中。 欲了解更详细的信息和其他示例，请参阅GORM 文档中的 [Optimizer Hints/Index/Comment](hints.md)。

## 迭代

GORM 支持使用 `Rows` 方法对查询结果进行迭代。 当您需要处理大型数据集或在每个记录上单独执行操作时，此功能特别有用。

您可以通过对查询返回的行进行迭代，扫描每行到一个结构体中。 该方法提供了对如何处理每条记录的粒度控制。（granular control）。

```go
rows, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).Rows(ctx)
defer rows.Close()

for rows.Next() {
  var user User
  // ScanRows 扫描每一行进结构体
  db.ScanRows(rows, &user)

  // 对每一个 User 进行操作
}
```

这种方法非常适合于使用标准查询方法无法轻松实现的复杂数据处理。

## FindInBatches

`FindInBatches` 允许分批查询和处理记录。 这对于有效地处理大型数据集、减少内存使用和提高性能尤其有用。

使用`FindInBatches`, GORM 处理指定批大小的记录。 在批处理函数中，您可以对每批记录应用操作。回调拿到的是当前批的记录和批号，不再有 `tx`；在回调里写库时照常用 `gorm.G`。

```go
// 每批处理 100 条记录
err := gorm.G[User](db).Where(UserProcessed.Eq(false)).FindInBatches(ctx, 100, func(users []User, batch int) error {
  for i := range users {
    // 对批中的每条记录进行操作，并保存修改
    if _, err := gorm.G[User](db).UpdateObj(ctx, &users[i], UserProcessed.Set(true)); err != nil {
      return err
    }
  }

  // len(users) 是当前批的记录数
  // 'batch' 变量表示当前批号

  // 返回 error 将阻止更多的批处理
  return nil
})

// err 包含批处理过程中遇到的错误
```

`FindInBatches` 是分批处理大量数据的有效工具，可以优化资源使用和性能。

## 查询钩子

GORM 提供了使用钩子的能力，例如 `AfterFind`，这些钩子是在查询的生命周期中触发的。 这些钩子允许在特定时间点执行自定义逻辑，如从数据库检索记录后。

此钩子对查询后的数据处理或默认值设置非常有用。 欲了解更详细的信息和额外的钩子，请参阅GORM文档中的 [Hooks](hooks.md)。

```go
func (u *User) AfterFind(tx *gorm.DB) (err error) {
  // 在找到 user 后自定义逻辑
  if u.Role == "" {
    u.Role = "user" // 如果没有指定，将设置默认 role
  }
  return
}

// 查询 User 时会自动调用 AfterFind 钩子
```

## <span id="pluck">Pluck</span>

`gorm.Pluck` 用于从数据库中查询单列并扫描结果到切片（slice），切片的元素类型由列的类型决定。 当您需要从模型中检索特定字段时，此方法非常理想。它的第二个参数是 `Query[M]`，直接从 `gorm.G` 开始时请传 `.Query`。

如果需要查询多个列，可以使用 `Select` 配合 [Scan](query.md#scan) 或者 [Find](query.md) 来代替。

```go
// 检索所有用户的 age
ages, err := gorm.Pluck(ctx, gorm.G[User](db).Query, UserAge) // []int

// 检索所有用户的 name
names, err := gorm.Pluck(ctx, gorm.G[User](db).Query, UserName) // []string

// 从其他表中检索 name
names, err := gorm.Pluck(ctx, gorm.G[User](db).Table("deleted_users").Query, UserName)

// Distinct 配合 Pluck
names, err := gorm.Pluck(ctx, gorm.G[User](db).Distinct(), UserName)
// SQL: SELECT DISTINCT `name` FROM `users`

// 查询多列
type NameAge struct {
  Name string
  Age  int
}
results, err := gorm.ScanAs[NameAge](ctx, gorm.G[User](db).Select(UserName.Column, UserAge.Column).Query)
users, err := gorm.G[User](db).Select(UserName.Column, UserAge.Column).Find(ctx)
```

## Scope

GORM中的 `Scopes` 是一个强大的特性，它允许您将常用的查询条件定义为可重用的方法。 这些作用域可以很容易地在查询中引用，从而使代码更加模块化和可读。

### 定义 Scopes

`Scopes` 被定义为接收并返回 `gorm.Query[M]` 的函数。 您可以根据您的应用程序的需要定义各种条件作为范围。

```go
// 筛选金额大于 1000 的记录
func AmountGreaterThan1000(q gorm.Query[Order]) gorm.Query[Order] {
  return q.Where(OrderAmount.Gt(1000))
}

// 使用信用卡支付的订单
func PaidWithCreditCard(q gorm.Query[Order]) gorm.Query[Order] {
  return q.Where(OrderPayModeSign.Eq("C"))
}

// 货到付款（COD）的订单
func PaidWithCod(q gorm.Query[Order]) gorm.Query[Order] {
  return q.Where(OrderPayModeSign.Eq("COD"))
}

// 按状态筛选订单
func OrderStatus(status []string) func(q gorm.Query[Order]) gorm.Query[Order] {
  return func(q gorm.Query[Order]) gorm.Query[Order] {
    return q.Where(OrderStatusCol.In(status...))
  }
}
```

### 在查询中使用 Scopes

你可以通过 `Scopes` 方法使用一个或者多个 Scope 来查询。 这允许您动态地连接多个条件。

```go
// 查找所有金额大于 1000 的信用卡订单
orders, err := gorm.G[Order](db).Scopes(AmountGreaterThan1000, PaidWithCreditCard).Find(ctx)

// 查找所有金额大于 1000 的 COD 订单
orders, err := gorm.G[Order](db).Scopes(AmountGreaterThan1000, PaidWithCod).Find(ctx)

// 查找所有金额大于 1000 且处于指定状态的订单
orders, err := gorm.G[Order](db).Scopes(AmountGreaterThan1000, OrderStatus([]string{"paid", "shipped"})).Find(ctx)
```

`Scopes` 是封装普通查询逻辑的一种干净而有效的方式，增强了代码的可维护性和可读性。 更详细的示例和用法，请参阅GORM 文档中的 [范围](scopes.md)。

## <span id="count">Count</span>

`Count` 方法用于检索匹配给定查询的记录数。 这是了解数据集大小的一个有用的功能，特别是在涉及有条件查询或数据分析的情况下。

### 得到匹配记录的 Count

您可以使用 `Count` 来确定符合您的查询中符合特定标准的记录的数量。

```go
// 统计指定名字的用户数
count, err := gorm.G[User](db).Where(gorm.Or(UserName.Eq("jinzhu"), UserName.Eq("jinzhu 2"))).Count(ctx)
// SQL: SELECT count(*) FROM `users` WHERE (`users`.`name` = "jinzhu" OR `users`.`name` = "jinzhu 2")

// 单个名字条件的计数
count, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).Count(ctx)
// SQL: SELECT count(*) FROM `users` WHERE `users`.`name` = "jinzhu"

// 统计其他表的记录数
count, err := gorm.G[User](db).Table("deleted_users").Count(ctx)
// SQL: SELECT count(*) FROM `deleted_users`
```

### 配合 Distinct 和 Group 使用 Count

GORM还允许对不同的值进行计数并对结果进行分组。

```go
// 统计不同的名字
count, err := gorm.G[User](db).Distinct(UserName.Column).Count(ctx)
// SQL: SELECT COUNT(DISTINCT(`name`)) FROM `users`

// 使用自定义 select 统计不同的值
count, err := gorm.G[User](db).Table("deleted_users").SelectRaw("count(distinct(name))").Count(ctx)
// SQL: SELECT count(distinct(name)) FROM `deleted_users`

// 统计分组后的记录
users := []User{
  {Name: "name1"},
  {Name: "name2"},
  {Name: "name3"},
  {Name: "name3"},
}

count, err := gorm.G[User](db).Group(UserName.Column).Count(ctx)
// 按 name 分组后计数
// count => 3
```

`CountCol` 统计某一列的非空值；与 `Distinct` 同用时统计不同值的个数：

```go
count, err := gorm.G[User](db).Distinct(UserName.Column).CountCol(ctx, UserName.Column)
// SQL: SELECT COUNT(DISTINCT(`name`)) FROM `users`
```
