# 用泛型替换 interface：改造方案

## 1. 结论

先说结论：**「把大部分 interface 换成泛型」做不到。** 原因是 Go 泛型只能处理编译期就知道的类型，而本仓库大多数 interface 做的是运行期多态。

能做的是四件事：

1. **删掉只有一个实现的 interface**，换成具体的泛型类型。这类共 12 个，集中在 `generics.go`、`internal/`、`schema/` 里。
2. **把 `interface{}` 收窄**：类型在编译期能定下来的地方（缓存、池、hook 调用、`G[T]` 的扫描路径）改用泛型。非测试代码里有 393 处 `interface{}`，改完还剩约 347 处（88%），见 §3.4。
3. **类型化查询 API（§4）**：`G[M]` 改用 `Field[M, V]` / `Cond[M]`，列名和值类型都在编译期检查。`*DB` 上的查询和写入 API 从公开 API 中下线，只保留原生 SQL、事务和会话相关的方法（§4.6）。库内的 `interface{}` 最终降到约 234 处（§4.7）。
4. **保留扩展点 interface**：驱动、插件和用户模型都要实现它们，删掉会让整个生态编译不过。

## 2. 硬约束

| 约束 | 影响 |
|---|---|
| Go 没有泛型方法（方法不能带类型参数） | `db.Find[T]()` 写不出来，泛型入口只能是顶层函数，比如现有的 `G[T](db)`，或者 `T` 在类型上就已经定下来 |
| 带类型集的约束（`string \| clause.Expression`）不能当普通类型用 | `Where(query interface{})` 没法改成「联合类型参数」，只能拆成几个函数，或者保持原样 |
| 泛型做不了异构集合 | `[]clause.Expression`、`map[string]clause.Clause`、`[]Plugin` 里每个元素的类型都不一样，必须用 interface |
| 模块路径是 `gorm.io/gorm`，`gorm.io/driver/*` 都依赖 `Dialector` / `Migrator` / `ConnPool` / `ColumnType` 等 | 动这些 interface，等于要 fork 全部驱动 |
| 用户模型靠「可选接口」接入：`BeforeCreate`、`TableName`、`GormDataType`、`Scan/Value` 等 | 这些是运行期在任意 `interface{}` 上做的类型断言，泛型没法替代 |
| 本仓库是 upstream gorm 的 fork | **已定：不再合 upstream**，对外 API 可以破坏性修改 |
| `go.mod` 写的是 `go 1.18` | **已定：根模块和 `tests/` 都升到 1.26**，`slices` / `maps` / `iter` 都能用 |

## 3. interface 清单与处置

### 3.1 删除：只有一个实现，换成具体泛型类型

| interface | 位置 | 唯一实现 | 处置 |
|---|---|---|---|
| `Interface[T]` / `CreateInterface[T]` / `ChainInterface[T]` / `ExecInterface[T]` | `generics.go` | `g[T]` / `createG[T]` / `chainG[T]` / `execG[T]` | 把这几个结构体导出，`G[T]` 直接返回 `*G[T]`。「不同阶段只能调用不同方法」的限制改由具体类型的方法集来保证 |
| `SetUpdateOnlyInterface[T]` / `SetCreateOrUpdateInterface[T]` | `generics.go` | `setCreateOrUpdateG[T]` 等 | 同上 |
| `JoinBuilder` / `PreloadBuilder` | `generics.go` | `joinBuilder` / `preloadBuilder` | 导出成具体类型，回调签名改成 `func(*JoinBuilder, ...)` |
| `stmt_store.Store` | `internal/stmt_store` | `lruStore` | 直接用 `*lru.LRU[string, *Stmt]` 包一层，不再要 interface |
| `stmt_store.ConnPool` | `internal/stmt_store` | 和 `gorm.ConnPool` 重复 | 改用泛型约束 `func New[P interface{ PrepareContext(...) }]`，或者直接收 `func(ctx, query) (*sql.Stmt, error)` |
| `schema.FieldNewValuePool` | `schema/interfaces.go` | `*sync.Pool` | 换成泛型 `pool.Pool[T]`（对 `sync.Pool` 的类型安全封装），去掉 `Get() interface{}` |
| `migrator.GormDataTypeInterface` | `migrator/migrator.go` | 和 `schema.GormDataTypeInterface` 重复 | 删掉，统一引用 schema 包里的那个 |

**兼容性（已定）**：旧类型名直接删除，不加别名过渡。用户代码里写了 `gorm.ChainInterface[User]` 的地方会编译失败，要改成新的具体类型。

### 3.2 改造：接口保留，内部 `interface{}` 换成泛型

| 位置 | 现状 | 改造 |
|---|---|---|
| `Config.cacheStore *sync.Map` | 一个 map 里混放 `reflect.Type → *Schema` 和 `preparedStmtDBKey → *PreparedStmtDB` | 拆成两份：`syncx.Map[reflect.Type, *schema.Schema]` 和一个普通字段，去掉所有 `.(*Schema)` 断言 |
| `schema.serializerMap`、`schema/pool.go` 里的 `sync.Map` | key 和 value 都是 `interface{}` | 用 `syncx.Map[K, V]` |
| `Statement.Settings sync.Map`、`DB.Set/Get/InstanceGet` | `interface{}` | 对外签名不动；另加 `gorm.GetAs[T](db, key) (T, bool)` 顶层函数，内部少写断言 |
| `utils.Contains` / `ToStringKey` / `AssertEqual` 等 | 只能用于 `[]string` 或 `interface{}` | 改成泛型版本，能用 `slices.Contains` 的地方直接替换 |
| `G[T]` 的 `Find` / `First` / `FindInBatches` | 内部走 `db.Find(&r)` → `Scan` 里对 `Statement.Dest` 做 `interface{}` type switch + 反射 | 新增 `scanInto[T](rows, sch) ([]T, error)`：`T` 已知，可以跳过 dest 分派，`reflect.Type` 只解析一次。`DB` 上的旧 API 不动 |
| `ExecInterface[T].Scan(ctx, r interface{})` | 目标是任意类型 | 换成顶层函数 `ScanAs[R any]`，见 §4.4 |
| `schema.Field.ValueOf` / `Set` | 返回值和参数都是 `interface{}`，`Set` 里有约 48 个 `case` 的 type switch | **不改签名**（`Field` 是运行期解析出来的，类型在编译期不知道）。只把里面重复的 int/uint/float 分支用泛型 helper（`setNumber[T constraints.Integer]`）合并，减少重复代码，行为不变 |
| `callbacks.callMethod(db, func(value interface{}, tx) bool)` | 对模型逐个做 hook 断言 | 断言逻辑不变；把 9 段几乎一样的 hook 调用合并成一个泛型 helper `callHook[H any](db, pick func(*schema.Schema) bool, call func(H, *gorm.DB) error)` |
| `interface{}` → `any` | 400+ 处 | 用 `gofmt -r 'interface{} -> any'` 机械替换。这只是写法统一，不算删 interface；不再合 upstream，所以要做 |

### 3.3 保留：运行期多态或对外扩展点

| interface | 保留原因 |
|---|---|
| `Dialector`、`ConnPool`、`TxBeginner`、`ConnPoolBeginner`、`TxCommitter`、`Tx`、`GetDBConnector`、`SavePointerDialectorInterface`、`ErrorTranslator`、`ParamsFilter`、`Rows` | 驱动实现，或 `*sql.DB` / `*sql.Tx` / `PreparedStmtDB` 等多种实现之间互相替换 |
| `Migrator`、`ColumnType`、`Index`、`TableType` | 每个驱动各有实现 |
| `Plugin`、`Option` | 插件生态；`[]Option` 是异构集合 |
| `logger.Interface`、`logger.Writer` | 用户自定义 logger |
| `clause.Expression`、`clause.Interface`、`clause.Builder`、`clause.Writer`、`NegationExpressionBuilder`、`Assigner`、`AssociationAssigner` | SQL AST 节点是异构集合，泛型表达不了「和类型」(sum type) |
| `StatementModifier`、`Valuer`(GormValue) | 用户自定义表达式 |
| `callbacks.*Interface`（9 个 hook） | 用户模型的可选接口，在运行期断言 |
| `schema.Tabler`、`TablerWithNamer`、`Namer`、`Replacer`、`GormDataTypeInterface`、`ConstraintInterface`、`*ClausesInterface`、`SerializerInterface`、`SerializerValuerInterface` | 同上，属于用户扩展点 |
| `migrator.BuildIndexOptionsInterface` | 驱动的 migrator 在用 |

统计：共 60 个具名 interface，**删 12 个（20%），保留 48 个**。保留下来的 interface 里，内部的 `interface{}` 按 §3.2 收窄。

### 3.4 收窄后还剩多少 `interface{}`

基线是非测试代码里的 393 处（不含 `tests/` 目录）。

能去掉的约 46 处：

| 来源 | 处数 | 说明 |
|---|---|---|
| `generics.go` 里 8 个 interface 的方法声明 | 26 | 只是删掉了重复的声明，具体类型方法上的 `Where(query interface{}, ...)` 等参数**还在**，参数语义没有变窄 |
| `callMethod` 改成泛型 hook helper | 8 | |
| `FieldNewValuePool` 和 `sync.Pool.New` | 4 | |
| `Settings.Range` / `cacheStore` key | 4 | |
| `utils` / `utils/tests` 的断言工具 | 4 | |

真正把参数类型变窄的只有约 20 处（5%）。

剩下约 347 处，按保留原因分：

| 保留原因 | 约处数 | 位置 |
|---|---|---|
| `DB` / `Statement` / `Association` 对外 API 接收异构输入（dest、query、args、map） | 87 | `chainable_api.go`、`finisher_api.go`、`statement.go`、`association.go`、`gorm.go` |
| 驱动和 Migrator 契约（`...any` 参数来自 `database/sql`；`AutoMigrate` 一次传入多种模型） | 73 | `interfaces.go`、`prepare_stmt.go`、`migrator.go`、`migrator/` |
| `schema` 包运行期反射：`Field.ValueOf/Set`、serializer、constraint | 50 | `schema/` |
| callbacks 里的 SQL 参数、更新用的 map、`assignValue` | 49 | `callbacks/` |
| `G[T]` 具体类型上的 `Where/Or/Not/Having/Order/Raw` 参数 | 29 | `generics.go` |
| SQL AST 的值：`Expr.Vars`、`Eq.Value`、`Assignment.Value` | 21 | `clause/` |
| printf 风格日志参数和 `ExplainSQL` | 20 | `logger/` |
| `rows.Scan` 的扫描目标 | 16 | `scan.go` |
| 其他 | 2 | |

P4 做完之后，这些都会写成 `any`，但仍然是动态类型。

剩下的 `interface{}` 主要有三个来源：

1. `database/sql` 自己的签名就是 `...any`；
2. 老 `DB` API 和 `Where` 本来就设计成接收多种输入；
3. `schema.Field` 是运行期解析出来的。

第 2 类由 §4 的类型化查询 API 处理。

## 4. 类型化查询 API

### 4.1 目标与边界

目标是让用户写 `G[M]` 查询时，在编译期就检查两件事：

- 列属于模型 `M`；
- 值的类型和列的 Go 类型一致。

只有 `WhereRaw`、`Raw`、`Exec` 这几个原生 SQL 入口还接收 `any`。

做不到的是库内部：条件最终还是会变成 `clause.Expr{Vars []any}` 交给 `database/sql`。这次改的是**类型检查发生的位置**，从运行期挪到用户代码的编译期，内部的 `any` 并没有消失。

新 API 里不新增 interface。类型参数挂在值上（`Field[M, V]`），需要擦掉类型参数的地方用「结构体 + 闭包」，不用接口。

### 4.2 列：`Field[M, V]`

```go
type Field[M, V any] struct {
	Column[M]          // 去掉了 V 的列句柄，给 Select / Group / Distinct 用
}
type Column[M any] struct{ bindName string } // 例如 "Name"、"Embed.Name"

// 通过选择器拿列，不用写字符串
func Col[M, V any](sel func(*M) *V) Field[M, V]
// 兜底：选择器拿不到时用（见下面的约束）
func ColNamed[M, V any](goField string) Field[M, V]
```

- **`Col` 的解析方式**：
  1. 对 `new(M)` 调用 `sel`；
  2. 用返回指针相对结构体基址的偏移，加上类型 `V`，在 `reflect.Type` 里递归找到字段路径；
  3. 生成 `bindName`，结果按 `(M, 偏移)` 缓存。
- **出错就 panic**：只用于包级变量初始化，语义同 `regexp.MustCompile`。`ColNamed` 在构造时用反射校验字段存在、类型是 `V`。
- **约束**：嵌入的是**指针结构体**（`*Embed`）时，`sel` 会对 nil 解引用，所以不支持 `Col`，改用 `ColNamed`。
- **DB 列名延迟到 Build 时解析**：用 `stmt.Schema.FieldsByBindName[bindName].DBName` 取列名。原因是列名取决于每个 `DB` 自己的 `NamingStrategy`，构造时还定不下来。找不到字段时，通过 `AddError` 报错。

用法：

```go
var UserCols = struct {
	ID   gorm.Field[User, uint]
	Name gorm.Field[User, string]
	Age  gorm.Field[User, int]
}{
	gorm.Col(func(u *User) *uint { return &u.ID }),
	gorm.Col(func(u *User) *string { return &u.Name }),
	gorm.Col(func(u *User) *int { return &u.Age }),
}
```

不做代码生成。如果以后觉得手写列声明太啰嗦，再单独评估要不要做 `go:generate`。

### 4.3 条件、排序、赋值

这些都是结构体，内部包一个 `clause.Expression`：

| 构造 | 签名 | 说明 |
|---|---|---|
| 比较 | `f.Eq(V)`、`Neq`、`Gt`、`Gte`、`Lt`、`Lte`、`Between(lo, hi V)`、`In(...V)`、`NotIn(...V)`、`IsNull()`、`IsNotNull()` → `Cond[M]` | 所有 `V` 都能用；能不能比较由 SQL 决定 |
| 字符串 | `Like[M any, V ~string](f Field[M, V], pattern V) Cond[M]`，以及 `NotLike` | 写成顶层函数：Go 不能给方法加额外约束 |
| 组合 | `And[M](...Cond[M])`、`Or[M](...Cond[M])`、`Not[M](Cond[M])` | 替代现在的 `.Or()` / `.Not()` 链式方法 |
| 列比较 | `EqCol[M, V any](a, b Field[M, V]) Cond[M]` 等 | 两列的 `V` 必须相同 |
| 排序 | `f.Asc()`、`f.Desc()` → `Order[M]` | |
| 赋值 | `f.Set(V)`、`f.SetExpr(Expr[V])` → `Assign[M]` | 替代 `Update(name string, value any)` |

### 4.4 `Query[M]`：P3 导出后的具体类型

| 现有方法（P3 之后） | 新签名 |
|---|---|
| `Where(query interface{}, args ...interface{})`、`Or`、`Not` | `Where(...Cond[M])`；原生 SQL 用 `WhereRaw(sql string, args ...any)` |
| `Order(value interface{})` | `Order(...Order[M])` |
| `Select(query string, args ...interface{})`、`Distinct(args ...interface{})` | `Select(...Column[M])`、`Distinct(...Column[M])` |
| `Group(name string)`、`Having(query interface{}, ...)` | `Group(...Column[M])`、`Having(...Cond[M])` |
| `Update(ctx, name string, value any)` | `Update(ctx, ...Assign[M])` |
| `Count(ctx, column string)` | `Count(ctx)`；需要按某列计数时用 `CountCol(ctx, Column[M])` |
| `Table(name string, args ...interface{})` | `Table(name string)` |
| `Scan(ctx, r interface{})` | 顶层函数 `ScanAs[R any](ctx, q *Query[M]) ([]R, error)` |
| 没有对应方法 | 顶层函数 `Pluck[M, V any](ctx, q *Query[M], f Field[M, V]) ([]V, error)` |
| `Scopes(...func(*Statement))` | `Scopes(...func(*Query[M]) *Query[M])` |
| `Raw(sql, values ...interface{})`、`Exec(...)` | 保留 `any`，类型本来就定不下来 |

### 4.5 Join 和 Preload

Join 的 `on` 条件涉及两个模型，用顶层函数拿到第二个类型参数：

```go
// 两边列的 V 必须相同
func On[M, J, V any](a Field[M, V], b Field[J, V]) JoinOn[M, J]
func (j JoinOn[M, J]) Where(...Cond[J]) JoinOn[M, J]   // 只对被 join 的表生效
func (q *Query[M]) Join(...Joiner[M]) *Query[M]         // JoinOn[M, J].Inner() / .Left() 返回 Joiner[M]
```

`Joiner[M]` 是结构体，内部是一个 `func(*DB) *DB` 闭包，这样就把 `J` 擦掉了。被 join 的表的 `Cond[J]` 在 Build 时会带上表别名。

Preload 用同样的方式：

```go
func Rel[M, R any](sel func(*M) *[]R) Relation[M, R]   // 一对多 / 多对多
func RelOne[M, R any](sel func(*M) *R) Relation[M, R]   // 一对一 / belongs-to
func (r Relation[M, R]) Preload(fn ...func(*PreloadQuery[R]) *PreloadQuery[R]) Preloader[M]
func (q *Query[M]) Preload(...Preloader[M]) *Query[M]
```

现在用字符串关联名的 `Preload(association string, ...)` 和 `Joins(clause.JoinTarget, ...)` 会被删掉。

### 4.6 老 API 下线

用户已于 2026-12-23 确认：`*DB` 上的查询和写入 API 从公开 API 中下线，用户代码统一改用 `G[M]`。

#### 4.6.1 `*DB` 公开方法的去留

| 处置 | 方法 | 理由 |
|---|---|---|
| **保留** | `Session`、`WithContext`、`Debug`、`Transaction`、`Begin`、`Commit`、`Rollback`、`SavePoint`、`RollbackTo`、`Connection`、`Set`、`Get`、`InstanceSet`、`InstanceGet`、`Callback`、`AddError`、`DB`、`Use`、`ToSQL`、`Migrator`、`AutoMigrate`、`Clauses` | 不是查询 API；插件和 `G[M]` 都要用 |
| **保留**（原生 SQL 和驱动契约） | `Raw`、`Exec`、`Row`、`Rows`、`Scan`、`ScanRows`、`Table`（去掉 `args`，改成 `Table(name string)`）、`Limit` | 驱动 migrator 在用，见 §4.6.3 |
| **改成泛型** | `SetupJoinTable(model, field, joinTable interface{})` → `SetupJoinTable[M, JT any](db *DB, field string) error` | |
| **下线**（改成包内小写方法，或删除） | `Model`、`Where`、`Not`、`Or`、`Select`、`Omit`、`Distinct`、`MapColumns`、`Joins`、`InnerJoins`、`Group`、`Having`、`Order`、`Offset`、`Scopes`、`Preload`、`Attrs`、`Assign`、`Unscoped`、`Create`、`CreateInBatches`、`Save`、`First`、`Take`、`Last`、`Find`、`FindInBatches`、`FirstOrInit`、`FirstOrCreate`、`Update`、`Updates`、`UpdateColumn`、`UpdateColumns`、`Delete`、`Count`、`Pluck`、`Association`（包括整个 `Association` 类型的公开方法） | 由 `G[M]` 替代 |

`G[M]` 的实现本身就是基于这些方法的。它和 `association.go` 都在 `gorm` 包里，改成调小写版本即可。

#### 4.6.2 `G[M]` 需要先补的能力

下面这些下线前必须补齐，否则就是能力丢失：

| 老 API | `Query[M]` 的替代 |
|---|---|
| `Save(&obj)` | `Save(ctx, *M)` |
| `Model(&obj).Updates(...)`：按对象主键更新，hook 拿到的是这个对象 | `UpdateObj(ctx, *M, ...Assign[M])` |
| `Delete(&obj)` | `DeleteObj(ctx, *M)` |
| `Attrs(...).FirstOrInit` / `Assign(...).FirstOrCreate` | `FirstOrInit(ctx, attrs, assigns []Assign[M])`、`FirstOrCreate(...)` |
| `UpdateColumn(s)`：跳过 hook 和更新时间 | `SkipHooks()` 链式方法，配合 `Update` 使用 |
| `Unscoped()`、`Omit(...)` | `Unscoped()`、`Omit(...Column[M])` |
| `Scopes(func(*DB) *DB)` | `Scopes(func(*Query[M]) *Query[M])`（§4.4） |
| `Model(&u).Association("Pets").Append/Replace/Delete/Clear/Count/Find` | `Relation[M, R]` 上的方法：`Append(ctx, db, owner *M, items ...R)` 等，类型化 |
| hook 里写的 `tx.Model(...).Update(...)` | hook 签名不变（`BeforeCreate(tx *gorm.DB)`），里面改用 `gorm.G[X](tx)` |

#### 4.6.3 内部和外部调用方

- **`callbacks/`**：调用约 21 处，主要是 preload 和关联保存里的 `Where`、`Select`、`Omit`、`Unscoped`、`Model`、`Find`、`Create`、`Table`、`Preload`。改法：
  - 直接设置 `Statement` 字段；
  - 用 `Clauses(clause.Where{...})` 加条件；
  - 用 `tx.Callback().Query().Execute(tx)` 执行。
  - `processor.Execute` 已经导出，不需要新增「友元」接口。
- **`migrator/`**：`Model` 2 处、`Where` 1 处，改成 `Statement` / `Clauses`。其余用的是保留的 `Raw`、`Exec`、`Scan`、`Row(s)`、`Session`、`Table`、`Limit`。
- **外部驱动**：本机模块缓存里的 mysql v1.6.0、postgres v1.0.8、sqlite v1.6.0 只用到 `Exec`、`Raw`、`Scan`、`Row(s)`、`Session`、`Table`、`Limit`、`Transaction`、`Debug`，都在保留列表里。`tests/go.mod` 依赖的 sqlserver、gaussdb 本机没有缓存，**P9 开始前必须拉下来核对**。
- **外部插件**（dbresolver、opentelemetry 等）：只用 `Callback` 和 `Statement` 的不受影响；调了下线方法的会编译失败。P9 前需要列出项目实际在用的插件，逐个核对。
- **`tests/`**：56 个文件里有约 1500 处老 API 调用，只有 2 个文件用了 `G[`。**这是整个方案里工作量最大的一块。**

### 4.7 对 `interface{}` 数量的影响

| 阶段 | 库内 `interface{}` / `any`（非测试代码） |
|---|---|
| 基线 | 393 |
| §3 做完 | 约 347 |
| P5–P6（`G[M]` 改成类型化 API） | 约 321 |
| P9（`*DB` 查询 API 下线） | 约 234 |

剩下约 234 处都必须保留：

- `database/sql` 的 `...any` 签名；
- 驱动契约和 `AutoMigrate` 的多模型参数；
- `schema` 的运行期反射；
- SQL AST 的值；
- 日志参数；
- 下线方法改成小写后，其内部实现留下的部分。

用户代码只有在调用 `WhereRaw`、`Raw`、`Exec`、`Scan` 时才会碰到 `any`。

### 4.8 测试

- 在 `tests/` 下新建 `query_typed_test.go`。
- 每个构造都用 DryRun 断言生成的 SQL 和参数，再用 sqlite 实际执行一遍。
- 覆盖面：
  - `Col` 偏移解析，包括非指针嵌入结构体、偏移为 0 的字段、同偏移不同类型的字段；
  - 自定义 `NamingStrategy` 下的列名；
  - join 时被 join 表的表别名。
- 编译期约束（列属于别的模型、值类型不符）用 `go vet` 跑不出来，所以在测试里写一份「不应编译通过」的样例清单，用 `go build` 子进程验证。

## 5. 实施阶段

每个阶段单独提 PR，都必须通过 `go test ./...` 和 `tests/` 下的 sqlite 全量测试。mysql / postgres 等其他驱动的测试至少在 CI 里跑一次。

| 阶段 | 内容 | 对外 API | 风险 |
|---|---|---|---|
| P0 | 根模块和 `tests/` 的 `go.mod` 都升到 1.26，CI 的 Go 版本也一起改；新增 `internal/syncx.Map[K,V]`、`internal/pool.Pool[T]` | 无 | 低。只影响还在用旧 Go 版本的下游用户 |
| P1 | §3.2 中纯内部的部分：拆 cacheStore、改 serializerMap/pool、utils 泛型化、`FieldNewValuePool`、`stmt_store.Store/ConnPool`、合并重复的 `GormDataTypeInterface` | 无（`FieldNewValuePool` 是导出字段，类型会变，需要搜一下下游有没有在用） | 低 |
| P2 | `Field.Set` 和 hook 调用里的重复分支用泛型 helper 合并 | 无 | 中。`Set` 的类型转换分支多，必须靠现有测试兜住；改之前先补一份覆盖每个 kind 的表驱动测试 |
| P3 | `generics.go` 的 8 个 interface 改成导出的具体类型；新增 `scanInto[T]` | **破坏性**（旧类型名直接删除，回调签名改变） | 中 |
| P4 | `interface{}` → `any` 全量替换 | 写法变化，没有语义变化 | 低 |
| P5 | §4.2–§4.4：`Field` / `Col` / `Cond` / `Order` / `Assign`；`Query[M]` 的 `Where` / `Order` / `Select` / `Group` / `Having` / `Update` / `Count` 换成新签名；`ScanAs`、`Pluck` | **破坏性**（`G[M]` 上带 `interface{}` 的方法被删除） | 中。`Col` 的偏移解析是新逻辑，要把测试补齐 |
| P6 | §4.5：类型化的 Join 和 Preload，删掉字符串版本 | **破坏性** | 中高。join 的表别名和嵌套 preload 的边界情况多 |
| P7 | §4.6.2：在 `Query[M]` 上补齐能力（`Save`、`UpdateObj`、`DeleteObj`、`FirstOrInit/Create`、`SkipHooks`、`Unscoped`、`Omit`、`Relation` 的关联操作），以及泛型版的 `SetupJoinTable` | 只新增 | 中 |
| P8 | 迁移调用方：`callbacks/` 和 `migrator/` 改用 `Statement` / `Clauses` / `Execute`；`tests/` 中约 1500 处调用改写到 `G[M]`。此时老 API 还在，新老两套测试必须同时通过 | 无 | 高，主要是工作量。按测试文件分批提 PR；每批先确认老用例是绿的，再改写，改写后断言不能放宽 |
| P9 | §4.6.1：把下线方法改成小写或删除；删除只覆盖老 API 的测试；核对 sqlserver、gaussdb 驱动和在用的插件 | **破坏性** | 高。开始前必须完成 §4.6.3 的外部核对 |

每个阶段的验收标准：

- 测试全绿；
- `go vet` 和 golangci-lint 通过；
- `tests/benchmark_test.go` 前后对比，没有退化；P3 的 `G[T]` 查询路径应该有提升。

## 6. 决策记录

| 问题 | 结论 |
|---|---|
| Go 版本 | 1.26 |
| 是否还合 upstream gorm | 不合 |
| P3 旧类型名 | 直接删除，不加别名 |
| 方向 | 删单实现 interface + 收窄 `interface{}` + 类型化查询 API（§4） |
| `*DB` 上的老 API 是否从公开 API 下线 | 下线，用户 2026-12-23 确认。保留和下线的清单见 §4.6.1 |
