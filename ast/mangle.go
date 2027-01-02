// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ast

import "strings"

// Mangled returns what a private name such as __x is called in a class: _Class__x.
func Mangled(class, name string) string {
	if !strings.HasPrefix(name, "__") || strings.HasSuffix(name, "__") || strings.Contains(name, ".") {
		return name
	}
	class = strings.TrimLeft(class, "_")
	if class == "" {
		return name
	}
	return "_" + class + name
}

// StoredName returns the variable in which the function is stored.
func (o *FunctionDef) StoredName() Identifier {
	if o.private != "" {
		return o.private
	}
	return o.Name
}

// StoredName returns the variable in which the class is stored.
func (o *ClassDef) StoredName() Identifier {
	if o.private != "" {
		return o.private
	}
	return o.Name
}

// Mangle changes the private names in the classes of a program.
func Mangle(tree Ast) {
	mangle(tree, "")
}

func mangle(tree Ast, class string) {
	change := func(name *Identifier) {
		if strings.HasPrefix(string(*name), "__") {
			*name = Identifier(Mangled(class, string(*name)))
		}
	}
	Walk(tree, func(node Ast) bool {
		if inner, ok := node.(*ClassDef); ok {
			inner.private = inner.Name
			change(&inner.private)
			for _, expr := range inner.DecoratorList {
				mangle(expr, class)
			}
			for _, expr := range inner.Bases {
				mangle(expr, class)
			}
			for _, keyword := range inner.Keywords {
				mangle(keyword, class)
			}
			if inner.Starargs != nil {
				mangle(inner.Starargs, class)
			}
			if inner.Kwargs != nil {
				mangle(inner.Kwargs, class)
			}
			for _, stmt := range inner.Body {
				mangle(stmt, string(inner.Name))
			}
			return false
		}
		if class == "" {
			return true
		}
		switch node := node.(type) {
		case *FunctionDef:
			node.private = node.Name
			change(&node.private)
		case *Name:
			change(&node.Id)
		case *Attribute:
			change(&node.Attr)
		case *Arg:
			change(&node.Arg)
		case *ExceptHandler:
			change(&node.Name)
		case *MatchAs:
			change(&node.Name)
		case *MatchStar:
			change(&node.Name)
		case *MatchMapping:
			change(&node.Rest)
		case *MatchClass:
			for i := range node.KwdAttrs {
				change(&node.KwdAttrs[i])
			}
		case *Alias:
			change(&node.AsName)
		case *Global:
			for i := range node.Names {
				change(&node.Names[i])
			}
		case *Nonlocal:
			for i := range node.Names {
				change(&node.Names[i])
			}
		}
		return true
	})
}
