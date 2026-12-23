package gorm

import "gorm.io/gorm/internal/dbapi"

func init() {
	dbapi.Register(dbapi.Ops[*DB]{
		Model:    (*DB).model,
		Where:    (*DB).where,
		Select:   (*DB).selectFields,
		Omit:     (*DB).omit,
		Unscoped: (*DB).unscoped,
		Preload:  (*DB).preload,
		Find:     (*DB).find,
		Create:   (*DB).create,
		Delete:   (*DB).delete,
	})
}
