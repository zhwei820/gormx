# 设置

GORM 提供了 `Set`, `Get`, `InstanceSet`, `InstanceGet` 方法来允许用户传值给 [钩子](hooks.md) 或其他方法

Gorm 中有一些特性用到了这种机制，如迁移表格时传递表格选项。

```go
// 创建表时添加表后缀
db.Set("gorm:table_options", "ENGINE=InnoDB").AutoMigrate(&User{})
```

注意：`gorm.G[M](db)` 执行时总会新建 `*Statement`，`db.Set` / `db.InstanceSet` 写入的值不会带进类型化操作及其钩子。这些方法仍对留在 `*gorm.DB` 上的方法（如上面的 `AutoMigrate`）和自定义 Callback 有效；要从调用方把值传给钩子，请用 `context.WithValue`。

## Set / Get

把值放进传给执行方法的 `ctx`，钩子通过 `tx.Statement.Context` 读取，关联记录的钩子也能读到，例如：

```go
type myValueKey struct{}

type User struct {
  gorm.Model
  CreditCard CreditCard
  // ...
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
  myValue := tx.Statement.Context.Value(myValueKey{})
  // myValue => 123
  return nil
}

type CreditCard struct {
  gorm.Model
  Number string
  UserID uint
}

func (card *CreditCard) BeforeCreate(tx *gorm.DB) error {
  myValue := tx.Statement.Context.Value(myValueKey{})
  // myValue => 123
  return nil
}

myValue := 123
ctx := context.WithValue(context.Background(), myValueKey{}, myValue)
gorm.G[User](db).Create(ctx, &User{CreditCard: CreditCard{Number: "411111111111"}})
```

`Get` 读取的是 `Set` 写入当前 `*gorm.DB` 的值，例如在自定义 Callback 或 Migrator 中读取 `gorm:table_options`；`gorm.GetAs[T](db, key)` 会同时检查值的类型。

## InstanceSet / InstanceGet

`InstanceSet` / `InstanceGet` 把值绑定在当前 `*Statement` 上。类型化操作每次执行都会新建 `*Statement`，钩子收到的 `tx` 也是新会话，所以它们只适合在同一个操作的自定义 Callback 之间传值，例如：

```go
db.Callback().Create().Before("gorm:create").Register("my_plugin:before_create", func(db *gorm.DB) {
  db.InstanceSet("my_value", 123)
})

db.Callback().Create().After("gorm:create").Register("my_plugin:after_create", func(db *gorm.DB) {
  myValue, ok := db.InstanceGet("my_value")
  // ok => true
  // myValue => 123
})

gorm.G[User](db).Create(ctx, &User{})
```

在创建关联时，GORM 创建了一个新 `*Statement`，所以关联记录的 Callback 不能读取到其它实例的设置。
