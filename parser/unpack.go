// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Helpers of the grammar for *a and **a, := and annotations of variables

package parser

import (
	"github.com/donseba/gpython/ast"
	"github.com/donseba/gpython/py"
)

// addArgument adds an argument to those of a call. A *a is a Starred in Args and a
// **a is a Keyword without a name.
func addArgument(yylex yyLexer, call, argument *ast.Call) *ast.Call {
	unpacked := false
	for _, keyword := range call.Keywords {
		unpacked = unpacked || keyword.Arg == ""
	}
	for _, arg := range argument.Args {
		_, starred := arg.(*ast.Starred)
		switch {
		case starred && unpacked:
			yylex.(*yyLex).errorAt(posOf(arg), "iterable argument unpacking follows keyword argument unpacking")
		case !starred && unpacked:
			yylex.(*yyLex).errorAt(posOf(arg), "positional argument follows keyword argument unpacking")
		case !starred && len(call.Keywords) > 0:
			yylex.(*yyLex).errorAt(posOf(arg), "positional argument follows keyword argument")
		}
	}
	call.Args = append(call.Args, argument.Args...)
	call.Keywords = append(call.Keywords, argument.Keywords...)
	return call
}

// starArguments moves one *a after the other positional arguments to Starargs, and one
// **a after the keywords to Kwargs. In other calls they stay in Args and Keywords.
func starArguments(call *ast.Call) *ast.Call {
	stars := 0
	for _, arg := range call.Args {
		if _, ok := arg.(*ast.Starred); ok {
			stars++
		}
	}
	unpacked := 0
	for _, keyword := range call.Keywords {
		if keyword.Arg == "" {
			unpacked++
		}
	}
	if last := len(call.Args) - 1; stars == 1 {
		if starred, ok := call.Args[last].(*ast.Starred); ok {
			call.Starargs = starred.Value
			call.Args = call.Args[:last]
		}
	}
	if last := len(call.Keywords) - 1; unpacked == 1 && call.Keywords[last].Arg == "" {
		call.Kwargs = call.Keywords[last].Value
		call.Keywords = call.Keywords[:last]
	}
	if len(call.Args) == 0 {
		call.Args = nil
	}
	if len(call.Keywords) == 0 {
		call.Keywords = nil
	}
	return call
}

// checkElement refuses [*a for a in b]
func checkElement(yylex yyLexer, element ast.Expr) {
	if _, ok := element.(*ast.Starred); ok {
		yylex.(*yyLex).errorAt(posOf(element), "iterable unpacking cannot be used in comprehension")
	}
}

// namedExpr makes the node of target := value
func namedExpr(yylex yyLexer, pos ast.Pos, target, value ast.Expr) ast.Expr {
	name, ok := target.(*ast.Name)
	if !ok {
		yylex.(*yyLex).errorAt(posOf(target), "cannot use assignment expressions with %s", exprName(target))
		return value
	}
	name.Ctx = ast.Store
	return &ast.NamedExpr{ExprBase: ast.ExprBase{Pos: pos}, Target: name, Value: value}
}

// annotated makes the node of target: annotation = value. The value can be nil.
func annotated(yylex yyLexer, pos ast.Pos, target, annotation, value ast.Expr) ast.Stmt {
	switch target.(type) {
	case *ast.Name, *ast.Attribute, *ast.Subscript:
		setCtx(yylex, target, ast.Store)
	case *ast.Tuple, *ast.List:
		yylex.(*yyLex).errorAt(posOf(target), "only single target (not %s) can be annotated", exprName(target))
	default:
		yylex.(*yyLex).errorAt(posOf(target), "illegal target for annotation")
	}
	return &ast.AnnAssign{StmtBase: ast.StmtBase{Pos: pos}, Target: target, Annotation: annotation, Value: value}
}

// posOf returns where an expression starts. Calls etc. have the position of their last part.
func posOf(node ast.Ast) ast.Pos {
	switch x := node.(type) {
	case *ast.Call:
		if x.Func != nil {
			return posOf(x.Func)
		}
	case *ast.Attribute:
		return posOf(x.Value)
	case *ast.Subscript:
		return posOf(x.Value)
	}
	return ast.Pos{Lineno: node.GetLineno(), ColOffset: node.GetColOffset()}
}

// exprName returns what an expression is, for an error.
func exprName(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Attribute:
		return "attribute"
	case *ast.Subscript:
		return "subscript"
	case *ast.Starred:
		return "starred"
	case *ast.Name:
		return "name"
	case *ast.List:
		return "list"
	case *ast.Tuple:
		return "tuple"
	case *ast.Lambda:
		return "lambda"
	case *ast.Call:
		if f, ok := x.Func.(*ast.Attribute); ok && f.Attr == "format" {
			if _, ok := f.Value.(*ast.Str); ok {
				return "f-string expression" // see fString.expr
			}
		}
		return "function call"
	case *ast.BoolOp, *ast.BinOp, *ast.UnaryOp:
		return "expression"
	case *ast.GeneratorExp:
		return "generator expression"
	case *ast.Await:
		return "await expression"
	case *ast.Yield, *ast.YieldFrom:
		return "yield expression"
	case *ast.ListComp:
		return "list comprehension"
	case *ast.SetComp:
		return "set comprehension"
	case *ast.DictComp:
		return "dict comprehension"
	case *ast.Dict:
		return "dict literal"
	case *ast.Set:
		return "set display"
	case *ast.NameConstant:
		switch x.Value {
		case py.True:
			return "True"
		case py.False:
			return "False"
		}
		return "None"
	case *ast.Ellipsis:
		return "ellipsis"
	case *ast.Compare:
		return "comparison"
	case *ast.IfExp:
		return "conditional expression"
	case *ast.NamedExpr:
		return "named expression"
	}
	return "literal"
}

// setContext sets the context of a target of an assignment or del. With hint the error says
// that == can be what is meant.
func setContext(yylex yyLexer, expr ast.Expr, ctx ast.ExprContext, hint bool) {
	switch x := expr.(type) {
	case *ast.Tuple:
		x.Ctx = ctx
		setCtxs(yylex, x.Elts, ctx)
		return
	case *ast.List:
		x.Ctx = ctx
		setCtxs(yylex, x.Elts, ctx)
		return
	case *ast.Starred:
		if ctx != ast.Del {
			x.Ctx = ctx
			setContext(yylex, x.Value, ctx, false)
			return
		}
	case ast.SetCtxer:
		x.SetCtx(ctx)
		return
	}
	action, end := "assign to", ""
	if ctx == ast.Del {
		action = "delete"
	}
	if hint {
		end = " here. Maybe you meant '==' instead of '='?"
	}
	yylex.(*yyLex).errorAt(posOf(expr), "cannot %s %s%s", action, exprName(expr), end)
}

// setTargets sets the context of the targets of an assignment.
func setTargets(yylex yyLexer, targets []ast.Expr, value ast.Expr) {
	hint := len(targets) == 1
	switch x := value.(type) {
	case *ast.Lambda, *ast.Yield, *ast.YieldFrom, *ast.Starred:
		hint = false
	case *ast.UnaryOp:
		hint = hint && x.Op != ast.Not
	}
	for _, target := range targets {
		switch x := target.(type) {
		case *ast.BoolOp, *ast.Compare, *ast.IfExp, *ast.Lambda, *ast.NameConstant, *ast.GeneratorExp:
			setContext(yylex, target, ast.Store, false)
		case *ast.UnaryOp:
			setContext(yylex, target, ast.Store, hint && x.Op != ast.Not)
		default:
			setContext(yylex, target, ast.Store, hint)
		}
	}
}

// setAugmented sets the context of the target of += etc.
func setAugmented(yylex yyLexer, target ast.Expr) {
	switch target.(type) {
	case *ast.Name, *ast.Attribute, *ast.Subscript:
		setCtx(yylex, target, ast.Store)
	default:
		yylex.(*yyLex).errorAt(posOf(target), "'%s' is an illegal expression for augmented assignment", exprName(target))
	}
}

// keywordError is for a call such as f(a.b=1).
func keywordError(yylex yyLexer, name ast.Expr) {
	if _, ok := name.(*ast.NameConstant); ok {
		yylex.(*yyLex).errorAt(posOf(name), "cannot assign to %s", exprName(name))
		return
	}
	yylex.(*yyLex).errorAt(posOf(name), "expression cannot contain assignment, perhaps you meant \"==\"?")
}

// checkGenerators refuses f(x for x in y, 1). A generator in its own brackets starts before
// its first expression.
func checkGenerators(yylex yyLexer, call *ast.Call, comma bool) {
	if len(call.Args)+len(call.Keywords) < 2 && !comma {
		return
	}
	for _, arg := range call.Args {
		if x, ok := arg.(*ast.GeneratorExp); ok && posOf(x) == posOf(x.Elt) {
			yylex.(*yyLex).errorAt(posOf(x), "Generator expression must be parenthesized")
		}
	}
}

// slashArg is the / in def f(a, /, b) while the parameters are read.
const slashArg = "/"

// takeSlash takes the / out of the parameters of a function.
func takeSlash(yylex yyLexer, args *ast.Arguments) {
	lex := yylex.(*yyLex)
	var rest []*ast.Arg
	slashes := 0
	for i, arg := range args.Args {
		switch {
		case arg.Arg != slashArg:
			rest = append(rest, arg)
		case i == 0:
			lex.errorAt(arg.Pos, "at least one argument must precede /")
			return
		case slashes > 0:
			lex.errorAt(arg.Pos, "/ may appear only once")
			return
		default:
			slashes++
			args.Posonly = i
		}
	}
	for _, arg := range args.Kwonlyargs {
		if arg.Arg == slashArg {
			lex.errorAt(arg.Pos, "/ must be ahead of *")
			return
		}
	}
	if slashes > 0 {
		args.Args = rest
	}
}

// checkStar refuses def f(*) without a name after the star.
func checkStar(yylex yyLexer, args *ast.Arguments, pos ast.Pos) {
	if args.Vararg == nil && len(args.Kwonlyargs) == 0 {
		yylex.(*yyLex).errorAt(pos, "named arguments must follow bare *")
	}
}
