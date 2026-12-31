# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The functools module

from functools import *


def error(function, *args, **kwargs):
    # Print the result of a call, or its error
    try:
        print("no error:", repr(function(*args, **kwargs)))
    except Exception as e:
        print(type(e).__name__, e)


print(reduce(lambda a, b: a + b, [1, 2, 3]), reduce(lambda a, b: a + b, [], 5))
print(reduce(max, [3, 9, 2]), reduce(lambda a, b: a + [b], 'ab', []))
error(reduce, max, [])
p = partial(int, base=2)
print(p('101'), p.args, p.keywords, p.func, partial(print, 1, sep='-'))
print(partial(partial(max, 1), 5)(3), partial(p)('11'))
partial(print, 'a', end='!\n')('b')
error(partial, 1)
print(sorted('bA', key=partial(str.lower)))
calls = []
@lru_cache(maxsize=2)
def f(x, y=0):
    """doc f"""
    calls.append(x)
    return x * 2
print(f(1), f(2), f(1), f(3), f(2), calls, f.cache_info(), f.__name__, f.__doc__, f.__wrapped__(5))
print(f.cache_info().hits, f.cache_parameters())
f.cache_clear()
print(f.cache_info(), f(1, y=2), f(1, y=2), f(1, 2), f.cache_info())
error(f, [])
@cache
def fib(n):
    return n if n < 2 else fib(n - 1) + fib(n - 2)
print(fib(90), fib.cache_info())
@lru_cache
def g(x):
    return x
print(g(1), g(1.0), g(True), g.cache_info())
@lru_cache(typed=True)
def h(x):
    return x
print(h(1), h(1.0), h.cache_info(), lru_cache(0)(lambda: 1)(), lru_cache(maxsize=None)(len)('abc'))
@lru_cache
def bad(x):
    raise ValueError(x)
error(bad, 1)
error(bad, 1)
print(bad.cache_info())
class A:
    n = 0

    @lru_cache(None)
    def m(self, x):
        A.n += 1
        return x + 1

    @cached_property
    def c(self):
        """dc"""
        A.n += 1
        return A.n
a = A()
print(a.m(1), a.m(1), A.n, a.c, a.c, A.c.__doc__, a.__dict__)
del a.c
print(a.c)
def deco(fn):

    @wraps(fn)
    def w(*a, **k):
        return fn(*a, **k) + 1
    return w
@deco
def k(x):
    """doc k"""
    return x
k.extra = 1
print(k(1), k.__name__, k.__doc__, k.__wrapped__(1), wraps(k)(lambda: 0).extra, k.__qualname__)
print(k.__module__)
@total_ordering
class T:

    def __init__(s, v):
        s.v = v

    def __eq__(s, o):
        return s.v == o.v

    def __lt__(s, o):
        return s.v < o.v if isinstance(o, T) else NotImplemented
print(T(1) < T(2), T(1) <= T(1), T(2) > T(1), T(1) >= T(2), max(T(1), T(5)).v)
error(lambda: T(1) <= 5)
error(total_ordering, A)
@total_ordering
class U:

    def __init__(s, v):
        s.v = v

    def __eq__(s, o):
        return s.v == o.v

    def __ge__(s, o):
        return s.v >= o.v
print(U(1) < U(2), U(1) <= U(1), U(2) > U(1), U(1) >= U(2))
print(sorted([3, 1, 2], key=cmp_to_key(lambda a, b: b - a)))
print(max([3, 1], key=cmp_to_key(lambda a, b: a - b)))
@singledispatch
def s(x):
    return 'obj'
@s.register(int)
def _(x):
    return 'int'
@s.register(list)
def _(x):
    return 'list'
s.register(A, lambda x: 'A')
class B(A):
    pass
print(s(1), s('a'), s([]), s(A()), s(B()), s(True), s(2 ** 80), s.__name__, s.dispatch(int)(1))
class Cell:

    def set(self, v):
        return v
    on = partialmethod(set, True)
print(Cell().on())
