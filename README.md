# gpython

[![Build Status](https://github.com/donseba/gpython/workflows/CI/badge.svg)](https://github.com/donseba/gpython/actions)
[![Go Reference](https://pkg.go.dev/badge/github.com/donseba/gpython.svg)](https://pkg.go.dev/github.com/donseba/gpython)
[![License](https://img.shields.io/badge/License-BSD--3-blue.svg)](https://github.com/donseba/gpython/blob/main/LICENSE)

This is a fork of [go-python/gpython](https://github.com/go-python/gpython), which is no longer maintained.

gpython is a part re-implementation, part port of the Python 3.4
interpreter in Go, with much of what was added up to Python 3.12.  Although there are many areas of improvement,
it stands as an noteworthy achievement in capability and potential.
 
gpython includes:

  * lexer, parser, and compiler
  * runtime and high-level convenience functions
  * multi-context interpreter instancing
  * easy embedding into your Go application
  * interactive mode (REPL) ([try the original online](https://gpython.org), which has less than this fork)


gpython does not include all python modules, as many of the core
modules are written in C not python. See [Modules](#modules) for those it has.

## Install

With Go installed:

    go install github.com/donseba/gpython@latest

## Objectives

gpython started as an experiment to investigate how hard
porting Python to Go might be.  It turns out that all those C modules
are a significant barrier to making gpython a complete replacement
to CPython.  

However, to those who want to embed a highly popular and known language
into their Go application, gpython could be a great choice over less
capable (or lesser known) alternatives.

## Status

gpython currently:
 - Parses Python 3.4 and much of what came later. `async` and `await` are keywords, so
   code of Python 3.4 that uses them as names does not work
 - Runs Python 3 for the modules that are currently supported
 - Supports concurrent multi-interpreter ("multi-context") execution

Most scripts take about two to four times as long as with CPython. Modules that are
written in Go, such as `json` and `re`, are about as fast. A [π computation test](https://github.com/donseba/gpython/tree/main/examples/pi_chudnovsky_bs.py)
runs quicker under gpython, as the Go long integer primitives are likely faster than the
Python ones. `go test -bench Scripts ./stdlib` measures the speed.

@ncw started gpython in 2013 and work on is sporadic. If you or someone
you know would be interested to take it futher, it would be much appreciated.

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

## Getting Started

The [embedding example](https://github.com/donseba/gpython/tree/main/examples/embedding) demonstrates how to
easily embed and invoke gpython from any Go application.

Of interest, gpython is able to run multiple interpreter instances simultaneously,
allowing you to embed gpython naturally into your Go application.  This makes it
possible to use gpython in a server situation where complete interpreter 
independence is paramount.  See this in action in the [multi-context example](https://github.com/donseba/gpython/tree/main/examples/multi-context).
 
If you are looking to get involved, a light and easy place to start is adding more convenience functions to [py/util.go](https://github.com/donseba/gpython/tree/main/py/util.go).  See [notes.txt](https://github.com/donseba/gpython/blob/main/notes.txt) for bigger ideas.


## Other Projects of Interest

  * [grumpy](https://github.com/grumpyhome/grumpy) - a python to go transpiler

## Community

You can chat with the go-python community (or which gpython is part)
at [go-python@googlegroups.com](https://groups.google.com/forum/#!forum/go-python)
or on the [Gophers Slack](https://gophers.slack.com/) in the `#go-python` channel.

## License

This is licensed under the [BSD 3-Clause license](LICENSE), however it contains code which
was ported fairly directly from the CPython source code under
the [PSF LICENSE](https://github.com/python/cpython/blob/main/LICENSE).
