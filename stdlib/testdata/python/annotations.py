# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

print(list[int], dict[str, list[int]], int | None, None | int, int | str | int, list[int] | None, tuple[int, ...], type[int], set['A'], tuple[()])
x = list[int]
print(x([1, 2]), x.__origin__, x.__args__, x == list[int], hash(x) == hash(list[int]), type(x), type(int | None), (int | str) == (str | int), hash(int | str) == hash(str | int))
print(isinstance(5, int | None), isinstance(None, int | None), isinstance('a', int | None), isinstance(5, (str, int | float)), issubclass(bool, int | str))
for f in (lambda: isinstance(5, list[int]), lambda: isinstance(5, None), lambda: int[3], lambda: 5 | int, lambda: list[int][str], lambda: 'A' | None, lambda: issubclass(5, int), lambda: issubclass(int, 5)):
    try: print(f())
    except TypeError as e: print('TypeError', e)
class S(list): pass
print(S[int], S[int]([1]), type(S[int]([1])))
class L(list[int]): pass
print(L([1]), L.__mro__, L.__orig_bases__)
def f(a: int, b: 'str' = 5, *c: list[int], d: int | None = None, **e: float) -> None:
    z: undefined_name = 1
    return z
print(f.__annotations__, f(1))
def g(): pass
print(g.__annotations__)
x: int
y: str = 'a'
class P:
    b: int
    a: list[str] = []
    c: 'P'
    d = 1
    if True:
        e: float = 1.5
class Q(P): pass
print(P.__annotations__, Q.__annotations__, __annotations__)
try: print(P.b)
except AttributeError as e: print(e)
def h():
    try:
        q: int
        return q
    except UnboundLocalError as e: return str(e)
print(h())
o = P()
o.v: int = 7
print(o.v)
