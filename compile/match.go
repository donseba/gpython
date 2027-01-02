// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The match statement

package compile

import (
	"github.com/donseba/gpython/ast"
	"github.com/donseba/gpython/py"
	"github.com/donseba/gpython/vm"
)

// matcher makes the code for the pattern of a case.
//
// The code of a pattern has the value on top of the stack, and takes it off. When the
// value does not match it jumps to a label that takes off everything that is left. The
// names of a pattern only get their value when all of it matches. Until then the values
// are in a list, that is on the stack below the value that is matched.
type matcher struct {
	c     *compiler
	names []ast.Identifier // all names of the pattern, by their place in the list
	fails []*Label         // fails[n] has n values above those at the start
	base  int              // the number of values above the list at the start
	bound map[ast.Identifier]bool
}

// fail returns the label to jump to with a number of values above the list.
func (m *matcher) fail(values int) *Label {
	n := values - m.base
	for len(m.fails) <= n {
		m.fails = append(m.fails, new(Label))
	}
	return m.fails[n]
}

// endFails puts the labels in the code.
func (m *matcher) endFails() {
	for n := len(m.fails) - 1; n >= 0; n-- {
		m.c.Label(m.fails[n])
		if n > 0 {
			m.c.Op(vm.POP_TOP)
		}
	}
}

// match compiles a match statement.
func (c *compiler) match(node *ast.Match) {
	end := new(Label)
	c.Expr(node.Subject)
	for i, one := range node.Cases {
		c.SetLineno(one)
		next := new(Label)
		last := i == len(node.Cases)-1
		if one.Guard == nil && !last {
			c.checkRefutable(one.Pattern)
		}
		m := &matcher{c: c, names: patternNames(one.Pattern), bound: map[ast.Identifier]bool{}}
		if len(m.names) > 0 {
			c.OpArg(vm.MATCH_START, uint32(len(m.names))) // [value list value]
		} else {
			c.Op(vm.DUP_TOP)
		}
		m.pattern(one.Pattern, 0)
		if len(m.names) > 0 {
			c.OpArg(vm.UNPACK_SEQUENCE, uint32(len(m.names)))
			for _, name := range m.names {
				c.NameOp(string(name), ast.Store)
			}
		}
		if one.Guard != nil {
			c.Expr(one.Guard)
			c.Jump(vm.POP_JUMP_IF_FALSE, next)
		}
		c.Op(vm.POP_TOP)
		c.Stmts(one.Body)
		c.Jump(vm.JUMP_ABSOLUTE, end)
		m.endFails()
		if len(m.names) > 0 && len(m.fails) > 0 {
			c.Op(vm.POP_TOP) // the list
		}
		c.Label(next)
	}
	c.Op(vm.POP_TOP)
	c.Label(end)
}

// irrefutable returns the pattern that matches anything, such as a name, or nil.
func irrefutable(pattern ast.Pattern) *ast.MatchAs {
	switch p := pattern.(type) {
	case *ast.MatchAs:
		if p.Pattern == nil {
			return p
		}
		return irrefutable(p.Pattern)
	case *ast.MatchOr:
		return irrefutable(p.Patterns[len(p.Patterns)-1])
	}
	return nil
}

// checkRefutable refuses a pattern that matches anything when others come after it.
func (c *compiler) checkRefutable(pattern ast.Pattern) {
	if p := irrefutable(pattern); p == nil {
		return
	} else if p.Name == "" {
		c.panicSyntaxErrorf(p, "wildcard makes remaining patterns unreachable")
	} else {
		c.panicSyntaxErrorf(p, "name capture '%s' makes remaining patterns unreachable", p.Name)
	}
}

// patternNames returns the names that get a value in a pattern.
func patternNames(pattern ast.Pattern) (names []ast.Identifier) {
	seen := map[ast.Identifier]bool{"": true}
	add := func(name ast.Identifier) {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	ast.Walk(pattern, func(node ast.Ast) bool {
		switch p := node.(type) {
		case *ast.MatchAs:
			add(p.Name)
		case *ast.MatchStar:
			add(p.Name)
		case *ast.MatchMapping:
			add(p.Rest)
		case ast.Expr:
			return false
		}
		return true
	})
	return names
}

// capture keeps the value on top of the stack for a name.
func (m *matcher) capture(node ast.Ast, name ast.Identifier, below int) {
	if name == "" {
		m.c.Op(vm.POP_TOP)
		return
	}
	if m.bound[name] {
		m.c.panicSyntaxErrorf(node, "multiple assignments to name '%s' in pattern", name)
	}
	m.bound[name] = true
	for i, other := range m.names {
		if other == name {
			m.c.OpArg(vm.LOAD_SMALL_INT, uint32(i))
		}
	}
	m.c.OpArg(vm.MATCH_CAPTURE, uint32(below+1))
}

// pattern makes the code for a pattern. There are below values between the list and the
// value.
func (m *matcher) pattern(pattern ast.Pattern, below int) {
	c := m.c
	c.SetLineno(pattern)
	switch p := pattern.(type) {
	case *ast.MatchValue:
		c.Expr(p.Value)
		c.OpArg(vm.COMPARE_OP, vm.PyCmp_EQ)
		c.Jump(vm.POP_JUMP_IF_FALSE, m.fail(below))

	case *ast.MatchSingleton:
		c.LoadConst(p.Value)
		c.OpArg(vm.COMPARE_OP, vm.PyCmp_IS)
		c.Jump(vm.POP_JUMP_IF_FALSE, m.fail(below))

	case *ast.MatchAs:
		if p.Pattern != nil {
			c.Op(vm.DUP_TOP)
			m.pattern(p.Pattern, below+1)
		}
		m.capture(p, p.Name, below)

	case *ast.MatchOr:
		m.or(p, below)

	case *ast.MatchSequence:
		m.sequence(p, below)

	case *ast.MatchMapping:
		m.mapping(p, below)

	case *ast.MatchClass:
		seen := map[ast.Identifier]bool{}
		names := make(py.Tuple, len(p.KwdAttrs))
		for i, name := range p.KwdAttrs {
			if seen[name] {
				c.panicSyntaxErrorf(p.KwdPatterns[i], "attribute name repeated in class pattern: %s", name)
			}
			seen[name] = true
			names[i] = py.String(name)
		}
		c.Expr(p.Cls)
		c.LoadConst(names)
		c.OpArg(vm.MATCH_CLASS, uint32(len(p.Patterns))) // [values found]
		c.Jump(vm.POP_JUMP_IF_FALSE, m.fail(below+1))
		m.parts(append(append([]ast.Pattern{}, p.Patterns...), p.KwdPatterns...), below)

	case *ast.MatchStar:
		c.panicSyntaxErrorf(p, "invalid syntax")
	}
}

// parts unpacks the values on top of the stack, and matches each of them.
func (m *matcher) parts(patterns []ast.Pattern, below int) {
	m.c.OpArg(vm.UNPACK_SEQUENCE, uint32(len(patterns)))
	for i, pattern := range patterns {
		m.pattern(pattern, below+len(patterns)-1-i)
	}
}

func (m *matcher) or(p *ast.MatchOr, below int) {
	c := m.c
	end := new(Label)
	var first map[ast.Identifier]bool
	before := m.bound
	for i, one := range p.Patterns {
		if i < len(p.Patterns)-1 {
			c.checkRefutable(one)
		}
		inner := &matcher{c: c, names: m.names, base: below + 1, bound: map[ast.Identifier]bool{}}
		for name := range before {
			inner.bound[name] = true
		}
		c.Op(vm.DUP_TOP)
		inner.pattern(one, below+1)
		if i == 0 {
			first = inner.bound
		} else {
			same := len(first) == len(inner.bound)
			for name := range first {
				same = same && inner.bound[name]
			}
			if !same {
				c.panicSyntaxErrorf(p, "alternative patterns bind different names")
			}
		}
		c.Op(vm.POP_TOP)
		c.Jump(vm.JUMP_ABSOLUTE, end)
		inner.endFails()
	}
	m.bound = first
	c.Jump(vm.JUMP_ABSOLUTE, m.fail(below+1))
	c.Label(end)
}

func (m *matcher) sequence(p *ast.MatchSequence, below int) {
	c := m.c
	star := -1
	for i, one := range p.Patterns {
		if _, ok := one.(*ast.MatchStar); ok {
			if star >= 0 {
				c.panicSyntaxErrorf(p, "multiple starred names in sequence pattern")
			}
			star = i
		}
	}
	size := len(p.Patterns)
	op := uint32(size) << 1
	if star >= 0 {
		op = uint32(size-1)<<1 | 1
	}
	c.OpArg(vm.MATCH_SEQUENCE, op) // [value found]
	c.Jump(vm.POP_JUMP_IF_FALSE, m.fail(below+1))
	if star < 0 {
		m.parts(p.Patterns, below)
		return
	}
	after := size - star - 1
	if name := p.Patterns[star].(*ast.MatchStar).Name; name == "" {
		// The values that *_ matches are not read, as there can be many
		c.LoadConst(py.Int(star))
		c.LoadConst(py.Int(after))
		c.Op(vm.MATCH_ENDS)
		m.parts(append(append([]ast.Pattern{}, p.Patterns[:star]...), p.Patterns[star+1:]...), below)
		return
	}
	if star > 255 {
		c.panicSyntaxErrorf(p, "too many expressions in star-unpacking sequence pattern")
	}
	c.OpArg(vm.UNPACK_EX, uint32(star+after<<8))
	for i, one := range p.Patterns {
		if i == star {
			m.capture(one, one.(*ast.MatchStar).Name, below+size-1-i)
		} else {
			m.pattern(one, below+size-1-i)
		}
	}
}

func (m *matcher) mapping(p *ast.MatchMapping, below int) {
	c := m.c
	seen := map[interface{}]bool{}
	for _, key := range p.Keys {
		var value py.Object
		switch k := key.(type) {
		case *ast.Str:
			value = k.S
		case *ast.Bytes:
			value = py.String(k.S)
		case *ast.Num:
			value = k.N
		case *ast.NameConstant:
			value = k.Value
		}
		switch k := value.(type) {
		case nil, *py.BigInt:
		default:
			if text, err := py.ReprAsString(k); err == nil {
				if seen[text] {
					c.panicSyntaxErrorf(p, "mapping pattern checks duplicate key (%s)", text)
				}
				seen[text] = true
			}
		}
		c.Expr(key)
	}
	c.OpArg(vm.BUILD_TUPLE, uint32(len(p.Keys)))
	rest := uint32(0)
	if p.Rest != "" {
		rest = 1
	}
	c.OpArg(vm.MATCH_MAPPING, rest) // [values found]
	c.Jump(vm.POP_JUMP_IF_FALSE, m.fail(below+1))
	size := len(p.Keys) + int(rest)
	c.OpArg(vm.UNPACK_SEQUENCE, uint32(size))
	for i, one := range p.Patterns {
		m.pattern(one, below+size-1-i)
	}
	if rest == 1 {
		m.capture(p, p.Rest, below)
	}
}
