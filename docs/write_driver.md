# 编写驱动

GORM 为热门数据库提供内置支持，例如 `SQLite`、`MySQL`、`Postgres`、`SQLServer`、`ClickHouse`。当您需要将 GORM 集成到不直接支持的数据库或具有独特功能的数据库时，可以创建自定义驱动。这涉及实现 GORM 提供的 `Dialector` 接口。

## 兼容 MySQL 或 Postgres 方言

对于行为与 `MySQL` 或 `Postgres` 非常接近的数据库，通常可以直接使用对应的方言。但如果您的数据库与这些方言差别较大，或提供了额外的功能，建议开发自定义驱动。

## 实现 Dialector 接口

GORM 中的 `Dialector` 接口包含一组方法，数据库驱动必须实现这些方法，以便在数据库与 GORM 之间进行通信。让我们来看看这些关键方法：

```go
type Dialector interface {
  Name() string                      // 返回数据库方言的名称
  Initialize(*DB) error              // 初始化数据库连接
  Migrator(db *DB) Migrator          // 提供数据库迁移工具
  DataTypeOf(*schema.Field) string   // 确定字段的数据类型
  DefaultValueOf(*schema.Field) clause.Expression // 提供字段的默认值
  BindVarTo(writer clause.Writer, stmt *Statement, v any) // 处理 SQL 语句中的变量绑定
  QuoteTo(clause.Writer, string)     // 处理标识符的引号
  Explain(sql string, vars ...any) string // 把变量代入 SQL 语句，生成可读的 SQL
}
```

这个接口中的每个方法在 GORM 与数据库的交互中都起着至关重要的作用，从建立连接到处理查询和迁移。

`Initialize` 拿到的 `*DB` 与[编写插件](write_plugins.md)中回调拿到的是同一个类型：驱动可以使用 `Config`（`ClauseBuilders`、`ConnPool` 等）、`Callback()`、`Statement` 以及 `*DB` 上仍公开的方法（`Raw`、`Exec`、`Row`、`Rows`、`Scan`、`Session`、`Clauses` 等）；`Where`、`Find`、`Create` 等查询方法在本 fork 中已不再公开。GORM 自带回调通过 `gorm.io/gorm/internal/dbapi` 调用这些未导出方法，该包外部驱动无法导入；驱动需要执行查询时（例如在 `Migrator` 里查元数据），请使用 `Raw` / `Exec` 或 `gorm.G[M](db)`。

### 嵌套事务支持

如果您的数据库支持保存点，您可以实现 `SavePointerDialectorInterface` 以获得嵌套事务支持和 `SavePoint` 支持。

```go
type SavePointerDialectorInterface interface {
    SavePoint(tx *DB, name string) error // 在事务中保存一个保存点
    RollbackTo(tx *DB, name string) error // 将事务回滚到指定的保存点
}
```

通过实现这些方法，您可以启用保存点和嵌套事务的支持，从而提供高级的事务管理功能。

### 自定义子句构建器

在 GORM 中定义自定义子句构建器允许您扩展特定数据库操作的查询功能。在这个示例中，我们将通过步骤定义一个自定义子句构建器，用于 "LIMIT" 子句，这个子句可能具有特定数据库的行为。

- **第一步：定义一个自定义子句构建器函数**

要创建一个自定义子句构建器，您需要定义一个符合 `clause.ClauseBuilder` 类型的函数。这个函数将负责构建特定操作的 SQL 子句。在我们的示例中，我们将创建一个自定义的 "LIMIT" 子句构建器。

这是一个自定义 "LIMIT" 子句构建器函数的基本结构：

```go
func MyCustomLimitBuilder(c clause.Clause, builder clause.Builder) {
    if limit, ok := c.Expression.(clause.Limit); ok {
        // 在这里处理 "LIMIT" 子句的逻辑
        // 可以通过 limit.Limit 和 limit.Offset 获取 limit 的值
        builder.WriteString("MYLIMIT")
    }
}
```

- 该函数接收两个参数：`clause.Clause` 类型的 `c` 和 `clause.Builder` 类型的 `builder`。
- 函数内部检查 `c.Expression` 是否为 `clause.Limit`，如果是，就处理 "LIMIT" 子句的逻辑。

把 `MYLIMIT` 替换为您的数据库实际的 SQL 逻辑，在这里实现 "LIMIT" 子句的数据库特定行为。

- **第二步：注册自定义子句构建器**

要让 GORM 使用自定义的 "LIMIT" 子句构建器，需要把它注册到 `db.ClauseBuilders` map 中，通常在驱动初始化时完成：

```go
func (d *MyDialector) Initialize(db *gorm.DB) error {
    // 注册自定义的 "LIMIT" 子句构建器
    db.ClauseBuilders["LIMIT"] = MyCustomLimitBuilder

    //...
}
```

这段代码以 `"LIMIT"` 为键，把自定义子句构建器注册到 `db.ClauseBuilders` map 中，与 "LIMIT" 子句关联起来。

- **第三步：使用自定义子句构建器**

注册之后，GORM 在生成涉及 "LIMIT" 子句的 SQL 时就会调用它，您可以用自定义逻辑生成所需的子句。

下面是在查询中使用自定义 "LIMIT" 子句构建器的示例：

```go
// 用 Limit 方法添加 "LIMIT" 子句
query := gorm.G[User](db).Limit(10) // 也可以加上偏移量，例如 .Limit(10).Offset(5)

// 执行查询
results, err := query.Find(ctx)
// SQL: SELECT * FROM `users` MYLIMIT
```

在这个示例中，我们调用了 Limit 方法，GORM 会在背后调用自定义的 "LIMIT" 子句构建器（MyCustomLimitBuilder）来生成 "LIMIT" 子句。

可以参考 [MySQL 驱动](https://github.com/go-gorm/mysql) 获取灵感和指导，它演示了如何实现 `Dialector` 接口以适配 MySQL 数据库的特定需求。
