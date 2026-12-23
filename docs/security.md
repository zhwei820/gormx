# 安全

GORM 使用 `database/sql` 的参数占位符来构造 SQL 语句，这可以自动转义参数，避免 SQL 注入数据

> **注意** Logger 打印的 SQL 并不像最终执行的 SQL 那样已经转义，复制和运行这些 SQL 时应当注意。

## 查询条件

用户的输入只能作为参数，例如：

```go
var UserName = gorm.Col(func(u *User) *string { return &u.Name })

userInput := "jinzhu;drop table users;"

// 安全的，会被转义
gorm.G[User](db).Where(UserName.Eq(userInput)).First(ctx)
gorm.G[User](db).WhereRaw("name = ?", userInput).First(ctx)

// SQL 注入
gorm.G[User](db).WhereRaw(fmt.Sprintf("name = %v", userInput)).First(ctx)
```

类型化列（`gorm.Col` 声明的列）生成的条件、排序、赋值，列名都来自模型 schema，值都作为参数绑定，不会被注入。

## 内联条件

本 fork 的 `First`、`Last`、`Take`、`Find`、`Delete` 等方法不接受内联条件，条件只能通过 `Where` / `WhereRaw` 传入，规则同上一节。

当通过用户输入的整形主键检索记录时，你应该对变量进行类型检查。

```go
userInputID := "1=1;drop table users;"
// 安全，返回错误
id, err := strconv.Atoi(userInputID)
if err != nil {
    return err
}
gorm.G[User](db).Where(gorm.PK[User](id)).First(ctx)

// gorm.PK 也会把值作为参数绑定，不会被注入，但不做类型检查
gorm.G[User](db).Where(gorm.PK[User](userInputID)).First(ctx)
// SELECT * FROM `users` WHERE `users`.`id` = "1=1;drop table users;" ORDER BY `users`.`id` LIMIT 1

// SQL 注入
gorm.G[User](db).WhereRaw(userInputID).First(ctx)
// SELECT * FROM `users` WHERE 1=1;drop table users; ORDER BY `users`.`id` LIMIT 1
```

## SQL 注入方法

为了支持某些功能，一些输入不会被转义，调用方法时要小心用户输入的参数。这些方法基本都以 `Raw` 结尾，或直接接收 SQL 字符串：

```go
gorm.G[User](db).SelectRaw("name; drop table users;").First(ctx)
gorm.G[User](db).DistinctRaw("name; drop table users;").First(ctx)

gorm.G[User](db).GroupRaw("name; drop table users;").First(ctx)

gorm.G[User](db).GroupRaw("name").HavingRaw("1 = 1;drop table users;").First(ctx)

gorm.G[User](db).Raw("select name from users; drop table users;").First(ctx)

gorm.G[User](db).Exec(ctx, "select name from users; drop table users;")
db.Exec("select name from users; drop table users;")

gorm.G[User](db).OrderRaw("name; drop table users;").First(ctx)

gorm.G[User](db).Table("users; drop table users;").Find(ctx)
gorm.G[User](db).TableExpr("users; drop table users;").Find(ctx)

gorm.G[User](db).WhereRaw("id=1; drop table users;").Delete(ctx)

gorm.G[User](db).JoinRaw("inner join orders; drop table users;").Find(ctx)

gorm.G[User](db).OmitRaw("name; drop table users;").Create(ctx, &user)

// 尽管在 Exec() 中做了参数化，gorm.Expr 仍然可以被注入
db.Exec("UPDATE users SET name = '?' WHERE id = 1", gorm.Expr("alice'; drop table users;-- "))
gorm.G[User](db).Where(gorm.PK[User](1)).Update(ctx, UserName.SetExpr("'alice'; drop table users;-- "))

gorm.G[User](db).WhereRaw("id=1").Where(gorm.Not(gorm.SQL[User]("name = 'alice'; drop table users;"))).Find(ctx)

gorm.G[User](db).WhereRaw("id=1").Where(gorm.Or(gorm.SQL[User]("name = 'alice'; drop table users;"))).Find(ctx)

gorm.G[User](db).WhereRaw("name = 'alice'; drop table users;").Find(ctx)

// 下面的写法只能通过 SQL 盲注的方式注入
gorm.G[User](db).WhereRaw("2 or 1=1-- ").First(ctx)

gorm.G[User](db).WhereRaw("2 or 1=1-- ").FirstOrCreate(ctx, nil, nil)

gorm.G[User](db).WhereRaw("2 or 1=1-- ").FirstOrInit(ctx, nil, nil)

gorm.G[User](db).WhereRaw("2 or 1=1-- ").Last(ctx)

gorm.G[User](db).WhereRaw("2 or 1=1-- ").Take(ctx)
```

`Pluck`、`Select`、`Group`、`Order`、`Distinct`、`Omit` 只接受类型化的列，不再是注入点；对应的 `*Raw` 版本才接收 SQL 字符串。

避免 SQL 注入的一般原则是，不信任用户提交的数据。您可以进行白名单验证来测试用户的输入是否为已知安全的、已批准、已定义的输入，并且在使用用户的输入时，仅将它们作为参数。
