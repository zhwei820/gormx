package mysqlclient

import (
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"gitlab.matrixport.com/common/gconv"
	"gitlab.matrixport.com/common/gconv/dec_util"
	"gitlab.matrixport.com/common/log"
)

func TestBatchTrunkDecimalPrecision(t *testing.T) {
	t.Parallel()
	var decimalPrecision int32 = 18
	type BB struct {
		A decimal.Decimal
		B *decimal.Decimal
		C int
		D *int
	}
	type AA struct {
		A   decimal.Decimal
		B   *decimal.Decimal
		BB  BB
		BBB *BB
		C   int
		D   *int
	}
	structObj := func() AA {
		res := AA{
			A: dec_util.FromString("1.00000122111111122111111111111111322222112222344444455555566666677777777"),
			B: &decimal.Decimal{},
			BB: BB{
				A: dec_util.FromString("12121.0343943947327493247329473274392"),
				B: &decimal.Decimal{},
			},
			BBB: &BB{
				A: dec_util.FromString("12121.0343943947327493247329473274392"),
				B: &decimal.Decimal{},
				D: new(int),
			},
		}
		*res.B = dec_util.FromString("1.00000122111111122111111111111111322222112222344444455555566666677777777")
		*res.BB.B = dec_util.FromString("1.00000122111111122111111111111111322222112222344444455555566666677777777")
		*res.BBB.B = dec_util.FromString("1.00000122111111122111111111111111322222112222344444455555566666677777777")
		return res
	}
	structObjDst := structObj()
	BatchTrunkDecimalPrecision(&structObjDst, decimalPrecision)

	structObjSrc := structObj()

	fmt.Println("===>structObjDst", gconv.Export(structObjDst))
	fmt.Println("===>structObjSrc", gconv.Export(structObjSrc))

	assert.Equal(t, structObjSrc.A.Truncate(decimalPrecision).String(), structObjDst.A.String())
	assert.Equal(t, structObjSrc.B.Truncate(decimalPrecision).String(), structObjDst.B.String())

	assert.Equal(t, structObjSrc.BB.A.Truncate(decimalPrecision).String(), structObjDst.BB.A.String())
	assert.Equal(t, structObjSrc.BB.B.Truncate(decimalPrecision).String(), structObjDst.BB.B.String())

	assert.Equal(t, structObjSrc.BBB.A.Truncate(decimalPrecision).String(), structObjDst.BBB.A.String())
	assert.Equal(t, structObjSrc.BBB.B.Truncate(decimalPrecision).String(), structObjDst.BBB.B.String())

	// will panic if passed a raw struct
	structObjSrc = structObj()
	fn := func() {
		defer func() {
			if err := recover(); err != nil {
				fmt.Println("===>panic as expected")
			} else {
				panic("should panic!!")
			}
		}()
		BatchTrunkDecimalPrecision(structObjSrc, decimalPrecision) // will panic if passed a raw struct
	}
	fn()
}

func TestBatchTrunkDecimalPrecisionSkipsUnsettable(t *testing.T) {
	t.Parallel()
	obj := struct {
		CreatedAt time.Time
		Nil       *decimal.Decimal
		hidden    decimal.Decimal
		Amount    decimal.Decimal
	}{CreatedAt: time.Now(), hidden: decimal.RequireFromString("1.239"), Amount: decimal.RequireFromString("1.239")}
	assert.NoError(t, BatchTrunkDecimalPrecision(&obj, 2))
	assert.Nil(t, obj.Nil)
	assert.Equal(t, "1.239", obj.hidden.String())
	assert.Equal(t, "1.23", obj.Amount.String())
}

type OrderA struct {
	ID        uint64 `json:"id" gorm:"primary_key"`
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime:milli;not null"`
	UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime:milli;not null"`
	Biz       string `json:"biz" gorm:"type:varchar(32);not null;uniqueIndex:uiq_biz_and_serial_no;comment:'业务线'"`                             // 业务线
	SerialNo  string `json:"serial_no" gorm:"type:varchar(64);not null;uniqueIndex:uiq_biz_and_serial_no;index:idx_serial_no;comment:'业务序列号'"` // 业务流水号
	// 业务订单ID
	OrderID string `json:"order_id" gorm:"type:varchar(64);not null;comment:'业务订单ID'"`
	// OrderStatus
	OrderStatus int32 `json:"order_status" gorm:"type:tinyint;not null;comment:'OrderStatus'"`
}

type OrderB struct {
	OrderA
}

func (b *OrderB) IndexDef() []IndexDef {
	return []IndexDef{
		{
			IndexType: IndexNormal,
			Columns:   []string{"order_id", "order_status"},
		},
		{
			IndexType: IndexUnique,
			Columns:   []string{"biz", "serial_no"},
		},
	}
}

type OrderC struct {
	OrderB
}

// TableName 表名
func (r *OrderC) TableName() string {
	return "order_c"
}

func Test_getIndexDef(t *testing.T) {
	t.Parallel()
	getIndexDef(&OrderA{})
	res := getIndexDef(&OrderB{})
	fmt.Println("res", gconv.Export(res))
}

func Test_migrateIndexDef(t *testing.T) {
	t.Parallel()
	log.InitLogger("beat", true, "DEBUG", "json", log.OnlyOutputStdout)

	db := NewMysqlDB(&DatabaseConf{
		Host:     "localhost:3306",
		Password: "123456",
		Database: "tests",
		User:     "root",
	})
	AutoMigrateWithPanic(db, true, &OrderA{})
	go func() {
		defer func() {
			if err := recover(); err != nil {
				fmt.Println("err", err)
			}
		}()
		AutoMigrateWithPanic(db, true, &OrderB{})
	}()
	AutoMigrateWithPanic(db, true, &OrderC{})
	time.Sleep(time.Second)
}
