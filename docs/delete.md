# 删除

本页示例用到的列：

```go
var (
    EmailEmail = gorm.Col(func(e *Email) *string { return &e.Email })
    EmailName  = gorm.Col(func(e *Email) *string { return &e.Name })
    UserName   = gorm.Col(func(u *User) *string { return &u.Name })
    UserAge    = gorm.Col(func(u *User) *uint8 { return &u.Age })
    UserRole   = gorm.Col(func(u *User) *string { return &u.Role })
)
```

## 删除一条记录

`DeleteObj` 按对象的主键删除这一条记录，对象的主键必须有值；`Delete` 删除 `Where` 匹配的所有记录，参见 [批量删除](#batch_delete)，例如：

```go
ctx := context.Background()

// Email 的 ID 是 `10`
gorm.G[Email](db).DeleteObj(ctx, &email)
// DELETE from emails where id = 10;

// 带额外条件的删除
gorm.G[Email](db).Where(EmailName.Eq("jinzhu")).DeleteObj(ctx, &email)
// DELETE from emails where name = "jinzhu" AND id = 10;
```

## 根据主键删除

GORM 允许通过 `gorm.PK` 条件按主键删除对象，主键值可以是数字，也可以是字符串。查看 [查询](query.md) 了解详情。

```go
gorm.G[User](db).Where(gorm.PK[User](10)).Delete(ctx)
// DELETE FROM users WHERE id = 10;

gorm.G[User](db).Where(gorm.PK[User]("10")).Delete(ctx)
// DELETE FROM users WHERE id = "10";

gorm.G[User](db).Where(gorm.PK[User](1, 2, 3)).Delete(ctx)
// DELETE FROM users WHERE id IN (1,2,3);
```

## 钩子函数

对于删除操作，GORM 支持 `BeforeDelete`、`AfterDelete` Hook，在删除记录时会调用这些方法，查看 [Hook](hooks.md) 获取详情。`DeleteObj` 的 hook 接收的是传入的对象

```go
func (u *User) BeforeDelete(tx *gorm.DB) (err error) {
    if u.Role == "admin" {
        return errors.New("admin user not allowed to delete")
    }
    return
}
```

## <span id="batch_delete">批量删除</span>

`Delete` 会删除所有匹配 `Where` 条件的记录

```go
gorm.G[Email](db).Where(gorm.Like(EmailEmail, "%jinzhu%")).Delete(ctx)
// DELETE from emails where email LIKE "%jinzhu%";
```

要删除一批已经加载出来的记录，把它们的主键传给 `gorm.PK`，生成一条 `IN` 语句

```go
var users = []User{{ID: 1}, {ID: 2}, {ID: 3}}
ids := []any{}
for _, u := range users {
  ids = append(ids, u.ID)
}

gorm.G[User](db).Where(gorm.PK[User](ids...)).Delete(ctx)
// DELETE FROM users WHERE id IN (1,2,3);

gorm.G[User](db).Where(gorm.Like(UserName, "%jinzhu%"), gorm.PK[User](ids...)).Delete(ctx)
// DELETE FROM users WHERE name LIKE "%jinzhu%" AND id IN (1,2,3);
```

### 阻止全局删除

当你试图执行不带任何条件的批量删除时，GORM 将不会运行并返回 `ErrMissingWhereClause` 错误

如果一定要这么做，你必须添加一些条件，或者使用原生 SQL，或者开启 `AllowGlobalUpdate` 模式，如下例：

```go
_, err := gorm.G[User](db).Delete(ctx) // gorm.ErrMissingWhereClause

gorm.G[User](db).WhereRaw("1 = 1").Delete(ctx)
// DELETE FROM `users` WHERE 1 = 1

db.Exec("DELETE FROM users")
// DELETE FROM users

gorm.G[User](db.Session(&gorm.Session{AllowGlobalUpdate: true})).Delete(ctx)
// DELETE FROM users
```

### 返回删除行的数据

`DeleteReturning` 删除匹配的记录并返回被删除的数据，仅当数据库支持回写功能时才能正常运行，如下例：

```go
// 回写所有的列
users, err := gorm.G[User](db).Where(UserRole.Eq("admin")).DeleteReturning(ctx)
// DELETE FROM `users` WHERE `users`.`role` = "admin" RETURNING *
// users => []User{{ID: 1, Name: "jinzhu", Role: "admin", Salary: 100}, {ID: 2, Name: "jinzhu.2", Role: "admin", Salary: 1000}}

// 回写指定的列
users, err := gorm.G[User](db, clause.Returning{Columns: []clause.Column{{Name: "name"}, {Name: "salary"}}}).
  Where(UserRole.Eq("admin")).DeleteReturning(ctx)
// DELETE FROM `users` WHERE `users`.`role` = "admin" RETURNING `name`,`salary`
// users => []User{{ID: 0, Name: "jinzhu", Role: "", Salary: 100}, {ID: 0, Name: "jinzhu.2", Role: "", Salary: 1000}}
```

## 软删除

如果你的模型包含了 `gorm.DeletedAt` 字段（该字段也被包含在 `gorm.Model` 中），那么该模型将会自动获得软删除的能力！

当调用 `Delete` 或 `DeleteObj` 时，GORM 并不会从数据库中删除该记录，而是将该记录的 `DeletedAt` 设置为当前时间，而后的一般查询方法将无法查找到此条记录。

```go
// user 的 ID 是 `111`
gorm.G[User](db).DeleteObj(ctx, &user)
// UPDATE users SET deleted_at="2013-10-29 10:23" WHERE id = 111 AND deleted_at IS NULL;

// 批量删除
gorm.G[User](db).Where(UserAge.Eq(20)).Delete(ctx)
// UPDATE users SET deleted_at="2013-10-29 10:23" WHERE age = 20 AND deleted_at IS NULL;

// 查询时会忽略被软删除的记录
users, err := gorm.G[User](db).Where(UserAge.Eq(20)).Find(ctx)
// SELECT * FROM users WHERE age = 20 AND deleted_at IS NULL;
```

如果你并不想嵌套 `gorm.Model`，你也可以像下方例子那样开启软删除特性：

```go
type User struct {
  ID      int
  Deleted gorm.DeletedAt
  Name    string
}
```

### 查找被软删除的记录

你可以使用 `Unscoped` 来查询到被软删除的记录

```go
users, err := gorm.G[User](db).Unscoped().Where(UserAge.Eq(20)).Find(ctx)
// SELECT * FROM users WHERE age = 20;
```

### 永久删除

你可以使用 `Unscoped` 来永久删除匹配的记录

```go
// order 的 ID 是 `10`
gorm.G[Order](db).Unscoped().DeleteObj(ctx, &order)
// DELETE FROM orders WHERE id=10;
```

### 删除标志

默认情况下，`gorm.Model` 使用 `*time.Time` 作为 `DeletedAt` 的字段类型，不过软删除插件 `gorm.io/plugin/soft_delete` 同时也提供其他的数据格式支持

{% note warn %}
**提示** 当使用 DeletedAt 创建唯一复合索引时，你必须使用其他的数据类型，例如通过 `gorm.io/plugin/soft_delete` 插件将字段类型定义为 unix 时间戳等等

```go
import "gorm.io/plugin/soft_delete"

type User struct {
  ID        uint
  Name      string                `gorm:"uniqueIndex:udx_name"`
  DeletedAt soft_delete.DeletedAt `gorm:"uniqueIndex:udx_name"`
}
```
{% endnote %}

#### Unix 时间戳

使用 unix 时间戳作为删除标志

```go
import "gorm.io/plugin/soft_delete"

type User struct {
  ID        uint
  Name      string
  DeletedAt soft_delete.DeletedAt
}

// 查询
SELECT * FROM users WHERE deleted_at = 0;

// 软删除
UPDATE users SET deleted_at = /* current unix second */ WHERE ID = 1;
```

你同样可以指定使用毫秒 `milli` 或纳秒 `nano` 作为值，如下例：

```go
type User struct {
  ID    uint
  Name  string
  DeletedAt soft_delete.DeletedAt `gorm:"softDelete:milli"`
  // DeletedAt soft_delete.DeletedAt `gorm:"softDelete:nano"`
}

// 查询
SELECT * FROM users WHERE deleted_at = 0;

// 软删除
UPDATE users SET deleted_at = /* current unix milli second or nano second */ WHERE ID = 1;
```

#### 使用 `1` / `0` 作为删除标志

```go
import "gorm.io/plugin/soft_delete"

type User struct {
  ID    uint
  Name  string
  IsDel soft_delete.DeletedAt `gorm:"softDelete:flag"`
}

// 查询
SELECT * FROM users WHERE is_del = 0;

// 软删除
UPDATE users SET is_del = 1 WHERE ID = 1;
```

#### 混合模式

混合模式可以使用 `0`、`1` 或者 unix 时间戳来标记数据是否被软删除，并同时可以保存被删除时间

```go
type User struct {
  ID        uint
  Name      string
  DeletedAt time.Time
  IsDel     soft_delete.DeletedAt `gorm:"softDelete:flag,DeletedAtField:DeletedAt"` // use `1` `0`
  // IsDel     soft_delete.DeletedAt `gorm:"softDelete:,DeletedAtField:DeletedAt"` // use `unix second`
  // IsDel     soft_delete.DeletedAt `gorm:"softDelete:nano,DeletedAtField:DeletedAt"` // use `unix nano second`
}

// 查询
SELECT * FROM users WHERE is_del = 0;

// 软删除
UPDATE users SET is_del = 1, deleted_at = /* current unix second */ WHERE ID = 1;
```
