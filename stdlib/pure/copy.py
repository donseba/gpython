# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The copy module

from collections import deque as _deque


class Error(Exception):
    """A value that can not be copied"""


error = Error

_containers = (list, dict, set, _deque)
_values = (str, int, float, bytes, complex, frozenset)


def _new(x, cls):
    # An instance of a class with the attributes of x, without calling __init__
    for base in _values:
        if isinstance(x, base):
            return base.__new__(cls, _native(x))
    return cls.__new__(cls)


def _fill(y, x, copied):
    # Put the items of a container in its copy, without the methods of a subclass
    if isinstance(x, list):
        list.extend(y, copied)
    elif isinstance(x, dict):
        for key, value in copied:
            dict.__setitem__(y, key, value)
    elif isinstance(x, set):
        set.update(y, copied)


def _is_instance(x):
    return not isinstance(x, type) and _is_script(type(x))


def _slots(x):
    # The names of the __slots__ that have a value
    names = []
    for cls in type(x).__mro__:
        slots = cls.__dict__.get("__slots__", ())
        for name in (slots,) if isinstance(slots, str) else slots:
            if name[:2] == "__" and name[-2:] != "__":
                name = "_" + cls.__name__.lstrip("_") + name
            if name not in ("__dict__", "__weakref__") and hasattr(x, name):
                names.append(name)
    return names


def copy(x):
    """copy(x) -> a copy of x with the same items"""
    cls = type(x)
    if cls in (list, dict, set, _deque):
        return x.copy()
    if isinstance(x, type) or cls in _values or cls in (tuple, bool, type(None)):
        return x
    method = getattr(cls, "__copy__", None)
    if method is not None:
        return method(x)
    if isinstance(x, BaseException):
        y = _exception(x)
        y.__dict__.update(x.__dict__)
        return y
    if isinstance(x, _containers) and not _is_instance(x):
        return x.copy()
    if not _is_instance(x):
        _check(x)
        return x
    if isinstance(x, tuple):
        y = tuple.__new__(cls, tuple.__iter__(x))
    else:
        y = _new(x, cls)
    _fill(y, x, list(dict.items(x)) if isinstance(x, dict) else list(_native(x)) if isinstance(x, _containers) else ())
    _set_state(y, x, getattr(x, "__dict__", {}))
    return y


def _set_state(y, x, state, memo=None):
    method = getattr(type(y), "__setstate__", None)
    if method is not None:
        getter = getattr(type(x), "__getstate__", None)
        method(y, state if getter is None else getter(x))
        return
    if state:
        y.__dict__.update(state)
    for name in _slots(x):
        value = getattr(x, name)
        object.__setattr__(y, name, value if memo is None else deepcopy(value, memo))


def _check(x):
    name = type(x).__name__
    if name in ("generator", "module", "TextIOWrapper", "file", "list_iterator"):
        raise TypeError("cannot pickle '%s' object" % name)


def deepcopy(x, memo=None, _nil=[]):
    """deepcopy(x, memo=None) -> a copy of x with copies of its items"""
    cls = type(x)
    if cls in (int, str, float, bool, type(None)):
        return x
    if memo is None:
        memo = {}
    key = id(x)
    y = memo.get(key, _nil)
    if y is not _nil:
        return y

    if cls is list:
        y = []
        memo[key] = y
        for item in x:
            y.append(deepcopy(item, memo))
    elif cls is dict:
        y = {}
        memo[key] = y
        for name, value in x.items():
            y[deepcopy(name, memo)] = deepcopy(value, memo)
    elif cls is tuple:
        y = tuple([deepcopy(item, memo) for item in x])
        if key in memo:
            return memo[key]  # it is in one of its own items
        for a, b in zip(x, y):
            if a is not b:
                break
        else:
            y = x
    elif isinstance(x, type):
        return x
    else:
        method = getattr(cls, "__deepcopy__", None)
        if method is not None:
            y = method(x, memo)
        else:
            y = _deep(x, cls, memo)
    memo[key] = y
    if y is not x:
        memo.setdefault(id(memo), []).append(x)  # keep x, as its id is used
    return y


def _deep(x, cls, memo):
    if isinstance(x, (set, frozenset)) and not _is_instance(x):
        return cls([deepcopy(item, memo) for item in x])
    if isinstance(x, (dict, _deque)) and not _is_instance(x):
        # Counter, defaultdict etc.
        y = x.copy()
        y.clear()
        memo[id(x)] = y
        if isinstance(x, dict):
            for name, value in x.items():
                y[deepcopy(name, memo)] = deepcopy(value, memo)
        else:
            y.extend([deepcopy(item, memo) for item in x])
        return y
    if isinstance(x, BaseException):
        y = _exception(x, deepcopy(x.args, memo))
        memo[id(x)] = y
        y.__dict__.update(deepcopy(x.__dict__, memo))
        return y
    if not _is_instance(x):
        _check(x)
        return x
    if isinstance(x, tuple):
        y = tuple.__new__(cls, [deepcopy(item, memo) for item in tuple.__iter__(x)])
    else:
        y = _new(x, cls)
    memo[id(x)] = y
    if isinstance(x, dict):
        _fill(y, x, [(deepcopy(name, memo), deepcopy(value, memo)) for name, value in dict.items(x)])
    elif isinstance(x, _containers):
        _fill(y, x, [deepcopy(item, memo) for item in _native(x)])
    _set_state(y, x, deepcopy(getattr(x, "__dict__", {}), memo), memo)
    return y


def replace(obj, **changes):
    """replace(obj, **changes) -> a copy of obj with other values for some fields"""
    method = getattr(type(obj), "__replace__", None)
    if method is None:
        raise TypeError("replace() does not support %s objects" % type(obj).__name__)
    return method(obj, **changes)
