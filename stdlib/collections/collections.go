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
		CodeSrc: source,
	})
}
