# 更新

本页示例用到的列：

```go
var (
    UserID          = gorm.Col(func(u *User) *uint { return &u.ID })
    UserName        = gorm.Col(func(u *User) *string { return &u.Name })
    UserAge         = gorm.Col(func(u *User) *uint8 { return &u.Age })
    UserActive      = gorm.Col(func(u *User) *bool { return &u.Active })
    UserRole        = gorm.Col(func(u *User) *string { return &u.Role })
    UserAdmin       = gorm.Col(func(u *User) *bool { return &u.Admin })
    UserSalary      = gorm.Col(func(u *User) *int { return &u.Salary })
    UserCompanyName = gorm.Col(func(u *User) *string { return &u.CompanyName })
)
```

## 保存所有字段

`Save` 会保存所有的字段，即使字段是零值

```go
ctx := context.Background()

user, err := gorm.G[User](db).First(ctx)

user.Name = "jinzhu 2"
user.Age = 100
gorm.G[User](db).Save(ctx, &user)
// UPDATE users SET name='jinzhu 2', age=100, birthday='2016-01-01', updated_at = '2013-11-17 21:34:10' WHERE id=111;
```

`Save` 是一个 upsert 函数：
- 如果值不包含主键，它执行 `Create`
- 如果值包含主键，它先执行 **Update**（所有字段，等同 `Select(*)`）
- 如果 **Update** 后 `rows affected = 0`，它自动回退为 `Create`

> 💡 **注意**：`Save` 保证一定会发生更新或插入。
> 如果不希望在没有匹配行时创建记录，请使用 [`SelectRaw("*").UpdateObj()`](#更新选定字段)。

```go
gorm.G[User](db).Save(ctx, &User{Name: "jinzhu", Age: 100})
// INSERT INTO `users` (`name`,`age`,`birthday`,`update_at`) VALUES ("jinzhu",100,"0000-00-00 00:00:00","0000-00-00 00:00:00")

gorm.G[User](db).Save(ctx, &User{ID: 1, Name: "jinzhu", Age: 100})
// UPDATE `users` SET `name`="jinzhu",`age`=100,`birthday`="0000-00-00 00:00:00",`update_at`="0000-00-00 00:00:00" WHERE `id` = 1
```

## 更新单个列

`Update` 更新 `Where` 匹配的所有记录，需要有一些条件，否则将会引起 `ErrMissingWhereClause` 错误，查看 [阻止全局更新](#block_global_updates) 了解详情。
`UpdateObj` 按对象的主键更新这一条记录，并把新值回写到对象上。

```go
// 根据条件更新
rows, err := gorm.G[User](db).Where(UserActive.Eq(true)).Update(ctx, UserName.Set("hello"))
// UPDATE users SET name='hello', updated_at='2013-11-17 21:34:10' WHERE active=true;

// User 的 ID 是 `111`
gorm.G[User](db).UpdateObj(ctx, &user, UserName.Set("hello"))
// UPDATE users SET name='hello', updated_at='2013-11-17 21:34:10' WHERE id=111;

// 根据条件和 model 的值进行更新
gorm.G[User](db).Where(UserActive.Eq(true)).UpdateObj(ctx, &user, UserName.Set("hello"))
// UPDATE users SET name='hello', updated_at='2013-11-17 21:34:10' WHERE active=true AND id=111;
```

## 更新多列

`Update` / `UpdateObj` 可以一次传入多个列赋值（相当于原来的 `map[string]interface{}`），零值也会被更新；`Updates` 接受一个 `struct`，默认情况下 GORM 只会更新非零值的字段

```go
// 根据 `struct` 更新属性，只会更新非零值的字段
rows, err := gorm.G[User](db).Where(UserID.Eq(111)).Updates(ctx, User{Name: "hello", Age: 18, Active: false})
// UPDATE users SET name='hello', age=18, updated_at = '2013-11-17 21:34:10' WHERE id = 111;

// 根据列赋值更新属性
gorm.G[User](db).UpdateObj(ctx, &user, UserName.Set("hello"), UserAge.Set(18), UserActive.Set(false))
// UPDATE users SET active=false, age=18, name='hello', updated_at='2013-11-17 21:34:10' WHERE id=111;
```

{% note warn %}
**注意** 使用 struct 更新时，GORM 将只更新非零值字段。你可能想用列赋值来更新属性，或者使用 `Select` 声明字段来更新
{% endnote %}

## 更新选定字段

如果您想要在用 struct 更新时选择、忽略某些字段，您可以使用 `Select`、`Omit`。用列赋值更新时只会更新列出的列，不需要 `Select`

```go
// 选择 Struct 的字段（会选中零值的字段）
gorm.G[User](db).Where(UserID.Eq(111)).Select(UserName.Column, UserAge.Column).Updates(ctx, User{Name: "new_name", Age: 0})
// UPDATE users SET name='new_name', age=0 WHERE id=111;

// 忽略 Role 字段
gorm.G[User](db).Where(UserID.Eq(111)).Omit(UserRole.Column).Updates(ctx, User{Name: "hello", Role: "admin", Age: 18})
// UPDATE users SET name='hello', age=18, updated_at='2013-11-17 21:34:10' WHERE id=111;

// 选择所有字段（选择包括零值字段的所有字段）
// User 的 ID 是 `111`
user.Name, user.Role, user.Age = "jinzhu", "admin", 0
gorm.G[User](db).SelectRaw("*").UpdateObj(ctx, &user)

// 选择除 Role 外的所有字段（包括零值字段的所有字段）
gorm.G[User](db).SelectRaw("*").Omit(UserRole.Column).UpdateObj(ctx, &user)
```

{% note warn %}
**注意** 不要在 `Where(...).Updates` 上用 `SelectRaw("*")`：传入的 struct 不带主键，主键列也会被选中并更新为零值。按主键更新所有字段请用 `UpdateObj`。
{% endnote %}

## 更新 Hook

GORM 支持的 hook 包括：`BeforeSave`、`BeforeUpdate`、`AfterSave`、`AfterUpdate`。更新记录时将调用这些方法，查看 [Hooks](hooks.md) 获取详细信息。`UpdateObj` 的 hook 接收的是传入的对象；`Update` 的 hook 接收的是一个零值 `User`

```go
func (u *User) BeforeUpdate(tx *gorm.DB) (err error) {
    if u.Role == "admin" {
        return errors.New("admin user not allowed to update")
    }
    return
}
```

## 批量更新

`Update`、`Updates` 会更新 `Where` 匹配的所有记录

```go
// 使用 struct 更新
gorm.G[User](db).Where(UserRole.Eq("admin")).Updates(ctx, User{Name: "hello", Age: 18})
// UPDATE users SET name='hello', age=18 WHERE role = 'admin';

// 使用列赋值更新
gorm.G[User](db).Where(UserID.In(10, 11)).Update(ctx, UserName.Set("hello"), UserAge.Set(18))
// UPDATE users SET age=18, name='hello' WHERE id IN (10, 11);
```

### <span id="block_global_updates">阻止全局更新</span>

如果你执行一个没有任何条件的批量更新，GORM 默认不会运行，并且会返回 `ErrMissingWhereClause` 错误

你可以用一些条件，使用原生 SQL 或者启用 `AllowGlobalUpdate` 模式，例如：

```go
_, err := gorm.G[User](db).Update(ctx, UserName.Set("jinzhu")) // gorm.ErrMissingWhereClause

gorm.G[User](db).WhereRaw("1 = 1").Update(ctx, UserName.Set("jinzhu"))
// UPDATE users SET `name` = "jinzhu" WHERE 1 = 1

db.Exec("UPDATE users SET name = ?", "jinzhu")
// UPDATE users SET name = "jinzhu"

gorm.G[User](db.Session(&gorm.Session{AllowGlobalUpdate: true})).Update(ctx, UserName.Set("jinzhu"))
// UPDATE users SET `name` = "jinzhu"
```

### 更新的记录数

获取受更新影响的行数

```go
// Update、Updates、UpdateObj 直接返回更新的记录数
rows, err := gorm.G[User](db).Where(UserRole.Eq("admin")).Updates(ctx, User{Name: "hello", Age: 18})
// UPDATE users SET name='hello', age=18 WHERE role = 'admin';

rows // 返回更新的记录数
err  // 返回更新的错误
```

## 高级选项

### <span id="update_from_sql_expr">使用 SQL 表达式更新</span>

GORM 允许用 `SetExpr` 以 SQL 表达式更新列，例如：

```go
var (
    ProductPrice    = gorm.Col(func(p *Product) *float64 { return &p.Price })
    ProductQuantity = gorm.Col(func(p *Product) *int { return &p.Quantity })
)

// product 的 ID 是 `3`
gorm.G[Product](db).UpdateObj(ctx, &product, ProductPrice.SetExpr("price * ? + ?", 2, 100))
// UPDATE "products" SET "price" = price * 2 + 100, "updated_at" = '2013-11-17 21:34:10' WHERE "id" = 3;

gorm.G[Product](db).SkipHooks().UpdateObj(ctx, &product, ProductQuantity.SetExpr("quantity - ?", 1))
// UPDATE "products" SET "quantity" = quantity - 1 WHERE "id" = 3;

gorm.G[Product](db).SkipHooks().Where(ProductQuantity.Gt(1)).UpdateObj(ctx, &product, ProductQuantity.SetExpr("quantity - ?", 1))
// UPDATE "products" SET "quantity" = quantity - 1 WHERE "products"."quantity" > 1 AND "id" = 3;
```

另外，GORM 也允许 SQL 表达式或是带有 [自定义数据类型](data_types.md#gorm_valuer_interface) 的 Context Valuer，例如：

```go
// 使用自定义数据类型更新
type Location struct {
    X, Y int
}

func (loc Location) GormValue(ctx context.Context, db *gorm.DB) clause.Expr {
  return clause.Expr{
    SQL:  "ST_PointFromText(?)",
    Vars: []interface{}{fmt.Sprintf("POINT(%d %d)", loc.X, loc.Y)},
  }
}

gorm.G[User](db).Where(gorm.PK[User](1)).Updates(ctx, User{
  Name:  "jinzhu",
  Location: Location{X: 100, Y: 100},
})
// UPDATE `user_with_points` SET `name`="jinzhu",`location`=ST_PointFromText("POINT(100 100)") WHERE `user_with_points`.`id` = 1
```

### 根据子查询进行更新

使用子查询更新一个表：把查询作为 `SetExpr` 的参数

```go
CompanyName := gorm.Col(func(c *Company) *string { return &c.Name })

gorm.G[User](db).UpdateObj(ctx, &user, UserCompanyName.SetExpr("(?)",
  gorm.G[Company](db).Select(CompanyName.Column).WhereRaw("companies.id = users.company_id")))
// UPDATE "users" SET "company_name" = (SELECT name FROM companies WHERE companies.id = users.company_id) WHERE "id" = 111;

gorm.G[User](db).Table("users as u").WhereRaw("u.name = ?", "jinzhu").Update(ctx, UserCompanyName.SetExpr("(?)",
  gorm.G[Company](db).Table("companies as c").Select(CompanyName.Column).WhereRaw("c.id = u.company_id")))
// UPDATE users as u SET "company_name" = (SELECT name FROM companies as c WHERE c.id = u.company_id) WHERE u.name = 'jinzhu';
```

### 不使用 Hook 和时间追踪

如果你希望更新时跳过 `Hook` 方法，并且不追踪更新的时间，可以在 `Update`、`Updates`、`UpdateObj` 前加上 `SkipHooks()`，相当于原来的 `UpdateColumn`、`UpdateColumns`

```go
// 更新单列
gorm.G[User](db).SkipHooks().UpdateObj(ctx, &user, UserName.Set("hello"))
// UPDATE users SET name='hello' WHERE id = 111;

// 更新多列
gorm.G[User](db).SkipHooks().Where(UserID.Eq(111)).Updates(ctx, User{Name: "hello", Age: 18})
// UPDATE users SET name='hello', age=18 WHERE id = 111;

// 更新选定的列
gorm.G[User](db).SkipHooks().Where(UserID.Eq(111)).Select(UserName.Column, UserAge.Column).Updates(ctx, User{Name: "hello", Age: 0})
// UPDATE users SET name='hello', age=0 WHERE id = 111;
```

### 返回修改行的数据

`UpdateReturning` 更新匹配的记录并返回更新后的行，仅当数据库支持 Returning 时才能正常运行，例如：

```go
// 返回所有列
users, err := gorm.G[User](db).Where(UserRole.Eq("admin")).UpdateReturning(ctx, UserSalary.SetExpr("salary * ?", 2))
// UPDATE `users` SET `salary`=salary * 2,`updated_at`="2021-10-28 17:37:23.19" WHERE `users`.`role` = "admin" RETURNING *
// users => []User{{ID: 1, Name: "jinzhu", Role: "admin", Salary: 100}, {ID: 2, Name: "jinzhu.2", Role: "admin", Salary: 1000}}

// 返回指定的列
users, err := gorm.G[User](db, clause.Returning{Columns: []clause.Column{{Name: "name"}, {Name: "salary"}}}).
  Where(UserRole.Eq("admin")).UpdateReturning(ctx, UserSalary.SetExpr("salary * ?", 2))
// UPDATE `users` SET `salary`=salary * 2,`updated_at`="2021-10-28 17:37:23.19" WHERE `users`.`role` = "admin" RETURNING `name`,`salary`
// users => []User{{ID: 0, Name: "jinzhu", Role: "", Salary: 100}, {ID: 0, Name: "jinzhu.2", Role: "", Salary: 1000}}
```

### 检查字段是否有变更？

GORM 提供了 `Changed` 方法，它可以被用在 **Before Update Hook** 里，它会返回字段是否有变更的布尔值。

`Changed` 方法只能与 `UpdateObj`、`Update`、`Updates` 一起使用，它只是检查要更新的值与模型对象上的值是否相等（`Update`、`Updates` 的模型对象是零值，所以通常配合 `UpdateObj` 使用），如果值有变更，且字段没有被忽略，则返回 true

```go
func (u *User) BeforeUpdate(tx *gorm.DB) (err error) {
  // 如果 Role 字段有变更
    if tx.Statement.Changed("Role") {
    return errors.New("role not allowed to change")
    }

  if tx.Statement.Changed("Name", "Admin") { // 如果 Name 或 Admin 字段有变更
    tx.Statement.SetColumn("Age", 18)
  }

  // 如果任意字段有变更
    if tx.Statement.Changed() {
        tx.Statement.SetColumn("RefreshedAt", time.Now())
    }
    return nil
}

gorm.G[User](db).UpdateObj(ctx, &User{ID: 1, Name: "jinzhu"}, UserName.Set("jinzhu2"))
// Changed("Name") => true
gorm.G[User](db).UpdateObj(ctx, &User{ID: 1, Name: "jinzhu"}, UserName.Set("jinzhu"))
// Changed("Name") => false, 因为 `Name` 没有变更
gorm.G[User](db).Select(UserAdmin.Column).UpdateObj(ctx, &User{ID: 1, Name: "jinzhu"},
  UserName.Set("jinzhu2"), UserAdmin.Set(false))
// Changed("Name") => false, 因为 `Name` 没有被 Select 选中并更新
```

### 在 Update 时修改值

若要在 Before 钩子中改变要更新的值，如果它是一个通过 `Save` 的完整更新，可以直接修改对象的字段；否则，应该使用 `SetColumn`，例如：

```go
func (user *User) BeforeSave(tx *gorm.DB) (err error) {
  if pw, err := bcrypt.GenerateFromPassword(user.Password, 0); err == nil {
    tx.Statement.SetColumn("EncryptedPassword", pw)
  }

  if tx.Statement.Changed("Code") {
    user.Age += 20
    tx.Statement.SetColumn("Age", user.Age)
  }
}

gorm.G[User](db).UpdateObj(ctx, &user, UserName.Set("jinzhu"))
```
