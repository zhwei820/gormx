# 实体关联

本页示例使用下面的模型，以及在它们上面声明的列和关联：

```go
type User struct {
  gorm.Model
  Name              string
  BillingAddressID  uint
  BillingAddress    Address
  ShippingAddressID uint
  ShippingAddress   Address
  Emails            []Email
  Languages         []Language `gorm:"many2many:user_languages;"`
  Account           Account
  Orders            []Order
  CreditCard        CreditCard
  RoleID            uint
  Role              Role
  ManagerID         *uint
  Team              []User `gorm:"foreignKey:ManagerID"`
}

type Address struct {
  ID        uint
  Address1  string
  Address2  string
  CreatedAt time.Time
}

type Language struct {
  ID   uint
  Code string
  Name string
}

// Email、Account、Order、CreditCard 都带有 UserID 外键，Role 只有 ID 和 Name

var (
  UserName       = gorm.Col(func(u *User) *string { return &u.Name })
  UserLanguages  = gorm.RelMany(func(u *User) *[]Language { return &u.Languages })
  UserEmails     = gorm.RelMany(func(u *User) *[]Email { return &u.Emails })
  UserCreditCard = gorm.Rel(func(u *User) *CreditCard { return &u.CreditCard })
  UserRole       = gorm.Rel(func(u *User) *Role { return &u.Role })
  UserTeam       = gorm.RelMany(func(u *User) *[]User { return &u.Team })
  LanguageCode   = gorm.Col(func(l *Language) *string { return &l.Code })
  EmailUserID    = gorm.Col(func(e *Email) *uint { return &e.UserID })
)
```

## 自动创建、更新

GORM 在创建或更新记录时会自动保存其关联和引用，主要使用 upsert 技术来更新现有关联的外键引用。

### 在创建时自动保存关联

当你创建一条新的记录时，GORM 会自动保存它的关联数据。这个过程包括向关联表插入数据以及维护外键引用。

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

// 创建用户及其关联的地址、电子邮件和语言
err := gorm.G[User](db).Create(ctx, &user)
// BEGIN TRANSACTION;
// INSERT INTO `addresses` (`address1`,`address2`,`created_at`) VALUES ("Billing Address - Address 1","","2026-12-23 17:02:12.038") ON CONFLICT DO NOTHING RETURNING `id`;
// INSERT INTO `addresses` (`address1`,`address2`,`created_at`) VALUES ("Shipping Address - Address 1","","2026-12-23 17:02:12.038") ON CONFLICT DO NOTHING RETURNING `id`;
// INSERT INTO `users` (`created_at`,`updated_at`,`deleted_at`,`name`,`billing_address_id`,`shipping_address_id`,`role_id`,`manager_id`) VALUES ("2026-12-23 17:02:12.039","2026-12-23 17:02:12.039",NULL,"jinzhu",1,2,0,NULL) RETURNING `id`;
// INSERT INTO `emails` (`user_id`,`email`) VALUES (1,"jinzhu@example.com"),(1,"jinzhu-2@example.com") ON CONFLICT (`id`) DO UPDATE SET `user_id`=`excluded`.`user_id` RETURNING `id`;
// INSERT INTO `languages` (`code`,`name`) VALUES ("","ZH"),("","EN") ON CONFLICT DO NOTHING RETURNING `id`;
// INSERT INTO `user_languages` (`user_id`,`language_id`) VALUES (1,1),(1,2) ON CONFLICT DO NOTHING;
// COMMIT;

err = gorm.G[User](db).Save(ctx, &user)
```

### 通过 `FullSaveAssociations` 来更新关联

对于需要全面更新关联数据（不止外键）的情况，就应该使用 `FullSaveAssociations` 模式。

```go
// 更新用户并完全更新其所有关联
_, err := gorm.G[User](db.Session(&gorm.Session{FullSaveAssociations: true})).UpdateObj(ctx, &user)
// SQL：完全更新地址、用户、电子邮件表，包括现有的关联记录
```

使用 `FullSaveAssociations` 可以确保模型的整体状态（包括其所有关联）都反映到数据库中，从而在应用中保持数据的完整性和一致性。

## 跳过自动创建、更新

GORM 提供了在创建或更新操作过程中跳过自动保存关联的灵活性。通过 `Select` 或 `Omit` 方法，你可以指定具体哪些字段或关联在操作中被包含或排除。

### 使用 `Select` 来指定字段范围

`Select` 方法可以指定模型中的哪些字段应该被保存，也就是说只有被选中的字段会被包含在 SQL 中。

```go
user := User{
  // 用户及关联的数据
}

// 插入用户时仅包含 Name 字段
err := gorm.G[User](db).Select(UserName.Column).Create(ctx, &user)
// INSERT INTO `users` (`created_at`,`updated_at`,`name`) VALUES ("2026-12-23 17:02:12.039","2026-12-23 17:02:12.039","jinzhu") RETURNING `id`
```

### 使用 `Omit` 来排除字段或关联

关联不是列，不能传给类型化的 `Omit`，要用 `OmitRaw` 按名字排除（名字也可以用 `UserEmails.Name()` 这类关联的 `Name()` 取得）：

```go
// 创建用户时跳过字段 BillingAddress
err := gorm.G[User](db).OmitRaw("BillingAddress").Create(ctx, &user)

// 创建用户时跳过全部关联关系
err = gorm.G[User](db).OmitRaw(clause.Associations).Create(ctx, &user)
```

> **注意：** 对于多对多关联，GORM 会在创建连接表引用之前 upsert 关联记录。要跳过这一步，可以使用 `OmitRaw`，参数为关联名后面跟着 `.*`：
>
> ```go
> // 跳过 upsert Languages 关联记录，只创建连接表引用
> err := gorm.G[User](db).OmitRaw("Languages.*").Create(ctx, &user)
> ```
>
> 跳过创建关联及其引用：
>
> ```go
> // 跳过创建 Languages 关联及其引用
> err := gorm.G[User](db).OmitRaw("Languages").Create(ctx, &user)
> ```

通过使用 `Select` 和 `Omit`，你能够精细地调整 GORM 创建或更新模型的行为，也能控制关联的自动保存行为。

## Select/Omit 关联字段

在 GORM 中创建或者更新记录时，可以用 `SelectRaw` 和 `OmitRaw` 按 `关联名.字段名` 指定是否包含关联模型的某个字段。

使用 `SelectRaw`，你能够指定保存主模型时包含关联模型的哪些字段。在只保存部分关联时这非常有用。

而 `OmitRaw` 则能够排除关联模型的特定字段。在你想阻止关联模型的特定部分被保存时这会有用。

```go
user := User{
  Name:            "jinzhu",
  BillingAddress:  Address{Address1: "Billing Address - Address 1", Address2: "addr2"},
  ShippingAddress: Address{Address1: "Shipping Address - Address 1", Address2: "addr2"},
}

// 只选中 BillingAddress 的字段
err := gorm.G[User](db).SelectRaw("BillingAddress.Address1", "BillingAddress.Address2").Create(ctx, &user)
// INSERT INTO `users` (`created_at`,`updated_at`) VALUES ("2026-12-23 17:02:12.039","2026-12-23 17:02:12.039") RETURNING `id`
// 只写入了 users 的时间戳，Name 和两个地址都没有被选中，因而没有保存

// 创建用户和账单地址、邮寄地址，但不包括账单地址的指定字段
err = gorm.G[User](db).OmitRaw("BillingAddress.Address2", "BillingAddress.CreatedAt").Create(ctx, &user)
// INSERT INTO `addresses` (`address1`) VALUES ("Billing Address - Address 1") ON CONFLICT DO NOTHING RETURNING `id`;
// INSERT INTO `addresses` (`address1`,`address2`,`created_at`) VALUES ("Shipping Address - Address 1","addr2","2026-12-23 17:02:12.04") ON CONFLICT DO NOTHING RETURNING `id`;
// INSERT INTO `users` (`created_at`,`updated_at`,`deleted_at`,`name`,`billing_address_id`,`shipping_address_id`,`role_id`,`manager_id`) VALUES ("2026-12-23 17:02:12.04","2026-12-23 17:02:12.04",NULL,"jinzhu",4,5,0,NULL) RETURNING `id`;
```

## <span id="delete_with_select">删除关联</span>

GORM 能在删除主记录时用 `SelectRaw` 指定一并删除哪些关联（一对一、一对多、多对多）。在删除时维护好数据完整性、确保关联数据被妥当处理，这项特性非常有用。

你可以用 `SelectRaw` 来指定哪些关联应该随着主记录一起被删除：

```go
// 删除用户时，也删除用户的 Account
_, err := gorm.G[User](db).SelectRaw("Account").DeleteObj(ctx, &user)

// 删除用户时，也删除用户的 Orders、CreditCard 关联记录
_, err = gorm.G[User](db).SelectRaw("Orders", "CreditCard").DeleteObj(ctx, &user)

// 删除用户时，也删除用户的所有一对一、一对多和多对多关联
_, err = gorm.G[User](db).SelectRaw(clause.Associations).DeleteObj(ctx, &user)

// DeleteObj 一次只删除一条记录；删除多个用户时逐个调用
for i := range users {
  _, err = gorm.G[User](db).SelectRaw("Account").DeleteObj(ctx, &users[i])
}
```

> **注意：** 只有被删除记录的主键不为零时才会删除关联，GORM 用这些主键作为删除所选关联的条件。
>
> ```go
> // 这样无法实现预期效果
> _, err := gorm.G[User](db).SelectRaw("Account").Where(UserName.Eq("jinzhu")).Delete(ctx)
> // SQL：删除所有名为 jinzhu 的用户，但这些用户的账户不会被删除
>
> // 正确删除用户及其账户的方式
> _, err = gorm.G[User](db).SelectRaw("Account").Where(UserName.Eq("jinzhu")).DeleteObj(ctx, &User{Model: gorm.Model{ID: 1}})
> // SQL：删除名为 jinzhu 且 ID 为 1 的用户及其账户
>
> // 删除指定 ID 的用户及其账户
> _, err = gorm.G[User](db).SelectRaw("Account").DeleteObj(ctx, &User{Model: gorm.Model{ID: 1}})
> // SQL：删除 ID 为 1 的用户及其账户
> ```

## 关联模式

GORM 的关联模式提供了多种辅助方法来处理模型之间的关系，是管理关联数据的高效方式。

要启动关联模式，在 `gorm.Rel` / `RelPtr` / `RelMany` / `RelManyPtr` 声明的关联上调用 `Of`，传入数据库连接和源模型。源模型必须包含主键。

```go
var user User
assoc := UserLanguages.Of(db, &user)
```

关联模式没有单独的 `Error` 字段，错误由每个方法直接返回。`gorm.Rel` 等在声明时就会检查选择器指向的是不是模型的字段（不是则 panic）；字段是否构成合法关联则在调用时检查，不合法时返回 `gorm.ErrUnsupportedRelation`。

### 查询关联

检索关联记录，可以带有或不带有额外的条件。

```go
// 简单查询
languages, err := UserLanguages.Of(db, &user).Find(ctx)

// 带条件查询
codes := []string{"zh-CN", "en-US", "ja-JP"}
languages, err = UserLanguages.Of(db, &user).Find(ctx, LanguageCode.In(codes...))
```

### 追加关联

为 `多对多`、`一对多` 添加新的关联，或者替换 `一对一`、`属于` 关系中的当前关联。

```go
// 追加新的语言
err := UserLanguages.Of(db, &user).Append(ctx, &languageZH, &languageEN)

err = UserLanguages.Of(db, &user).Append(ctx, &Language{Name: "DE"})

err = UserCreditCard.Of(db, &user).Append(ctx, &CreditCard{Number: "411111111111"})
```

### 替换关联

用新的关联替换当前的关联。

```go
// 替换现有的语言
err := UserLanguages.Of(db, &user).Replace(ctx, &languageZH, &languageEN)

err = UserLanguages.Of(db, &user).Replace(ctx, &Language{Name: "DE"}, &languageEN)
```

### 删除关联

删除源模型与参数之间的关系，只删除引用。

```go
// 删除指定的语言
err := UserLanguages.Of(db, &user).Delete(ctx, &languageZH, &languageEN)
```

### 清空关联

删除源模型和关联之间的所有引用。

```go
// 清空所有语言
err := UserLanguages.Of(db, &user).Clear(ctx)
```

### 关联计数

获取当前关联的数量，可以带有或不带有条件。

```go
// 统计所有语言
count, err := UserLanguages.Of(db, &user).Count(ctx)

// 带条件统计
codes := []string{"zh-CN", "en-US", "ja-JP"}
count, err = UserLanguages.Of(db, &user).Count(ctx, LanguageCode.In(codes...))
```

### 批量数据处理

关联模式允许你批量处理多条记录的关系，包括查询、追加、替换、删除和计数。源模型是切片时用 `OfAll`（`[]M`）或 `OfAllPtr`（`[]*M`）。

- **查询关联**：检索一组记录的关联数据。

```go
roles, err := UserRole.OfAll(db, &users).Find(ctx)
```

- **删除关联**：在多条记录上删除特定的关联。

```go
err := UserTeam.OfAll(db, &users).Delete(ctx, &userA)
```

- **计数关联**：获取一批记录的关联数量。

```go
count, err := UserTeam.OfAll(db, &users).Count(ctx)
```

- **追加/替换关联**：管理多条记录的关联。用 `AppendEach` / `ReplaceEach`，每个源记录对应一个切片参数，参数个数要与源记录数一致。

```go
var users = []User{user1, user2, user3}

// 批量为不同用户追加不同的 team
// 把 userA 加入 user1 的 team，userB 加入 user2 的 team，userA、userB、userC 加入 user3 的 team
err := UserTeam.OfAll(db, &users).AppendEach(ctx, []*User{&userA}, []*User{&userB}, []*User{&userA, &userB, &userC})

// 批量替换多个用户的 team
// 把 user1 的 team 重置为 userA，user2 的重置为 userB，user3 的重置为 userA、userB、userC
err = UserTeam.OfAll(db, &users).ReplaceEach(ctx, []*User{&userA}, []*User{&userB}, []*User{&userA, &userB, &userC})
```

## <span id="delete_association_record">删除关联记录</span>

在 GORM 中，关联模式的 `Replace`、`Delete` 和 `Clear` 方法主要影响外键引用，而不是关联记录本身。理解并管理好这一行为对数据完整性至关重要。

- **更新引用**：这些方法把关联的外键更新为 null（多对多则删除连接表记录），从而解除源模型与关联模型之间的联系。
- **不删除记录**：实际的关联记录在数据库中保持不变。

### 通过 `Unscoped` 来变更默认的删除行为

需要真正删除关联记录时，可以在关联模式上调用 `Unscoped`，它会从数据库中**物理删除**关联记录：

```go
err := UserEmails.Of(db, &user).Unscoped().Clear(ctx)
// DELETE FROM `emails` WHERE `emails`.`user_id` = 1
```

本 fork 的 `Unscoped` 总是物理删除，相当于原来的 `db.Unscoped().Model(&user).Association("Emails").Unscoped().Clear()`。原来不带 `db.Unscoped()`、只软删除关联记录（设置 `deleted_at`）的写法没有对应；需要软删除时，直接对关联模型执行 `Delete`（模型需带 `gorm.DeletedAt`），例如 `gorm.G[Email](db).Where(EmailUserID.Eq(user.ID)).Delete(ctx)`。

## <span id="tags">关联标签（Association Tags）</span>

GORM 中的关联标签用于指定如何处理模型之间的关联。这些标签定义了外键、引用、约束等关系细节。理解这些标签对于有效地建立和管理模型之间的关系至关重要。

| 标签                 | 描述                                           |
| ------------------ | -------------------------------------------- |
| `foreignKey`       | 指定当前模型中用作连接表外键的列名。                           |
| `references`       | 指定连接表外键所映射到的引用表中的列名。                         |
| `polymorphic`      | 定义多态类型，通常是模型名。                               |
| `polymorphicValue` | 设置多态值，未另行指定时通常是表名。                           |
| `many2many`        | 指定多对多关系使用的连接表名。                              |
| `joinForeignKey`   | 指定连接表中映射回当前模型表的外键列。                          |
| `joinReferences`   | 指定连接表中指向引用模型表的外键列。                           |
| `constraint`       | 为关联指定 `OnUpdate`、`OnDelete` 等关系约束。            |
