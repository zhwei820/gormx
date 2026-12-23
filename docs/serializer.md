# 序列化器

序列化器（Serializer）是一个可扩展的接口，用于自定义数据如何在数据库中序列化和反序列化。

GORM 提供了一些默认的序列化器：`json`、`gob`、`unixtime`，下面是一个如何使用它们的快速示例

```go
type User struct {
	ID          uint
	Name        []byte                 `gorm:"serializer:json"`
	Roles       Roles                  `gorm:"serializer:json"`
	Contracts   map[string]interface{} `gorm:"serializer:json"`
	JobInfo     Job                    `gorm:"type:bytes;serializer:gob"`
	CreatedTime int64                  `gorm:"serializer:unixtime;type:time"` // 将 int 作为日期时间存储到数据库中
}

type Roles []string

type Job struct {
	Title    string
	Location string
	IsIntern bool
}

var UserID = gorm.Col(func(u *User) *uint { return &u.ID })

createdAt := time.Date(2020, 1, 1, 0, 8, 0, 0, time.UTC)
data := User{
  Name:        []byte("jinzhu"),
  Roles:       []string{"admin", "owner"},
  Contracts:   map[string]interface{}{"name": "jinzhu", "age": 10},
  CreatedTime: createdAt.Unix(),
  JobInfo: Job{
    Title:    "Developer",
    Location: "NY",
    IsIntern: false,
  },
}

gorm.G[User](DB).Create(ctx, &data)
// INSERT INTO `users` (`name`,`roles`,`contracts`,`job_info`,`created_time`) VALUES
//   ("\"amluemh1\"","[\"admin\",\"owner\"]","{\"age\":10,\"name\":\"jinzhu\"}",<gob binary>,"2020-01-01 00:08:00")

result, err := gorm.G[User](DB).Where(UserID.Eq(data.ID)).First(ctx)
// result => User{
//   Name:        []byte("jinzhu"),
//   Roles:       []string{"admin", "owner"},
//   Contracts:   map[string]interface{}{"name": "jinzhu", "age": 10},
//   CreatedTime: createdAt.Unix(),
//   JobInfo: Job{
//     Title:    "Developer",
//     Location: "NY",
//     IsIntern: false,
//   },
// }

result, err = gorm.G[User](DB).Where(gorm.Match(User{Name: []byte("jinzhu")})).Take(ctx)
// SELECT * FROM `users` WHERE `users`.`name` = "\"amluemh1\"" LIMIT 1
```

> **注意** 按序列化字段查询时要用 `gorm.Match`，它会先用序列化器转换值；类型化列的 `Eq` 等条件直接绑定原始的 Go 值，不经过序列化器（`UserName.Eq([]byte("jinzhu"))` 生成的是 `name = "jinzhu"`，查不到记录）。

## 注册序列化器

一个 Serializer 需要实现如何对数据进行序列化和反序列化，所以需要实现如下接口

```go
import "gorm.io/gorm/schema"

type SerializerInterface interface {
	Scan(ctx context.Context, field *schema.Field, dst reflect.Value, dbValue interface{}) error
	SerializerValuerInterface
}

type SerializerValuerInterface interface {
	Value(ctx context.Context, field *schema.Field, dst reflect.Value, fieldValue interface{}) (interface{}, error)
}
```

例如，默认 `JSONSerializer` 的实现如下：

```go
// JSONSerializer json serializer
type JSONSerializer struct {
}

// Scan implements serializer interface
func (JSONSerializer) Scan(ctx context.Context, field *schema.Field, dst reflect.Value, dbValue interface{}) (err error) {
	fieldValue := reflect.New(field.FieldType)

	if dbValue != nil {
		var bytes []byte
		switch v := dbValue.(type) {
		case []byte:
			bytes = v
		case string:
			bytes = []byte(v)
		default:
			return fmt.Errorf("failed to unmarshal JSONB value: %#v", dbValue)
		}

		err = json.Unmarshal(bytes, fieldValue.Interface())
	}

	field.ReflectValueOf(ctx, dst).Set(fieldValue.Elem())
	return
}

// Value implements serializer interface
func (JSONSerializer) Value(ctx context.Context, field *Field, dst reflect.Value, fieldValue interface{}) (interface{}, error) {
	return json.Marshal(fieldValue)
}
```

使用以下代码注册：

```go
schema.RegisterSerializer("json", JSONSerializer{})
```

注册序列化器后，就可以通过 `serializer` 标签使用它，例如：

```go
type User struct {
	Name []byte `gorm:"serializer:json"`
}
```

## 自定义序列化器类型

除了通过标签使用已注册的序列化器，你也可以创建一个实现了上述 `SerializerInterface` 接口的自定义类型，直接将其用作字段类型，例如：

```go
type EncryptedString string

// ctx: 包含请求作用域的值
// field: 使用该序列化器的字段，包含 GORM 设置和结构体标签
// dst: 当前模型的值，在下面的例子中是 `user`
// dbValue: 当前字段在数据库中的值
func (es *EncryptedString) Scan(ctx context.Context, field *schema.Field, dst reflect.Value, dbValue interface{}) (err error) {
	switch value := dbValue.(type) {
	case []byte:
		*es = EncryptedString(bytes.TrimPrefix(value, []byte("hello")))
	case string:
		*es = EncryptedString(strings.TrimPrefix(value, "hello"))
	default:
		return fmt.Errorf("unsupported data %#v", dbValue)
	}
	return nil
}

// ctx: 包含请求作用域的值
// field: 使用该序列化器的字段，包含 GORM 设置和结构体标签
// dst: 当前模型的值，在下面的例子中是 `user`
// fieldValue: dst 中当前字段的值
func (es EncryptedString) Value(ctx context.Context, field *schema.Field, dst reflect.Value, fieldValue interface{}) (interface{}, error) {
	return "hello" + string(es), nil
}

type User struct {
	gorm.Model
	Password EncryptedString
}

data := User{
	Password: EncryptedString("pass"),
}

gorm.G[User](DB).Create(ctx, &data)
// INSERT INTO `users` (`password`) VALUES ("hellopass")

result, err := gorm.G[User](DB).Where(gorm.PK[User](data.ID)).First(ctx)
// result => User{
//   Password: EncryptedString("pass"),
// }

result, err = gorm.G[User](DB).Where(gorm.Match(User{Password: EncryptedString("pass")})).Take(ctx)
// SELECT * FROM `users` WHERE `users`.`password` = "hellopass" AND `users`.`deleted_at` IS NULL LIMIT 1
```
