// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package parse

import (
	q "text/template/parse"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("text/template/parse", map[string]reg.DirectCallAdapter{
		"(*ActionNode).Copy":        method_ptr_ActionNode_Copy,
		"(*ActionNode).String":      method_ptr_ActionNode_String,
		"(*BoolNode).Copy":          method_ptr_BoolNode_Copy,
		"(*BoolNode).String":        method_ptr_BoolNode_String,
		"(*BranchNode).Copy":        method_ptr_BranchNode_Copy,
		"(*BranchNode).String":      method_ptr_BranchNode_String,
		"(*BreakNode).Copy":         method_ptr_BreakNode_Copy,
		"(*BreakNode).String":       method_ptr_BreakNode_String,
		"(*ChainNode).Add":          method_ptr_ChainNode_Add,
		"(*ChainNode).Copy":         method_ptr_ChainNode_Copy,
		"(*ChainNode).String":       method_ptr_ChainNode_String,
		"(*CommandNode).Copy":       method_ptr_CommandNode_Copy,
		"(*CommandNode).String":     method_ptr_CommandNode_String,
		"(*CommentNode).Copy":       method_ptr_CommentNode_Copy,
		"(*CommentNode).String":     method_ptr_CommentNode_String,
		"(*ContinueNode).Copy":      method_ptr_ContinueNode_Copy,
		"(*ContinueNode).String":    method_ptr_ContinueNode_String,
		"(*DotNode).Copy":           method_ptr_DotNode_Copy,
		"(*DotNode).String":         method_ptr_DotNode_String,
		"(*DotNode).Type":           method_ptr_DotNode_Type,
		"(*FieldNode).Copy":         method_ptr_FieldNode_Copy,
		"(*FieldNode).String":       method_ptr_FieldNode_String,
		"(*IdentifierNode).Copy":    method_ptr_IdentifierNode_Copy,
		"(*IdentifierNode).SetPos":  method_ptr_IdentifierNode_SetPos,
		"(*IdentifierNode).SetTree": method_ptr_IdentifierNode_SetTree,
		"(*IdentifierNode).String":  method_ptr_IdentifierNode_String,
		"(*IfNode).Copy":            method_ptr_IfNode_Copy,
		"(*ListNode).Copy":          method_ptr_ListNode_Copy,
		"(*ListNode).CopyList":      method_ptr_ListNode_CopyList,
		"(*ListNode).String":        method_ptr_ListNode_String,
		"(*NilNode).Copy":           method_ptr_NilNode_Copy,
		"(*NilNode).String":         method_ptr_NilNode_String,
		"(*NilNode).Type":           method_ptr_NilNode_Type,
		"(*NodeType).Type":          method_ptr_NodeType_Type,
		"(*NumberNode).Copy":        method_ptr_NumberNode_Copy,
		"(*NumberNode).String":      method_ptr_NumberNode_String,
		"(*PipeNode).Copy":          method_ptr_PipeNode_Copy,
		"(*PipeNode).CopyPipe":      method_ptr_PipeNode_CopyPipe,
		"(*PipeNode).String":        method_ptr_PipeNode_String,
		"(*Pos).Position":           method_ptr_Pos_Position,
		"(*RangeNode).Copy":         method_ptr_RangeNode_Copy,
		"(*StringNode).Copy":        method_ptr_StringNode_Copy,
		"(*StringNode).String":      method_ptr_StringNode_String,
		"(*TemplateNode).Copy":      method_ptr_TemplateNode_Copy,
		"(*TemplateNode).String":    method_ptr_TemplateNode_String,
		"(*TextNode).Copy":          method_ptr_TextNode_Copy,
		"(*TextNode).String":        method_ptr_TextNode_String,
		"(*Tree).Copy":              method_ptr_Tree_Copy,
		"(*VariableNode).Copy":      method_ptr_VariableNode_Copy,
		"(*VariableNode).String":    method_ptr_VariableNode_String,
		"(*WithNode).Copy":          method_ptr_WithNode_Copy,
		"(NodeType).Type":           method_NodeType_Type,
		"(Pos).Position":            method_Pos_Position,
		"IsEmptyTree":               func_IsEmptyTree,
		"New":                       func_New,
		"NewIdentifier":             func_NewIdentifier,
	})
}

func method_ptr_ActionNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ActionNode).Copy(reg.DirectCallArg[*q.ActionNode](ctx, 0)))
}

func method_ptr_ActionNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ActionNode).String(reg.DirectCallArg[*q.ActionNode](ctx, 0)))
}

func method_ptr_BoolNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BoolNode).Copy(reg.DirectCallArg[*q.BoolNode](ctx, 0)))
}

func method_ptr_BoolNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BoolNode).String(reg.DirectCallArg[*q.BoolNode](ctx, 0)))
}

func method_ptr_BranchNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BranchNode).Copy(reg.DirectCallArg[*q.BranchNode](ctx, 0)))
}

func method_ptr_BranchNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BranchNode).String(reg.DirectCallArg[*q.BranchNode](ctx, 0)))
}

func method_ptr_BreakNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BreakNode).Copy(reg.DirectCallArg[*q.BreakNode](ctx, 0)))
}

func method_ptr_BreakNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BreakNode).String(reg.DirectCallArg[*q.BreakNode](ctx, 0)))
}

func method_ptr_ChainNode_Add(ctx reg.DirectCallContext) {
	(*q.ChainNode).Add(reg.DirectCallArg[*q.ChainNode](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_ChainNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ChainNode).Copy(reg.DirectCallArg[*q.ChainNode](ctx, 0)))
}

func method_ptr_ChainNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ChainNode).String(reg.DirectCallArg[*q.ChainNode](ctx, 0)))
}

func method_ptr_CommandNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommandNode).Copy(reg.DirectCallArg[*q.CommandNode](ctx, 0)))
}

func method_ptr_CommandNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommandNode).String(reg.DirectCallArg[*q.CommandNode](ctx, 0)))
}

func method_ptr_CommentNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommentNode).Copy(reg.DirectCallArg[*q.CommentNode](ctx, 0)))
}

func method_ptr_CommentNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommentNode).String(reg.DirectCallArg[*q.CommentNode](ctx, 0)))
}

func method_ptr_ContinueNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ContinueNode).Copy(reg.DirectCallArg[*q.ContinueNode](ctx, 0)))
}

func method_ptr_ContinueNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ContinueNode).String(reg.DirectCallArg[*q.ContinueNode](ctx, 0)))
}

func method_ptr_DotNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DotNode).Copy(reg.DirectCallArg[*q.DotNode](ctx, 0)))
}

func method_ptr_DotNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DotNode).String(reg.DirectCallArg[*q.DotNode](ctx, 0)))
}

func method_ptr_DotNode_Type(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DotNode).Type(reg.DirectCallArg[*q.DotNode](ctx, 0)))
}

func method_ptr_FieldNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FieldNode).Copy(reg.DirectCallArg[*q.FieldNode](ctx, 0)))
}

func method_ptr_FieldNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FieldNode).String(reg.DirectCallArg[*q.FieldNode](ctx, 0)))
}

func method_ptr_IdentifierNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IdentifierNode).Copy(reg.DirectCallArg[*q.IdentifierNode](ctx, 0)))
}

func method_ptr_IdentifierNode_SetPos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IdentifierNode).SetPos(reg.DirectCallArg[*q.IdentifierNode](ctx, 0), reg.DirectCallArg[q.Pos](ctx, 1)))
}

func method_ptr_IdentifierNode_SetTree(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IdentifierNode).SetTree(reg.DirectCallArg[*q.IdentifierNode](ctx, 0), reg.DirectCallArg[*q.Tree](ctx, 1)))
}

func method_ptr_IdentifierNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IdentifierNode).String(reg.DirectCallArg[*q.IdentifierNode](ctx, 0)))
}

func method_ptr_IfNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IfNode).Copy(reg.DirectCallArg[*q.IfNode](ctx, 0)))
}

func func_IsEmptyTree(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsEmptyTree(reg.DirectCallArg[q.Node](ctx, 0)))
}

func method_ptr_ListNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ListNode).Copy(reg.DirectCallArg[*q.ListNode](ctx, 0)))
}

func method_ptr_ListNode_CopyList(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ListNode).CopyList(reg.DirectCallArg[*q.ListNode](ctx, 0)))
}

func method_ptr_ListNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ListNode).String(reg.DirectCallArg[*q.ListNode](ctx, 0)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[[]map[string]any](ctx, 1)...))
}

func func_NewIdentifier(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewIdentifier(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_NilNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NilNode).Copy(reg.DirectCallArg[*q.NilNode](ctx, 0)))
}

func method_ptr_NilNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NilNode).String(reg.DirectCallArg[*q.NilNode](ctx, 0)))
}

func method_ptr_NilNode_Type(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NilNode).Type(reg.DirectCallArg[*q.NilNode](ctx, 0)))
}

func method_NodeType_Type(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NodeType.Type(reg.DirectCallArg[q.NodeType](ctx, 0)))
}

func method_ptr_NodeType_Type(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NodeType).Type(reg.DirectCallArg[*q.NodeType](ctx, 0)))
}

func method_ptr_NumberNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NumberNode).Copy(reg.DirectCallArg[*q.NumberNode](ctx, 0)))
}

func method_ptr_NumberNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NumberNode).String(reg.DirectCallArg[*q.NumberNode](ctx, 0)))
}

func method_ptr_PipeNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PipeNode).Copy(reg.DirectCallArg[*q.PipeNode](ctx, 0)))
}

func method_ptr_PipeNode_CopyPipe(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PipeNode).CopyPipe(reg.DirectCallArg[*q.PipeNode](ctx, 0)))
}

func method_ptr_PipeNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PipeNode).String(reg.DirectCallArg[*q.PipeNode](ctx, 0)))
}

func method_Pos_Position(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pos.Position(reg.DirectCallArg[q.Pos](ctx, 0)))
}

func method_ptr_Pos_Position(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pos).Position(reg.DirectCallArg[*q.Pos](ctx, 0)))
}

func method_ptr_RangeNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RangeNode).Copy(reg.DirectCallArg[*q.RangeNode](ctx, 0)))
}

func method_ptr_StringNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StringNode).Copy(reg.DirectCallArg[*q.StringNode](ctx, 0)))
}

func method_ptr_StringNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StringNode).String(reg.DirectCallArg[*q.StringNode](ctx, 0)))
}

func method_ptr_TemplateNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TemplateNode).Copy(reg.DirectCallArg[*q.TemplateNode](ctx, 0)))
}

func method_ptr_TemplateNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TemplateNode).String(reg.DirectCallArg[*q.TemplateNode](ctx, 0)))
}

func method_ptr_TextNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TextNode).Copy(reg.DirectCallArg[*q.TextNode](ctx, 0)))
}

func method_ptr_TextNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TextNode).String(reg.DirectCallArg[*q.TextNode](ctx, 0)))
}

func method_ptr_Tree_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tree).Copy(reg.DirectCallArg[*q.Tree](ctx, 0)))
}

func method_ptr_VariableNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.VariableNode).Copy(reg.DirectCallArg[*q.VariableNode](ctx, 0)))
}

func method_ptr_VariableNode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.VariableNode).String(reg.DirectCallArg[*q.VariableNode](ctx, 0)))
}

func method_ptr_WithNode_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.WithNode).Copy(reg.DirectCallArg[*q.WithNode](ctx, 0)))
}
