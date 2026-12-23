package schema

import (
	"reflect"

	"gorm.io/gorm/internal/syncx"
)

var (
	normalPool      syncx.Map[reflect.Type, *syncx.Pool[any]]
	poolInitializer = func(reflectType reflect.Type) *syncx.Pool[any] {
		v, _ := normalPool.LoadOrStore(reflectType, &syncx.Pool[any]{
			New: func() any {
				return reflect.New(reflectType).Interface()
			},
		})
		return v
	}
)
