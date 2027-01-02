// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Annotations such as x: int = 5

package compile

import (
	"strings"

	"github.com/donseba/gpython/ast"
	"github.com/donseba/gpython/py"
	"github.com/donseba/gpython/vm"
)

// hasFutureAnnotations looks for from __future__ import annotations. With it the
// annotations are not evaluated, so they can use names that do not exist yet.
func hasFutureAnnotations(body []ast.Stmt) bool {
	for _, stmt := range body {
		if node, ok := stmt.(*ast.ImportFrom); ok && node.Module == "__future__" {
			for _, name := range node.Names {
				if name.Name == "annotations" {
					return true
				}
			}
		}
	}
	return false
}

// annotation puts the value of an annotation on the stack.
func (c *compiler) annotation(expr ast.Expr) {
	if c.textAnnotations {
		c.LoadConst(py.String(sourceOf(expr)))
		return
	}
	c.Expr(expr)
}

// setupAnnotations makes the dict __annotations__ of a module or class when it has
// variables with an annotation.
func (c *compiler) setupAnnotations(body []ast.Stmt) {
	found := false
	for _, stmt := range body {
		ast.Walk(stmt, func(node ast.Ast) bool {
			switch node.(type) {
			case *ast.FunctionDef, *ast.ClassDef, *ast.Lambda:
				return false
			case *ast.AnnAssign:
				found = true
			}
			return !found
		})
	}
	if found {
		c.OpArg(vm.BUILD_MAP, 0)
		c.OpName(vm.STORE_NAME, "__annotations__")
	}
}

// variableAnnotation remembers the annotation of a variable of a module or class. In a
// function it is not evaluated.
func (c *compiler) variableAnnotation(node *ast.AnnAssign) {
	if c.scopeType != compilerScopeModule && c.scopeType != compilerScopeClass {
		return
	}
	name, ok := node.Target.(*ast.Name)
	c.annotation(node.Annotation)
	if !ok {
		c.Op(vm.POP_TOP)
		return
	}
	c.OpName(vm.LOAD_NAME, "__annotations__")
	c.LoadConst(py.String(name.Id))
	c.Op(vm.STORE_SUBSCR)
}

var operators = map[ast.OperatorNumber]struct {
	text  string
	level int
}{
	ast.BitOr: {"|", 1}, ast.BitXor: {"^", 2}, ast.BitAnd: {"&", 3}, ast.LShift: {"<<", 4}, ast.RShift: {">>", 4},
	ast.Add: {"+", 5}, ast.Sub: {"-", 5},
	ast.Mult: {"*", 6}, ast.Div: {"/", 6}, ast.FloorDiv: {"//", 6}, ast.Modulo: {"%", 6}, ast.Pow: {"**", 7},
}

// sourceOf returns the source of an annotation, in the way that Python writes it.
func sourceOf(expr ast.Ast) string {
	list := func(exprs []ast.Expr) string {
		parts := make([]string, len(exprs))
		for i, e := range exprs {
			parts[i] = sourceOf(e)
		}
		return strings.Join(parts, ", ")
	}
	constant := func(v py.Object) string {
		text, err := py.ReprAsString(v)
		if err != nil {
			panic(err)
		}
		return text
	}
	switch e := expr.(type) {
	case *ast.Name:
		return string(e.Id)
	case *ast.NameConstant:
		return constant(e.Value)
	case *ast.Str:
		return constant(e.S)
	case *ast.Bytes:
		return constant(e.S)
	case *ast.Num:
		return constant(e.N)
	case *ast.Ellipsis:
		return "..."
	case *ast.Attribute:
		return sourceOf(e.Value) + "." + string(e.Attr)
	case *ast.Subscript:
		return sourceOf(e.Value) + "[" + sourceOf(e.Slice) + "]"
	case *ast.Index:
		if tuple, ok := e.Value.(*ast.Tuple); ok && len(tuple.Elts) > 1 {
			return list(tuple.Elts)
		}
		return sourceOf(e.Value)
	case *ast.Slice:
		part := func(e ast.Expr) string {
			if e == nil {
				return ""
			}
			return sourceOf(e)
		}
		text := part(e.Lower) + ":" + part(e.Upper)
		if e.Step != nil {
			text += ":" + sourceOf(e.Step)
		}
		return text
	case *ast.List:
		return "[" + list(e.Elts) + "]"
	case *ast.Tuple:
		if len(e.Elts) == 1 {
			return "(" + list(e.Elts) + ",)"
		}
		return "(" + list(e.Elts) + ")"
	case *ast.Starred:
		return "*" + sourceOf(e.Value)
	case *ast.BinOp:
		operator := operators[e.Op]
		left, right := sourceOf(e.Left), sourceOf(e.Right)
		if inner, ok := e.Left.(*ast.BinOp); ok && operators[inner.Op].level < operator.level {
			left = "(" + left + ")"
		}
		if inner, ok := e.Right.(*ast.BinOp); ok && operators[inner.Op].level <= operator.level {
			right = "(" + right + ")"
		}
		return left + " " + operator.text + " " + right
	case *ast.UnaryOp:
		operator := map[ast.UnaryOpNumber]string{ast.Invert: "~", ast.Not: "not ", ast.UAdd: "+", ast.USub: "-"}[e.Op]
		return operator + sourceOf(e.Operand)
	case *ast.Call:
		args := list(e.Args)
		for _, keyword := range e.Keywords {
			if args != "" {
				args += ", "
			}
			args += string(keyword.Arg) + "=" + sourceOf(keyword.Value)
		}
		return sourceOf(e.Func) + "(" + args + ")"
	}
	return ast.Dump(expr)
}
