package schema_test

import (
	"context"
	"reflect"
	"testing"

	"gorm.io/gorm/schema"
)

type numericSetModel struct {
	ID  uint
	I   int
	I8  int8
	I16 int16
	I32 int32
	I64 int64
	U   uint
	U8  uint8
	U16 uint16
	U32 uint32
	U64 uint64
	F32 float32
	F64 float64
}

func ptrptr[T any](v T) any { p := &v; return &p }

func TestFieldSetNumeric(t *testing.T) {
	s, err := schema.Parse(&numericSetModel{}, &schema.Cache{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}

	sources := map[string]any{
		"int": int(7), "int8": int8(7), "int16": int16(7), "int32": int32(7), "int64": int64(7),
		"uint": uint(7), "uint8": uint8(7), "uint16": uint16(7), "uint32": uint32(7), "uint64": uint64(7),
		"float32": float32(7), "float64": float64(7),
		"string": "7", "bytes": []byte("7"),
		"**int": ptrptr(int(7)), "**int8": ptrptr(int8(7)), "**int16": ptrptr(int16(7)), "**int32": ptrptr(int32(7)), "**int64": ptrptr(int64(7)),
		"**uint": ptrptr(uint(7)), "**uint8": ptrptr(uint8(7)), "**uint16": ptrptr(uint16(7)), "**uint32": ptrptr(uint32(7)), "**uint64": ptrptr(uint64(7)),
		"**float32": ptrptr(float32(7)), "**float64": ptrptr(float64(7)),
	}

	for _, name := range []string{"I", "I8", "I16", "I32", "I64", "U", "U8", "U16", "U32", "U64", "F32", "F64"} {
		field := s.LookUpField(name)
		for srcName, src := range sources {
			m := numericSetModel{}
			rv := reflect.ValueOf(&m).Elem()
			if err := field.Set(context.Background(), rv, src); err != nil {
				t.Errorf("%s <- %s: %v", name, srcName, err)
				continue
			}
			got := rv.FieldByName(name)
			var f float64
			switch got.Kind() {
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				f = float64(got.Int())
			case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
				f = float64(got.Uint())
			default:
				f = got.Float()
			}
			if f != 7 {
				t.Errorf("%s <- %s: got %v", name, srcName, f)
			}
		}

		// a nil inner pointer of the field's own family leaves the value untouched
		m := numericSetModel{}
		rv := reflect.ValueOf(&m).Elem()
		rv.FieldByName(name).Set(reflect.ValueOf(int64(3)).Convert(rv.FieldByName(name).Type()))
		var nilSrc any
		switch rv.FieldByName(name).Kind() {
		case reflect.Float32, reflect.Float64:
			var p *float64
			nilSrc = &p
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			var p *uint64
			nilSrc = &p
		default:
			var p *int64
			nilSrc = &p
		}
		if err := field.Set(context.Background(), rv, nilSrc); err != nil {
			t.Errorf("%s <- nil: %v", name, err)
		}
		if got := rv.FieldByName(name).Convert(reflect.TypeOf(float64(0))).Float(); got != 3 {
			t.Errorf("%s <- nil pointer: got %v, want unchanged 3", name, got)
		}

		if err := field.Set(context.Background(), rv, "not-a-number"); err == nil {
			t.Errorf("%s <- invalid string: want error", name)
		}
	}
}
