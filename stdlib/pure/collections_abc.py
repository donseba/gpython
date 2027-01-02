# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The collections.abc module

from abc import ABCMeta as _ABCMeta, abstractmethod as _abstractmethod
from collections import ChainMap as _ChainMap, deque as _deque
from types import GenericAlias as _GenericAlias


class _Meta(_ABCMeta):
    # An abstract class with _methods is the base of every class that has these methods
    def __subclasscheck__(cls, subclass):
        methods = cls.__dict__.get("_methods")
        if methods is not None and isinstance(subclass, type) and _class_has_methods(subclass, methods):
            return True
        return super().__subclasscheck__(subclass)


class Hashable(metaclass=_Meta):
    _methods = ("__hash__",)

    @_abstractmethod
    def __hash__(self): return 0


class Iterable(metaclass=_Meta):
    _methods = ("__iter__",)

    @_abstractmethod
    def __iter__(self):
        while False:
            yield None

    __class_getitem__ = classmethod(_GenericAlias)


class Iterator(Iterable):
    _methods = ("__iter__", "__next__")

    @_abstractmethod
    def __next__(self): raise StopIteration

    def __iter__(self): return self


class Reversible(Iterable):
    _methods = ("__reversed__", "__iter__")

    @_abstractmethod
    def __reversed__(self):
        while False:
            yield None


class Generator(Iterator):
    _methods = ("__iter__", "__next__", "send", "throw", "close")

    def __next__(self): return self.send(None)

    @_abstractmethod
    def send(self, value): raise StopIteration

    @_abstractmethod
    def throw(self, typ, val=None, tb=None): raise typ

    def close(self):
        try:
            self.throw(GeneratorExit)
        except (GeneratorExit, StopIteration):
            pass
        else:
            raise RuntimeError("generator ignored GeneratorExit")


class Awaitable(metaclass=_Meta):
    _methods = ("__await__",)

    @_abstractmethod
    def __await__(self): yield

    __class_getitem__ = classmethod(_GenericAlias)


class Coroutine(Awaitable):
    _methods = ("__await__", "send", "throw", "close")

    @_abstractmethod
    def send(self, value): raise StopIteration

    @_abstractmethod
    def throw(self, typ, val=None, tb=None): raise typ

    def close(self):
        try:
            self.throw(GeneratorExit)
        except (GeneratorExit, StopIteration):
            pass
        else:
            raise RuntimeError("coroutine ignored GeneratorExit")


class AsyncIterable(metaclass=_Meta):
    _methods = ("__aiter__",)

    @_abstractmethod
    def __aiter__(self): return AsyncIterator()

    __class_getitem__ = classmethod(_GenericAlias)


class AsyncIterator(AsyncIterable):
    _methods = ("__anext__", "__aiter__")

    @_abstractmethod
    async def __anext__(self): raise StopAsyncIteration

    def __aiter__(self): return self


class AsyncGenerator(AsyncIterator):
    _methods = ("__aiter__", "__anext__", "asend", "athrow", "aclose")

    async def __anext__(self): return await self.asend(None)

    @_abstractmethod
    async def asend(self, value): raise StopAsyncIteration

    @_abstractmethod
    async def athrow(self, typ, val=None, tb=None): raise typ

    async def aclose(self):
        try:
            await self.athrow(GeneratorExit)
        except (GeneratorExit, StopAsyncIteration):
            pass
        else:
            raise RuntimeError("asynchronous generator ignored GeneratorExit")


class Sized(metaclass=_Meta):
    _methods = ("__len__",)

    @_abstractmethod
    def __len__(self): return 0


class Container(metaclass=_Meta):
    _methods = ("__contains__",)

    @_abstractmethod
    def __contains__(self, x): return False

    __class_getitem__ = classmethod(_GenericAlias)


class Collection(Sized, Iterable, Container):
    _methods = ("__len__", "__iter__", "__contains__")


class _CallableAlias:
    # Callable[[int], str]
    def __init__(self, args, result):
        if not isinstance(args, list) and args is not ...:
            raise TypeError("Expected a list of types, an ellipsis, ParamSpec, or Concatenate. Got %r" % (args,))
        self.__origin__ = Callable
        self.__args__ = (..., result) if args is ... else tuple(args) + (result,)

    def __repr__(self):
        args = "..." if self.__args__[0] is ... else "[" + repr(list[self.__args__[:-1]])[5:-1] + "]"
        if len(self.__args__) == 1:
            args = "[]"
        return "collections.abc.Callable[%s, %s]" % (args, repr(list[self.__args__[-1]])[5:-1])

    def __eq__(self, other):
        return self.__args__ == other.__args__ if isinstance(other, _CallableAlias) else NotImplemented

    def __hash__(self): return hash(self.__args__)
    def __or__(self, other): return _union(self, other)
    def __ror__(self, other): return _union(other, self)


class Callable(metaclass=_Meta):
    _methods = ("__call__",)

    @_abstractmethod
    def __call__(self, *args, **kwds): return False

    def __class_getitem__(cls, item):
        if not isinstance(item, tuple) or len(item) != 2:
            raise TypeError("Callable must be used as Callable[[arg, ...], result].")
        return _CallableAlias(*item)


class Set(Collection):
    def __le__(self, other):
        if not isinstance(other, Set):
            return NotImplemented
        return len(self) <= len(other) and all([item in other for item in self])

    def __lt__(self, other):
        if not isinstance(other, Set):
            return NotImplemented
        return len(self) < len(other) and self.__le__(other)

    def __gt__(self, other):
        if not isinstance(other, Set):
            return NotImplemented
        return len(self) > len(other) and self.__ge__(other)

    def __ge__(self, other):
        if not isinstance(other, Set):
            return NotImplemented
        return len(self) >= len(other) and all([item in self for item in other])

    def __eq__(self, other):
        if not isinstance(other, Set):
            return NotImplemented
        return len(self) == len(other) and self.__le__(other)

    @classmethod
    def _from_iterable(cls, it): return cls(it)

    def __and__(self, other):
        if not isinstance(other, Iterable):
            return NotImplemented
        return self._from_iterable([value for value in other if value in self])

    __rand__ = __and__

    def isdisjoint(self, other):
        for value in other:
            if value in self:
                return False
        return True

    def __or__(self, other):
        if not isinstance(other, Iterable):
            return NotImplemented
        return self._from_iterable(list(self) + list(other))

    __ror__ = __or__

    def __sub__(self, other):
        if not isinstance(other, Iterable):
            return NotImplemented
        other = other if isinstance(other, Set) else self._from_iterable(other)
        return self._from_iterable([value for value in self if value not in other])

    def __rsub__(self, other):
        if not isinstance(other, Iterable):
            return NotImplemented
        return self._from_iterable([value for value in other if value not in self])

    def __xor__(self, other):
        if not isinstance(other, Iterable):
            return NotImplemented
        other = other if isinstance(other, Set) else self._from_iterable(other)
        return (self - other) | (other - self)

    __rxor__ = __xor__
    __hash__ = None

    def _hash(self): return hash(frozenset(self))


class MutableSet(Set):
    @_abstractmethod
    def add(self, value): raise NotImplementedError

    @_abstractmethod
    def discard(self, value): raise NotImplementedError

    def remove(self, value):
        if value not in self:
            raise KeyError(value)
        self.discard(value)

    def pop(self):
        for value in self:
            self.discard(value)
            return value
        raise KeyError

    def clear(self):
        for value in list(self):
            self.discard(value)

    def __ior__(self, it):
        for value in it:
            self.add(value)
        return self

    def __iand__(self, it):
        for value in self - it:
            self.discard(value)
        return self

    def __isub__(self, it):
        for value in list(it):
            self.discard(value)
        return self

    def __ixor__(self, it):
        for value in list(it):
            if value in self:
                self.discard(value)
            else:
                self.add(value)
        return self


class MappingView(Sized):
    def __init__(self, mapping): self._mapping = mapping
    def __len__(self): return len(self._mapping)
    def __repr__(self): return "%s(%r)" % (type(self).__name__, self._mapping)

    __class_getitem__ = classmethod(_GenericAlias)


class KeysView(MappingView, Set):
    @classmethod
    def _from_iterable(cls, it): return set(it)
    def __contains__(self, key): return key in self._mapping
    def __iter__(self): return iter(self._mapping)


class ItemsView(MappingView, Set):
    @classmethod
    def _from_iterable(cls, it): return set(it)

    def __contains__(self, item):
        key, value = item
        try:
            found = self._mapping[key]
        except KeyError:
            return False
        return found is value or found == value

    def __iter__(self):
        for key in self._mapping:
            yield (key, self._mapping[key])


class ValuesView(MappingView, Collection):
    def __contains__(self, value):
        for key in self._mapping:
            found = self._mapping[key]
            if found is value or found == value:
                return True
        return False

    def __iter__(self):
        for key in self._mapping:
            yield self._mapping[key]


class Mapping(Collection):
    @_abstractmethod
    def __getitem__(self, key): raise KeyError

    def get(self, key, default=None):
        try:
            return self[key]
        except KeyError:
            return default

    def __contains__(self, key):
        try:
            self[key]
        except KeyError:
            return False
        return True

    def keys(self): return KeysView(self)
    def items(self): return ItemsView(self)
    def values(self): return ValuesView(self)

    def __eq__(self, other):
        if not isinstance(other, Mapping):
            return NotImplemented
        return dict(self.items()) == dict(other.items())

    __reversed__ = None
    __hash__ = None


class MutableMapping(Mapping):
    _missing = object()

    @_abstractmethod
    def __setitem__(self, key, value): raise KeyError

    @_abstractmethod
    def __delitem__(self, key): raise KeyError

    def pop(self, key, default=_missing):
        try:
            value = self[key]
        except KeyError:
            if default is self._missing:
                raise
            return default
        del self[key]
        return value

    def popitem(self):
        for key in self:
            value = self[key]
            del self[key]
            return key, value
        raise KeyError

    def clear(self):
        for key in list(self):
            del self[key]

    def update(self, other=(), **kwds):
        if isinstance(other, Mapping) or hasattr(other, "keys"):
            for key in other.keys():
                self[key] = other[key]
        else:
            for key, value in other:
                self[key] = value
        for key, value in kwds.items():
            self[key] = value

    def setdefault(self, key, default=None):
        try:
            return self[key]
        except KeyError:
            self[key] = default
        return default


class Sequence(Reversible, Collection):
    @_abstractmethod
    def __getitem__(self, index): raise IndexError

    def __iter__(self):
        i = 0
        try:
            while True:
                yield self[i]
                i += 1
        except IndexError:
            return

    def __contains__(self, value):
        for item in self:
            if item is value or item == value:
                return True
        return False

    def __reversed__(self):
        for i in reversed(range(len(self))):
            yield self[i]

    def index(self, value, start=0, stop=None):
        if start < 0:
            start = max(len(self) + start, 0)
        if stop is None:
            stop = len(self)
        elif stop < 0:
            stop += len(self)
        for i in range(start, min(stop, len(self))):
            if self[i] is value or self[i] == value:
                return i
        raise ValueError

    def count(self, value): return sum([1 for item in self if item is value or item == value])


class MutableSequence(Sequence):
    @_abstractmethod
    def __setitem__(self, index, value): raise IndexError

    @_abstractmethod
    def __delitem__(self, index): raise IndexError

    @_abstractmethod
    def insert(self, index, value): raise IndexError

    def append(self, value): self.insert(len(self), value)

    def clear(self):
        while len(self) > 0:
            self.pop()

    def reverse(self):
        n = len(self)
        for i in range(n // 2):
            self[i], self[n - i - 1] = self[n - i - 1], self[i]

    def extend(self, values):
        for value in list(values) if values is self else values:
            self.append(value)

    def pop(self, index=-1):
        value = self[index]
        del self[index]
        return value

    def remove(self, value): del self[self.index(value)]

    def __iadd__(self, values):
        self.extend(values)
        return self


class ByteString(Sequence):
    pass


class Buffer(metaclass=_Meta):
    pass


def _register(base, *classes):
    for cls in classes:
        base.register(cls)


# The types of Go do not have all of their special methods, so they are all named here
_views = (type({}.keys()), type({}.values()), type({}.items()))
_iterators = (type(iter([])), type(iter(range(0))), type(iter(_deque())), type(reversed([])), enumerate, map, filter, zip)
_register(Hashable, *[cls for cls in (int, str, tuple, float, range, type(len)) if not issubclass(cls, Hashable)])
_register(Iterator, *_iterators)
_register(Generator, type(x for x in ()))
_register(Sequence, tuple, str, range, bytes)
_register(MutableSequence, list, _deque)
_register(ByteString, bytes)
_register(Buffer, bytes)
_register(Set, frozenset)
_register(MutableSet, set)
_register(MutableMapping, dict, _ChainMap)
_register(KeysView, _views[0])
_register(ValuesView, _views[1])
_register(ItemsView, _views[2])
_register(Reversible, dict, *_views)
_register(Callable, type(len), type(len.__call__), type, type(lambda: 0), type([].append))
