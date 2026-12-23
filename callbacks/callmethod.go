package callbacks

import (
	"reflect"

	"gorm.io/gorm"
)

// hookFunc calls one hook on value and reports whether value implements it.
type hookFunc func(value any, tx *gorm.DB) (called bool, err error)

// hook adapts a hook method expression, e.g. BeforeSaveInterface.BeforeSave; it is skipped unless enabled.
func hook[H any](enabled bool, method func(H, *gorm.DB) error) hookFunc {
	return func(value any, tx *gorm.DB) (bool, error) {
		if !enabled {
			return false, nil
		}
		if h, ok := value.(H); ok {
			return true, method(h, tx)
		}
		return false, nil
	}
}

// callHooks runs hooks on the statement value; when the value itself implements none, it runs them on each element.
func callHooks(db *gorm.DB, hooks ...hookFunc) {
	tx := db.Session(&gorm.Session{NewDB: true})
	call := func(value any) (called bool) {
		for _, h := range hooks {
			c, err := h(value, tx)
			if c {
				called = true
				db.AddError(err)
			}
		}
		return called
	}

	if called := call(db.Statement.ReflectValue.Interface()); !called {
		switch db.Statement.ReflectValue.Kind() {
		case reflect.Slice, reflect.Array:
			db.Statement.CurDestIndex = 0
			for i := 0; i < db.Statement.ReflectValue.Len(); i++ {
				if value := reflect.Indirect(db.Statement.ReflectValue.Index(i)); value.CanAddr() {
					call(value.Addr().Interface())
				} else {
					db.AddError(gorm.ErrInvalidValue)
					return
				}
				db.Statement.CurDestIndex++
			}
		case reflect.Struct:
			if db.Statement.ReflectValue.CanAddr() {
				call(db.Statement.ReflectValue.Addr().Interface())
			} else {
				db.AddError(gorm.ErrInvalidValue)
			}
		}
	}
}
