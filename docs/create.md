# 创建

## 创建记录

```go
var (
    UserName      = gorm.Col(func(u *User) *string { return &u.Name })
    UserAge       = gorm.Col(func(u *User) *uint8 { return &u.Age })
    UserCreatedAt = gorm.Col(func(u *User) *time.Time { return &u.CreatedAt })
)

user := User{Name: "Jinzhu", Age: 18, Birthday: time.Now()}

ctx := context.Background()
err := gorm.G[User](db).Create(ctx, &user) // 通过数据的指针来创建

// 需要影响行数时，传入 WithResult
result := gorm.WithResult()
err = gorm.G[User](db, result).Create(ctx, &user)

user.ID             // 返回插入数据的主键
err                 // 返回 error
result.RowsAffected // 返回插入记录的条数
```

使用 `CreateInBatches` 创建多条记录：

```go
users := []User{
    {Name: "Jinzhu", Age: 18, Birthday: time.Now()},
    {Name: "Jackson", Age: 19, Birthday: time.Now()},
}

result := gorm.WithResult()
err := gorm.G[User](db, result).CreateInBatches(ctx, &users, len(users)) // 传入切片的指针来插入多行

err                 // 返回 error
result.RowsAffected // 返回插入记录的条数
```

{% note warn %}
**注意** `CreateInBatches` 只接受 `*[]User`，不接受 `[]*User`；传入空切片会返回 `gorm.ErrEmptySlice`。
{% endnote %}

## 用指定的字段创建记录

创建记录并为指定字段赋值。

```go
gorm.G[User](db).Select(UserName.Column, UserAge.Column, UserCreatedAt.Column).Create(ctx, &user)
// INSERT INTO `users` (`created_at`,`updated_at`,`name`,`age`) VALUES ("2020-07-04 11:05:21.775","2020-07-04 11:05:21.775","jinzhu",18)
```

创建记录并忽略传递给 `Omit` 的字段值

```go
gorm.G[User](db).Omit(UserName.Column, UserAge.Column, UserCreatedAt.Column).Create(ctx, &user)
// INSERT INTO `users` (`birthday`,`updated_at`) VALUES ("2020-01-01 00:00:00.000", "2020-07-04 11:05:21.775")
```

## <span id="batch_insert">批量插入</span>

要高效地插入大量记录，请将切片传递给 `CreateInBatches` 方法。GORM 会为每个批次生成一条 SQL 来插入数据，回填主键值，并触发 `Hook` 方法。当这些记录被分割成多个批次时，GORM 会开启一个**事务**来处理它们。

```go
var users = []User{{Name: "jinzhu1"}, {Name: "jinzhu2"}, {Name: "jinzhu3"}}
gorm.G[User](db).CreateInBatches(ctx, &users, len(users))

for _, user := range users {
  user.ID // 1,2,3
}
```

第三个参数是批次大小：

```go
var users = []User{{Name: "jinzhu_1"}, ...., {Name: "jinzhu_10000"}}

// 批次大小 100
gorm.G[User](db).CreateInBatches(ctx, &users, 100)
```

[Upsert](#upsert) 和 [关联创建](#create_with_associations) 同样支持批量插入

{% note warn %}
**注意** 使用 `CreateBatchSize` 选项初始化 GORM 实例后，`Create` 以及创建关联时的所有 `INSERT` 都会遵循这个批次大小
{% endnote %}

```go
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  CreateBatchSize: 1000,
})

db := db.Session(&gorm.Session{CreateBatchSize: 1000})

users = [5000]User{{Name: "jinzhu", Pets: []Pet{pet1, pet2, pet3}}...}

gorm.G[User](db).CreateInBatches(ctx, &users, 1000)
// INSERT INTO users xxx (5 batches)
// INSERT INTO pets xxx (15 batches)
```

## 创建钩子

GORM 允许用户通过实现 `BeforeSave`、`BeforeCreate`、`AfterSave`、`AfterCreate` 接口来自定义钩子。这些钩子方法会在创建一条记录时被调用，关于钩子的生命周期请参阅 [Hooks](hooks.md)。

```go
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
  u.UUID = uuid.New()

    if u.Role == "admin" {
        return errors.New("invalid role")
    }
    return
}
```

如果你想跳过 `Hooks` 方法，可以使用 `SkipHooks` 会话模式，例子如下

```go
skip := db.Session(&gorm.Session{SkipHooks: true})

gorm.G[User](skip).Create(ctx, &user)

gorm.G[User](skip).CreateInBatches(ctx, &users, 100)
```

## 根据 Map 创建

GORM 支持用一组列赋值来创建记录，相当于原来的 `map[string]interface{}`：

```go
gorm.G[User](db).Set(UserName.Set("jinzhu"), UserAge.Set(18)).Create(ctx)
// INSERT INTO `users` (`age`,`name`) VALUES (18,"jinzhu")
```

`Set(...).Create` 一次只插入一行。要用 `[]map[string]interface{}{}` 批量插入，把模型类型换成 map 并用 `Table` 指定表名：

```go
gorm.G[map[string]interface{}](db).Table("users").CreateInBatches(ctx, &[]map[string]interface{}{
  {"Name": "jinzhu_1", "Age": 18},
  {"Name": "jinzhu_2", "Age": 20},
}, 100)
```

{% note warn %}
**注意** 使用 `Set` 或 map 创建时，钩子方法不会执行，关联不会被保存，且不会回写主键。
{% endnote %}

## <span id="create_from_sql_expr">使用 SQL 表达式、Context Valuer 创建记录</span>

GORM 允许使用 SQL 表达式来插入数据，有两种方法可以达成该目的：用 `SetExpr` 给列赋值，或者使用 [自定义数据类型](data_types.md#gorm_valuer_interface)，示例如下：

```go
// 用 SetExpr 创建
UserLocation := gorm.Col(func(u *User) *Location { return &u.Location })

gorm.G[User](db).Set(
  UserName.Set("jinzhu"),
  UserLocation.SetExpr("ST_PointFromText(?)", "POINT(100 100)"),
).Create(ctx)
// INSERT INTO `users` (`location`,`name`) VALUES (ST_PointFromText("POINT(100 100)"),"jinzhu");

// 用自定义数据类型创建
type Location struct {
    X, Y int
}

// Scan 实现 sql.Scanner 接口
func (loc *Location) Scan(v interface{}) error {
  // Scan a value into struct from database driver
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

type User struct {
  Name     string
  Location Location
}

gorm.G[User](db).Create(ctx, &User{
  Name:     "jinzhu",
  Location: Location{X: 100, Y: 100},
})
// INSERT INTO `users` (`name`,`location`) VALUES ("jinzhu",ST_PointFromText("POINT(100 100)"))
```

## 高级选项

### <span id="create_with_associations">关联创建</span>

创建关联数据时，如果关联值非零，这些关联会被 upsert，并且它们的 `Hooks` 方法也会被调用。

```go
type CreditCard struct {
  gorm.Model
  Number   string
  UserID   uint
}

type User struct {
  gorm.Model
  Name       string
  CreditCard CreditCard
}

gorm.G[User](db).Create(ctx, &User{
  Name: "jinzhu",
  CreditCard: CreditCard{Number: "411111111111"},
})
// INSERT INTO `users` ...
// INSERT INTO `credit_cards` ...
```

你可以通过 `SelectRaw`、`OmitRaw` 按关联名来跳过关联保存，示例如下：

```go
gorm.G[User](db).OmitRaw("CreditCard").Create(ctx, &user)

// 跳过所有关联
gorm.G[User](db).OmitRaw(clause.Associations).Create(ctx, &user)
```

### <span id="default_values">默认值</span>

你可以通过结构体 Tag `default` 来定义字段的默认值，示例如下：

```go
type User struct {
  ID   int64
  Name string `gorm:"default:galeone"`
  Age  int64  `gorm:"default:18"`
}
```

插入记录时，值为[零值](https://tour.golang.org/basics/12)的字段会使用这些默认值

{% note warn %}
**注意**，对于声明了默认值的字段，像 `0`、`''`、`false` 这样的零值不会被保存到数据库中，你可以使用指针类型或者 Scanner/Valuer 来避免这种情况。
{% endnote %}

```go
type User struct {
  gorm.Model
  Name string
  Age  *int           `gorm:"default:18"`
  Active sql.NullBool `gorm:"default:true"`
}
```

{% note warn %}
**注意**，若要让字段在数据库中拥有默认值则必须使用 `default` Tag 来为结构体字段设置默认值。如果想要在数据库迁移的时候跳过默认值，可以使用 `default:(-)`，示例如下：
{% endnote %}

```go
type User struct {
  ID        string `gorm:"default:uuid_generate_v3()"` // db func
  FirstName string
  LastName  string
  Age       uint8
  FullName  string `gorm:"->;type:GENERATED ALWAYS AS (concat(firstname,' ',lastname));default:(-);"`
}
```

{% note warn %}
**注意** **SQLite** 不支持批量插入的时候使用默认值。前往 [SQLite Insert stmt](https://www.sqlite.org/lang_insert.html) 了解。下面是一个使用案例：

```go
type Pet struct {
    Name string `gorm:"default:cat"`
}

// 在 SQLite 中，这是不支持的，所以 GORM 会构建一条错误的 SQL 来返回错误：
// INSERT INTO `pets` (`name`) VALUES ("dog"),(DEFAULT) RETURNING `name`
gorm.G[Pet](db).CreateInBatches(ctx, &[]Pet{{Name: "dog"}, {}}, 2)
```
一个可行的替代方案是通过钩子方法来设置默认字段

```go
func (p *Pet) BeforeCreate(tx *gorm.DB) (err error) {
    if p.Name == "" {
        p.Name = "cat"
    }
}
```

你可以在 [issues#6335](https://github.com/go-gorm/gorm/issues/6335) 了解到更多有关信息。
{% endnote %}

当使用 virtual/generated value 时，你可能需要禁用它的创建/更新权限，前往 [字段级权限](models.md#field_permission) 了解字段权限。

### <span id="upsert">Upsert 及冲突</span>

GORM 为不同数据库提供了对 Upsert 的兼容性支持。冲突处理通过 `gorm.G` 的可选参数（或 `Clauses`）传入 `clause.OnConflict`。

```go
import "gorm.io/gorm/clause"

// 冲突时什么都不做
gorm.G[User](db, clause.OnConflict{DoNothing: true}).Create(ctx, &user)

// 在 `id` 冲突时，将列更新为默认值
gorm.G[User](db, clause.OnConflict{
  Columns:   []clause.Column{{Name: "id"}},
  DoUpdates: clause.Assignments(map[string]interface{}{"role": "user"}),
}).CreateInBatches(ctx, &users, len(users))
// MERGE INTO "users" USING *** WHEN NOT MATCHED THEN INSERT *** WHEN MATCHED THEN UPDATE SET ***; SQL Server
// INSERT INTO `users` *** ON DUPLICATE KEY UPDATE ***; MySQL

// 使用 SQL 表达式
gorm.G[User](db, clause.OnConflict{
  Columns:   []clause.Column{{Name: "id"}},
  DoUpdates: clause.Assignments(map[string]interface{}{"count": gorm.Expr("GREATEST(count, VALUES(count))")}),
}).CreateInBatches(ctx, &users, len(users))
// INSERT INTO `users` *** ON DUPLICATE KEY UPDATE `count`=GREATEST(count, VALUES(count));

// 在 `id` 冲突时，将列更新为新值
gorm.G[User](db, clause.OnConflict{
  Columns:   []clause.Column{{Name: "id"}},
  DoUpdates: clause.AssignmentColumns([]string{"name", "age"}),
}).CreateInBatches(ctx, &users, len(users))
// MERGE INTO "users" USING *** WHEN NOT MATCHED THEN INSERT *** WHEN MATCHED THEN UPDATE SET "name"="excluded"."name"; SQL Server
// INSERT INTO "users" *** ON CONFLICT ("id") DO UPDATE SET "name"="excluded"."name", "age"="excluded"."age"; PostgreSQL
// INSERT INTO `users` *** ON DUPLICATE KEY UPDATE `name`=VALUES(name),`age`=VALUES(age); MySQL

// 冲突时，更新除主键以及有 SQL 函数默认值的列以外的所有列
gorm.G[User](db, clause.OnConflict{
  UpdateAll: true,
}).CreateInBatches(ctx, &users, len(users))
// INSERT INTO "users" *** ON CONFLICT ("id") DO UPDATE SET "name"="excluded"."name", "age"="excluded"."age", ...;
// INSERT INTO `users` *** ON DUPLICATE KEY UPDATE `name`=VALUES(name),`age`=VALUES(age), ...; MySQL
```

前往 [高级查询](advanced_query.md) 了解有关 `FirstOrInit`、`FirstOrCreate` 的信息。

查看 [原生 SQL 和 SQL 生成器](sql_builder.md) 获取详情
