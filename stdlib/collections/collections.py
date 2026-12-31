# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# namedtuple and ChainMap. The other types of the collections module are written in Go.

_keywords = frozenset("""False None True and as assert async await break class continue def del
    elif else except finally for from global if import in is lambda nonlocal not or pass raise
    return try while with yield""".split())


class _NamedTuple:
    # Go code finds the values of an instance by _fields and _items, see TupleItems.
    _fields = ()
    _field_defaults = {}

    def __new__(cls, *args, **kwargs):
        fields = cls._fields
        if kwargs or len(args) != len(fields):
            args = cls._bind(args, kwargs)
        self = object.__new__(cls)
        self.__dict__["_items"] = args
        return self

    @classmethod
    def _bind(cls, args, kwargs):
        fields = cls._fields
        name = cls.__name__ + ".__new__()"
        if len(args) > len(fields):
            raise TypeError("%s takes %d positional arguments but %d were given" % (name, len(fields) + 1, len(args) + 1))
        values = list(args)
        missing = []
        for field in fields[len(args):]:
            if field in kwargs:
                values.append(kwargs.pop(field))
            elif field in cls._field_defaults:
                values.append(cls._field_defaults[field])
            else:
                missing.append(repr(field))
        for field in kwargs:
            if field in fields:
                raise TypeError("%s got multiple values for argument %r" % (name, field))
            raise TypeError("%s got an unexpected keyword argument %r" % (name, field))
        if missing:
            text = missing[-1]
            if len(missing) == 2:
                text = " and ".join(missing)
            elif len(missing) > 2:
                text = ", ".join(missing[:-1]) + ", and " + text
            raise TypeError("%s missing %d required positional argument%s: %s" % (
                name, len(missing), "s" if len(missing) > 1 else "", text))
        return tuple(values)

    @classmethod
    def _make(cls, iterable):
        "Make a new %s of the values of iterable"
        values = tuple(iterable)
        if len(values) != len(cls._fields):
            raise TypeError("Expected %d arguments, got %d" % (len(cls._fields), len(values)))
        return cls(*values)

    def _asdict(self):
        "Return a dict with the values by their names"
        return dict(zip(self._fields, self._items))

    def _replace(self, **kwargs):
        "Return a copy with other values for some of the fields"
        values = [kwargs.pop(field, value) for field, value in zip(self._fields, self._items)]
        if kwargs:
            raise ValueError("Got unexpected field names: %r" % list(kwargs))
        return self._make(values)

    def __repr__(self):
        values = ["%s=%r" % pair for pair in zip(self._fields, self._items)]
        return self.__class__.__name__ + "(" + ", ".join(values) + ")"

    def __iter__(self):
        return iter(self._items)

    def __len__(self):
        return len(self._items)

    def __bool__(self):
        return len(self._items) > 0

    def __getitem__(self, key):
        return self._items[key]

    def __contains__(self, value):
        return value in self._items

    def __hash__(self):
        return hash(self._items)

    def __eq__(self, other):
        return self._items == tuple(other) if isinstance(other, tuple) else NotImplemented

    def __ne__(self, other):
        return self._items != tuple(other) if isinstance(other, tuple) else NotImplemented

    def __lt__(self, other):
        return self._items < tuple(other) if isinstance(other, tuple) else NotImplemented

    def __le__(self, other):
        return self._items <= tuple(other) if isinstance(other, tuple) else NotImplemented

    def __gt__(self, other):
        return self._items > tuple(other) if isinstance(other, tuple) else NotImplemented

    def __ge__(self, other):
        return self._items >= tuple(other) if isinstance(other, tuple) else NotImplemented

    def __add__(self, other):
        return self._items + tuple(other) if isinstance(other, tuple) else NotImplemented

    def __radd__(self, other):
        return tuple(other) + self._items if isinstance(other, tuple) else NotImplemented

    def __mul__(self, count):
        return self._items * count

    __rmul__ = __mul__

    def count(self, value):
        return self._items.count(value)

    def index(self, value, *args):
        return self._items.index(value, *args)


def _field(i):
    return property(lambda self: self._items[i])


def namedtuple(typename, field_names, *, rename=False, defaults=None, module=None):
    """namedtuple(typename, field_names) -> a class for tuples whose values have a name"""
    if isinstance(field_names, str):
        field_names = field_names.replace(",", " ").split()
    names = [str(name) for name in field_names]
    typename = str(typename)
    if rename:
        for i, name in enumerate(names):
            if not name.isidentifier() or name in _keywords or name.startswith("_") or name in names[:i]:
                names[i] = "_%d" % i
    for name in [typename] + names:
        if not name.isidentifier():
            raise ValueError("Type names and field names must be valid identifiers: %r" % name)
        if name in _keywords:
            raise ValueError("Type names and field names cannot be a keyword: %r" % name)
    seen = set()
    for name in names:
        if name.startswith("_") and not rename:
            raise ValueError("Field names cannot start with an underscore: %r" % name)
        if name in seen:
            raise ValueError("Encountered duplicate field name: %r" % name)
        seen.add(name)

    values = {}
    if defaults is not None:
        defaults = tuple(defaults)
        if len(defaults) > len(names):
            raise TypeError("Got more default values than field names")
        values = dict(zip(names[len(names) - len(defaults):], defaults))

    class result(_NamedTuple):
        _fields = tuple(names)
        _field_defaults = values

    result.__name__ = result.__qualname__ = typename
    result.__module__ = module or "__main__"
    result.__doc__ = "%s(%s)" % (typename, ", ".join(names))
    for i, name in enumerate(names):
        setattr(result, name, _field(i))
    return result


class ChainMap:
    """ChainMap(*maps) -> a dict of several dicts, a key is found in the first one that has it"""

    def __init__(self, *maps):
        self.maps = list(maps) or [{}]

    def __missing__(self, key):
        raise KeyError(key)

    def __getitem__(self, key):
        for mapping in self.maps:
            if key in mapping:
                return mapping[key]
        return self.__missing__(key)

    def get(self, key, default=None):
        return self[key] if key in self else default

    def _merged(self):
        merged = {}
        for mapping in reversed(self.maps):
            merged.update(mapping)
        return merged

    def __len__(self):
        return len(self._merged())

    def __iter__(self):
        return iter(self._merged())

    def __contains__(self, key):
        return any([key in mapping for mapping in self.maps])

    def __bool__(self):
        return any(self.maps)

    def __repr__(self):
        return "ChainMap(" + ", ".join([repr(mapping) for mapping in self.maps]) + ")"

    def __eq__(self, other):
        if isinstance(other, ChainMap):
            other = other._merged()
        return self._merged() == other

    def keys(self):
        return self._merged().keys()

    def values(self):
        return self._merged().values()

    def items(self):
        return self._merged().items()

    def copy(self):
        return self.__class__(self.maps[0].copy(), *self.maps[1:])

    def new_child(self, m=None, **kwargs):
        if m is None:
            m = kwargs
        elif kwargs:
            m.update(kwargs)
        return self.__class__(m, *self.maps)

    @property
    def parents(self):
        return self.__class__(*self.maps[1:])

    def __setitem__(self, key, value):
        self.maps[0][key] = value

    def __delitem__(self, key):
        if key not in self.maps[0]:
            raise KeyError("Key not found in the first mapping: %r" % (key,))
        del self.maps[0][key]

    def setdefault(self, key, default=None):
        if key not in self:
            self[key] = default
        return self[key]

    def update(self, *args, **kwargs):
        self.maps[0].update(*args, **kwargs)

    def pop(self, key, *args):
        if key not in self.maps[0] and not args:
            raise KeyError("Key not found in the first mapping: %r" % (key,))
        return self.maps[0].pop(key, *args)

    def popitem(self):
        if not self.maps[0]:
            raise KeyError("No keys found in the first mapping.")
        return self.maps[0].popitem()

    def clear(self):
        self.maps[0].clear()
