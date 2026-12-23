# Scopes

作用域允许你复用通用的逻辑，这种共享逻辑需要定义为类型 `func(gorm.Query[M]) gorm.Query[M]`。

## 查询

Scope 查询示例：

```go
var (
  OrderAmount    = gorm.Col(func(o *Order) *int { return &o.Amount })
  OrderPayMode   = gorm.Col(func(o *Order) *string { return &o.PayMode })
  OrderStatusCol = gorm.Col(func(o *Order) *string { return &o.Status })
)

func AmountGreaterThan1000(q gorm.Query[Order]) gorm.Query[Order] {
  return q.Where(OrderAmount.Gt(1000))
}

func PaidWithCreditCard(q gorm.Query[Order]) gorm.Query[Order] {
  return q.Where(OrderPayMode.Eq("card"))
}

func PaidWithCod(q gorm.Query[Order]) gorm.Query[Order] {
  return q.Where(OrderPayMode.Eq("cod"))
}

func OrderStatus(status []string) func(gorm.Query[Order]) gorm.Query[Order] {
  return func(q gorm.Query[Order]) gorm.Query[Order] {
    return q.Scopes(AmountGreaterThan1000).Where(OrderStatusCol.In(status...))
  }
}

orders, err := gorm.G[Order](db).Scopes(AmountGreaterThan1000, PaidWithCreditCard).Find(ctx)
// 查找所有金额大于 1000 的信用卡订单

orders, err := gorm.G[Order](db).Scopes(AmountGreaterThan1000, PaidWithCod).Find(ctx)
// 查找所有金额大于 1000 的 COD 订单

orders, err := gorm.G[Order](db).Scopes(AmountGreaterThan1000, OrderStatus([]string{"paid", "shipped"})).Find(ctx)
// 查找所有金额大于1000 的已付款或已发货订单
```

### <span id="pagination">分页</span>

把 scope 写成泛型函数，就可以用于任意模型：

```go
func Paginate[M any](r *http.Request) func(gorm.Query[M]) gorm.Query[M] {
  return func(q gorm.Query[M]) gorm.Query[M] {
    query := r.URL.Query()
    page, _ := strconv.Atoi(query.Get("page"))
    if page <= 0 {
      page = 1
    }

    pageSize, _ := strconv.Atoi(query.Get("page_size"))
    switch {
    case pageSize > 100:
      pageSize = 100
    case pageSize <= 0:
      pageSize = 10
    }

    offset := (page - 1) * pageSize
    return q.Offset(offset).Limit(pageSize)
  }
}

users, err := gorm.G[User](db).Scopes(Paginate[User](r)).Find(ctx)
articles, err := gorm.G[Article](db).Scopes(Paginate[Article](r)).Find(ctx)
```

## 动态表

使用 `Scopes` 来动态指定查询的表

```go
func TableOfYear(user *User, year int) func(gorm.Query[User]) gorm.Query[User] {
  return func(q gorm.Query[User]) gorm.Query[User] {
    tableName := user.TableName() + "_" + strconv.Itoa(year)
    return q.Table(tableName)
  }
}

users, err := gorm.G[User](db).Scopes(TableOfYear(user, 2019)).Find(ctx)
// SELECT * FROM `users_2019`

users, err := gorm.G[User](db).Scopes(TableOfYear(user, 2020)).Find(ctx)
// SELECT * FROM `users_2020`

// 其他数据库中的表
func TableOfOrg(user *User, dbName string) func(gorm.Query[User]) gorm.Query[User] {
  return func(q gorm.Query[User]) gorm.Query[User] {
    tableName := dbName + "." + user.TableName()
    return q.Table(tableName)
  }
}

users, err := gorm.G[User](db).Scopes(TableOfOrg(user, "org1")).Find(ctx)
// SELECT * FROM `org1`.`users`

users, err := gorm.G[User](db).Scopes(TableOfOrg(user, "org2")).Find(ctx)
// SELECT * FROM `org2`.`users`
```

## 更新

Scope 更新、删除示例。

scope 函数拿不到 `*gorm.DB`，也不能向查询添加错误（`Query` 没有 `AddError`）。需要先查库、或可能失败的逻辑，放在构造 scope 的函数里完成，并把错误返回给调用方：

```go
var (
  ArticleOrgID     = gorm.Col(func(a *Article) *uint { return &a.OrgID })
  ArticleName      = gorm.Col(func(a *Article) *string { return &a.Name })
  OrganizationName = gorm.Col(func(o *Organization) *string { return &o.Name })
)

func CurOrganization(ctx context.Context, db *gorm.DB, r *http.Request) (func(gorm.Query[Article]) gorm.Query[Article], error) {
  org := r.URL.Query().Get("org")
  if org == "" {
    return nil, errors.New("invalid organization")
  }

  organization, err := gorm.G[Organization](db).Where(OrganizationName.Eq(org)).First(ctx)
  if err != nil {
    return nil, err
  }
  return func(q gorm.Query[Article]) gorm.Query[Article] {
    return q.Where(ArticleOrgID.Eq(organization.ID))
  }, nil
}

curOrg, err := CurOrganization(ctx, db, r)
if err != nil {
  return err
}

_, err = gorm.G[Article](db).Scopes(curOrg).UpdateObj(ctx, &article, ArticleName.Set("name 1"))
// UPDATE `articles` SET `name`="name 1" WHERE `articles`.`org_id` = 111 AND `id` = 1
_, err = gorm.G[Article](db).Scopes(curOrg).Delete(ctx)
// DELETE FROM `articles` WHERE `articles`.`org_id` = 111
```
