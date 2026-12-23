package bytecodeexec

import (
	"math"
	"reflect"
	"testing"
)

func TestConvertFloatToInt(t *testing.T) {
	for _, tc := range []struct {
		x      float64
		target reflect.Type
		want   any
	}{
		{12.9, reflect.TypeFor[int](), 12},
		{12.9, reflect.TypeFor[int8](), int8(12)},
		{200, reflect.TypeFor[int8](), int8(127)},
		{-300, reflect.TypeFor[int8](), int8(-128)},
		{1e20, reflect.TypeFor[int64](), int64(math.MaxInt64)},
		{-1e20, reflect.TypeFor[int64](), int64(math.MinInt64)},
		{12.9, reflect.TypeFor[uint8](), uint8(12)},
		{-1, reflect.TypeFor[uint8](), uint8(255)},
		{300, reflect.TypeFor[uint8](), uint8(255)},
		{100.5, reflect.TypeFor[uint64](), uint64(100)},
		{-1, reflect.TypeFor[uint64](), uint64(math.MaxUint64)},
		{1e20, reflect.TypeFor[uint64](), uint64(math.MaxUint64)},
		{100.5, reflect.TypeFor[uintptr](), uintptr(100)},
	} {
		got, ok := convertFloatToInt(reflect.ValueOf(tc.x), tc.target)
		if !ok || got != tc.want {
			t.Errorf("convertFloatToInt(%v, %v) = %v, %t; want %v", tc.x, tc.target, got, ok, tc.want)
		}
	}
	if got, ok := convertFloatToInt(reflect.ValueOf(float32(12.9)), reflect.TypeFor[int]()); !ok || got != 12 {
		t.Errorf("float32 conversion = %v, %t; want 12", got, ok)
	}
	if got, ok := convertFloatToInt(reflect.ValueOf(1.0), reflect.TypeFor[string]()); ok || got != nil {
		t.Errorf("conversion to string = %v, %t; want nil, false", got, ok)
	}
}
