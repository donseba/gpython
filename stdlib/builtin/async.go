// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import "github.com/donseba/gpython/py"

func builtin_aiter(self py.Object, value py.Object) (py.Object, error) {
	method := py.LookupSpecial(value, "__aiter__")
	if method == nil {
		return nil, py.ExceptionNewf(py.TypeError, "'%s' object is not an async iterable", value.Type().Name)
	}
	it, err := py.Call(method, nil, nil)
	if err != nil {
		return nil, err
	}
	if py.LookupSpecial(it, "__anext__") == nil {
		return nil, py.ExceptionNewf(py.TypeError, "aiter() returned not an async iterator of type '%s'", it.Type().Name)
	}
	return it, nil
}

func builtin_anext(self py.Object, args py.Tuple) (py.Object, error) {
	var it, def py.Object
	if err := py.UnpackTuple(args, nil, "anext", 1, 2, &it, &def); err != nil {
		return nil, err
	}
	method := py.LookupSpecial(it, "__anext__")
	if method == nil {
		return nil, py.ExceptionNewf(py.TypeError, "'%s' object is not an async iterator", it.Type().Name)
	}
	next, err := py.Call(method, nil, nil)
	if err != nil || def == nil {
		return next, err
	}
	return py.NextOr(next, def)
}
