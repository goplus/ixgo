package bytecode

import (
	"fmt"
	"go/constant"
	"go/types"
)

// EncodeDebugObject preserves declaration identity using the supplied type ID.
func EncodeDebugObject(obj types.Object, id TypeID) (DebugObject, error) {
	if obj == nil {
		return DebugObject{}, nil
	}
	out := DebugObject{Name: obj.Name(), Pos: obj.Pos(), Type: id}
	if pkg := obj.Pkg(); pkg != nil {
		out.PackagePath, out.PackageName = pkg.Path(), pkg.Name()
	}
	switch obj := obj.(type) {
	case *types.Func:
		out.Kind = DebugObjectFunc
	case *types.Builtin:
		out.Kind = DebugObjectBuiltin
	case *types.Var:
		out.Kind = DebugObjectVar
	case *types.Const:
		out.Kind = DebugObjectConst
		if obj.Val().Kind() == constant.Unknown {
			return out, fmt.Errorf("bytecode: unsupported unknown debug constant")
		}
		out.Constant = obj.Val().ExactString()
	default:
		return out, fmt.Errorf("bytecode: unsupported debug object %T", obj)
	}
	return out, nil
}

// DecodeDebugObject restores a declaration using an already reconstructed type.
func DecodeDebugObject(obj DebugObject, typ types.Type) (types.Object, error) {
	if obj.Kind == DebugObjectNone {
		return nil, nil
	}
	var pkg *types.Package
	if obj.PackagePath != "" {
		pkg = types.NewPackage(obj.PackagePath, obj.PackageName)
	}
	switch obj.Kind {
	case DebugObjectFunc:
		sig, ok := typ.(*types.Signature)
		if !ok {
			return nil, fmt.Errorf("bytecode: invalid debug function signature")
		}
		return types.NewFunc(obj.Pos, pkg, obj.Name, sig), nil
	case DebugObjectBuiltin:
		if builtin, ok := types.Universe.Lookup(obj.Name).(*types.Builtin); ok {
			return builtin, nil
		}
		if builtin, ok := types.Unsafe.Scope().Lookup(obj.Name).(*types.Builtin); ok {
			return builtin, nil
		}
		return nil, fmt.Errorf("bytecode: unknown debug builtin %q", obj.Name)
	case DebugObjectVar:
		return types.NewVar(obj.Pos, pkg, obj.Name, typ), nil
	case DebugObjectConst:
		v, err := ParseConstant(obj.Constant)
		if err != nil {
			return nil, fmt.Errorf("bytecode: invalid debug constant %q", obj.Constant)
		}
		return types.NewConst(obj.Pos, pkg, obj.Name, typ, v), nil
	default:
		return nil, fmt.Errorf("bytecode: unknown debug object kind %q", obj.Kind)
	}
}
