# Context

GORM 的 Context 支持是一项强大的功能，增强了 Go 应用中数据库操作的灵活性和可控性。 它允许在不同的操作模式、超时设置以及甚至集成到钩子/回调和中间件中进行上下文管理。 让我们从不同方面深入了解：

## 单会话模式

单会话模式适用于执行单独的操作。 它确保特定操作在上下文的范围内执行，从而提供更好的控制和监控。

Context 直接作为第一个参数传给执行方法：

```go
users, err := gorm.G[User](db).Find(ctx)
```

## 持续会话模式

持续会话模式非常适合执行一系列相关的操作。 它在这些操作之间保持上下文，对于事务等场景特别有用。

类型化 API 的执行方法总是使用自己的 `ctx` 参数，它会覆盖 `db.WithContext(ctx)` 设置的 Context，所以一系列操作要共享同一个 Context，就把同一个 `ctx` 传给每个操作。`WithContext` 对仍留在 `*gorm.DB` 上的方法（`Transaction`、`Begin`、`Raw`、`Exec`、`AutoMigrate` 等）生效：

```go
var UserRole = gorm.Col(func(u *User) *string { return &u.Role })

user, err := gorm.G[User](db).Where(gorm.PK[User](1)).First(ctx)
gorm.G[User](db).UpdateObj(ctx, &user, UserRole.Set("admin"))

db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
  return gorm.G[User](tx).Create(ctx, &User{Name: "jinzhu"})
})
```

## Context 超时

为 Context 设置超时可以控制长时间运行的查询的执行时长。 这对于保持性能和避免数据库交互中的资源锁定至关重要。

把带超时的 Context 直接传给操作：

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

users, err := gorm.G[User](db).Find(ctx)
```

## Hooks/Callbacks 中的 Context

Context 也可以在 GORM 的 Hook/Callbacks 中访问。 这使得在这些生命周期事件中可以使用上下文信息。 Context 通过 `Statement.Context` 字段获取，它就是传给执行方法的 `ctx`：

```go
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
  ctx := tx.Statement.Context
  // ...使用 ctx 做一些你想做的事
  return
}
```

## 在 Chi 中间件的集成

GORM 的 Context 支持扩展到 web 服务器中间件，例如 Chi 路由器中的中间件。 这允许为 web 请求范围内的所有数据库操作设置一个带有超时的上下文。

```go
func SetDBMiddleware(next http.Handler) http.Handler {
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    timeoutContext, cancel := context.WithTimeout(r.Context(), time.Second)
    defer cancel()
    next.ServeHTTP(w, r.WithContext(timeoutContext))
  })
}

// 路由初始化
r := chi.NewRouter()
r.Use(SetDBMiddleware)

// 路由接口
r.Get("/", func(w http.ResponseWriter, r *http.Request) {
  users, err := gorm.G[User](db).Find(r.Context())
  // ... db 操作
})

r.Get("/user", func(w http.ResponseWriter, r *http.Request) {
  user, err := gorm.G[User](db).First(r.Context())
  // ... db 操作
})
```

**注意**：使用 `WithContext` 设置 `Context` 是 goroutine 安全的；类型化查询不可变，同样可以在多个 goroutine 间共享。 这确保了数据库操作在多个 goroutine 中被安全地管理。 如需更多详细信息，请参考 GORM 的 [Session 文档](session.md)。

## 日志记录器集成

GORM 的日志记录器也接受 `Context`，这可以用于日志跟踪，并与现有的日志基础设施集成。

有关更多详细信息，请参考 [Logger](logger.md) 文档
