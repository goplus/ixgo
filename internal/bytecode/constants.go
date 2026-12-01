package bytecode

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
)

// ExactString represents floats as ratios and complex values as sums.
func Constant(expr ast.Expr) (out constant.Value) {
	out = constant.MakeUnknown()
	defer func() {
		if recover() != nil {
			out = constant.MakeUnknown()
		}
	}()
	switch x := expr.(type) {
	case *ast.BasicLit:
		return constant.MakeFromLiteral(x.Value, x.Kind, 0)
	case *ast.Ident:
		if x.Name == "true" || x.Name == "false" {
			return constant.MakeBool(x.Name == "true")
		}
	case *ast.ParenExpr:
		return Constant(x.X)
	case *ast.UnaryExpr:
		if x.Op == token.ADD || x.Op == token.SUB {
			return constant.UnaryOp(x.Op, Constant(x.X), 0)
		}
	case *ast.BinaryExpr:
		switch x.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO:
			return constant.BinaryOp(Constant(x.X), x.Op, Constant(x.Y))
		}
	}
	return out
}

func ParseConstant(text string) (constant.Value, error) {
	expr, err := parser.ParseExpr(text)
	if err != nil {
		return nil, err
	}
	v := Constant(expr)
	if v.Kind() == constant.Unknown {
		return nil, fmt.Errorf("bytecode: invalid constant %q", text)
	}
	return v, nil
}
