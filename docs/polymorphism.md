# 多态关联

## 多态关联

GORM 为 `has one` 和 `has many` 提供了多态关联支持，它会把拥有者实体的表名保存到多态类型字段中，把主键值保存到多态 ID 字段中。

默认情况下，`polymorphic:<value>` 会用 `<value>` 作为类型列和 ID 列的前缀，多态类型字段保存的值是复数形式的表名。

```go
type Dog struct {
  ID   int
  Name string
  Toys []Toy `gorm:"polymorphic:Owner;"`
}

type Toy struct {
  ID        int
  Name      string
  OwnerID   int
  OwnerType string
}

err := gorm.G[Dog](db).Create(ctx, &Dog{Name: "dog1", Toys: []Toy{{Name: "toy1"}, {Name: "toy2"}}})
// INSERT INTO `dogs` (`name`) VALUES ("dog1") RETURNING `id`
// INSERT INTO `toys` (`name`,`owner_id`,`owner_type`) VALUES ("toy1",1,"dogs"),("toy2",1,"dogs") ON CONFLICT (`id`) DO UPDATE SET `owner_type`=`excluded`.`owner_type`,`owner_id`=`excluded`.`owner_id` RETURNING `id`
```

你可以用下面这些 GORM 标签分别指定多态属性：

- `polymorphicType`：指定类型列。
- `polymorphicId`：指定 ID 列。
- `polymorphicValue`：指定类型的值。

```go
type Dog struct {
  ID   int
  Name string
  Toys []Toy `gorm:"polymorphicType:Kind;polymorphicId:OwnerID;polymorphicValue:master"`
}

type Toy struct {
  ID        int
  Name      string
  OwnerID   int
  Kind      string
}

err := gorm.G[Dog](db).Create(ctx, &Dog{Name: "dog1", Toys: []Toy{{Name: "toy1"}, {Name: "toy2"}}})
// INSERT INTO `dogs` (`name`) VALUES ("dog1") RETURNING `id`
// INSERT INTO `toys` (`name`,`owner_id`,`kind`) VALUES ("toy1",1,"master"),("toy2",1,"master") ON CONFLICT (`id`) DO UPDATE SET `kind`=`excluded`.`kind`,`owner_id`=`excluded`.`owner_id` RETURNING `id`
```

以上示例使用的是 has many 关系，同样的规则也适用于 has one 关系。
