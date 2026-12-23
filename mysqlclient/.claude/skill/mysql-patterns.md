---
name: mysql-patterns
description: mysqlclient 库开发规范指南。当需要使用或扩展 mysqlclient 库时使用，涉及以下任何关键词时应触发：NewMysqlDB、DatabaseConf、Tx 事务、NewTxImp、Conditioner 条件构造、AutoMigrateWithPanic、IndexDef、Read Replicas 读写分离、RangeWithPage 全表遍历、Pagination 分页、ICustomGormField 自定义字段类型、BatchTrunkDecimalPrecision、Preload 关联加载、CreateInBatches 批量操作、OnConflict Upsert、Joins 联表、Raw SQL。
allowed-tools: Read, Grep, Glob
---

# mysqlclient 库 MySQL / GORM 开发规范

## 核心文件速览

```
client.go          → NewMysqlDB、DatabaseConf、RangeWithPage、Replicas 配置
common.go          → Conditioner、Locker、Pager、PagerImp 接口与实现
transaction.go     → Tx 接口定义
transaction_imp.go → TxImp 实现（NewTxImp）
util.go            → AutoMigrateWithPanic、IndexDef、Pagination、BatchTrunkDecimalPrecision、ICustomGormField
logger.go          → 自定义 GORM logger（集成 zap）
```

---

## 1. 数据库连接初始化

```go
db := mysqlclient.NewMysqlDB(&mysqlclient.DatabaseConf{
    Host:                 "127.0.0.1:3306",
    User:                 "root",
    Password:             "secret",
    Database:             "mydb",
    MaxIdleConns:         5,
    MaxOpenConns:         50,
    ConnMaxLifetime:      3600,           // 秒
    LogLevel:             logger.Error,   // Silent=1, Error=2, Warn=3, Info=4
    SqlSlowThresholdMill: 200,            // 慢查询阈值（毫秒）
    DisableNestedTransaction: false,

    // 可选：读副本
    Replicas: []*mysqlclient.DatabaseUriItems{
        {Host: "replica:3306", User: "root", Password: "secret", Database: "mydb"},
    },

    // 可选：TLS
    UseTLS:          true,
    CertificatePath: "/path/to/cert.pem", // 空则 skip-verify
})
```

**必须遵守的规则：**
- `LogLevel` 禁止设置为 `logger.Silent`（会触发 warn 日志）；生产环境推荐 `logger.Error`
- URI charset 固定为 `utf8mb4`，`NewMysqlDB` 内部强制写入，调用方无需设置
- `DatabaseConf.uri()` 会在生成 URI 后立即 `maskSensitiveInfo()`，调用后原结构体中的敏感字段会被脱敏

---

## 2. 事务（Tx 接口）

```go
// 推荐方式：Transaction 自动 Begin / Rollback / Commit
tx := mysqlclient.NewTxImp(db)
err := tx.Transaction(func(txDB mysqlclient.Tx) error {
    if err := txDB.CreateOne(ctx, &entity); err != nil {
        return err // 自动回滚
    }
    _, err := txDB.Update(ctx, &Model{}, cond, map[string]interface{}{"status": 1})
    return err // 返回 nil 自动提交
})

// 手动控制（少用）
txDB := tx.Begin()
defer txDB.Rollback()
if err := txDB.CreateOne(ctx, &entity); err != nil {
    return err
}
return txDB.Commit().Error()

// 需要访问原始 *gorm.DB 时
txDB.Gorm().WithContext(ctx).Raw("...").Scan(&result)
```

**Tx 接口全部方法：**

| 方法 | 说明 |
|------|------|
| `CreateOne(ctx, record)` | 创建记录（含关联） |
| `CreateOneOmitAssociations(ctx, record)` | 创建记录，跳过关联表 |
| `Count(ctx, model, cond)` | 按条件计数 |
| `Take(ctx, model, cond)` | 查单条（not found → error） |
| `Find(ctx, slice, cond)` | 查列表 |
| `Update(ctx, model, cond, map)` | 按条件更新，返回 rowsAffected |
| `Lock(ctx, locker)` | FOR UPDATE 加锁（必须在事务内） |
| `IsInTransaction()` | 判断当前是否在事务中 |
| `WithContext(ctx)` | 传递 context |
| `Transaction(fn)` | 函数式事务包装器 |
| `Gorm()` | 获取底层 `*gorm.DB` |

**规则：**
- `Update` 内部已加 `Omit(clause.Associations)`，防止更新关联表
- 事务内**禁止**发 HTTP/gRPC 请求或 Kafka 消息（应在事务提交后执行）
- 加锁前必须调用 `IsInTransaction()` 断言或直接用 `Lock()`（内部会检查，否则返回 `ErrLockNotInTransaction`）

---

## 3. 条件构造（Conditioner）

```go
// 链式构造
cond := mysqlclient.NewConditioner().
    EqUserID("u123").
    EqStatus(1).
    Gt("created_at", startTime).
    In("type", "A", "B", "C").
    OrderByColumn("id", true). // true = DESC
    Pager(mysqlclient.PagerImp{Limit: 20, Offset: 0})

// 在 Tx 方法中使用
_ = tx.Find(ctx, &list, cond)

// 在原始 gorm.DB 中使用
db.Clauses(cond.GormConditions()...).Find(&list)

// 复合 OR 条件
cond := mysqlclient.NewConditioner().Or(
    mysqlclient.GormEq("order_id", id1),
    mysqlclient.GormEq("serial_no", sn),
)

// 独立 Expr 函数（用于 Or/And 组合）
mysqlclient.ExprOr(
    mysqlclient.ExprIsUserID("u1"),
    mysqlclient.ExprIsStatus(2),
)
```

**内置域字段快捷方法：** `EqOrderID`, `EqUserID`, `EqBillID`, `EqAccountID`, `EqAccountType`, `EqStatus`, `EqSerialNo`, `EqOpType`, `EqType`, `EqProcess`, `EqID`, `EqEntity`, `EqExchange`, `EqProductID`, `EqActive`

---

## 4. FOR UPDATE 加锁

加锁对象必须实现 `Locker` 接口，且目标字段必须是唯一索引字段：

```go
type MyLocker struct {
    serialNo string
}

func (l *MyLocker) LockConditioner() *mysqlclient.Conditioner {
    return mysqlclient.NewConditioner().EqSerialNo(l.serialNo)
}

func (l *MyLocker) LockModel() interface{} {
    return &MyModel{}
}

// 使用（必须在事务内）
err := tx.Transaction(func(txDB mysqlclient.Tx) error {
    return txDB.Lock(ctx, &MyLocker{serialNo: "SN001"})
})
```

---

## 5. 分页查询

### 方式一：`PagerImp`（嵌入结构体 + `Tx.Find`）

```go
type XxxPageFilter struct {
    mysqlclient.PagerImp // Limit=0 表示不分页

    UserID string
    Status int
}

// Limit=0 查全量
_, list, err := repo.GetPage(ctx, &XxxPageFilter{})

// 带分页
count, list, err := repo.GetPage(ctx, &XxxPageFilter{
    PagerImp: mysqlclient.PagerImp{Limit: 20, Offset: 0},
    UserID:   "u123",
})
```

在 Repo 实现中：

```go
func (r *Repo) GetPage(ctx context.Context, filter *XxxPageFilter) (int64, []*Xxx, error) {
    db := r.db.WithContext(ctx).Model(&Xxx{})
    if filter.UserID != "" {
        db = db.Where("user_id = ?", filter.UserID)
    }
    var count int64
    if err := db.Count(&count).Error; err != nil {
        return 0, nil, errors.V2MysqlErr(err)
    }
    if filter.Limit != 0 {
        db = db.Scopes(filter.GormPage) // PagerImp.GormPage，默认 Limit=10
    }
    var list []*Xxx
    if err := db.Order("id desc").Find(&list).Error; err != nil {
        return 0, nil, errors.V2MysqlErr(err)
    }
    return count, list, nil
}
```

### 方式二：`Pagination` scope（HTTP 入参场景）

```go
// PageFilter.Limit 超过 100 自动截断为 100，低于 1 默认 10
db.Scopes(mysqlclient.Pagination(mysqlclient.PageFilter{Offset: 0, Limit: 20})).Find(&list)

// 泛型版本
db.Scopes(mysqlclient.PaginationFunc(offset, limit)).Find(&list)
```

### 方式三：`RangeWithPage`（大表全量遍历）

```go
type Info struct { UserID string; Age int }
var results []Info
for val := range mysqlclient.RangeWithPage(ctx, db, 2000, &results, "SELECT user_id, age FROM user_info WHERE status = ?", 1) {
    if v, ok := val.(Info); ok {
        // 处理每条记录
    }
}
// 错误在内部 log，chan 关闭时遍历自动结束
```

---

## 6. Schema 迁移与索引定义

```go
// GORM 模型实现 IndexDef() 和 TableName()
type MyModel struct {
    ID       int64  `gorm:"primaryKey"`
    UserID   string `gorm:"size:64"`
    SerialNo string `gorm:"size:128"`
    Status   int
}

func (m *MyModel) TableName() string { return "my_model" }

func (m *MyModel) IndexDef() []mysqlclient.IndexDef {
    return []mysqlclient.IndexDef{
        {
            IndexType: mysqlclient.IndexUnique,
            Columns:   []string{"serial_no"}, // 生成 uniq_serial_no
        },
        {
            IndexType: mysqlclient.IndexNormal,
            Columns:   []string{"user_id", "status"}, // 生成 idx_user_id_status
        },
        {
            IndexType:  mysqlclient.IndexNormal,
            Columns:    []string{"user_id"},
            IndexName:  "my_custom_idx", // 自定义索引名（超过64字符时必须手动指定）
        },
    }
}

// 在 main.go 中调用（autoMigrate=true 时执行迁移 + 索引创建）
mysqlclient.AutoMigrateWithPanic(db, conf.AutoMigrate, &MyModel{})
// AutoMigrateWithPanic 会在 goroutine 中做结构一致性检查，不匹配时 panic
```

---

## 7. Read Replicas 读写分离

```go
// 查询路由到副本（适合只读查询）
db.Scopes(mysqlclient.UseReplicasScope).Find(&list)

// 或用 Clauses
db.Clauses(mysqlclient.UseReplicasExpression()).Find(&list)

// 常量 tag（dbresolver 注册用，不需要手动使用）
// mysqlclient.ReplicasTag = "db_replicas_tag"
```

---

## 8. 错误处理

```go
// 标准转换：GORM error → 项目 error
errors.V2MysqlErr(db.Error)

// 带注解（附加上下文信息）
errors.Annotate(errors.V2MysqlErr(err), "查询失败")

// not found 判断
if errors.IsNotFound(err) {
    return nil, nil
}

// 已存在判断（OnConflict / unique 冲突）
if errors.IsAlreadyExists(err) {
    return nil, nil
}
```

---

## 9. 自定义 GORM 字段类型

实现 `ICustomGormField` 接口，并用编译时断言检查：

```go
type MyField struct{ val string }

var _ mysqlclient.ICustomGormField = MyField{} // 编译时断言

func (f MyField) GormDataType() string { return "varchar(64)" }
func (f MyField) GormValue(_ context.Context, _ *gorm.DB) clause.Expr {
    return clause.Expr{SQL: "?", Vars: []interface{}{f.val}}
}
func (f *MyField) Scan(value interface{}) error { /* ... */ return nil }
func (f MyField) Value() (driver.Value, error)  { return f.val, nil }
```

---

## 10. Decimal 精度截断

```go
// 默认精度 18 位小数
mysqlclient.BatchTrunkDecimalPrecision(&myStruct)

// 自定义精度
mysqlclient.BatchTrunkDecimalPrecision(&myStruct, 8)

// 全局默认精度可覆盖
mysqlclient.DecimalPrecision = 8
```

支持递归处理嵌套结构体中的 `decimal.Decimal` 和 `*decimal.Decimal` 字段。

---

## 11. 关联加载（Preload）

通过 `Tx.Gorm()` 获取底层 `*gorm.DB` 后使用 GORM 原生 Preload：

```go
// 基础 Preload
db.WithContext(ctx).Preload("User").Preload("AmendInfo").Find(&orders)

// 嵌套关联
db.WithContext(ctx).Preload("Contracts.SubContracts").Find(&orders)

// 带条件的 Preload
db.WithContext(ctx).Preload("RenewalOp", "op_type = ? AND status = ?",
    OpTypeRenewal, OpStatusWaitApprove).Find(&orders)

// 带字段选择（减少数据量）
db.WithContext(ctx).Preload("User", func(db *gorm.DB) *gorm.DB {
    return db.Select("user_id", "name", "email")
}).Find(&orders)
```

**规则：**
- Preload 不走 `Tx` 接口，需通过 `txDB.Gorm()` 访问底层 `*gorm.DB`
- Create/Update 时必须加 `Omit(clause.Associations)` 防止误操作关联表，Preload 仅用于查询

---

## 12. 批量操作与 Upsert

```go
// 批量创建
records := make([]*MyModel, 0, len(items))
// ... 填充 records
result := db.WithContext(ctx).CreateInBatches(records, len(records))
if result.Error != nil {
    return errors.V2MysqlErr(result.Error)
}

// 批量创建，分批次（适合超大数据量）
db.WithContext(ctx).CreateInBatches(records, 50)

// 冲突时忽略（INSERT IGNORE 等效）
db.WithContext(ctx).
    Clauses(clause.OnConflict{DoNothing: true}).
    CreateInBatches(records, 50)

// 也可以直接用库内置常量
db.WithContext(ctx).Clauses(mysqlclient.InsertIgnoreClause).Create(&entity)

// 冲突时更新指定字段（UPSERT）
db.WithContext(ctx).
    Clauses(clause.OnConflict{
        Columns:   []clause.Column{{Name: "biz"}, {Name: "serial_no"}}, // 冲突判定唯一键
        DoUpdates: clause.AssignmentColumns([]string{"amount", "updated_at"}),
    }).Create(item)

// FirstOrCreate + Assign（查不到则创建，查到则按 Assign 更新）
db.WithContext(ctx).
    Where("exchange = ? AND currency = ?", exchange, currency).
    Assign(&MyModel{Balance: balance}).
    FirstOrCreate(&entity)
```

---

## 13. 复杂查询技巧

```go
// Joins 联表查询
db.WithContext(ctx).
    Joins("LEFT JOIN user ON user.user_id = order.user_id").
    Where("user.kyc_status = ?", KycPassed).
    Find(&orders)

// Select 指定字段（避免全字段扫描）
var ids []string
db.WithContext(ctx).
    Model(&MyModel{}).
    Where("status = ?", StatusActive).
    Select("order_id").
    Scan(&ids)

// Scan 到自定义结构体（非 GORM 模型）
type Summary struct {
    UserID string
    Total  int64
}
var summaries []Summary
db.WithContext(ctx).
    Model(&MyModel{}).
    Select("user_id, count(*) as total").
    Group("user_id").
    Scan(&summaries)

// Raw SQL（复杂查询 / UNION）
db.WithContext(ctx).Raw(`
    SELECT * FROM ((?) UNION (?)) t ORDER BY t.created_at DESC LIMIT ? OFFSET ?
`, query1, query2, limit, offset).Scan(&result)

// GORM 原生事务（Repo 内部自包含，无需 Tx 接口）
err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    if err := tx.Delete(&MyModel{}, "exchange = ?", exchange).Error; err != nil {
        return err
    }
    return tx.CreateInBatches(&records, 20).Error
})

// 子查询
subQuery := db.WithContext(ctx).Model(&MyModel{}).Select("user_id").Where("status = ?", 1)
db.WithContext(ctx).Where("user_id IN (?)", subQuery).Find(&list)

// Exec 执行原生 DDL / DML
db.WithContext(ctx).Exec("UPDATE my_model SET status = ? WHERE expired_at < NOW()", StatusExpired)
```

---

## 14. 其他常量与工具

```go
// INSERT IGNORE（避免重复插入报错）
db.Clauses(mysqlclient.InsertIgnoreClause).Create(&entity)

// 预设错误
mysqlclient.ErrLockNotInTransaction // Lock() 不在事务内时返回
mysqlclient.ErrUpdateModelIsNil     // Update() model 为 nil 时返回

// 分页默认值
mysqlclient.DefaultPageOffset   = 0
mysqlclient.DefualtPageMaxLimit = 100
mysqlclient.DefualtPageMinLimit = 10
```
