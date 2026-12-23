package mysqlclient

import (
	"context"
	"database/sql/driver"
	"fmt"
	"reflect"
	"strings"

	"github.com/shopspring/decimal"
	"gitlab.matrixport.com/base/errors"
	"gitlab.matrixport.com/common/gconv"
	"gitlab.matrixport.com/common/generic_tool"
	"gitlab.matrixport.com/common/log"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	DefaultPageOffset   = 0
	DefualtPageMaxLimit = 100
	DefualtPageMinLimit = 10
)

// 用于检查orm model 与数据库字段的一致性, 避免由于数据库字段缺失, 导致程序运行中报错
func checkDBStructure(db *gorm.DB, item interface{}) {
	txDB := db.Begin()
	defer txDB.Rollback() // rollback when func exit
	if err := errors.V2MysqlErr(ops.Create(ops.Model(txDB, item), item).Error); err != nil && !errors.IsAlreadyExists(err) {
		log.ErrorZ(context.Background(), "checkDBStructure failed", zap.Error(err), zap.Reflect("item", item))
		panic(err) // panic if table field not matched
	}
}

func AutoMigrateWithPanic(db *gorm.DB, autoMigrate bool, tables ...interface{}) {
	if autoMigrate {
		if err := db.AutoMigrate(tables...); err != nil {
			log.ErrorZ(context.Background(), "auto migrate table failed", zap.Error(err))
			panic(err)
		}
		migrateIndexDef(db, tables...)
	}
	go func() {
		for _, t := range tables {
			checkDBStructure(db, t)
		}
	}()
}

type IndexType string

const (
	IndexNormal IndexType = "idx_"
	IndexUnique IndexType = "uniq_"
)

/*
	[]mysqlclient.IndexDef{
		{
			IndexType: mysqlclient.IndexNormal,
			Columns:   []string{"order_id", "order_status"}, // index_name: uniq_order_id_order_status
		},
		{
			IndexType: mysqlclient.IndexUnique,
			Columns:   []string{"biz", "serial_no"}, // index_name: uniq_biz_serial_no
		},
	}
*/

type IndexDef struct {
	IndexType IndexType
	Columns   []string
	IndexName string // optional
} // 索引定义

func (d *IndexDef) indexName() string {
	if d.IndexName != "" {
		return d.IndexName
	}
	index := string(d.IndexType) + strings.Join(d.Columns, "_")
	llen := len(index)
	if llen > 64 {
		llen = 64
	}
	return index[:llen]
}

// 迁移mysql索引 (测试环境初始化的时候使用)
func migrateIndexDef(db *gorm.DB, tables ...interface{}) {
	for _, tableIface := range tables {
		indexDefList := getIndexDef(tableIface)
		tableName := getTableName(tableIface)

		for _, index := range indexDefList {
			if tableName == "" {
				fmt.Println("please set tableName manually, table", gconv.Export(tableIface))
				panic("please set tableName manually")
			}
			indexName := index.indexName()
			rows := []struct {
				KeyName string
			}{}
			if err := errors.V2MysqlErr(db.Raw(fmt.Sprintf(`SHOW INDEX FROM %s WHERE Key_name = ?;`, tableName), indexName).Scan(&rows).Error); err != nil {
				panic(err)
			}
			if len(rows) == 0 { // need insert new index
				uniq := ""
				if index.IndexType == IndexUnique {
					uniq = "unique"
				}
				if err := errors.V2MysqlErr(db.Exec(fmt.Sprintf(
					`CREATE %s INDEX %s ON %s (%s);`,
					uniq, indexName, tableName, strings.Join(index.Columns, ", "),
				)).Error); err != nil {
					panic(err)
				}
			}
		}
	}
}

func getIndexDef(tableIface interface{}) []IndexDef {
	// Create a reflect.Value from the interface value
	value := reflect.ValueOf(tableIface)

	// Call the IndexDef method using reflection
	method := value.MethodByName("IndexDef")
	if !method.IsValid() || method.IsNil() || method.IsZero() {
		return nil
	}
	results := method.Call(nil)

	// Get the first return value (the map[string]string) from the results
	mapValue := results[0]

	// Convert the reflect.Value to a map[string]string
	mapType := reflect.TypeOf([]IndexDef{})
	mapValue = mapValue.Convert(mapType)
	mapInterface := mapValue.Interface()
	if list, ok := mapInterface.([]IndexDef); ok {
		return list
	}
	return nil
}

func getTableName(tableIface interface{}) string {
	// Create a reflect.Value from the interface value
	value := reflect.ValueOf(tableIface)

	// Call the IndexDef method using reflection
	method := value.MethodByName("TableName")
	if !method.IsValid() || method.IsNil() || method.IsZero() {
		return ""
	}
	results := method.Call(nil)

	// Get the first return value (the map[string]string) from the results
	mapValue := results[0]

	// Convert the reflect.Value to a map[string]string
	mapType := reflect.TypeOf("")
	mapValue = mapValue.Convert(mapType)
	mapInterface := mapValue.Interface()
	if s, ok := mapInterface.(string); ok {
		return s
	}
	return ""
}

// PageFilter sql page filter
type PageFilter struct {
	Offset int32 `json:"offset" form:"offset" validate:"gte=0"` // 偏移量
	Limit  int32 `json:"limit" form:"limit" `                   // 限制
}

// Pagination
func Pagination(page PageFilter) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page.Offset <= DefaultPageOffset {
			page.Offset = DefaultPageOffset
		}
		switch {
		case page.Limit > DefualtPageMaxLimit:
			page.Limit = DefualtPageMaxLimit
		case page.Limit <= DefaultPageOffset:
			page.Limit = DefualtPageMinLimit
		}
		return ops.Offset(db, int(page.Offset)).Limit(int(page.Limit))
	}
}

func PaginationFunc[T generic_tool.Number](offset, limit T) func(db *gorm.DB) *gorm.DB {
	return Pagination(PageFilter{Offset: int32(offset), Limit: int32(limit)})
}

var DecimalPrecision int32 = 18

func BatchTrunkDecimalPrecision(structObj interface{}, precision ...int32) error {
	decimalPrecision := DecimalPrecision
	if len(precision) != 0 {
		decimalPrecision = precision[0]
	}
	value := reflect.ValueOf(structObj)
	if value.Type().Kind() != reflect.Pointer {
		if value.CanAddr() {
			value = value.Addr()
		} else {
			panic(fmt.Sprintf("value can not addressable: %v", value))
		}
	}
	return doTrunc(value, decimalPrecision)
}

func doTrunc(value reflect.Value, decimalPrecision int32) error {
	if !value.CanInterface() {
		return nil
	}
	if value.Type().Kind() != reflect.Pointer {
		if value.CanAddr() {
			value = value.Addr()
		} else {
			panic(fmt.Sprintf("value can not addressable: %v", value))
		}
	}
	if value.IsNil() {
		return nil
	}

	v := value.Elem() // acquire value referenced by pointer
	if v.Type().Kind() != reflect.Struct {
		return nil
	}
	for i := range v.NumField() {
		fieldVal := v.Field(i)
		if !fieldVal.CanSet() { // unexported
			continue
		}
		switch value := fieldVal.Interface().(type) {
		case *decimal.Decimal:
			if value == nil {
				continue
			}
			newValue := value.Truncate(decimalPrecision)
			fieldVal.Set(reflect.ValueOf(&newValue))
		case decimal.Decimal:
			newValue := value.Truncate(decimalPrecision)
			fieldVal.Set(reflect.ValueOf(newValue))
		default:
			if fieldVal.Kind() == reflect.Struct {
				fieldVal = fieldVal.Addr()
			}
			if fieldVal.Kind() == reflect.Pointer {
				if err := doTrunc(fieldVal, decimalPrecision); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// used for check CustomGormField
/*
	type CustomGormField struct{}
	var _ ICustomGormField = CustomGormField{} // check ICustomGormField
*/
type ICustomGormField interface {
	GormDataType() string
	GormValue(ctx context.Context, db *gorm.DB) clause.Expr
	Scan(value interface{}) error
	Value() (driver.Value, error)
}

var InsertIgnoreClause = clause.Insert{Modifier: "IGNORE"} // insert ignore clause
