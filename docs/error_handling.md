# 错误处理

在 Go 语言的应用开发中，特别是在使用 GORM 与数据库交互时，有效的错误处理是构建稳健应用的基石。

## 基本错误处理

错误由操作方法直接返回，遵循 Go 标准的错误处理方式：

```go
ctx := context.Background()

var UserName = gorm.Col(func(u *User) *string { return &u.Name })

// 通过返回值处理错误
user, err := gorm.G[User](db).Where(UserName.Eq("jinzhu")).First(ctx)
if err != nil {
  // 处理错误...
}

// 不返回记录的操作，返回受影响行数和错误
rowsAffected, err := gorm.G[User](db).Where(gorm.PK[User](1)).Delete(ctx)
if err != nil {
  // 处理错误...
}
```

仍留在 `*gorm.DB` 上的方法（`Raw`、`Exec`、`AutoMigrate` 等）会在 `*gorm.DB` 的 `Error` 字段中记录错误，执行后要检查这个字段：

```go
if err := db.Exec("UPDATE users SET name = ? WHERE id = ?", "jinzhu", 1).Error; err != nil {
  // 处理错误...
}
```

## `ErrRecordNotFound`

当使用 `First`、`Last`、`Take` 等方法未找到记录时，GORM 会返回 `ErrRecordNotFound`。

```go
ctx := context.Background()

user, err := gorm.G[User](db).Where(gorm.PK[User](100)).First(ctx)
if errors.Is(err, gorm.ErrRecordNotFound) {
  // 处理未找到记录的错误...
}
```

## 处理错误代码

许多数据库返回带有特定代码的错误，这些代码可能表明各种问题，如约束违规、连接问题或语法错误。 在 GORM 中处理这些错误代码，需要解析数据库返回的错误并取出相应的代码。

```go
import (
    "github.com/go-sql-driver/mysql"
    "gorm.io/gorm"
)

// ...

err := gorm.G[Record](db).Create(ctx, &newRecord)
if err != nil {
    if mysqlErr, ok := err.(*mysql.MySQLError); ok {
        switch mysqlErr.Number {
        case 1062: // MySQL 中表示重复条目的代码
            // 处理重复条目
        // 为其他特定错误代码添加 case
        default:
            // 处理其他错误
        }
    } else {
        // 处理非 MySQL 错误或未知错误
    }
}
```

## 方言转换错误

当启用 `TranslateError` 时，GORM 可以返回与所使用的数据库方言相关的特定错误，GORM 将数据库特有的错误转换为其自己的通用错误。

```go
db, err := gorm.Open(postgres.Open(postgresDSN), &gorm.Config{TranslateError: true})
```

- **ErrDuplicatedKey**

当插入操作违反唯一约束时，会发生此错误：

```go
err := gorm.G[Record](db).Create(ctx, &newRecord)
if errors.Is(err, gorm.ErrDuplicatedKey) {
    // 处理重复键错误...
}
```

- **ErrForeignKeyViolated**

当违反外键约束时，会遇到此错误：

```go
err := gorm.G[Record](db).Create(ctx, &newRecord)
if errors.Is(err, gorm.ErrForeignKeyViolated) {
    // 处理外键违规错误...
}
```

通过启用 `TranslateError`，GORM 提供了一种更统一的错误处理方式，将不同数据库的特定错误转换为常见的 GORM 错误类型。

## 错误列表

要获取 GORM 可能返回的完整错误列表，请参考本仓库的 [errors.go](../errors.go)。
