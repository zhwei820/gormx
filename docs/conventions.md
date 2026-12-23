# 约定

## 使用 `ID` 作为主键

默认情况下，GORM 会使用 `ID` 作为表的主键。

```go
type User struct {
  ID   string // 默认情况下，名为 `ID` 的字段会作为表的主键
  Name string
}
```

你可以通过标签 `primaryKey` 将其它字段设为主键

```go
// 将 `UUID` 设为主键
type Animal struct {
  ID     int64
  UUID   string `gorm:"primaryKey"`
  Name   string
  Age    int64
}
```

此外，您还可以看看 [复合主键](composite_primary_key.md)

## 复数表名

GORM 使用结构体名的 `蛇形命名` 作为表名。对于结构体 `User`，根据约定，其表名为 `users`

### TableName

您可以实现 `Tabler` 接口来更改默认表名，例如：

```go
type Tabler interface {
    TableName() string
}

// TableName 会将 User 的表名重写为 `profiles`
func (User) TableName() string {
  return "profiles"
}
```

> **注意：** `TableName` 不支持动态变化，它会被缓存下来以便后续使用。想要使用动态表名，你可以使用 `Table` 或 `Scopes`，例如：

```go
func UserTable(user User) string {
  if user.Admin {
    return "admin_users"
  }
  return "users"
}

gorm.G[User](db).Table(UserTable(user)).Create(ctx, &user)

// 查询时也可以封装成 Scopes
func UserTableScope(user User) func(gorm.Query[User]) gorm.Query[User] {
  return func(q gorm.Query[User]) gorm.Query[User] {
    return q.Table(UserTable(user))
  }
}

users, err := gorm.G[User](db).Scopes(UserTableScope(user)).Find(ctx)
```

`Scopes` 返回的是 `Query[M]`，不能再接 `Create`，所以写入时直接在 `gorm.G[User](db)` 上调用 `Table`。

### 临时指定表名

您可以使用 `Table` 方法临时指定表名，例如：

```go
var UserName = gorm.Col(func(u *User) *string { return &u.Name })

// 根据 User 的字段创建 `deleted_users` 表
db.Table("deleted_users").AutoMigrate(&User{})

// 从另一张表查询数据
deletedUsers, err := gorm.G[User](db).Table("deleted_users").Find(ctx)
// SELECT * FROM `deleted_users`;

gorm.G[User](db).Table("deleted_users").Where(UserName.Eq("jinzhu")).Delete(ctx)
// DELETE FROM `deleted_users` WHERE `deleted_users`.`name` = 'jinzhu';
```

查看 [from 子查询](advanced_query.md#from_subquery) 了解如何在 FROM 子句中使用子查询（`TableExpr`）

### <span id="naming_strategy">命名策略</span>

GORM 允许用户通过覆盖默认的 `NamingStrategy` 来修改默认的命名约定，`NamingStrategy` 用于生成 `TableName`、`ColumnName`、`JoinTableName`、`RelationshipFKName`、`CheckerName`、`IndexName`，详情请查看 [GORM 配置](gorm_config.md#naming_strategy)

## 列名

根据约定，数据表的列名使用的是 struct 字段名的 `蛇形命名`

```go
type User struct {
  ID        uint      // 列名是 `id`
  Name      string    // 列名是 `name`
  Birthday  time.Time // 列名是 `birthday`
  CreatedAt time.Time // 列名是 `created_at`
}
```

您可以使用 `column` 标签或 [`命名策略`](#naming_strategy) 来覆盖列名

```go
type Animal struct {
  AnimalID int64     `gorm:"column:beast_id"`         // 将列名设为 `beast_id`
  Birthday time.Time `gorm:"column:day_of_the_beast"` // 将列名设为 `day_of_the_beast`
  Age      int64     `gorm:"column:age_of_the_beast"` // 将列名设为 `age_of_the_beast`
}
```

## 时间戳追踪

### CreatedAt

对于有 `CreatedAt` 字段的模型，创建记录时，如果该字段值为零值，则将该字段的值设为当前时间

```go
var UserCreatedAt = gorm.Col(func(u *User) *time.Time { return &u.CreatedAt })

gorm.G[User](db).Create(ctx, &user) // 将 `CreatedAt` 设为当前时间

user2 := User{Name: "jinzhu", CreatedAt: time.Now()}
gorm.G[User](db).Create(ctx, &user2) // user2 的 `CreatedAt` 不会被修改

// 想要修改该值，您可以使用 `UpdateObj`
gorm.G[User](db).UpdateObj(ctx, &user, UserCreatedAt.Set(time.Now()))
```

你可以通过将 `autoCreateTime` 标签置为 `false` 来禁用时间戳追踪，例如：

```go
type User struct {
  CreatedAt time.Time `gorm:"autoCreateTime:false"`
}
```

### UpdatedAt

对于有 `UpdatedAt` 字段的模型，更新记录时，将该字段的值设为当前时间。创建记录时，如果该字段值为零值，则将该字段的值设为当前时间

```go
gorm.G[User](db).Save(ctx, &user) // 将 `UpdatedAt` 设为当前时间

gorm.G[User](db).UpdateObj(ctx, &user, UserName.Set("jinzhu")) // 会将 `UpdatedAt` 设为当前时间

gorm.G[User](db).SkipHooks().UpdateObj(ctx, &user, UserName.Set("jinzhu")) // `UpdatedAt` 不会被修改

user2 := User{Name: "jinzhu", UpdatedAt: time.Now()}
gorm.G[User](db).Create(ctx, &user2) // 创建记录时，user2 的 `UpdatedAt` 不会被修改

user3 := User{Name: "jinzhu", UpdatedAt: time.Now()}
gorm.G[User](db).Save(ctx, &user3) // 更新时，user3 的 `UpdatedAt` 会修改为当前时间
```

`SkipHooks()` 对应原来的 `UpdateColumn`：既跳过钩子，也不更新 `UpdatedAt`。

你可以通过将 `autoUpdateTime` 标签置为 `false` 来禁用时间戳追踪，例如：

```go
type User struct {
  UpdatedAt time.Time `gorm:"autoUpdateTime:false"`
}
```

> **注意** GORM 支持拥有多种类型的时间追踪字段。可以根据 UNIX（毫/纳）秒，查看 [模型](models.md#time_tracking) 获取详情
