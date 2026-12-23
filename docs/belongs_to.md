# 多对一

## 多对一

`belongs to` 会与另一个模型建立一对一的连接，声明它的模型的每一个实例都“属于”另一个模型的一个实例。

例如，您的应用包含 user 和 company，并且每个 user 能且只能被分配给一个 company，下面的类型就表示这种关系。注意，在 `User` 对象中，既有 `CompanyID` 也有 `Company`。默认情况下，`CompanyID` 被隐含地用来在 `User` 和 `Company` 表之间创建外键关系，因此必须包含在 `User` 结构体中才能填充 `Company` 内部结构体。

```go
// `User` 属于 `Company`，`CompanyID` 是外键
type User struct {
  gorm.Model
  Name      string
  CompanyID int
  Company   Company
}

type Company struct {
  ID   int
  Name string
}
```

请参阅 [预加载](#预加载) 以了解如何填充内部结构体。

## 重写外键

要定义一个 belongs to 关系，外键必须存在。默认的外键名使用拥有者的类型名加上其主字段名。

例如，定义一个属于 `Company` 的 `User` 模型，按约定外键应该是 `CompanyID`。

GORM 同时提供了自定义外键的方式，例如：

```go
type User struct {
  gorm.Model
  Name         string
  CompanyRefer int
  Company      Company `gorm:"foreignKey:CompanyRefer"`
  // 使用 CompanyRefer 作为外键
}

type Company struct {
  ID   int
  Name string
}
```

## 重写引用

对于 belongs to 关系，GORM 通常使用拥有者的主字段作为外键的值。对于上面的例子，它是 `Company` 的 `ID` 字段。

当你把 user 分配给某个 company 时，GORM 会把 company 的 `ID` 保存到 user 的 `CompanyID` 字段。

同样的，您也可以使用标签 `references` 来更改它，例如：

```go
type User struct {
  gorm.Model
  Name      string
  CompanyID string
  Company   Company `gorm:"references:Code"` // 使用 Code 作为引用
}

type Company struct {
  ID   int
  Code string
  Name string
}
```

> **注意：** 如果外键名恰好在拥有者类型中存在，GORM 通常会错误地认为它是 `has one` 关系。我们需要在 `belongs to` 关系中指定 `references`。

```go
type User struct {
  gorm.Model
  Name      string
  CompanyID string
  Company   Company `gorm:"references:CompanyID"` // 使用 Company.CompanyID 作为引用
}

type Company struct {
  CompanyID   int
  Code        string
  Name        string
}
```

## Belongs to 的 CRUD

查看 [关联模式](associations.md#关联模式) 获取 belongs to 相关的用法

## 预加载

GORM 可以通过 `Preload`、`Join` 预加载 belongs to 关联的记录，查看 [预加载](preload.md) 获取详情

## 外键约束

你可以通过 `constraint` 标签配置 `OnUpdate`、`OnDelete` 实现外键约束，在使用 GORM 进行迁移时它会被创建，例如：

```go
type User struct {
  gorm.Model
  Name      string
  CompanyID int
  Company   Company `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

type Company struct {
  ID   int
  Name string
}
```
