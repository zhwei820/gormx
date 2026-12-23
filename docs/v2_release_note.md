# GORM 2.0 发布说明

> 本 fork 此后已移除 `*gorm.DB` 上的非类型化查询和写入 API，只保留类型化 API（见 [The Generics Way](the_generics_way.md)）；本页是 GORM 2.0 的历史说明，其中的示例已改写为新 API。

GORM 2.0 完全从零开始，引入了一些不兼容的 API 变更和许多改进

**摘要**

* 性能改进
* 代码模块化
* Context，批量插入，预编译模式，DryRun 模式，Join 预加载，Find To Map，Create From Map，FindInBatches 支持
* 支持嵌套事务，SavePoint，Rollback To SavePoint
* SQL 生成器，命名参数，分组条件，Upsert，锁， 支持 Optimizer/Index/Comment Hint，子查询改进，使用SQL表达式、Context Valuer 进行 CRUD
* 完整的自引用支持，连接表改进，批量数据的关联模式
* 允许跟踪创建/更新时间的多个字段，UNIX (毫秒/纳秒) 支持
* 支持字段权限：只读、只写、只创建、只更新、忽略
* 新的插件系统，为多个数据库提供了官方插件，读写分离，prometheus 集成...
* 全新的 Hook API：带插件的统一接口
* 新迁移器：允许为关系创建数据库外键，更智能的自动迁移，支持约束以及检查器，支持增强索引
* 全新的 Logger：支持 context、改进可扩展性
* 统一命名策略：表名、字段名、连接表名、外键、检查器、索引名称规则
* 更好的自定义类型支持（例如： JSON）

## 如何升级

* GORM 的开发已经迁移至 [github.com/go-gorm](https://github.com/go-gorm)，import 路径也修改为 `gorm.io/gorm` ，对于以前的项目，您可以继续使用 `github.com/jinzhu/gorm` [GORM V1 Document](https://v1.gorm.io/)
* 数据库驱动被拆分为独立的项目，例如：[github.com/go-gorm/sqlite](https://github.com/go-gorm/sqlite)，且它的 import 路径也变更为 `gorm.io/driver/sqlite`

### 安装

```go
go get gorm.io/gorm
// **注意** GORM `v2.0.0` 发布的 git tag 是 `v1.20.0`
```

### 快速开始

```go
import (
  "context"
  "gorm.io/gorm"
  "gorm.io/driver/sqlite"
)

var (
  UserName = gorm.Col(func(u *User) *string { return &u.Name })
  UserAge  = gorm.Col(func(u *User) *int { return &u.Age })
  UserRole = gorm.Col(func(u *User) *string { return &u.Role })
)

func init() {
  db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{})
  ctx := context.Background()

  db.AutoMigrate(&Product{})
  gorm.G[User](db).Create(ctx, &user)
  user, err = gorm.G[User](db).Where(gorm.PK[User](1)).First(ctx)
  gorm.G[User](db).UpdateObj(ctx, &user, UserAge.Set(18))
  gorm.G[User](db).Omit(UserRole.Column).UpdateObj(ctx, &user, UserName.Set("jinzhu"), UserRole.Set("admin"))
  gorm.G[User](db).DeleteObj(ctx, &user)
}
```

## 主要特性

此发布说明仅涵盖了 GORM V2 中的重大更改，作为快速参考

#### Context 支持

* 数据库操作支持 `Context`（本 fork 中 `ctx` 是每个结束方法的必传参数）
* Logger 也支持用于追踪的 context

```go
users, err := gorm.G[User](db).Find(ctx)
```

#### 批量插入

要有效地插入大量记录，可以将一个 slice 传递给 `CreateInBatches` 方法。批次大小不小于切片长度时，GORM 将生成一个单一的 SQL 语句来插入所有数据，并回填主键的值，钩子方法也会被调用。

```go
var users = []User{{Name: "jinzhu1"}, {Name: "jinzhu2"}, {Name: "jinzhu3"}}
gorm.G[User](db).CreateInBatches(ctx, &users, len(users))

for _, user := range users {
  user.ID // 1,2,3
}
```

使用 `CreateInBatches` 创建时，你还可以指定每批创建的数量，例如：

```go
var users = []User{{Name: "jinzhu_1"}, ...., {Name: "jinzhu_10000"}}

// 数量为 100
gorm.G[User](db).CreateInBatches(ctx, &users, 100)
```

#### 预编译模式

预编译模式会预编译 Sql 执行语句，以加速后续执行速度

```go
// 全局模式，所有的操作都会创建并缓存预编译语句，以加速后续执行速度
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{PrepareStmt: true})

// 会话模式，当前会话中的操作会创建并缓存预编译语句
tx := db.Session(&gorm.Session{PrepareStmt: true})
user, err := gorm.G[User](tx).Where(gorm.PK[User](1)).First(ctx)
users, err := gorm.G[User](tx).Find(ctx)
gorm.G[User](tx).UpdateObj(ctx, &user, UserAge.Set(18))
```

#### DryRun 模式

DryRun 模式会生成但不执行 SQL，可以用于检查、测试生成的 SQL。类型化 API 不返回 `Statement`，可以用 `ToSQL` 拿到生成的 SQL：

```go
sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
  gorm.G[User](tx).Where(gorm.PK[User](1)).Find(ctx)
  return tx
})
// SELECT * FROM `users` WHERE `users`.`id` = 1
```

#### Joins 预加载

使用 JOIN 预加载关联，并处理 null 数据避免 scan 失败

```go
var (
  UserID      = gorm.Col(func(u *User) *uint { return &u.ID })
  UserCompany = gorm.Rel(func(u *User) *Company { return &u.Company })
  UserManager = gorm.RelPtr(func(u *User) **User { return &u.Manager })
  UserAccount = gorm.Rel(func(u *User) *Account { return &u.Account })
)

users, err := gorm.G[User](db).Join(UserCompany.LeftJoin(), UserManager.LeftJoin(), UserAccount.LeftJoin()).
  Where(UserID.In(1, 2)).Find(ctx)
```

#### Find To Map

Scan 结果到 `map[string]interface{}` 或 `[]map[string]interface{}`

```go
result, err := gorm.G[map[string]interface{}](db).Table("users").WhereRaw("id = ?", 1).Take(ctx)
```

#### Create From Map

本 fork 用 `Set` 按列赋值来替代从 `map[string]interface{}` 创建；没有从 `[]map[string]interface{}` 批量创建的方法，请构造 `[]User` 后使用 `CreateInBatches`

```go
gorm.G[User](db).Set(UserName.Set("jinzhu"), UserAge.Set(18)).Create(ctx)
// INSERT INTO `users` (`age`,`name`) VALUES (18,"jinzhu")
```

#### FindInBatches

用于批量查询并处理记录

```go
err := gorm.G[User](db).Where(UserAge.Gt(13)).FindInBatches(ctx, 100, func(results []User, batch int) error {
  // 批量处理
  return nil
})
```

#### 嵌套事务

```go
db.Transaction(func(tx *gorm.DB) error {
  gorm.G[User](tx).Create(ctx, &user1)

  tx.Transaction(func(tx2 *gorm.DB) error {
    gorm.G[User](tx2).Create(ctx, &user2)
    return errors.New("rollback user2") // rollback user2
  })

  tx.Transaction(func(tx2 *gorm.DB) error {
    gorm.G[User](tx2).Create(ctx, &user3)
    return nil
  })

  return nil // commit user1 and user3
})
```

#### SavePoint，RollbackTo

```go
tx := db.Begin()
gorm.G[User](tx).Create(ctx, &user1)

tx.SavePoint("sp1")
gorm.G[User](tx).Create(ctx, &user2)
tx.RollbackTo("sp1") // rollback user2

tx.Commit() // commit user1
```

#### 命名参数

GORM 支持使用 `sql.NamedArg`，`map[string]interface{}` 作为命名参数

```go
gorm.G[User](db).WhereRaw("name1 = @name OR name2 = @name", sql.Named("name", "jinzhu")).Find(ctx)
// SELECT * FROM `users` WHERE name1 = "jinzhu" OR name2 = "jinzhu"

gorm.G[User](db).WhereRaw("name1 = @name OR name2 = @name", map[string]interface{}{"name": "jinzhu2"}).First(ctx)
// SELECT * FROM `users` WHERE name1 = "jinzhu2" OR name2 = "jinzhu2" ORDER BY `users`.`id` LIMIT 1

gorm.G[User](db).Raw(
  "SELECT * FROM users WHERE name1 = @name OR name2 = @name2 OR name3 = @name",
  sql.Named("name", "jinzhu1"), sql.Named("name2", "jinzhu2"),
).Find(ctx)
// SELECT * FROM users WHERE name1 = "jinzhu1" OR name2 = "jinzhu2" OR name3 = "jinzhu1"

db.Exec(
  "UPDATE users SET name1 = @name, name2 = @name2, name3 = @name",
  map[string]interface{}{"name": "jinzhu", "name2": "jinzhu2"},
)
// UPDATE users SET name1 = "jinzhu", name2 = "jinzhu2", name3 = "jinzhu"
```

#### 分组条件

```go
var (
  PizzaPizza = gorm.Col(func(p *Pizza) *string { return &p.Pizza })
  PizzaSize  = gorm.Col(func(p *Pizza) *string { return &p.Size })
)

gorm.G[Pizza](db).Where(gorm.Or(
  gorm.And(PizzaPizza.Eq("pepperoni"), gorm.Or(PizzaSize.Eq("small"), PizzaSize.Eq("medium"))),
  gorm.And(PizzaPizza.Eq("hawaiian"), PizzaSize.Eq("xlarge")),
)).Find(ctx)

// SELECT * FROM `pizzas` WHERE ((`pizzas`.`pizza` = "pepperoni" AND (`pizzas`.`size` = "small" OR `pizzas`.`size` = "medium")) OR (`pizzas`.`pizza` = "hawaiian" AND `pizzas`.`size` = "xlarge"))
```

#### 子查询

```go
// Where 子查询
gorm.G[Order](db).WhereRaw("amount > (?)", gorm.G[Order](db).SelectRaw("AVG(amount)").Query).Find(ctx)
// SELECT * FROM `orders` WHERE amount > (SELECT AVG(amount) FROM `orders`)

// From 子查询
gorm.G[User](db).TableExpr("(?) as u", gorm.G[User](db).Select(UserName.Column, UserAge.Column).Query).WhereRaw("age = ?", 18).Find(ctx)
// SELECT * FROM (SELECT `name`,`age` FROM `users`) as u WHERE age = 18

// Update 子查询
var (
  UserCompanyName = gorm.Col(func(u *User) *string { return &u.CompanyName })
  CompanyName     = gorm.Col(func(c *Company) *string { return &c.Name })
)

gorm.G[User](db).UpdateObj(ctx, &user,
  UserCompanyName.SetExpr("(?)", gorm.G[Company](db).Select(CompanyName.Column).WhereRaw("companies.id = users.company_id")),
)
// UPDATE `users` SET `company_name`=(SELECT `name` FROM `companies` WHERE companies.id = users.company_id) WHERE `id` = 1
```

#### Upsert

`clause.OnConflict` 为不同的数据库（SQLite，MySQL，PostgreSQL，SQL Server）提供了兼容的 Upsert 支持

```go
import "gorm.io/gorm/clause"

gorm.G[User](db, clause.OnConflict{DoNothing: true}).CreateInBatches(ctx, &users, len(users))

gorm.G[User](db, clause.OnConflict{
  Columns:   []clause.Column{{Name: "id"}},
  DoUpdates: clause.Assignments(map[string]interface{}{"name": "jinzhu", "age": 18}),
}).CreateInBatches(ctx, &users, len(users))
// MERGE INTO "users" USING *** WHEN NOT MATCHED THEN INSERT *** WHEN MATCHED THEN UPDATE SET ***; SQL Server
// INSERT INTO `users` *** ON DUPLICATE KEY UPDATE name="jinzhu", age=18; MySQL

gorm.G[User](db, clause.OnConflict{
  Columns:   []clause.Column{{Name: "id"}},
  DoUpdates: clause.AssignmentColumns([]string{"name", "age"}),
}).CreateInBatches(ctx, &users, len(users))
// MERGE INTO "users" USING *** WHEN NOT MATCHED THEN INSERT *** WHEN MATCHED THEN UPDATE SET "name"="excluded"."name"; SQL Server
// INSERT INTO "users" *** ON CONFLICT ("id") DO UPDATE SET "name"="excluded"."name", "age"="excluded"."age"; PostgreSQL
// INSERT INTO `users` *** ON DUPLICATE KEY UPDATE `name`=VALUES(name),`age`=VALUES(age); MySQL
```

#### Locking

```go
gorm.G[User](db, clause.Locking{Strength: "UPDATE"}).Find(ctx)
// SELECT * FROM `users` FOR UPDATE

gorm.G[User](db, clause.Locking{
  Strength: "SHARE",
  Table: clause.Table{Name: clause.CurrentTable},
}).Find(ctx)
// SELECT * FROM `users` FOR SHARE OF `users`
```

#### Optimizer/Index/Comment Hint

```go
import "gorm.io/hints"

// Optimizer Hints
gorm.G[User](db, hints.New("hint")).Find(ctx)
// SELECT /*+ hint */ * FROM `users`

// Index Hints
gorm.G[User](db, hints.UseIndex("idx_user_name")).Find(ctx)
// SELECT * FROM `users` USE INDEX (`idx_user_name`)

// Comment Hints
gorm.G[User](db, hints.Comment("select", "master")).Find(ctx)
// SELECT /* master */ * FROM `users`
```

查看 [Hint](hints.md) 获取详情

#### 使用 SQL 表达式、Context Valuer 进行 CRUD

```go
type Location struct {
    X, Y int
}

func (loc Location) GormDataType() string {
  return "geometry"
}

func (loc Location) GormValue(ctx context.Context, db *gorm.DB) clause.Expr {
  return clause.Expr{
    SQL:  "ST_PointFromText(?)",
    Vars: []interface{}{fmt.Sprintf("POINT(%d %d)", loc.X, loc.Y)},
  }
}

gorm.G[User](db).Create(ctx, &User{
  Name:     "jinzhu",
  Location: Location{X: 100, Y: 100},
})
// INSERT INTO `users` (`name`,`location`) VALUES ("jinzhu",ST_PointFromText("POINT(100 100)"))

gorm.G[User](db).Where(gorm.PK[User](1)).Updates(ctx, User{
  Name:     "jinzhu",
  Location: Location{X: 100, Y: 100},
})
// UPDATE `users` SET `name`="jinzhu",`location`=ST_PointFromText("POINT(100 100)") WHERE `users`.`id` = 1
```

查看 [自定义数据类型](data_types.md#gorm_valuer_interface) 获取详情

#### 字段权限

支持字段权限，权限级别有：只读、只写、只创建、只更新、忽略

```go
type User struct {
  Name string `gorm:"<-:create"` // 允许读和创建
  Name string `gorm:"<-:update"` // 允许读和更新
  Name string `gorm:"<-"`        // 允许读和写（创建和更新）
  Name string `gorm:"->:false;<-:create"` // 只创建
  Name string `gorm:"->"` // 只读
  Name string `gorm:"-"`  // 忽略
}
```

#### 支持多个字段追踪 create/update 时间（ time、unix (毫/纳) 秒）

```go
type User struct {
  CreatedAt time.Time // 在创建时，如果该字段值为零值，则使用当前时间填充
  UpdatedAt int       // 在创建时该字段值为零值或者在更新时，使用当前时间戳的秒数填充
  Updated   int64 `gorm:"autoUpdateTime:nano"` // 使用时间戳的纳秒数填充更新时间
  Updated2   int64 `gorm:"autoUpdateTime:milli"` // 使用时间戳的毫秒数填充更新时间
  Created   int64 `gorm:"autoCreateTime"`      // 使用时间戳的秒数填充创建时间
}
```

#### 多数据库，读写分离

GORM 通过 `DB Resolver` 插件提供了多数据库，读写分离支持。该插件还支持基于当前 struct 和表自动切换数据库和表，自定义负载均衡逻辑的多 source、replica

查看 [Database Resolver](dbresolver.md) 获取详情

#### Prometheus

GORM 提供了 `Prometheus` 插件来收集 `DBStats` 和用户自定义指标

查看 [Prometheus](prometheus.md) 获取详情

#### 命名策略

GORM 允许用户通过覆盖默认的`命名策略`更改默认的命名约定，命名策略被用于构建： `TableName`、`ColumnName`、`JoinTableName`、`RelationshipFKName`、`CheckerName`、`IndexName`。查看 [GORM 配置](gorm_config.md) 获取详情

```go
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  NamingStrategy: schema.NamingStrategy{TablePrefix: "t_", SingularTable: true},
})
```

#### Logger

* Context 支持
* 自定义或关闭日志的颜色
* 慢 SQL 日志，慢 SQL 默认阈值是 200ms
* 优化了 SQL 日志格式，可以更方便的复制到数据库控制台中执行

#### 事务模式

默认情况下，GORM 所有的写操作都会在事务中运行，以确保数据的一致性。 如果不需要，您可以在初始化时禁用它来加速写入操作

```go
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  SkipDefaultTransaction: true,
})
```

#### 数据类型（以 JSON 为例）

GORM 优化了对自定义类型的支持，现在您可以定义一个 struct 来支持所有类型的数据库

下面以 JSON 为例（支持 SQLite、MySQL、Postgres。参考自：https://github.com/go-gorm/datatypes/blob/master/json.go ）

```go
import "gorm.io/datatypes"

type User struct {
  gorm.Model
  Name       string
  Attributes datatypes.JSON
}

gorm.G[User](db).Create(ctx, &User{
  Name:       "jinzhu",
  Attributes: datatypes.JSON([]byte(`{"name": "jinzhu", "age": 18, "tags": ["tag1", "tag2"], "orgs": {"orga": "orga"}}`)),
})

// datatypes 的查询条件是 clause.Expression，通过 Clauses 传入
// 查询 attributes 中有 role 字段的 user
user, err := gorm.G[User](db).Clauses(clause.Where{Exprs: []clause.Expression{datatypes.JSONQuery("attributes").HasKey("role")}}).First(ctx)
// 查询 attributes 中有 orgs->orga 字段的 user
user, err = gorm.G[User](db).Clauses(clause.Where{Exprs: []clause.Expression{datatypes.JSONQuery("attributes").HasKey("orgs", "orga")}}).First(ctx)
```

#### Smart Select

GORM 可以通过 [`Select`](query.md) 选择指定的字段，而在 V2 中，通过一个较小的 struct，可以使用 GORM 提供的 smart select 模式

```go
type User struct {
  ID     uint
  Name   string
  Age    int
  Gender string
  // 假设后面还有几百个字段...
}

type APIUser struct {
  ID   uint
  Name string
}

// 查询时会自动选择 `id`, `name` 字段
apiUsers, err := gorm.ScanAs[APIUser](ctx, gorm.G[User](db).Limit(10))
// SELECT `users`.`id`,`users`.`name` FROM `users` LIMIT 10
```

#### 批量关联模式

关联模式也支持批量处理，例如：

```go
var (
  UserRoles = gorm.RelMany(func(u *User) *[]Role { return &u.Roles })
  UserTeam  = gorm.RelMany(func(u *User) *[]User { return &u.Team })
)

// 查询所有用户的所有角色
roles, err := UserRoles.OfAll(db, &users).Find(ctx)

// 将 userA 从所有的 Team 中移除
err = UserTeam.OfAll(db, &users).Delete(ctx, &userA)

// 获取所有 Team 成员的不重复计数
count, err := UserTeam.OfAll(db, &users).Count(ctx)

// 对于 `AppendEach`、`ReplaceEach` 的批量处理，参数个数与 users 的长度必须相等，否则会返回错误
var users = []User{user1, user2, user3}
// 例如：我们有 3 个 user，将 userA 添加到 user1 的 Team，将 userB 添加到 user2 的 Team，将 userA、userB、userC 添加到 user3 的 Team
err = UserTeam.OfAll(db, &users).AppendEach(ctx, []*User{&userA}, []*User{&userB}, []*User{&userA, &userB, &userC})
// 将 user1 的 Team 重置为 userA，将 user2的 team 重置为 userB，将 user3 的 team 重置为 userA、userB 和 userC
err = UserTeam.OfAll(db, &users).ReplaceEach(ctx, []*User{&userA}, []*User{&userB}, []*User{&userA, &userB, &userC})
```

#### 删除关联记录

你可以在删除记录时通过 `SelectRaw` 来删除具有 has one、has many、many2many 关系的记录，例如：

```go
// 删除 user 时，也删除 user 的 account
gorm.G[User](db).SelectRaw("Account").DeleteObj(ctx, &user)

// 删除 user 时，也删除 user 的 Orders、CreditCards 记录
gorm.G[User](db).SelectRaw("Orders", "CreditCards").DeleteObj(ctx, &user)

// 删除 user 时，也删除用户所有 has one/many、many2many 记录
gorm.G[User](db).SelectRaw(clause.Associations).DeleteObj(ctx, &user)

// 删除 users 时，也删除 user 们的 account（本 fork 没有按切片删除对象的方法，需逐个删除）
for i := range users {
  gorm.G[User](db).SelectRaw("Account").DeleteObj(ctx, &users[i])
}
```

## 破坏性变更

我们尽可能的列出破坏性、无法被编译器捕获的变更。如果您发现了任何遗漏的内容，欢迎在 [这里](https://github.com/go-gorm/gorm.io) 创建 issue 或 pr

#### Tag

* GORM V2 使用 `camelCase` 风格的 tag 名。`snake_case` 风格的 tag 已经失效，例如： `auto_increment`、`unique_index`、`polymorphic_value`、`embeded_prefix`，查看 [Model Tag](models.md#tags) 获取详情
* 用于指定外键的 tag 已变更为 `foreignKey`，`references`，查看 [Association Tag](associations.md#tags) 获取详情
* 不支持 `sql` 标签

#### Table Name

`TableName` *不再* 允许动态表名， 因为 `TableName` 的返回值会被缓存下来

```go
func (User) TableName() string {
  return "t_user"
}
```

动态表名请使用 `Table`，例如：

```go
func UserTable(u *User) string {
  return "user_" + u.Role
}

gorm.G[User](db).Table(UserTable(&user)).Create(ctx, &user)
```

#### 创建和删除表格需要使用 Migrator

以前创建和删除表格是这样的：

```go
db.CreateTable(&MyTable{})
db.DropTable(&MyTable{})
```

现在您需要这样做：

```go
db.Migrator().CreateTable(&MyTable{})
db.Migrator().DropTable(&MyTable{})
```

#### 外键

以前您可以这样添加外键约束：

```go
db.Model(&MyTable{}).AddForeignKey("profile_id", "profiles(id)", "NO ACTION", "NO ACTION")
```

现在您需要这样添加约束：

```go
db.Migrator().CreateConstraint(&Users{}, "Profiles")
db.Migrator().CreateConstraint(&Users{}, "fk_users_profiles")
```

对于postgres，GORM 会将其翻译为：

```sql
ALTER TABLE `Profiles` ADD CONSTRAINT `fk_users_profiles` FORIEGN KEY (`useres_id`) REFRENCES `users`(`id`))
```

#### 方法链和协程安全

为了减少 GC 分配，在使用链式调用时，GORM V2 会共享 `Statement`，且只在初始化 `*gorm.DB` 或调用 `New Session Method` 后创建新的 `Statement`。想要复用 `*gorm.DB`，您需要确保该它刚调用过 `New Session Method`。

本 fork 的 `Query[M]` 是不可变值，每次调用结束方法都会基于新的 `Statement` 构建 SQL，因此查询对象可以任意复用，例如：

```go
db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})

// 安全
for i := 0; i < 100; i++ {
  go gorm.G[User](db).Where(...).First(ctx)
}

q := gorm.G[User](db).Where(UserName.Eq("jinzhu"))
// 安全，Query 不会被后续的链式调用修改
for i := 0; i < 100; i++ {
  go q.Where(...).First(ctx) // `name = 'jinzhu'` 会应用至该查询
}
```

查看 [方法链](method_chaining.md) 获取详情

#### 默认值

创建记录后，GORM V2 不会自动加载由数据库生成的默认值，查看 [默认值](create.md#default_values) 获取详情

#### 软删除

在 GORM V1 中，如果 model 中有一个名为 `DeletedAt` 的字段则自动开启软删除。在V2，您需要在想启用软删除的 model 中使用 `gorm.DeletedAt`，例如：

```go
type User struct {
  ID        uint
  DeletedAt gorm.DeletedAt
}

type User struct {
  ID      uint
  // 字段名无要求
  Deleted gorm.DeletedAt
}
```

> **注意：** `gorm.Model` 使用了 `gorm.DeletedAt`，如果你已经嵌入了它，则不需要做什么修改

#### BlockGlobalUpdate

GORM V2 默认启用了 `BlockGlobalUpdate` 模式。想要触发全局 update/delete，你必须使用一些条件、原生 SQL 或者启用 `AllowGlobalUpdate` 模式，例如：

```go
gorm.G[User](db).WhereRaw("1 = 1").Delete(ctx)

db.Exec("delete from users")

gorm.G[User](db.Session(&gorm.Session{AllowGlobalUpdate: true})).Delete(ctx)
```

#### ErrRecordNotFound

GORM V2 只有在你使用 `First`、`Last`、`Take` 这些预期会返回结果的方法查询记录时，才会返回 `ErrRecordNotFound`，我们还移除了 `RecordNotFound` 方法，请使用 `errors.Is` 来检查错误，例如：

```go
user, err := gorm.G[User](db).First(ctx)
errors.Is(err, gorm.ErrRecordNotFound)
```

#### Hook 方法

在 V2 中，Before/After Create/Update/Save/Find/Delete 必须定义为 `func(tx *gorm.DB) error` 类型的方法，这是类似于插件 callback 的统一接口。如果定义为其它类型，它不会生效，并且会打印一个警告日志，查看 [Hook](hooks.md) 获取详情

```go
var RoleName = gorm.Col(func(r *Role) *string { return &r.Name })

func (user *User) BeforeCreate(tx *gorm.DB) error {
  // 通过 tx.Statement 修改当前操作，例如：
  tx.Statement.Selects = append(tx.Statement.Selects, "Name", "Age")
  tx.Statement.AddClause(clause.OnConflict{DoNothing: true})

  // 除了当前子句，基于 tx 的操作会运行在同一个事务中
  _, err := gorm.G[Role](tx).Where(RoleName.Eq(user.Role)).First(tx.Statement.Context)
  // SELECT * FROM `roles` WHERE `roles`.`name` = "admin" ORDER BY `roles`.`id` LIMIT 1
  return err
}
```

#### Update Hook 支持 `Changed`

当使用 `Update`、`UpdateObj` 更新时，您可以在 `BeforeUpdate`, `BeforeSave` Hook 中使用 `Changed` 方法来检查字段是否有更改

```go
func (user *User) BeforeUpdate(tx *gorm.DB) error {
  if tx.Statement.Changed("Name", "Admin") { // 如果 Name 或 Admin 有变动
    tx.Statement.SetColumn("Age", 18)
  }

  if tx.Statement.Changed() { // 如果任何字段有变动
    tx.Statement.SetColumn("Age", 18)
  }
  return nil
}

var UserAdmin = gorm.Col(func(u *User) *bool { return &u.Admin })

gorm.G[User](db).UpdateObj(ctx, &user, UserName.Set("Jinzhu")) // 将 `Name` 更新为 `Jinzhu`
gorm.G[User](db).UpdateObj(ctx, &user, UserName.Set("Jinzhu"), UserAdmin.Set(false)) // 将 `Name` 更新为 `Jinzhu`，`Admin` 更新为 false

gorm.G[User](db).Select(UserName.Column, UserAdmin.Column).UpdateObj(ctx, &user, UserName.Set("Jinzhu")) // 更新选中且被赋值的字段，只会将 `Name` 更新为 `Jinzhu`

// 注意：`Changed` 只检查赋值与 UpdateObj 所传对象的字段值是否相等，不相等时返回 true，并保存该字段
gorm.G[User](db).UpdateObj(ctx, &User{ID: 1, Name: "jinzhu"}, UserName.Set("jinzhu2")) // Changed("Name") => true
gorm.G[User](db).UpdateObj(ctx, &User{ID: 1, Name: "jinzhu"}, UserName.Set("jinzhu"))  // Changed("Name") => false，`Name` 没有变化
gorm.G[User](db).Select(UserAdmin.Column).UpdateObj(ctx, &User{ID: 1, Name: "jinzhu"}, UserName.Set("jinzhu2"), UserAdmin.Set(false)) // Changed("Name") => false，`Name` 没有被选中更新
```

#### 插件

插件 callback 也需要被定义为 `func(tx *gorm.DB) error` 类型的方法，查看 [Write Plugins](write_plugins.md) 获取详情

#### 使用 struct 更新

使用 struct 更新时，GORM V2 允许使用 `Select` 来选择要更新的零值字段。在本 fork 中，用 `Set` 显式赋值即可更新零值，例如：

```go
gorm.G[User](db).UpdateObj(ctx, &user, UserRole.Set(""), UserAge.Set(0))
// UPDATE `users` SET `age`=0,`role`="" WHERE `id` = 1
```

#### 关联

GORM V1允许使用一些设置来跳过 create/update 关联。在 V2 中，您可以使用 `Select` 来完成这项工作，例如：

```go
gorm.G[User](db).OmitRaw(clause.Associations).Create(ctx, &user)
gorm.G[User](db).OmitRaw(clause.Associations).Save(ctx, &user)

gorm.G[User](db).SelectRaw("Company").Save(ctx, &user)
```

此外，GORM V2 不再允许通过 `Set("gorm:auto_preload", true)` 进行预加载，你可以使用 `PreloadAll` 预加载所有直接关联，例如：

```go
// 预加载所有关联
users, err := gorm.G[User](db).PreloadAll().Find(ctx)
```

此外，还可以查看字段权限，它可以用来全局跳过 creating/updating 关联

在创建、更新记录时，GORM V2 将使用 upsert 来保存关联记录。不会再保存完整的关联数据，避免受未完成数据的影响，以保护您的数据，例如：

```go
user := User{
  Name:            "jinzhu",
  BillingAddress:  Address{Address1: "Billing Address - Address 1"},
  ShippingAddress: Address{Address1: "Shipping Address - Address 1"},
  Emails:          []Email{
    {Email: "jinzhu@example.com"},
    {Email: "jinzhu-2@example.com"},
  },
  Languages:       []Language{
    {Name: "ZH"},
    {Name: "EN"},
  },
}

gorm.G[User](db).Create(ctx, &user)
// BEGIN TRANSACTION;
// INSERT INTO "addresses" (address1) VALUES ("Billing Address - Address 1"), ("Shipping Address - Address 1") ON DUPLICATE KEY DO NOTHING;
// INSERT INTO "users" (name,billing_address_id,shipping_address_id) VALUES ("jinzhu", 1, 2);
// INSERT INTO "emails" (user_id,email) VALUES (111, "jinzhu@example.com"), (111, "jinzhu-2@example.com") ON DUPLICATE KEY DO NOTHING;
// INSERT INTO "languages" ("name") VALUES ('ZH'), ('EN') ON DUPLICATE KEY DO NOTHING;
// INSERT INTO "user_languages" ("user_id","language_id") VALUES (111, 1), (111, 2) ON DUPLICATE KEY DO NOTHING;
// COMMIT;
```

#### Join Table

在 GORM V2 中，`JoinTable` 可以是一个带有 `软删除`、`Hook` 且定义了其它字段的全功能 model，例如：

```go
type Person struct {
  ID        int
  Name      string
  Addresses []Address `gorm:"many2many:person_addresses;"`
}

type Address struct {
  ID   uint
  Name string
}

type PersonAddress struct {
  PersonID  int
  AddressID int
  CreatedAt time.Time
  DeletedAt gorm.DeletedAt
}

func (PersonAddress) BeforeCreate(db *gorm.DB) error {
  // ...
}

var PersonAddresses = gorm.RelMany(func(p *Person) *[]Address { return &p.Addresses })

// PersonAddress 必须定义好所需的外键，否则会报错
err := gorm.SetupJoinTable[Person, Address, PersonAddress](db, PersonAddresses)
```

然后，您可以使用标准的 GORM 方法来操作连接表的数据，例如：

```go
var (
  PersonAddressPersonID  = gorm.Col(func(pa *PersonAddress) *int { return &pa.PersonID })
  PersonAddressAddressID = gorm.Col(func(pa *PersonAddress) *int { return &pa.AddressID })
)

results, err := gorm.G[PersonAddress](db).Where(PersonAddressPersonID.Eq(person.ID)).Find(ctx)

gorm.G[PersonAddress](db).Where(PersonAddressAddressID.Eq(int(address.ID))).Delete(ctx)

gorm.G[PersonAddress](db).Create(ctx, &PersonAddress{PersonID: person.ID, AddressID: int(address.ID)})
```

#### Count

Count 仅支持 `*int64` 作为参数。本 fork 中 `Count(ctx)` 直接返回 `(int64, error)`：

```go
count, err := gorm.G[User](db).Count(ctx)
```

#### 事务

移除了 `RollbackUnlessCommitted` 之类的事务方法，建议使用 `Transaction` 方法包裹事务

```go
db.Transaction(func(tx *gorm.DB) error {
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

查看 [事务](transactions.md) 获取详情

#### Migrator

* Migrator 默认会创建数据库外键
* Migrator 更加独立，重命名了很多 API，以便使用统一 API 接口为每个数据库提供更好的支持
* 如果大小、精度、是否为空可以更改，则 AutoMigrate 会改变列的类型
* 通过 `check` 标签支持检查器
* 增强 `index` 标签的设置

查看 [Migration](migration.md) 获取详情

```go
type UserIndex struct {
  Name  string `gorm:"check:named_checker,(name <> 'jinzhu')"`
  Name2 string `gorm:"check:(age > 13)"`
  Name4 string `gorm:"index"`
  Name5 string `gorm:"index:idx_name,unique"`
  Name6 string `gorm:"index:,sort:desc,collate:utf8,type:btree,length:10,where:name3 != 'jinzhu'"`
}
```

## Happy Hacking!
