# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The functools module. lru_cache is written in Go.

from collections import namedtuple as _namedtuple

WRAPPER_ASSIGNMENTS = ("__module__", "__name__", "__qualname__", "__doc__", "__annotations__")
WRAPPER_UPDATES = ("__dict__",)

_missing = object()


def update_wrapper(wrapper, wrapped, assigned=WRAPPER_ASSIGNMENTS, updated=WRAPPER_UPDATES):
    """update_wrapper(wrapper, wrapped) -> wrapper, with the name and documentation of wrapped"""
    for name in assigned:
        try:
            value = getattr(wrapped, name)
        except AttributeError:
            continue
        setattr(wrapper, name, value)
    for name in updated:
        for key, value in getattr(wrapped, name, {}).items():
            setattr(wrapper, key, value)
    wrapper.__wrapped__ = wrapped
    return wrapper


def wraps(wrapped, assigned=WRAPPER_ASSIGNMENTS, updated=WRAPPER_UPDATES):
    """wraps(wrapped) -> a decorator that calls update_wrapper"""
    return lambda wrapper: update_wrapper(wrapper, wrapped, assigned, updated)


def reduce(function, iterable, initial=_missing):
    """reduce(function, iterable[, initial]) -> function(function(first, second), third) and so on"""
    values = iter(iterable)
    if initial is _missing:
        for initial in values:
            break
        else:
            raise TypeError("reduce() of empty iterable with no initial value")
    for value in values:
        initial = function(initial, value)
    return initial


class partial:
    """partial(func, *args, **keywords) -> a function that calls func with these arguments and its own"""

    def __init__(self, func, *args, **keywords):
        if not callable(func):
            raise TypeError("the first argument must be callable")
        if isinstance(func, partial):
            args = func.args + args
            keywords = {**func.keywords, **keywords}
            func = func.func
        self.func = func
        self.args = args
        self.keywords = keywords

    def __call__(self, *args, **keywords):
        return self.func(*self.args, *args, **{**self.keywords, **keywords})

    def __repr__(self):
        args = [repr(self.func)]
        args.extend([repr(value) for value in self.args])
        args.extend(["%s=%r" % (name, value) for name, value in self.keywords.items()])
        return "functools.partial(" + ", ".join(args) + ")"


class partialmethod:
    """partialmethod(func, *args, **keywords) -> partial for a method of a class"""

    def __init__(self, func, *args, **keywords):
        self.func = func
        self.args = args
        self.keywords = keywords

    def __get__(self, instance, owner=None):
        func = self.func
        if hasattr(func, "__get__"):
            func = func.__get__(instance, owner)
        return partial(func, *self.args, **self.keywords)


class cached_property:
    """cached_property(func) -> a property that is calculated once for each instance"""

    def __init__(self, func):
        self.func = func
        self.attrname = None
        self.__doc__ = func.__doc__

    def __set_name__(self, owner, name):
        self.attrname = name

    def __get__(self, instance, owner=None):
        if instance is None:
            return self
        value = self.func(instance)
        instance.__dict__[self.attrname] = value
        return value


def cmp_to_key(mycmp):
    """cmp_to_key(mycmp) -> a key function for sorted() of a function that compares two values"""

    class K:
        def __init__(self, obj):
            self.obj = obj

        def __lt__(self, other):
            return mycmp(self.obj, other.obj) < 0

        def __gt__(self, other):
            return mycmp(self.obj, other.obj) > 0

        def __eq__(self, other):
            return mycmp(self.obj, other.obj) == 0

        def __le__(self, other):
            return mycmp(self.obj, other.obj) <= 0

        def __ge__(self, other):
            return mycmp(self.obj, other.obj) >= 0

    return K


def _order(name, result):
    # A comparison made of another one, where result gets the outcome and whether both are equal
    def compare(self, other):
        value = getattr(type(self), name)(self, other)
        if value is NotImplemented:
            return value
        return result(value, self, other)
    return compare


_orders = {
    "__lt__": (
        ("__gt__", lambda value, a, b: not value and a != b),
        ("__le__", lambda value, a, b: value or a == b),
        ("__ge__", lambda value, a, b: not value),
    ),
    "__le__": (
        ("__ge__", lambda value, a, b: not value or a == b),
        ("__lt__", lambda value, a, b: value and a != b),
        ("__gt__", lambda value, a, b: not value),
    ),
    "__gt__": (
        ("__lt__", lambda value, a, b: not value and a != b),
        ("__ge__", lambda value, a, b: value or a == b),
        ("__le__", lambda value, a, b: not value),
    ),
    "__ge__": (
        ("__le__", lambda value, a, b: not value or a == b),
        ("__gt__", lambda value, a, b: value and a != b),
        ("__lt__", lambda value, a, b: not value),
    ),
}


def total_ordering(cls):
    """total_ordering(cls) -> cls, with all comparisons made of __eq__ and one of the others"""
    defined = [name for name in ("__lt__", "__le__", "__gt__", "__ge__")
               if any([name in base.__dict__ for base in cls.__mro__ if base is not object])]
    if not defined:
        raise ValueError("must define at least one ordering operation: < > <= >=")
    for name, result in _orders[defined[0]]:
        if name not in defined:
            compare = _order(defined[0], result)
            compare.__name__ = name
            setattr(cls, name, compare)
    return cls


_CacheInfo = _namedtuple("CacheInfo", ["hits", "misses", "maxsize", "currsize"])


def lru_cache(maxsize=128, typed=False):
    """lru_cache(maxsize=128, typed=False) -> a decorator that remembers the results of a function"""
    if callable(maxsize):
        return _cached(maxsize, 128, typed)
    if maxsize is not None:
        maxsize = max(maxsize.__index__(), 0)
    return lambda function: _cached(function, maxsize, typed)


def _cached(function, maxsize, typed):
    wrapper = _lru_cache(function, maxsize, typed)
    wrapper.cache_info = lambda: _CacheInfo(*wrapper._info())
    wrapper.cache_parameters = lambda: {"maxsize": maxsize, "typed": typed}
    return update_wrapper(wrapper, function)


def cache(function):
    """cache(function) -> function, which remembers all its results"""
    return _cached(function, None, False)


def singledispatch(func):
    """singledispatch(func) -> a function that calls another one for each type of its first argument"""
    registry = {object: func}

    def dispatch(cls):
        for base in cls.__mro__:
            if base in registry:
                return registry[base]
        return func

    def classes(cls):
        found = getattr(cls, "__args__", (cls,)) if "Union" in type(cls).__name__ else (cls,)
        if all(isinstance(each, type) for each in found):
            return found
        return ()

    def register(cls, function=None):
        found = classes(cls)
        if function is None:
            if found:
                return lambda function: register(cls, function)
            hints = getattr(cls, "__annotations__", {})
            if not hints:
                raise TypeError("Invalid first argument to `register()`: %r. Use either `@register(some_class)` "
                                "or plain `@register` on an annotated function." % (cls,))
            function = cls
            code = getattr(function, "__code__", None)
            names = code.co_varnames if code else tuple(hints)
            name = next((name for name in names if name in hints), "return")
            cls = hints[name]
            found = classes(cls)
            if not found:
                raise TypeError("Invalid annotation for %r. %r is not a class." % (name, cls))
        if not found:
            raise TypeError("Invalid first argument to `register()`. %r is not a class or union type." % (cls,))
        for each in found:
            registry[each] = function
        return function

    def wrapper(*args, **keywords):
        if not args:
            raise TypeError("%s requires at least 1 positional argument" % func.__name__)
        return dispatch(type(args[0]))(*args, **keywords)

    wrapper.registry = registry
    wrapper.dispatch = dispatch
    wrapper.register = register
    return update_wrapper(wrapper, func)
