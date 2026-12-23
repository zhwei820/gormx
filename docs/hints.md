# Hints

GORM 提供了 optimizer/index/comment hint 支持

https://github.com/go-gorm/hints

hint 是 `clause.Expression`，可以作为 `gorm.G` 的第二个及之后的参数传入，也可以在查询链上用 `Clauses(...)` 追加。以下示例使用 MySQL 方言，并用到如下列声明：

```go
var UserID = gorm.Col(func(u *User) *uint { return &u.ID })
```

## Optimizer Hints

```go
import "gorm.io/hints"

gorm.G[User](db, hints.New("hint")).Find(ctx)
// SELECT /*+ hint */ * FROM `users`
```

## Index Hints

```go
import "gorm.io/hints"

gorm.G[User](db, hints.UseIndex("idx_user_name")).Find(ctx)
// SELECT * FROM `users` USE INDEX (`idx_user_name`)

gorm.G[User](db, hints.ForceIndex("idx_user_name", "idx_user_id").ForJoin()).Find(ctx)
// SELECT * FROM `users` FORCE INDEX FOR JOIN (`idx_user_name`,`idx_user_id`)

gorm.G[User](db,
    hints.ForceIndex("idx_user_name", "idx_user_id").ForOrderBy(),
    hints.IgnoreIndex("idx_user_name").ForGroupBy(),
).Find(ctx)
// SELECT * FROM `users` FORCE INDEX FOR ORDER BY (`idx_user_name`,`idx_user_id`) IGNORE INDEX FOR GROUP BY (`idx_user_name`)

// 也可以在查询链上追加
gorm.G[User](db).Where(UserID.Eq(1)).Clauses(hints.UseIndex("idx_user_name")).Find(ctx)
// SELECT * FROM `users` USE INDEX (`idx_user_name`) WHERE `users`.`id` = ?
```

## Comment Hints

```go
import "gorm.io/hints"

gorm.G[User](db, hints.Comment("select", "master")).Find(ctx)
// SELECT /* master */ * FROM `users`

gorm.G[User](db, hints.CommentBefore("insert", "node2")).Create(ctx, &user)
// /* node2 */ INSERT INTO `users` ...

gorm.G[User](db, hints.CommentAfter("insert", "node2")).Create(ctx, &user)
// INSERT INTO `users` /* node2 */ ...

gorm.G[User](db, hints.CommentAfter("where", "hint")).Where(UserID.Eq(1)).Find(ctx)
// SELECT * FROM `users` WHERE `users`.`id` = ? /* hint */
```
