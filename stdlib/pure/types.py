# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The types module

import abc as _abc

GenericAlias = type(list[int])
UnionType = type(int | None)
NoneType = type(None)
EllipsisType = type(...)
NotImplementedType = type(NotImplemented)


def _function(): yield


FunctionType = LambdaType = type(_function)
GeneratorType = type(_function())


async def _async(): pass


async def _async_generator(): yield


_value = _async()
CoroutineType = type(_value)
_value.close()
AsyncGeneratorType = type(_async_generator())
CodeType = type(_function.__code__)
BuiltinFunctionType = BuiltinMethodType = type(len)


class _Class:
    def method(self): pass


MethodType = type(_Class().method)
ModuleType = type(_abc)
DynamicClassAttribute = property
MemberDescriptorType = type(type("_Slots", (), {"__slots__": "x"}).x)
del _function, _Class, _async, _async_generator, _value


class SimpleNamespace:
    """SimpleNamespace(**kwargs) -> an object with these attributes"""

    def __init__(self, **kwargs):
        self.__dict__.update(kwargs)

    def __repr__(self):
        return "namespace(" + ", ".join(["%s=%r" % pair for pair in self.__dict__.items()]) + ")"

    def __eq__(self, other):
        if isinstance(other, SimpleNamespace):
            return self.__dict__ == other.__dict__
        return NotImplemented


class MappingProxyType:
    """MappingProxyType(mapping) -> the mapping, which can only be read"""

    def __init__(self, mapping):
        self.__dict__["_mapping"] = mapping

    def __getitem__(self, key): return self._mapping[key]
    def __contains__(self, key): return key in self._mapping
    def __iter__(self): return iter(self._mapping)
    def __len__(self): return len(self._mapping)
    def __reversed__(self): return reversed(self._mapping)
    def __eq__(self, other): return self._mapping == (other._mapping if isinstance(other, MappingProxyType) else other)
    def __or__(self, other): return self._mapping | (other._mapping if isinstance(other, MappingProxyType) else other)
    def __repr__(self): return "mappingproxy(%r)" % (self._mapping,)
    def __str__(self): return str(self._mapping)
    def __setattr__(self, name, value): raise AttributeError("'mappingproxy' object has no attribute %r" % name)
    def get(self, key, default=None): return self._mapping.get(key, default)
    def keys(self): return self._mapping.keys()
    def values(self): return self._mapping.values()
    def items(self): return self._mapping.items()
    def copy(self): return self._mapping.copy()


MappingProxyType.__name__ = MappingProxyType.__qualname__ = "mappingproxy"


def new_class(name, bases=(), kwds=None, exec_body=None):
    """new_class(name, bases=(), kwds=None, exec_body=None) -> a new class"""
    kwds = dict(kwds or {})
    meta = kwds.pop("metaclass", type(bases[0]) if bases else type)
    namespace = meta.__prepare__(name, bases, **kwds) if hasattr(meta, "__prepare__") else {}
    if exec_body is not None:
        exec_body(namespace)
    return meta(name, bases, namespace, **kwds)


def get_original_bases(cls):
    """get_original_bases(cls) -> the bases as they are in the source, such as Generic[T]"""
    return cls.__dict__.get("__orig_bases__", cls.__bases__)
