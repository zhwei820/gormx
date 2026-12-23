package schema

import (
	"reflect"

	"gorm.io/gorm/internal/syncx"
)

// Cache stores parsed schemas. The zero value is ready to use; share one Cache per naming strategy.
type Cache struct {
	schemas syncx.Map[cacheKey, *Schema]
	// embedded marks a cache used only while parsing an embedded struct, whose fields must not parse relationships.
	embedded bool
}

type cacheKey struct {
	modelType reflect.Type
	table     string
}
