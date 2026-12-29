package bytecodebind

import (
	"fmt"
	"go/token"
	"reflect"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

func bindCollection(d *bytecodeexec.Instruction, a bc.Aux, rt func(bc.TypeID) (reflect.Type, error), valid func(obj.Register) bool) error {
	invalid := func() error { return fmt.Errorf("invalid collection operands") }
	if d.Op != obj.OpSend && d.Op != obj.OpMapUpdate && !valid(d.Result) {
		return invalid()
	}

	var typeID bc.TypeID
	var kind reflect.Kind
	switch d.Op {
	case obj.OpMakeChan:
		typeID, kind = a.Target, reflect.Chan
		if len(d.Args) != 1 {
			return invalid()
		}
	case obj.OpMakeMap:
		typeID, kind = a.Target, reflect.Map
		if len(d.Args) > 1 {
			return invalid()
		}
		if len(d.Args) == 1 && d.Args[0] == -1 {
			d.Args = nil
		}
	case obj.OpMakeSlice:
		typeID, kind = a.Target, reflect.Slice
		if len(d.Args) != 2 {
			return invalid()
		}
	case obj.OpLookup:
		typeID = a.Source
		d.Args = []obj.Register{a.RuntimeSource, a.RuntimeKey}
		if a.CommaOk() {
			d.Flags |= bytecodeexec.CollectionCommaOK
		}
	case obj.OpRange:
		typeID = a.Source
		if len(d.Args) != 1 {
			return invalid()
		}
	case obj.OpNext:
		if len(d.Args) != 1 {
			return invalid()
		}
		if a.IsString() {
			d.Flags |= bytecodeexec.CollectionStringIter
		}
	case obj.OpSelect:
		return bindCollectionSelect(d, a, rt, valid)
	case obj.OpSend:
		typeID, kind = a.Chan, reflect.Chan
		d.Args = []obj.Register{a.RuntimeChan, a.RuntimeValue}
	case obj.OpMapUpdate:
		typeID, kind = a.Map, reflect.Map
		if len(d.Args) != 3 {
			return invalid()
		}
	case obj.OpUnOp:
		if a.Op != token.ARROW || len(d.Args) != 1 {
			return invalid()
		}
		typeID, kind = a.Type, reflect.Chan
		d.Token = token.ARROW
		if a.CommaOk() {
			d.Flags |= bytecodeexec.CollectionCommaOK
		}
	default:
		return invalid()
	}
	for _, r := range d.Args {
		if !valid(r) {
			return invalid()
		}
	}
	if d.Op == obj.OpNext {
		return nil
	}
	t, err := rt(typeID)
	if err != nil {
		return err
	}
	if t == nil || (kind != reflect.Invalid && t.Kind() != kind) {
		return invalid()
	}
	switch d.Op {
	case obj.OpLookup, obj.OpRange:
		if t.Kind() != reflect.Map && (t.Kind() != reflect.String || a.CommaOk()) {
			return invalid()
		}
	case obj.OpSend:
		if t.ChanDir() == reflect.RecvDir {
			return invalid()
		}
	case obj.OpUnOp:
		if t.ChanDir() == reflect.SendDir {
			return invalid()
		}
	}
	d.Type = t
	if d.Op == obj.OpLookup && t == reflect.TypeFor[map[int]int]() {
		d.Flags |= bytecodeexec.CollectionIntMapLookup
	}
	if d.Op == obj.OpRange && t.Kind() == reflect.Map {
		d.KeyBox = bytecodeexec.BindReflectBox(t.Key())
		d.ElemBox = bytecodeexec.BindReflectBox(t.Elem())
	}
	return nil
}

func bindCollectionSelect(d *bytecodeexec.Instruction, a bc.Aux, rt func(bc.TypeID) (reflect.Type, error), valid func(obj.Register) bool) error {
	n := len(a.States)
	if !a.Blocking() {
		n++ // reflect.Select also counts the default case.
	} else {
		d.Flags |= bytecodeexec.CollectionBlocking
	}
	if n > 65536 || len(d.Args) != 2*len(a.States) {
		return fmt.Errorf("invalid select operand count")
	}
	d.SelectDirs = make([]reflect.SelectDir, len(a.States))
	for i, state := range a.States {
		ch, send := d.Args[2*i], d.Args[2*i+1]
		if !valid(ch) {
			return fmt.Errorf("invalid select channel register")
		}
		t, err := rt(state.Chan)
		if err != nil {
			return err
		}
		if t == nil || t.Kind() != reflect.Chan {
			return fmt.Errorf("invalid select channel type")
		}
		switch state.Dir {
		case reflect.SelectSend:
			if t.ChanDir() == reflect.RecvDir || state.Send == 0 || !valid(send) {
				return fmt.Errorf("invalid select send case")
			}
		case reflect.SelectRecv:
			if t.ChanDir() == reflect.SendDir || state.Send != 0 || send != -1 {
				return fmt.Errorf("invalid select receive case")
			}
			d.Index++ // Number of receive values in the result tuple.
		default:
			return fmt.Errorf("invalid select direction %d", state.Dir)
		}
		d.SelectDirs[i] = state.Dir
	}
	return nil
}
