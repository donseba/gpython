// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package datetime provides the implementation of the python's 'datetime' module.
package datetime

import (
	_ "embed"
	"time"

	"github.com/donseba/gpython/py"
)

//go:embed datetime.py
var source string

func init() {
	py.RegisterModule(&py.ModuleImpl{
		Info: py.ModuleInfo{
			Name:     "datetime",
			Doc:      "Dates and times.",
			FileDesc: "<datetime>",
		},
		Methods: []*py.Method{
			py.MustNewMethod("_now", now, 0, "_now() -> microseconds since 1970 in UTC"),
			py.MustNewMethod("_local", local, 0, "_local(seconds) -> (offset, name) of the local time zone at that moment"),
		},
		CodeSrc: source,
	})
}

func now(self py.Object) (py.Object, error) {
	return py.Int(time.Now().UnixMicro()), nil
}

func local(self, seconds py.Object) (py.Object, error) {
	n, err := py.IndexInt(seconds)
	if err != nil {
		return nil, err
	}
	name, offset := time.Unix(int64(n), 0).Zone()
	return py.Tuple{py.Int(offset), py.String(name)}, nil
}
