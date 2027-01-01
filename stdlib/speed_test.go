// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdlib_test

import (
	"context"
	"errors"
	"testing"

	"github.com/donseba/gpython/py"
)

// The frames of a traceback are not used again for other calls.
func TestTracebackIsKept(t *testing.T) {
	_, err := run(t, `
def fib(n): return n if n < 2 else fib(n-1) + fib(n-2)
def inner(value):
    raise ValueError(value)
def outer(name):
    inner(name * 2)
try:
    outer("a")
finally:
    fib(10)
`, py.ContextOpts{})
	var info py.ExceptionInfo
	if !errors.As(err, &info) {
		t.Fatalf("got error %v", err)
	}
	// Other scripts use the same frames
	if _, err := run(t, "def f(a, b): return a if a == 0 else f(a - 1, b)\nf(50, 'x')", py.ContextOpts{}); err != nil {
		t.Fatal(err)
	}
	got := map[string]py.Object{}
	for tb := info.Traceback; tb != nil; tb = tb.Next {
		if len(tb.Frame.LocalVars) > 0 {
			got[tb.Frame.Code.Name] = tb.Frame.LocalVars[0]
		}
	}
	if got["inner"] != py.Object(py.String("aa")) || got["outer"] != py.Object(py.String("a")) {
		t.Errorf("got %v", got)
	}
}

// A short script that is started too late does not run at all.
func TestCanceledBefore(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if out, err := run(t, "print(1)", py.ContextOpts{GoContext: ctx}); !errors.Is(err, context.Canceled) || out != "" {
		t.Errorf("got %q, error %v", out, err)
	}
}

// A function of Go can stop the script, which does not do anything after that.
func TestCancelInFunction(t *testing.T) {
	goCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := py.NewContext(py.ContextOpts{GoContext: goCtx})
	defer ctx.Close()
	after := false
	module, err := ctx.ModuleInit(&py.ModuleImpl{
		Info: py.ModuleInfo{Name: "__main__"},
		Methods: []*py.Method{
			py.MustNewMethod("stop", func(self py.Object, args py.Tuple) (py.Object, error) { cancel(); return py.None, nil }, 0, ""),
			py.MustNewMethod("after", func(self py.Object, args py.Tuple) (py.Object, error) { after = true; return py.None, nil }, 0, ""),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	code, err := py.Compile("stop()\nafter()\n", "<test>", py.ExecMode, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ctx.RunCode(code, module.Globals, module.Globals, nil); !errors.Is(err, context.Canceled) || after {
		t.Errorf("got error %v, ran on: %v", err, after)
	}
}

func BenchmarkScripts(b *testing.B) {
	for name, source := range map[string]string{
		"calls":   "def fib(n): return n if n < 2 else fib(n-1) + fib(n-2)\nfib(20)",
		"methods": "class A:\n  def __init__(s): s.x = 0\n  def add(s, n): s.x += n\na = A()\nfor i in range(10000): a.add(i)",
		"numbers": "def f():\n  i = t = 0\n  while i < 10000:\n    t = (t + i * 3) % 1000003\n    i += 1\nf()",
		"names":   "i = t = 0\nwhile i < 10000:\n  if i % 3 == 0: t += i\n  i += 1",
		"dicts":   "d = {}\nfor i in range(10000): d[i % 100] = d.get(i % 100, 0) + 1",
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := run(b, source, py.ContextOpts{MaxAlloc: 1 << 30}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
