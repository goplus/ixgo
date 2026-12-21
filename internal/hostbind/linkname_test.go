package hostbind

import (
	"reflect"
	"testing"
)

type linkSourceCoro struct{}
type linkTargetCoro struct{}

func TestAdaptLinkCallAllowsOpaquePrivateTypes(t *testing.T) {
	var callbackSawValue bool
	source := reflect.ValueOf(func(fn func(*linkSourceCoro)) *linkSourceCoro {
		value := new(linkSourceCoro)
		fn(value)
		callbackSawValue = true
		return value
	})
	want := reflect.TypeFor[func(func(*linkTargetCoro)) *linkTargetCoro]()
	adapted, err := AdaptLinkCall(source, want, "iter@patch.newcoro->runtime.newcoro")
	if err != nil {
		t.Fatal(err)
	}
	got := adapted.Call([]reflect.Value{reflect.ValueOf(func(*linkTargetCoro) {})})[0]
	if !callbackSawValue {
		t.Fatal("opaque callback was not invoked")
	}
	if got.Type() != reflect.TypeFor[*linkTargetCoro]() || got.IsNil() {
		t.Fatalf("result = %v, want non-nil *linkTargetCoro", got)
	}
}

func TestAdaptLinkCallStillChecksArity(t *testing.T) {
	source := reflect.ValueOf(func(*linkSourceCoro) {})
	want := reflect.TypeFor[func(*linkTargetCoro, int)]()
	if _, err := AdaptLinkCall(source, want, "runtime.newcoro"); err == nil {
		t.Fatal("AdaptLinkCall accepted incompatible arity")
	}
}
