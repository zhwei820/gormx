# 编写插件

## Callbacks

GORM 的核心功能由 `Callbacks` 驱动。Callback 为 `Create`、`Query`、`Update`、`Delete`、`Row`、`Raw` 等数据库操作提供了钩子，可以借此深度定制 GORM 的行为。

回调是在全局的 `*gorm.DB` 级别的，不是在 session 级别的。如果需要不同的回调行为，应当初始化一个单独的 `*gorm.DB` 实例。

### 注册 Callback

您可以为特定操作注册回调。例如，要添加自定义图像裁剪功能：

```go
func cropImage(db *gorm.DB) {
  if db.Statement.Schema != nil {
    // 裁剪图片字段并上传到 CDN，示意代码
    for _, field := range db.Statement.Schema.Fields {
      switch db.Statement.ReflectValue.Kind() {
      case reflect.Slice, reflect.Array:
        for i := 0; i < db.Statement.ReflectValue.Len(); i++ {
          // 读取字段值
          if fieldValue, isZero := field.ValueOf(db.Statement.Context, db.Statement.ReflectValue.Index(i)); !isZero {
            if crop, ok := fieldValue.(CropInterface); ok {
              crop.Crop()
            }
          }
        }
      case reflect.Struct:
        // 读取字段值
        if fieldValue, isZero := field.ValueOf(db.Statement.Context, db.Statement.ReflectValue); !isZero {
          if crop, ok := fieldValue.(CropInterface); ok {
            crop.Crop()
          }
        }

        // 给字段赋值
        err := field.Set(db.Statement.Context, db.Statement.ReflectValue, "newValue")
      }
    }

    // 当前模型的所有字段
    db.Statement.Schema.Fields

    // 当前模型的所有主键字段
    db.Statement.Schema.PrimaryFields

    // 优先主键字段：数据库列名为 `id` 的字段，或第一个定义的主键
    db.Statement.Schema.PrioritizedPrimaryField

    // 当前模型的所有关联关系
    db.Statement.Schema.Relationships

    // 按字段名或列名查找字段
    field := db.Statement.Schema.LookUpField("Name")

    // 处理...
  }
}

// 为 Create 操作注册回调
db.Callback().Create().Register("crop_image", cropImage)
```

### 删除 Callback

不再需要的回调可以删除：

```go
// 从 Create 操作中删除 'gorm:create' 回调
db.Callback().Create().Remove("gorm:create")
```

### 替换 Callback

可以用新函数替换同名回调：

```go
// 用新函数替换 'gorm:create' 回调
db.Callback().Create().Replace("gorm:create", newCreateFunction)
```

### 注册带顺序的 Callback

注册回调时可以指定顺序，确保它在操作生命周期中的正确时机执行。

```go
// 在 'gorm:create' 之前执行
db.Callback().Create().Before("gorm:create").Register("update_created_at", updateCreated)

// 在 'gorm:create' 之后执行
db.Callback().Create().After("gorm:create").Register("update_created_at", updateCreated)

// 在 'gorm:query' 之后执行
db.Callback().Query().After("gorm:query").Register("my_plugin:after_query", afterQuery)

// 在 'gorm:delete' 之后执行
db.Callback().Delete().After("gorm:delete").Register("my_plugin:after_delete", afterDelete)

// 在 'gorm:update' 之前执行
db.Callback().Update().Before("gorm:update").Register("my_plugin:before_update", beforeUpdate)

// 在 'gorm:create' 之前、'gorm:before_create' 之后执行
db.Callback().Create().Before("gorm:create").After("gorm:before_create").Register("my_plugin:before_create", beforeCreate)

// 在所有其它回调之前执行
db.Callback().Create().Before("*").Register("update_created_at", updateCreated)

// 在所有其它回调之后执行
db.Callback().Create().After("*").Register("update_created_at", updateCreated)
```

### 预定义的 Callback

GORM 自带一组预定义回调来驱动标准功能。编写自定义插件或回调之前，建议先看一下这些[预定义的回调](https://github.com/go-gorm/gorm/blob/master/callbacks/callbacks.go)。

### 在 Callback 中能用什么

回调函数拿到的是 `*gorm.DB`。本 fork 把查询/写入方法（`Model`、`Where`、`Select`、`Find`、`Create`、`Update`、`Delete` 等）从 `*gorm.DB` 上下线了，回调里可用的是：

- `db.Statement` 及其字段：`Schema`、`Model`、`Dest`、`ReflectValue`、`Table`、`Clauses`、`Selects`、`Omits`、`Settings`、`Context`、`ConnPool`、`SQL`、`Vars`、`SkipHooks` 等；
- `Statement` 的方法：`AddClause`、`AddClauseIfNotExists`、`BuildCondition`、`Build`、`SetColumn`、`Changed`、`SelectAndOmitColumns`、`Quote`、`WriteQuoted`、`AddVar`、`Parse` 等；
- `*gorm.DB` 上仍公开的方法：`Session`、`WithContext`、`Debug`、`Clauses`、`Table`、`Limit`、`Scopes`、`Raw`、`Exec`、`Row`、`Rows`、`Scan`、`ScanRows`、`Set` / `Get`、`InstanceSet` / `InstanceGet`、`AddError`、`Callback`、`Use`、`ToSQL`、`Migrator`、事务相关方法，以及 `Error`、`RowsAffected`、`Config`、`Dialector` 等字段。

GORM 自带的回调（`gorm.io/gorm/callbacks`，如保存关联、预加载、软删除）通过仓库内的 `gorm.io/gorm/internal/dbapi` 包调用未导出的查询方法。`internal` 包受 Go 的可见性规则限制，**外部插件无法导入**，因此外部插件需要在回调里读写数据库时，请使用 `gorm.G[M](db)` 或 `db.Raw` / `db.Exec`。`gorm.G` 会基于当前连接（包括当前事务）开一个新语句，不会带上外层语句的条件：

```go
var (
  AuditLogTable  = gorm.Col(func(a *AuditLog) *string { return &a.Table })
  AuditLogAction = gorm.Col(func(a *AuditLog) *string { return &a.Action })
)

func auditAfterDelete(db *gorm.DB) {
  if db.Error != nil || db.Statement.Schema == nil {
    return
  }
  err := gorm.G[AuditLog](db).
    Set(AuditLogTable.Set(db.Statement.Table), AuditLogAction.Set("delete")).
    Create(db.Statement.Context)
  if err != nil {
    db.AddError(err)
  }
}
```

## 插件

GORM 的插件系统便于扩展和定制核心功能，在保持模块化架构的同时增强应用能力。

### `Plugin` 接口

要为 GORM 编写插件，需要定义一个实现了 `Plugin` 接口的 struct：

```go
type Plugin interface {
  Name() string
  Initialize(*gorm.DB) error
}
```

- **`Name` 方法**：返回插件唯一的字符串标识。
- **`Initialize` 方法**：插件的初始化逻辑，在插件首次注册到 GORM 时调用。

### 注册插件

插件实现 `Plugin` 接口后，即可注册到 GORM 实例上：

```go
// 注册插件示例
db.Use(MyCustomPlugin{})
```

### 访问已注册的插件

插件注册后保存在 GORM 的配置中，可以通过 `Plugins` map 访问：

```go
// 按名称访问已注册的插件
plugin := db.Config.Plugins[pluginName]
```

### 实践示例

Prometheus 插件是一个 GORM 插件的例子，它把 Prometheus 监控集成到 GORM 中：

```go
// 注册 Prometheus 插件
db.Use(prometheus.New(prometheus.Config{
  // 配置项
}))
```

[Prometheus 插件文档](prometheus.md) 详细介绍了它的实现和用法。
