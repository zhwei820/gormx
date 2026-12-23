# 性能

GORM 已经优化了许多东西来提高性能，其默认性能对大多数应用来说都够用了。但这里还是有一些关于如何为您的应用改进性能的方法。

## [禁用默认事务](transactions.md)

对于写操作（创建、更新、删除），为了确保数据的完整性，GORM 会将它们封装在一个事务里。但这会降低性能，你可以在初始化时禁用这种方式

```go
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  SkipDefaultTransaction: true,
})
```

## [缓存预编译语句](session.md)

执行任何 SQL 时都创建并缓存预编译语句，可以提高后续的调用速度

```go
var UserAge = gorm.Col(func(u *User) *int { return &u.Age })

// 全局模式
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  PrepareStmt: true,
})

// 会话模式
tx := db.Session(&gorm.Session{PrepareStmt: true})
user, err := gorm.G[User](tx).Where(gorm.PK[User](1)).First(ctx)
users, err := gorm.G[User](tx).Find(ctx)
gorm.G[User](tx).UpdateObj(ctx, &user, UserAge.Set(18))
```

> **注意** 也可以参考如何为 MySQL 开启 interpolateparams 以减少 roundtrip https://github.com/go-sql-driver/mysql#interpolateparams

### [带 PreparedStmt 的 SQL 生成器](sql_builder.md)

Prepared Statement 也可以和原生 SQL 一起使用，例如：

```go
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  PrepareStmt: true,
})

db.Raw("select sum(age) from users where role = ?", "admin").Scan(&age)
```

您也可以使用 GORM 的 API [DryRun 模式](session.md) 编写 SQL 并执行 prepared statement ，查看 [会话模式](session.md) 获取详情

## 选择字段

默认情况下，GORM 在查询时会选择所有的字段，您可以使用 `Select` 来指定您想要的字段

```go
var UserName = gorm.Col(func(u *User) *string { return &u.Name })

users, err := gorm.G[User](db).Select(UserName.Column, UserAge.Column).Find(ctx)
// SELECT `name`,`age` FROM `users`
```

或者定义一个较小的 API 结构体，使用 [智能选择字段功能](advanced_query.md)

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

// 查询时会自动选择 `id`、`name` 字段
apiUsers, err := gorm.ScanAs[APIUser](ctx, gorm.G[User](db).Limit(10))
// SELECT `users`.`id`,`users`.`name` FROM `users` LIMIT 10
```

## [迭代、FindInBatches](advanced_query.md)

用迭代（`Rows`）或 `FindInBatches` 分批查询并处理记录

## [Index Hints](hints.md)

[索引](indexes.md) 用于提高数据检索和 SQL 查询性能。`Index Hints` 向优化器提供了在查询处理过程中如何选择索引的信息。与 optimizer 相比，它可以更灵活地选择更有效的执行计划

```go
import "gorm.io/hints"

gorm.G[User](db).Clauses(hints.UseIndex("idx_user_name")).Find(ctx)
// SELECT * FROM `users` USE INDEX (`idx_user_name`)

gorm.G[User](db).Clauses(hints.ForceIndex("idx_user_name", "idx_user_id").ForJoin()).Find(ctx)
// SELECT * FROM `users` FORCE INDEX FOR JOIN (`idx_user_name`,`idx_user_id`)

gorm.G[User](db).Clauses(
    hints.ForceIndex("idx_user_name", "idx_user_id").ForOrderBy(),
    hints.IgnoreIndex("idx_user_name").ForGroupBy(),
).Find(ctx)
// SELECT * FROM `users` FORCE INDEX FOR ORDER BY (`idx_user_name`,`idx_user_id`) IGNORE INDEX FOR GROUP BY (`idx_user_name`)
```

## 读写分离

通过读写分离提高数据吞吐量，查看 [Database Resolver](dbresolver.md) 获取详情
