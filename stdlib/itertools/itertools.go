// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package itertools provides the implementation of the python's 'itertools' module.
package itertools

import (
	_ "embed"

	"github.com/donseba/gpython/py"
)

//go:embed itertools.py
var source string

func init() {
	py.RegisterModule(&py.ModuleImpl{
		Info: py.ModuleInfo{
			Name:     "itertools",
			Doc:      "Functions that make iterators.",
			FileDesc: "<itertools>",
		},
		CodeSrc: source,
	})
}
