# 预加载

## 预加载示例

GORM 允许使用 `Preload` 通过额外的 SQL 加载关联。要预加载的关联先用 `gorm.Rel` / `RelPtr` / `RelMany` / `RelManyPtr` 声明，再把它的 `Preload()` 传给查询的 `Preload` 方法，例如：

```go
type User struct {
  gorm.Model
  Username   string
  State      string
  Orders     []Order
  Profile    Profile
  RoleID     uint
  Role       Role
  CreditCard CreditCard
}

type Order struct {
  gorm.Model
  UserID     uint
  Price      float64
  State      string
  OrderItems []OrderItem
}

type OrderItem struct {
  ID        uint
  OrderID   uint
  ProductID uint
  Product   Product
}

// Profile、CreditCard 带有 UserID 外键；Role、Product 只有 ID 和 Name

var (
  UserState        = gorm.Col(func(u *User) *string { return &u.State })
  UserOrders       = gorm.RelMany(func(u *User) *[]Order { return &u.Orders })
  UserProfile      = gorm.Rel(func(u *User) *Profile { return &u.Profile })
  UserRole         = gorm.Rel(func(u *User) *Role { return &u.Role })
  UserCreditCard   = gorm.Rel(func(u *User) *CreditCard { return &u.CreditCard })
  OrderPrice       = gorm.Col(func(o *Order) *float64 { return &o.Price })
  OrderState       = gorm.Col(func(o *Order) *string { return &o.State })
  OrderItems       = gorm.RelMany(func(o *Order) *[]OrderItem { return &o.OrderItems })
  OrderItemProduct = gorm.Rel(func(i *OrderItem) *Product { return &i.Product })
)

// 查询 user 时预加载 Orders
users, err := gorm.G[User](db).Preload(UserOrders.Preload()).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`deleted_at` IS NULL
// SELECT * FROM `orders` WHERE `orders`.`user_id` IN (1,2,3,4) AND `orders`.`deleted_at` IS NULL

users, err = gorm.G[User](db).Preload(UserOrders.Preload(), UserProfile.Preload(), UserRole.Preload()).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`deleted_at` IS NULL
// SELECT * FROM `orders` WHERE `orders`.`user_id` IN (1,2,3,4) AND `orders`.`deleted_at` IS NULL // has many
// SELECT * FROM `profiles` WHERE `profiles`.`user_id` IN (1,2,3,4) // has one
// SELECT * FROM `roles` WHERE `roles`.`id` IN (1,2,3,4) // belongs to
```

## Joins 预加载

`Preload` 在单独的查询中加载关联数据，而 `Join` 预加载会使用 join 加载关联数据。`LeftJoin()` 生成 `LEFT JOIN`，`InnerJoin()` 生成 `INNER JOIN`，例如：

```go
type User struct {
  gorm.Model
  Name      string
  CompanyID *uint
  Company   Company
  ManagerID *uint
  Manager   *User
  Account   Account
}

type Company struct {
  ID    uint
  Name  string
  Alive bool
}

type Account struct {
  ID     uint
  UserID uint
  Number string
}

var (
  UserID       = gorm.Col(func(u *User) *uint { return &u.ID })
  UserName     = gorm.Col(func(u *User) *string { return &u.Name })
  UserCompany  = gorm.Rel(func(u *User) *Company { return &u.Company })
  UserManager  = gorm.RelPtr(func(u *User) **User { return &u.Manager })
  UserAccount  = gorm.Rel(func(u *User) *Account { return &u.Account })
  CompanyAlive = gorm.Col(func(c *Company) *bool { return &c.Alive })
)

users, err := gorm.G[User](db).Join(UserCompany.LeftJoin()).Find(ctx)
// SELECT `users`.`id`,`users`.`created_at`,`users`.`updated_at`,`users`.`deleted_at`,`users`.`name`,`users`.`company_id`,`users`.`manager_id`,`Company`.`id` AS `Company__id`,`Company`.`name` AS `Company__name`,`Company`.`alive` AS `Company__alive` FROM `users` LEFT JOIN `companies` `Company` ON `users`.`company_id` = `Company`.`id` WHERE `users`.`deleted_at` IS NULL

user, err := gorm.G[User](db).Join(UserCompany.LeftJoin(), UserManager.LeftJoin(), UserAccount.LeftJoin()).Where(gorm.PK[User](1)).First(ctx)
user, err = gorm.G[User](db).Join(UserCompany.LeftJoin(), UserManager.LeftJoin(), UserAccount.LeftJoin()).Where(UserName.Eq("jinzhu")).First(ctx)
users, err = gorm.G[User](db).Join(UserCompany.LeftJoin(), UserManager.LeftJoin(), UserAccount.LeftJoin()).Where(UserID.In(1, 2, 3, 4, 5)).Find(ctx)
```

带条件的 Join

```go
users, err := gorm.G[User](db).Join(UserCompany.LeftJoin(func(j gorm.JoinQuery[Company]) gorm.JoinQuery[Company] {
  return j.Where(CompanyAlive.Eq(true))
})).Find(ctx)
// SELECT `users`.`id`,`users`.`created_at`,`users`.`updated_at`,`users`.`deleted_at`,`users`.`name`,`users`.`company_id`,`users`.`manager_id`,`Company`.`id` AS `Company__id`,`Company`.`name` AS `Company__name`,`Company`.`alive` AS `Company__alive` FROM `users` LEFT JOIN `companies` `Company` ON `users`.`company_id` = `Company`.`id` AND `Company`.`alive` = true WHERE `users`.`deleted_at` IS NULL
```

`JoinQuery` 还提供 `Select`、`Omit`（限制加载的关联列）、`As`（指定别名）和 `From`（join 一个子查询）。

Join 嵌套模型，用 `gorm.Then` 串起嵌套的关联：

```go
users, err := gorm.G[User](db).Join(UserManager.LeftJoin(), gorm.Then(UserManager, UserCompany).LeftJoin()).Find(ctx)
// SELECT `users`.`id`,`users`.`created_at`,`users`.`updated_at`,`users`.`deleted_at`,`users`.`name`,`users`.`company_id`,`users`.`manager_id`,`Manager`.`id` AS `Manager__id`,`Manager`.`created_at` AS `Manager__created_at`,`Manager`.`updated_at` AS `Manager__updated_at`,`Manager`.`deleted_at` AS `Manager__deleted_at`,`Manager`.`name` AS `Manager__name`,`Manager`.`company_id` AS `Manager__company_id`,`Manager`.`manager_id` AS `Manager__manager_id`,`Manager__Company`.`id` AS `Manager__Company__id`,`Manager__Company`.`name` AS `Manager__Company__name`,`Manager__Company`.`alive` AS `Manager__Company__alive` FROM `users` LEFT JOIN `users` `Manager` ON `users`.`manager_id` = `Manager`.`id` AND `Manager`.`deleted_at` IS NULL LEFT JOIN `companies` `Manager__Company` ON `Manager`.`company_id` = `Manager__Company`.`id` WHERE `users`.`deleted_at` IS NULL
```

> **注意：** `Join` 预加载适用于一对一的关系，例如：`has one`、`belongs to`

## 预加载全部

`PreloadAll` 会预加载模型的全部关联，相当于原来的 `Preload(clause.Associations)`，例如：

```go
users, err := gorm.G[User](db).PreloadAll().Find(ctx)
```

`PreloadAll` 不会预加载嵌套的关联，但你可以将它与 [嵌套预加载](#nested_preloading) 一起使用，例如：

```go
users, err := gorm.G[User](db).Preload(gorm.Then(gorm.Then(UserOrders, OrderItems), OrderItemProduct).Preload()).PreloadAll().Find(ctx)
```

## 条件预加载

GORM 允许带条件地预加载关联：在 `Preload` 的选项函数里对 `PreloadQuery` 调用 `Where`（原生 SQL 条件用 `WhereRaw`）

```go
// 带条件的预加载 Orders
users, err := gorm.G[User](db).Preload(UserOrders.Preload(func(q gorm.PreloadQuery[Order]) gorm.PreloadQuery[Order] {
  return q.Where(OrderState.NotIn("cancelled"))
})).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`deleted_at` IS NULL
// SELECT * FROM `orders` WHERE `orders`.`user_id` IN (1,2,3,4) AND `orders`.`state` <> "cancelled" AND `orders`.`deleted_at` IS NULL

users, err = gorm.G[User](db).Where(UserState.Eq("active")).Preload(UserOrders.Preload(func(q gorm.PreloadQuery[Order]) gorm.PreloadQuery[Order] {
  return q.Where(OrderState.NotIn("cancelled"))
})).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`state` = "active" AND `users`.`deleted_at` IS NULL
// SELECT * FROM `orders` WHERE `orders`.`user_id` IN (1,2,3,4) AND `orders`.`state` <> "cancelled" AND `orders`.`deleted_at` IS NULL
```

## 自定义预加载 SQL

选项函数还可以调用 `PreloadQuery` 的 `Select`、`Omit`、`Order`、`OrderRaw`、`Limit`、`Offset`、`Unscoped`、`LimitPerRecord` 来自定义预加载 SQL，例如：

```go
users, err := gorm.G[User](db).Preload(UserOrders.Preload(func(q gorm.PreloadQuery[Order]) gorm.PreloadQuery[Order] {
  return q.Order(OrderPrice.Desc())
})).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`deleted_at` IS NULL
// SELECT * FROM `orders` WHERE `orders`.`user_id` IN (1,2,3,4) AND `orders`.`deleted_at` IS NULL ORDER BY `orders`.`price` DESC
```

原来传入 `func(db *gorm.DB) *gorm.DB` 可以对预加载查询做任意修改（如 `Joins`、`Clauses`），本 fork 不提供，只能使用上面列出的方法。

## <span id="nested_preloading">嵌套预加载</span>

GORM 支持嵌套预加载，用 `gorm.Then` 把关联串成嵌套路径，例如：

```go
users, err := gorm.G[User](db).Preload(
  gorm.Then(gorm.Then(UserOrders, OrderItems), OrderItemProduct).Preload(),
  UserCreditCard.Preload(),
).Find(ctx)

// 为 Orders 自定义预加载条件
// 这样 GORM 就不会预加载不匹配的 order 的 OrderItems
users, err = gorm.G[User](db).Preload(
  UserOrders.Preload(func(q gorm.PreloadQuery[Order]) gorm.PreloadQuery[Order] {
    return q.Where(OrderState.Eq("paid"))
  }),
  gorm.Then(UserOrders, OrderItems).Preload(),
).Find(ctx)
```

## <span id="embedded_preloading">嵌入预加载</span>

嵌入预加载用于 [嵌入结构体](models.md#embedded_struct)，尤其是同一个结构体被嵌入多次的情况。用选择器直接指向嵌入结构体里的关联字段即可：

```go
type Address struct {
  ID        int
  CountryID int
  Country   Country
}

type NestedAddress struct {
  Address
}

type Org struct {
  ID              int
  PostalAddress   Address `gorm:"embedded;embeddedPrefix:postal_address_"`
  VisitingAddress Address `gorm:"embedded;embeddedPrefix:visiting_address_"`
  AddressID       int
  Address         Address
  NestedAddress   NestedAddress `gorm:"embedded;embeddedPrefix:nested_address_"`
}

var (
  OrgAddress        = gorm.Rel(func(o *Org) *Address { return &o.Address })
  AddressCountry    = gorm.Rel(func(a *Address) *Country { return &a.Country })
  OrgPostalCountry  = gorm.Rel(func(o *Org) *Country { return &o.PostalAddress.Country })
  OrgNestedCountry  = gorm.Rel(func(o *Org) *Country { return &o.NestedAddress.Country })
)

// 只预加载 Org.Address 和 Org.Address.Country
gorm.G[Org](db).Preload(gorm.Then(OrgAddress, AddressCountry).Preload()) // Address 是 belongs to，Country 是 belongs to（嵌套关联）

// 只预加载 Org.PostalAddress.Country
gorm.G[Org](db).Preload(OrgPostalCountry.Preload()) // 关联名为 PostalAddress.Country，belongs to（嵌入关联）

// 只预加载 Org.NestedAddress.Country
gorm.G[Org](db).Preload(OrgNestedCountry.Preload()) // 关联名为 NestedAddress.Country，belongs to（嵌入关联）

// 预加载全部关联，包括 Address 但不包括 Address.Country，因为它不会预加载嵌套关联
gorm.G[Org](db).PreloadAll()
```

没有歧义时可以省略嵌入部分。选择器总会带上嵌入字段的路径，要使用省略后的名字，需要用 `gorm.RelNamed` 按名字声明：

```go
type Address struct {
  CountryID int
  Country   Country
}

type Org struct {
  ID      int
  Address Address `gorm:"embedded"`
}

var (
  OrgAddressCountry = gorm.Rel(func(o *Org) *Country { return &o.Address.Country }) // 关联名为 Address.Country
  OrgCountry        = gorm.RelNamed[Org, Country]("Country")                        // 省略 Address，因为没有歧义
)

gorm.G[Org](db).Preload(OrgAddressCountry.Preload())
gorm.G[Org](db).Preload(OrgCountry.Preload())
```

> **注意：** 嵌入预加载只适用于 `belongs to` 关系。其他关系的值在数据库中是相同的，无法区分它们。
