// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package collections provides the implementation of the python's 'collections' module.
package collections

import (
	_ "embed"

	"github.com/donseba/gpython/py"
)

//go:embed collections.py
var source string

func init() {
	py.RegisterModule(&py.ModuleImpl{
		Info: py.ModuleInfo{
			Name:     "collections",
			Doc:      "Other kinds of dicts, tuples and lists.",
			FileDesc: "<collections>",
		},
		Globals: py.StringDict{
			"Counter":     py.CounterType,
			"OrderedDict": py.OrderedDictType,
			"defaultdict": py.DefaultDictType,
			"deque":       py.DequeType,
		},
		Methods: []*py.Method{
			py.MustNewMethod("_itemgetter", itemGetter, 0, "_itemgetter(i) -> a function that returns item i of a tuple"),
		},
		CodeSrc: source,
	})
}

func itemGetter(self, index py.Object) (py.Object, error) {
	i, err := py.IndexInt(index)
	if err != nil {
		return nil, err
	}
	return py.NewMethod("itemgetter", func(self, value py.Object) (py.Object, error) {
		items, ok := py.TupleItems(value)
		if !ok {
			return nil, py.ExceptionNewf(py.TypeError, "descriptor for index '%d' for tuple subclasses doesn't apply to '%s' object", i, value.Type().Name)
		}
		if i < 0 || i >= len(items) {
			return nil, py.ExceptionNewf(py.IndexError, "tuple index out of range")
		}
		return items[i], nil
	}, 0, "")
}
