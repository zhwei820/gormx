# Logger

## 日志

Gorm 有一个 [默认 logger 实现](https://github.com/go-gorm/gorm/blob/master/logger/logger.go)，默认情况下，它会打印慢 SQL 和错误

Logger 接受的选项不多，您可以在初始化时自定义它，例如：

```go
var (
  UserID   = gorm.Col(func(u *User) *uint { return &u.ID })
  UserName = gorm.Col(func(u *User) *string { return &u.Name })
  UserAge  = gorm.Col(func(u *User) *uint8 { return &u.Age })
)

newLogger := logger.New(
  log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
  logger.Config{
    SlowThreshold:              time.Second,   // 慢 SQL 阈值
    LogLevel:                   logger.Silent, // 日志级别
    IgnoreRecordNotFoundError: true,           // 忽略 ErrRecordNotFound 错误
    ParameterizedQueries:      true,           // SQL 日志中不包含参数
    Colorful:                  false,          // 禁用彩色输出
  },
)

// 全局模式
db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{
  Logger: newLogger,
})

// 新建会话模式
tx := db.Session(&gorm.Session{Logger: newLogger})
user, err := gorm.G[User](tx).Where(UserID.Eq(1)).First(ctx)
gorm.G[User](tx).UpdateObj(ctx, &user, UserAge.Set(18))
```

### 日志级别

GORM 定义了这些日志级别：`Silent`、`Error`、`Warn`、`Info`

```go
db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{
  Logger: logger.Default.LogMode(logger.Silent),
})
```

### Debug

Debug 单个操作，将当前操作的 log 级别调整为 logger.Info

```go
gorm.G[User](db.Debug()).Where(UserName.Eq("jinzhu")).First(ctx)
```

## 自定义 Logger

参考 GORM 的 [默认 logger](https://github.com/go-gorm/gorm/blob/master/logger/logger.go) 来定义您自己的 logger

Logger 需要实现以下接口，它接受 `context`，所以你可以用它来追踪日志

```go
type Interface interface {
    LogMode(LogLevel) Interface
    Info(context.Context, string, ...any)
    Warn(context.Context, string, ...any)
    Error(context.Context, string, ...any)
    Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error)
}
```
