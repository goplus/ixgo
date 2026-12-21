package hostbind

import (
	"reflect"
	"strings"
	"testing"
)

func TestLookupExternalMethodRejectsInvalidOverride(t *testing.T) {
	typ := reflect.TypeOf((*strings.Reader)(nil))
	for _, tc := range []struct {
		name string
		fn   any
	}{
		{"no_params", func() int { return 1 }},
		{"wrong_receiver", func(int) int { return 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("LookupExternalMethod did not panic")
				}
			}()
			lookup := func(string) (reflect.Value, bool) { return reflect.ValueOf(tc.fn), true }
			LookupExternalMethod(typ, "Len", lookup)
		})
	}
}
