# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The operator module. These are functions of Python, so the limits for memory and time
# are those of the operators.

_abs = abs


def abs(a): return _abs(a)
def add(a, b): return a + b
def and_(a, b): return a & b
def concat(a, b): return a + b
def contains(a, b): return b in a
def delitem(a, b): del a[b]
def eq(a, b): return a == b
def floordiv(a, b): return a // b
def ge(a, b): return a >= b
def getitem(a, b): return a[b]
def gt(a, b): return a > b
def index(a): return a.__index__()
def inv(a): return ~a
def is_(a, b): return a is b
def is_not(a, b): return a is not b
def le(a, b): return a <= b
def lshift(a, b): return a << b
def lt(a, b): return a < b
def mod(a, b): return a % b
def mul(a, b): return a * b
def ne(a, b): return a != b
def neg(a): return -a
def not_(a): return not a
def or_(a, b): return a | b
def pos(a): return +a
def pow(a, b): return a ** b
def rshift(a, b): return a >> b
def sub(a, b): return a - b
def truediv(a, b): return a / b
def truth(a): return True if a else False
def xor(a, b): return a ^ b


invert = inv


def setitem(a, b, c):
    a[b] = c


def call(obj, *args, **kwargs):
    return obj(*args, **kwargs)


def countOf(a, b):
    """countOf(a, b) -> how many times b is in a"""
    count = 0
    for item in a:
        if item is b or item == b:
            count += 1
    return count


def indexOf(a, b):
    """indexOf(a, b) -> the first position of b in a"""
    for i, item in enumerate(a):
        if item is b or item == b:
            return i
    raise ValueError("sequence.index(x): x not in sequence")


def length_hint(obj, default=0):
    """length_hint(obj, default=0) -> the length, or default when it has none"""
    try:
        return len(obj)
    except TypeError:
        return default


def iadd(a, b):
    a += b
    return a


def iand(a, b):
    a &= b
    return a


def iconcat(a, b):
    a += b
    return a


def ifloordiv(a, b):
    a //= b
    return a


def ilshift(a, b):
    a <<= b
    return a


def imod(a, b):
    a %= b
    return a


def imul(a, b):
    a *= b
    return a


def ior(a, b):
    a |= b
    return a


def ipow(a, b):
    a **= b
    return a


def irshift(a, b):
    a >>= b
    return a


def isub(a, b):
    a -= b
    return a


def itruediv(a, b):
    a /= b
    return a


def ixor(a, b):
    a ^= b
    return a


class attrgetter:
    """attrgetter(*names) -> a function that returns these attributes of its argument"""

    def __init__(self, attr, *attrs):
        self._names = (attr,) + attrs
        for name in self._names:
            if not isinstance(name, str):
                raise TypeError("attribute name must be a string")
        self._parts = [name.split(".") for name in self._names]

    def _get(self, obj, parts):
        for name in parts:
            obj = getattr(obj, name)
        return obj

    def __call__(self, obj):
        if len(self._parts) == 1:
            return self._get(obj, self._parts[0])
        return tuple([self._get(obj, parts) for parts in self._parts])

    def __repr__(self):
        return "operator.attrgetter(%s)" % ", ".join([repr(name) for name in self._names])


class itemgetter:
    """itemgetter(*keys) -> a function that returns these items of its argument"""

    def __init__(self, item, *items):
        self._items = (item,) + items
        self._item = item

    def __call__(self, obj):
        if len(self._items) == 1:
            return obj[self._item]
        return tuple([obj[item] for item in self._items])

    def __repr__(self):
        return "operator.itemgetter(%s)" % ", ".join([repr(item) for item in self._items])


class methodcaller:
    """methodcaller(name, *args, **kwargs) -> a function that calls this method of its argument"""

    def __init__(self, name, *args, **kwargs):
        if not isinstance(name, str):
            raise TypeError("method name must be a string")
        self._name = name
        self._args = args
        self._kwargs = kwargs

    def __call__(self, obj):
        return getattr(obj, self._name)(*self._args, **self._kwargs)

    def __repr__(self):
        args = [repr(self._name)] + [repr(arg) for arg in self._args]
        args += ["%s=%r" % pair for pair in self._kwargs.items()]
        return "operator.methodcaller(%s)" % ", ".join(args)


__abs__ = abs
__add__ = add
__and__ = and_
__concat__ = concat
__contains__ = contains
__delitem__ = delitem
__eq__ = eq
__floordiv__ = floordiv
__ge__ = ge
__getitem__ = getitem
__gt__ = gt
__index__ = index
__inv__ = __invert__ = inv
__le__ = le
__lshift__ = lshift
__lt__ = lt
__mod__ = mod
__mul__ = mul
__ne__ = ne
__neg__ = neg
__not__ = not_
__or__ = or_
__pos__ = pos
__pow__ = pow
__rshift__ = rshift
__setitem__ = setitem
__sub__ = sub
__truediv__ = truediv
__xor__ = xor
