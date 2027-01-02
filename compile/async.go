// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package compile

import (
	"github.com/donseba/gpython/ast"
	"github.com/donseba/gpython/py"
	"github.com/donseba/gpython/vm"
)

// await replaces the value on the stack by what it returns in the end.
func (c *compiler) await() {
	c.Op(vm.GET_AWAITABLE)
	c.LoadConst(py.None)
	c.Op(vm.YIELD_FROM)
}

// asyncNext puts the next value of the asynchronous iterator on the stack. At the end it
// jumps to a label with only the iterator.
func (c *compiler) asyncNext(end *Label) {
	c.Op(vm.GET_ANEXT)
	c.LoadConst(py.None)
	c.Op(vm.ASYNC_NEXT)
	c.Jump(vm.POP_JUMP_IF_FALSE, end)
}

func (c *compiler) checkAsync(node ast.Ast, name string) {
	if !c.SymTable.Async {
		c.panicSyntaxErrorf(node, "'%s' outside async function", name)
	}
}
