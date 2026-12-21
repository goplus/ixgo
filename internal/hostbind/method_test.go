package hostbind

import (
	"reflect"
	"strings"
	"testing"
)

func TestLookupExternalMethodRejectsInvalidOverride(t *testing.T) {
	typ := reflect.TypeOf((*strings.Reader)(nil))
	for _, fn := range []any{
		func() int { return 1 },
		func(int) int { return 1 },
	} {
		t.Run("invalid", func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("LookupExternalMethod did not panic")
				}
			}()
			lookup := func(string) (reflect.Value, bool) { return reflect.ValueOf(fn), true }
			LookupExternalMethod(typ, "Len", lookup)
		})
	}
}
