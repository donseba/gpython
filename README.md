# gpython

[![Build Status](https://github.com/donseba/gpython/workflows/CI/badge.svg)](https://github.com/donseba/gpython/actions)
[![Go Reference](https://pkg.go.dev/badge/github.com/donseba/gpython.svg)](https://pkg.go.dev/github.com/donseba/gpython)
[![License](https://img.shields.io/badge/License-BSD--3-blue.svg)](LICENSE)

gpython is a Python interpreter written in Go. It lets a Go program run Python scripts,
without CPython and without cgo.

  * Python 3.4 with most of the language that was added up to 3.12, see
    [Differences with CPython](#differences-with-cpython)
  * limits on time, memory and modules, for [scripts of others](#running-scripts-of-others)
  * Go functions and types that a script can use
  * many interpreters next to each other in one program
  * a part of the standard library, see [Modules](#modules)
  * an interactive mode

It can not use packages that are written in C, such as `numpy`.

This is a fork of [go-python/gpython](https://github.com/go-python/gpython), which is no
longer maintained.

## Getting started

Add it to a Go program:

    go get github.com/donseba/gpython

```go
package main

import (
	"fmt"
	"log"

	"github.com/donseba/gpython/py"
	_ "github.com/donseba/gpython/stdlib"
)

func main() {
	ctx := py.NewContext(py.DefaultContextOpts())
	defer ctx.Close()

	module, err := py.RunSrc(ctx, "total = sum(x * x for x in range(10))", "script", nil)
	if err != nil {
		py.TracebackDump(err)
		log.Fatal(err)
	}
	fmt.Println(module.Globals["total"]) // 285
}
```

The [embedding example](examples/embedding) shows how a script uses Go functions and
types, and the [multi-context example](examples/multi-context) how to run many scripts at
the same time.

There is also a command, which runs a file, or starts the interactive mode without one:

    go install github.com/donseba/gpython@latest
    gpython script.py

## Running scripts of others

A program that runs scripts written by its users can limit what they do:

```go
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()

pyCtx := py.NewContext(py.ContextOpts{
	GoContext:  ctx,                        // stops the script, also inside try/except
	MaxAlloc:   64 << 20,                   // bytes
	MaxDepth:   200,                        // nested calls, 1000 when it is 0
	Restricted: true,                       // no files, no input(), and only these modules
	Modules:    []string{"math", "random", "json", "re"},
	Stdout:     &out,
})
defer pyCtx.Close()

module, err := pyCtx.ModuleInit(&py.ModuleImpl{
	Info: py.ModuleInfo{Name: "script"},
	Globals: py.StringDict{
		"say": py.MustNewMethod("say", say, 0, "say(text)"), // a Go function
	},
})
// ...
code, err := py.Compile(source, "script", py.ExecMode, 0, true)
// ...
_, err = pyCtx.RunCode(code, module.Globals, module.Globals, nil)
```

When a limit is reached, `err` is the error of the Go context or a
`*py.MemoryLimitError`. A script can not catch these.

  * `MaxAlloc` is an estimate of everything a script makes, also of what it no
    longer uses. It is not a hard limit of the process. Run hostile code in a
    separate process with a limit of the operating system.
  * Set `MaxAlloc` for the time limit as well. A calculation with large numbers, such as
    `3 ** 10**9`, can not be stopped, so it is refused when memory is limited.
  * Limit the length of the source you give to `py.Compile`, which is not stopped or
    counted. `eval`, `exec` and `compile` in a script are counted.
  * A regular expression that needs a lot of time is stopped too.
  * A Go function that is given to a script has to watch the Go context itself.
  * A Go function that needs the order of its keyword arguments gets them as `py.Keywords`:
    `func(self py.Object, args py.Tuple, keywords py.Keywords) (py.Object, error)`
  * Use a `py.Context` from one goroutine at a time.

## Modules

These work without access to files, so they can be used in `Modules`:

  * `math` and `random`
  * `json`: `dumps`, `loads`, `dump`, `load`, `JSONEncoder` and `JSONDecoder`
  * `re`, with its own matcher: lookaheads, lookbehinds, backreferences and named groups
  * `datetime`: `date`, `time`, `datetime`, `timedelta`, `timezone` and `tzinfo`, with
    `strftime`, `strptime` and `fromisoformat`
  * `collections`: `namedtuple`, `deque`, `Counter`, `defaultdict`, `OrderedDict` and `ChainMap`
  * `itertools`
  * `asyncio`, for tasks that wait for time and for each other: `run`, `gather`, `sleep`,
    `wait_for`, `timeout`, `TaskGroup`, locks and queues. There are no threads, so
    `to_thread` runs its function while the other tasks wait, and no sockets or subprocesses
  * `functools`, such as `lru_cache`, `partial`, `reduce` and `wraps`
  * `dataclasses`, `enum`, `abc`, `collections.abc`, `types` and `typing`
  * `copy`, `operator`, `heapq`, `bisect` and `statistics`
  * `string`, `array` and `binascii`

There is also `sys`, `os`, `time`, `glob`, `tempfile` and `marshal`.

## Differences with CPython

Added since Python 3.4: f-strings, `[*a, *b]`, `{**a}`, `f(*a, *b)`, `1_000`, `:=`,
annotations of variables, `|` for dicts, dicts that keep their order, types such as
`list[int]` and `int | None`, `__init_subclass__`, `__set_name__`, `__class_getitem__`,
and the newer methods of `str`, `int`, `dict`, `set` and `math`. Classes can extend
`list`, `dict`, `str`, `int` and most other types, and have a metaclass. The messages of
errors, also of most syntax errors, are those of CPython 3.12. Also added: `match`,
`async` and `await`, `__slots__`, `def f(a, /)`, private names such as `self.__x`,
`with (...)` over more lines, and exception groups. Keyword arguments and the attributes
of an object keep their order.

Not supported:

  * `@` as an operator, `except*`, `def f[T](x)` and `type X = ...`
  * the same quotes inside an f-string as around it, and decorators such as `@x[0]`
  * `bytearray` and `memoryview`, and most methods of `bytes` and its `%`
  * `__del__`, `breakpoint()`, `slice.indices()` and `traceback.tb_lineno`
  * `string.Template`, `time.strftime` and `time.strptime`. `datetime` does have them
  * modules that are not in the list above, such as `contextlib`, `io`, `decimal`,
    `pathlib`, `logging` and `threading`
  * a warning for a coroutine that was never awaited
  * an instance with its own `__hash__` as the same key as a `str` or a number
  * generators that are not finished are not closed by themselves, so their `finally`
    only runs after `close()`
  * reading an int of more than 262144 digits, `int()` gives a `ValueError`
  * patterns of `bytes` in `re`, `\N{...}`, and flags that print as `re.IGNORECASE`: they
    are numbers here
  * `UserDict`, `UserList`, `singledispatchmethod` and `RegexFlag`
  * the same random numbers as CPython after `random.seed()`

## Speed

Most scripts take about two to four times as long as with CPython. Modules that are
written in Go, such as `json` and `re`, are about as fast. Calculations with very large
numbers, such as [the digits of π](examples/pi_chudnovsky_bs.py), are faster than with
CPython. `go test -bench Scripts ./stdlib` measures the speed.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to report a bug, and how to change and test
the code.

## License

gpython has the [BSD 3-Clause license](LICENSE). Nick Craig-Wood started it in 2013, and
the go-python authors made most of it.

Some parts come from other projects, and keep their own license:

  * the code, grammar and texts that were ported from CPython:
    [PSF license](third_party/python/LICENSE). They were translated to Go and changed
  * `repl/web/wasm_exec.js` from Go: [BSD license](third_party/go/LICENSE)
  * `ast/spark.py` by John Aycock: the license is in the file
