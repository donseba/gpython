# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The abc module


def abstractmethod(function):
    """abstractmethod(function) -> function, which a subclass has to replace"""
    function.__isabstractmethod__ = True
    return function


class ABCMeta(type):
    """The metaclass of classes with abstract methods"""

    def __new__(mcls, name, bases, namespace, **kwargs):
        cls = super().__new__(mcls, name, bases, namespace, **kwargs)
        cls._abc_registry = []
        cls._abc_children = []
        for base in cls.__mro__[1:]:
            if isinstance(type(base), type) and "_abc_children" in base.__dict__:
                base._abc_children.append(cls)
        return update_abstractmethods(cls)

    def register(cls, subclass):
        """register(subclass) -> subclass, which counts as a subclass from now on"""
        if not isinstance(subclass, type):
            raise TypeError("Can only register classes")
        if issubclass(cls, subclass):
            if issubclass(subclass, cls):
                return subclass
            raise RuntimeError("Refusing to create an inheritance cycle")
        cls._abc_registry.append(subclass)
        return subclass

    def __instancecheck__(cls, instance):
        return cls.__subclasscheck__(type(instance))

    def __subclasscheck__(cls, subclass):
        if not isinstance(subclass, type):
            raise TypeError("issubclass() arg 1 must be a class")
        hook = getattr(cls, "__subclasshook__", None)
        if hook is not None:
            result = hook(subclass)
            if result is not NotImplemented:
                return bool(result)
        if type.__subclasscheck__(cls, subclass):
            return True
        for child in cls._abc_children:
            for registered in child._abc_registry:
                if issubclass(subclass, registered):
                    return True
        for registered in cls._abc_registry:
            if issubclass(subclass, registered):
                return True
        return False


def update_abstractmethods(cls):
    """update_abstractmethods(cls) -> cls, after looking for its abstract methods again"""
    names = {name for name, value in cls.__dict__.items() if getattr(value, "__isabstractmethod__", False)}
    for base in cls.__bases__:
        for name in getattr(base, "__abstractmethods__", ()):
            if getattr(getattr(cls, name, None), "__isabstractmethod__", False):
                names.add(name)
    cls.__abstractmethods__ = frozenset(names)
    return cls


class ABC(metaclass=ABCMeta):
    """A base class for classes with abstract methods"""

