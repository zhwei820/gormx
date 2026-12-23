package gorm

import "gorm.io/gorm/internal/dbapi"

func init() {
	dbapi.Register(dbapi.Ops[*DB]{
		Model:    (*DB).model,
		Where:    (*DB).where,
		Select:   (*DB).selectFields,
		Omit:     (*DB).omit,
		Unscoped: (*DB).unscoped,
		Offset:   (*DB).offset,
		Preload:  (*DB).preload,
		Find:     (*DB).find,
		Take:     (*DB).take,
		Count:    (*DB).count,
		Create:   (*DB).create,
		Updates:  (*DB).updates,
		Delete:   (*DB).delete,
	})
}
