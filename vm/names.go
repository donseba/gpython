// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vm

import "github.com/donseba/gpython/py"

// StoredNames returns the names that the code of a module or class sets, in the order of
// the source. A name can be in it more than once.
func StoredNames(code *py.Code) []string {
	var names []string
	for i := 0; i < len(code.Code); i++ {
		op := OpCode(code.Code[i])
		if !op.HAS_ARG() {
			continue
		}
		if arg := int(code.Code[i+1]) | int(code.Code[i+2])<<8; op == STORE_NAME && arg < len(code.Names) {
			names = append(names, code.Names[arg])
		}
		i += 2
	}
	return names
}

// localsInOrder returns the dict of locals().
func localsInOrder(f *py.Frame) py.Object {
	if f.Namespace != nil {
		return f.Namespace
	}
	names := StoredNames(f.Code)
	names = append(names, f.Code.Varnames...)
	names = append(names, f.Code.Cellvars...)
	names = append(names, f.Code.Freevars...)
	return py.NewAttributes(f.Locals, names)
}
