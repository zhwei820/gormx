// Package dbapi gives gorm's own subpackages the *gorm.DB query methods that are not exported.
// It cannot import gorm, so the methods are registered by gorm at init with D = *gorm.DB.
package dbapi

type Ops[D any] struct {
	Model    func(db D, value any) D
	Where    func(db D, query any, args ...any) D
	Select   func(db D, query any, args ...any) D
	Omit     func(db D, columns ...string) D
	Unscoped func(db D) D
	Offset   func(db D, offset int) D
	Preload  func(db D, query string, args ...any) D
	Find     func(db D, dest any, conds ...any) D
	Take     func(db D, dest any, conds ...any) D
	Count    func(db D, count *int64) D
	Create   func(db D, value any) D
	Updates  func(db D, values any) D
	Delete   func(db D, value any, conds ...any) D
}

var registered any

func Register[D any](ops Ops[D]) {
	registered = ops
}

// Get returns the registered methods; call it after package gorm is initialized, e.g. in a package-level var.
func Get[D any]() Ops[D] {
	return registered.(Ops[D])
}
