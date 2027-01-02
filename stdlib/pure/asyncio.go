// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pure

import (
	"bytes"
	"time"

	"github.com/donseba/gpython/py"
)

// The functions of asyncio that the language does not have
var asyncioMethods = []*py.Method{
	py.MustNewMethod("_time", func(self py.Object) (py.Object, error) {
		return py.Float(py.Monotonic()), nil
	}, 0, "_time() -> seconds"),
	py.MustNewMethod("_sleep", asyncioSleep, 0, "_sleep(seconds)"),
	py.MustNewMethod("_report", report, 0, "_report(text, exception) writes an error to stderr"),
	py.MustNewMethod("_is_coroutine", func(self py.Object, value py.Object) (py.Object, error) {
		return py.NewBool(value.Type() == py.CoroutineType), nil
	}, 0, "_is_coroutine(value)"),
	py.MustNewMethod("_is_coroutine_function", func(self py.Object, value py.Object) (py.Object, error) {
		if method, ok := value.(*py.BoundMethod); ok {
			value = method.Method
		}
		function, ok := value.(*py.Function)
		return py.NewBool(ok && function.Code.Flags&py.CO_COROUTINE != 0), nil
	}, 0, "_is_coroutine_function(value)"),
}

func asyncioSleep(self py.Object, value py.Object) (py.Object, error) {
	seconds, err := py.FloatAsFloat64(value)
	if err != nil {
		return nil, err
	}
	const longest = 24 * 60 * 60 // the loop looks at the time again after that
	return py.None, py.ContextLimits(self.(*py.Module).Context).Sleep(time.Duration(min(seconds, longest) * float64(time.Second)))
}

func report(self py.Object, args py.Tuple) (py.Object, error) {
	var text, exception py.Object
	if err := py.UnpackTuple(args, nil, "_report", 2, 2, &text, &exception); err != nil {
		return nil, err
	}
	message, err := py.StrAsString(text)
	if err != nil {
		return nil, err
	}
	out := bytes.NewBufferString(message)
	if e, ok := exception.(*py.Exception); ok {
		traceback, _ := e.Traceback.(*py.Traceback)
		info := py.ExceptionInfo{Type: e.Type(), Value: e, Traceback: traceback}
		info.TracebackDump(out)
	}
	sys, err := self.(*py.Module).Context.GetModule("sys")
	if err != nil {
		return nil, err
	}
	stderr := sys.Globals["stderr"]
	if stderr == nil || stderr == py.None {
		return py.None, nil
	}
	write, err := py.GetAttrString(stderr, "write")
	if err != nil {
		return nil, err
	}
	return py.Call(write, py.Tuple{py.String(out.String())}, nil)
}

// coroutine is types.coroutine. It makes the values of a generator function ones that can
// be awaited.
func coroutine(self py.Object, function py.Object) (py.Object, error) {
	if !py.Callable(function) {
		return nil, py.ExceptionNewf(py.TypeError, "types.coroutine() expects a callable")
	}
	if f, ok := function.(*py.Function); ok && f.Code.Flags&py.CO_GENERATOR != 0 {
		code := *f.Code
		code.Flags |= py.CO_ITERABLE_COROUTINE
		f.Code = &code
	}
	return function, nil
}
