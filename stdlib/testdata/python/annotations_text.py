# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Doc"""
from __future__ import annotations
def f(a: Foo, b: list[int] | None = None, *c: dict[str, 'X'], d: Callable[[int, str], bool], e: (int, str), f: x.y.z(1, a=2), g: 1 + 2 * 3, h: (1 + 2) * 3, i: tuple[int, ...], j: Literal['a', 1, None, True]) -> Bar: pass
for k, v in f.__annotations__.items(): print(k, repr(v))
class A:
    x: B = 1
    y: int
print(A.__annotations__, __doc__)
def outer():
    class In:
        z: Later
    return In.__annotations__
print(outer())
