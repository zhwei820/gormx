# 迁移

## AutoMigrate

AutoMigrate 用于自动迁移您的 schema，保持您的 schema 是最新的。

> **注意：** AutoMigrate 会创建表、缺失的外键、约束、列和索引。如果已有列的大小、精度发生变化，或者从非空变为可空，它会修改该列的类型。出于保护您数据的目的，它 **不会** 删除未使用的列

```go
db.AutoMigrate(&User{})

db.AutoMigrate(&User{}, &Product{}, &Order{})

// 创建表时添加后缀
db.Set("gorm:table_options", "ENGINE=InnoDB").AutoMigrate(&User{})
```

> **注意** AutoMigrate 会自动创建数据库外键约束，您可以在初始化时禁用此功能，例如：

```go
db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
  DisableForeignKeyConstraintWhenMigrating: true,
})
```

## Migrator 接口

GORM 提供了 Migrator 接口，该接口为每个数据库提供了统一的 API 接口，可用来为您的数据库构建独立迁移，例如：

SQLite 不支持 `ALTER COLUMN`、`DROP COLUMN`，当你试图修改表结构，GORM 将创建一个新表、复制所有数据、删除旧表、重命名新表。

一些版本的 MySQL 不支持 rename 列，索引。GORM 将基于您使用 MySQL 的版本执行不同 SQL

```go
type Migrator interface {
  // AutoMigrate
  AutoMigrate(dst ...any) error

  // Database
  CurrentDatabase() string
  FullDataTypeOf(*schema.Field) clause.Expr
  GetTypeAliases(databaseTypeName string) []string

  // Tables
  CreateTable(dst ...any) error
  DropTable(dst ...any) error
  HasTable(dst any) bool
  RenameTable(oldName, newName any) error
  GetTables() (tableList []string, err error)
  TableType(dst any) (TableType, error)

  // Columns
  AddColumn(dst any, field string) error
  DropColumn(dst any, field string) error
  AlterColumn(dst any, field string) error
  MigrateColumn(dst any, field *schema.Field, columnType ColumnType) error
  MigrateColumnUnique(dst any, field *schema.Field, columnType ColumnType) error
  HasColumn(dst any, field string) bool
  RenameColumn(dst any, oldName, field string) error
  ColumnTypes(dst any) ([]ColumnType, error)

  // Views
  CreateView(name string, option ViewOption) error
  DropView(name string) error

  // Constraints
  CreateConstraint(dst any, name string) error
  DropConstraint(dst any, name string) error
  HasConstraint(dst any, name string) bool

  // Indexes
  CreateIndex(dst any, name string) error
  DropIndex(dst any, name string) error
  HasIndex(dst any, name string) bool
  RenameIndex(dst any, oldName, newName string) error
  GetIndexes(dst any) ([]Index, error)
}
```

### 当前数据库

返回当前使用的数据库名

```go
db.Migrator().CurrentDatabase()
```

### 表

```go
// 为 `User` 创建表
db.Migrator().CreateTable(&User{})

// 将 "ENGINE=InnoDB" 添加到创建 `User` 的 SQL 里去
db.Set("gorm:table_options", "ENGINE=InnoDB").Migrator().CreateTable(&User{})

// 检查 `User` 对应的表是否存在
db.Migrator().HasTable(&User{})
db.Migrator().HasTable("users")

// 如果存在表则删除（删除时会忽略、删除外键约束)
db.Migrator().DropTable(&User{})
db.Migrator().DropTable("users")

// 重命名表
db.Migrator().RenameTable(&User{}, &UserInfo{})
db.Migrator().RenameTable("users", "user_infos")
```

### 列

```go
type User struct {
  Name string
}

// 添加 name 字段
db.Migrator().AddColumn(&User{}, "Name")
// 删除 name 字段
db.Migrator().DropColumn(&User{}, "Name")
// 修改 name 字段
db.Migrator().AlterColumn(&User{}, "Name")
// 检查 name 字段是否存在
db.Migrator().HasColumn(&User{}, "Name")

type User struct {
  Name    string
  NewName string
}

// 字段重命名
db.Migrator().RenameColumn(&User{}, "Name", "NewName")
db.Migrator().RenameColumn(&User{}, "name", "new_name")

// 字段类型
db.Migrator().ColumnTypes(&User{}) ([]gorm.ColumnType, error)

type ColumnType interface {
    Name() string
    DatabaseTypeName() string                 // varchar
    ColumnType() (columnType string, ok bool) // varchar(64)
    PrimaryKey() (isPrimaryKey bool, ok bool)
    AutoIncrement() (isAutoIncrement bool, ok bool)
    Length() (length int64, ok bool)
    DecimalSize() (precision int64, scale int64, ok bool)
    Nullable() (nullable bool, ok bool)
    Unique() (unique bool, ok bool)
    ScanType() reflect.Type
    Comment() (value string, ok bool)
    DefaultValue() (value string, ok bool)
}
```

### 视图

通过 `ViewOption` 创建视图。关于 `ViewOption`：

- `Query` 是一个 [子查询](advanced_query.md)，必填。
- 如果 `Replace` 为 true，执行 `CREATE OR REPLACE`，否则执行 `CREATE`。
- 如果 `CheckOption` 不为空，将其追加到 SQL 末尾，例如 `WITH LOCAL CHECK OPTION`。

> **注意** SQLite 目前不支持 `ViewOption` 中的 `Replace`

`ViewOption.Query` 的类型是 `*gorm.DB`，类型化查询需要用 `db.Raw("?", ...)` 包一层：

```go
var UserAge = gorm.Col(func(u *User) *int { return &u.Age })

query := db.Raw("?", gorm.G[User](db).Where(UserAge.Gt(20)))

// 创建视图
db.Migrator().CreateView("users_view", gorm.ViewOption{Query: query})
// CREATE VIEW `users_view` AS SELECT * FROM `users` WHERE `users`.`age` > 20

// 创建或替换视图
db.Migrator().CreateView("users_view", gorm.ViewOption{Query: query, Replace: true})
// CREATE OR REPLACE VIEW `users_view` AS SELECT * FROM `users` WHERE `users`.`age` > 20

// 创建带检查选项的视图
db.Migrator().CreateView("users_view", gorm.ViewOption{Query: query, CheckOption: "WITH CHECK OPTION"})
// CREATE VIEW `users_view` AS SELECT * FROM `users` WHERE `users`.`age` > 20 WITH CHECK OPTION

// 删除视图
db.Migrator().DropView("users_view")
// DROP VIEW IF EXISTS "users_view"
```

### 约束

```go
type UserIndex struct {
  Name  string `gorm:"check:name_checker,name <> 'jinzhu'"`
}

// 创建约束
db.Migrator().CreateConstraint(&User{}, "name_checker")

// 删除约束
db.Migrator().DropConstraint(&User{}, "name_checker")

// 检查约束是否存在
db.Migrator().HasConstraint(&User{}, "name_checker")
```

为关联创建外键

```go
type User struct {
  gorm.Model
  CreditCards []CreditCard
}

type CreditCard struct {
  gorm.Model
  Number string
  UserID uint
}

// 为 user 和 credit_cards 创建数据库外键
db.Migrator().CreateConstraint(&User{}, "CreditCards")
db.Migrator().CreateConstraint(&User{}, "fk_users_credit_cards")
// ALTER TABLE `credit_cards` ADD CONSTRAINT `fk_users_credit_cards` FOREIGN KEY (`user_id`) REFERENCES `users`(`id`)

// 检查 user 和 credit_cards 的数据库外键是否存在
db.Migrator().HasConstraint(&User{}, "CreditCards")
db.Migrator().HasConstraint(&User{}, "fk_users_credit_cards")

// 删除 user 和 credit_cards 的数据库外键
db.Migrator().DropConstraint(&User{}, "CreditCards")
db.Migrator().DropConstraint(&User{}, "fk_users_credit_cards")
```

### 索引

```go
type User struct {
  gorm.Model
  Name string `gorm:"size:255;index:idx_name,unique"`
}

// 为 Name 字段创建索引
db.Migrator().CreateIndex(&User{}, "Name")
db.Migrator().CreateIndex(&User{}, "idx_name")

// 删除 Name 字段的索引
db.Migrator().DropIndex(&User{}, "Name")
db.Migrator().DropIndex(&User{}, "idx_name")

// 检查索引是否存在
db.Migrator().HasIndex(&User{}, "Name")
db.Migrator().HasIndex(&User{}, "idx_name")

type User struct {
  gorm.Model
  Name  string `gorm:"size:255;index:idx_name,unique"`
  Name2 string `gorm:"size:255;index:idx_name_2,unique"`
}
// 重命名索引
db.Migrator().RenameIndex(&User{}, "Name", "Name2")
db.Migrator().RenameIndex(&User{}, "idx_name", "idx_name_2")
```

## 约束

GORM 会在自动迁移或建表时创建约束，详情请参阅 [约束](constraints.md) 或 [数据库索引](indexes.md)

## Atlas 集成

[Atlas](https://atlasgo.io) 是一个开源的数据库迁移工具，它与 GORM 有官方集成。

GORM 的 `AutoMigrate` 在大多数情况下都能胜任，但到了某个阶段，您可能需要切换到 [版本化迁移](https://atlasgo.io/concepts/declarative-vs-versioned#versioned-migrations) 策略。

这时，规划迁移脚本、确保其与 GORM 运行时的预期一致，就成了开发者自己的责任。

Atlas 可以借助官方的 [GORM Provider](https://github.com/ariga/atlas-provider-gorm) 为开发者自动规划数据库 schema 迁移。配置好 provider 后，运行以下命令即可自动规划迁移：

```bash
atlas migrate diff --env gorm
```

要了解如何将 Atlas 与 GORM 一起使用，请查看 [官方文档](https://atlasgo.io/guides/orms/gorm)。

## 其他迁移工具

要将 GORM 与其他基于 Go 的迁移工具一起使用，GORM 提供了一个通用的数据库接口，可能会对您有帮助。

```go
// 返回 `*sql.DB`
db.DB()
```

更多细节请参阅 [通用数据库接口](generic_interface.md)。
