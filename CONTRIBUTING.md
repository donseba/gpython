# Contributing

Bug reports and pull requests are welcome. Be friendly and patient with each other.

## Reporting a bug

Open an [issue](https://github.com/donseba/gpython/issues) with:

  * the shortest script that shows it
  * what gpython does, and what CPython does
  * the version of gpython and of Go, and your operating system

A script that gets around the limits in [Running scripts of others](README.md#running-scripts-of-others)
is a bug too.

## Pull requests

  * Keep a pull request to one subject. Open an issue first when it is a large change.
  * Add a test that fails without the change.
  * Show a benchmark when the change is about speed.
  * Start the message of a commit with the package it is about, such as
    `py: fix the order of keyword arguments`.
  * A new file starts with this header, with the year it is added:

    ```
    // Copyright 20xx The go-python Authors.  All rights reserved.
    // Use of this source code is governed by a BSD-style
    // license that can be found in the LICENSE file.
    ```

  * Your code falls under the [license](LICENSE) of this repository. Tell it in the pull
    request when a part comes from another project, with its license.

## Behaviour

gpython started from Python 3.4, and now follows CPython 3.12: the same results, and the
same messages for errors. [Differences with CPython](README.md#differences-with-cpython) has
what is not the same. Change that list when your change makes it shorter or longer.

Code that runs in a script must keep to the limits of its context. A loop that can take
long, and anything that can use much memory, has to check `py.ContextLimits`.

## Tests

    go test ./...

CI runs the tests on Linux, macOS and Windows, with the race detector, and also on 32-bit
Linux. It also runs these, which have to be clean:

    gofmt -l .
    go vet -composites=false ./...
    staticcheck ./...

Most tests of the language are scripts:

  * `stdlib/testdata/python` has scripts that print something, each with a `_golden.txt`
    file with what CPython 3.12 prints. Make that file with CPython, not with gpython:

        python3.12 stdlib/testdata/python/match.py > stdlib/testdata/python/match_golden.txt

  * `py/tests`, `vm/tests` and `stdlib/builtin/tests` have scripts with `assert`.
  * `stdlib/embedding_test.go` has the scripts that must be stopped by a limit.

`go test -bench Scripts ./stdlib` measures the speed.

## Where things are

| Directory  | What it does                                           |
|------------|--------------------------------------------------------|
| `parser`   | reads the source. The grammar is in `grammar.y`        |
| `ast`      | the tree that the parser makes                         |
| `symtable` | finds out which variables are local, global or shared  |
| `compile`  | makes bytecode of the tree                             |
| `vm`       | runs the bytecode                                      |
| `py`       | the types, such as `int` and `dict`, and the API for Go |
| `stdlib`   | the modules. Those written in Python are in `stdlib/pure` and next to some Go files |
| `repl`     | the interactive mode                                   |

Run `go generate ./parser` after a change in `grammar.y`. It needs
[goyacc](https://pkg.go.dev/golang.org/x/tools/cmd/goyacc).
