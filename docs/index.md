# GORM 指南

一个致力于对开发者友好的优秀 Golang ORM 库。

本仓库是 GORM 的 fork：`*gorm.DB` 上的查询和写入方法已从公开 API 中下线，只保留类型化的泛型 API（`gorm.G[M]`），列名和值类型都在编译期检查。设计说明见 [The Generics Way](the_generics_way.md)。

## 特性

* 全功能 ORM
* 关联 (Has One，Has Many，Belongs To，Many To Many，多态，单表继承)
* Create，Save，Update，Delete，Find 中钩子方法
* 支持类型化的 `Preload`、`Join` 预加载
* 事务，嵌套事务，Save Point，Rollback To Saved Point
* Context、预编译模式、DryRun 模式
* 批量插入，FindInBatches，Find To Map，用 `Set` 按列赋值创建（替代 Create with Map），使用 SQL 表达式、Context Valuer 进行 CRUD
* SQL 构建器，Upsert，数据库锁，Optimizer/Index/Comment Hint，命名参数，子查询
* 复合主键，索引，约束
* Auto Migration
* 自定义 Logger
* 类型化查询 API：列属于哪个模型、值是什么类型，都由编译器检查
* 可扩展且灵活的插件 API：数据库解析器（支持多数据库、读写分离）或 Prometheus 集成等
* 每个特性都经过了测试的重重考验
* 开发者友好

## 安装

本 fork 要求 Go 1.26 及以上。

```sh
go get -u gorm.io/gorm
go get -u gorm.io/driver/sqlite
```

## 快速入门

```go
package main

import (
  "context"
  "gorm.io/driver/sqlite"
  "gorm.io/gorm"
)

type Product struct {
  gorm.Model
  Code  string
  Price uint
}

// 类型化的列，在包级别声明一次
var (
  ProductID    = gorm.Col(func(p *Product) *uint { return &p.ID })
  ProductCode  = gorm.Col(func(p *Product) *string { return &p.Code })
  ProductPrice = gorm.Col(func(p *Product) *uint { return &p.Price })
)

func main() {
  db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
  if err != nil {
    panic("连接数据库失败")
  }

  ctx := context.Background()

  // 自动建表
  db.AutoMigrate(&Product{})

  // 创建
  err = gorm.G[Product](db).Create(ctx, &Product{Code: "D42", Price: 100})

  // 查询
  product, err := gorm.G[Product](db).Where(gorm.PK[Product](1)).First(ctx)      // 查找主键为 1 的产品
  products, err := gorm.G[Product](db).Where(ProductCode.Eq("D42")).Find(ctx) // 查找 code 为 D42 的所有产品

  // 更新 - 将产品价格更新为 200
  _, err = gorm.G[Product](db).Where(ProductID.Eq(product.ID)).Update(ctx, ProductPrice.Set(200))
  // 更新 - 更新多个字段
  _, err = gorm.G[Product](db).Where(ProductID.Eq(product.ID)).Updates(ctx, Product{Code: "F42", Price: 200}) // 仅更新非零字段
  _, err = gorm.G[Product](db).UpdateObj(ctx, &product, ProductPrice.Set(200), ProductCode.Set("F42"))         // 按 product 的主键更新

  // 删除 - 删除产品
  _, err = gorm.G[Product](db).DeleteObj(ctx, &product)
}
```

## 文档目录

**入门指南**

* [概述](index.md)
* [声明模型](models.md)
* [连接到数据库](connecting_to_the_database.md)
* [GORM CLI](https://gorm.io/cli/index.html)
* [The Generics Way](the_generics_way.md)

**CRUD 接口**

* [创建](create.md)
* [查询](query.md)
* [高级查询](advanced_query.md)
* [更新](update.md)
* [删除](delete.md)
* [原生 SQL 和 SQL 生成器](sql_builder.md)

**关联**

* [Belongs To](belongs_to.md)
* [Has One](has_one.md)
* [Has Many](has_many.md)
* [Many To Many](many_to_many.md)
* [Polymorphism](polymorphism.md)
* [关联模式](associations.md)
* [预加载](preload.md)

**教程**

* [Context](context.md)
* [错误处理](error_handling.md)
* [链式操作](method_chaining.md)
* [Session](session.md)
* [钩子](hooks.md)
* [事务](transactions.md)
* [迁移](migration.md)
* [Logger](logger.md)
* [通用数据库接口](generic_interface.md)
* [性能](performance.md)
* [自定义数据类型](data_types.md)
* [Scope](scopes.md)
* [约定](conventions.md)
* [设置](settings.md)

**高级主题**

* [Database Resolver](dbresolver.md)
* [Sharding](sharding.md)
* [Serializer](serializer.md)
* [Prometheus](prometheus.md)
* [提示](hints.md)
* [索引](indexes.md)
* [约束](constraints.md)
* [复合主键](composite_primary_key.md)
* [安全](security.md)
* [GORM 配置](gorm_config.md)
* [编写插件](write_plugins.md)
* [编写驱动](write_driver.md)
* [更新日志](changelog.md)
* [GORM 2.0 发布说明](v2_release_note.md)
* [社区](https://gorm.io/community.html)
* [贡献](https://gorm.io/contribute.html)
