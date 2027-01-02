# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The typing module. Types are only information: nothing checks them when a script runs.

import collections.abc as _abc
from abc import ABCMeta as _ABCMeta, abstractmethod as _abstractmethod
from collections import OrderedDict as _OrderedDict, defaultdict as _defaultdict, deque as _deque, \
    Counter as _Counter, ChainMap as _ChainMap, namedtuple as _namedtuple
from types import GenericAlias as _ItemAlias, UnionType as _UnionType, FunctionType as _FunctionType

TYPE_CHECKING = False
Text = str


def _type_repr(obj):
    if isinstance(obj, type):
        if obj.__module__ == "builtins":
            return obj.__qualname__
        return obj.__module__ + "." + obj.__qualname__
    if obj is ...:
        return "..."
    if isinstance(obj, _FunctionType):
        return obj.__name__
    if isinstance(obj, (list, tuple)):
        return "[" + ", ".join([_type_repr(item) for item in obj]) + "]"
    return repr(obj)


def _check(arg, message="Parameters to generic types must be types."):
    # None and text stand for a type
    if arg is None:
        return type(None)
    if isinstance(arg, str):
        return ForwardRef(arg)
    if isinstance(arg, _Form) and arg._name in ("Generic", "ClassVar", "Final", "Optional", "Union") or arg is Generic or arg is Protocol:
        raise TypeError("Plain %s is not valid as type argument" % (arg,))
    if isinstance(arg, (type, _Base, _ItemAlias, _UnionType, TypeVar, ForwardRef)) or arg is ... or callable(arg):
        return arg
    if type(arg) is tuple:
        raise TypeError("%s Got %r." % (message, arg))
    return arg


def _parameters(args):
    found = []
    for arg in args:
        if isinstance(arg, TypeVar):
            inner = (arg,)
        elif isinstance(arg, (list, tuple)):
            inner = _parameters(arg)
        elif isinstance(arg, type):
            inner = ()
        else:
            inner = getattr(arg, "__parameters__", ())
        for item in inner:
            if item not in found:
                found.append(item)
    return tuple(found)


def _substitute(args, names):
    result = []
    for arg in args:
        if isinstance(arg, TypeVar):
            arg = names.get(arg, arg)
        elif isinstance(arg, (list, tuple)):
            arg = type(arg)(_substitute(arg, names))
        elif not isinstance(arg, type) and getattr(arg, "__parameters__", ()):
            arg = arg[tuple([names.get(item, item) for item in arg.__parameters__])]
        result.append(arg)
    return result


class _Base:
    # Everything that can be used with | as a type
    def __or__(self, other): return Union[self, other]
    def __ror__(self, other): return Union[other, self]


class ForwardRef(_Base):
    """A type whose name is given as text"""

    def __init__(self, arg, is_argument=True, module=None, *, is_class=False):
        if not isinstance(arg, str):
            raise TypeError("Forward reference must be a string -- got %r" % (arg,))
        self.__forward_arg__ = arg

    def _evaluate(self, globalns, localns):
        return eval(self.__forward_arg__, globalns, localns)

    def __eq__(self, other):
        return self.__forward_arg__ == other.__forward_arg__ if isinstance(other, ForwardRef) else NotImplemented

    def __hash__(self): return hash(self.__forward_arg__)
    def __repr__(self): return "ForwardRef(%r)" % self.__forward_arg__


class TypeVar(_Base):
    """TypeVar(name) -> a type that is filled in later"""

    def __init__(self, name, *constraints, bound=None, covariant=False, contravariant=False, infer_variance=False):
        if covariant and contravariant:
            raise ValueError("Bivariant types are not supported.")
        if len(constraints) == 1:
            raise TypeError("A single constraint is not allowed")
        if constraints and bound is not None:
            raise TypeError("Constraints cannot be combined with bound=...")
        self.__name__ = name
        self.__bound__ = None if bound is None else _check(bound, "Bound must be a type.")
        self.__constraints__ = tuple([_check(item) for item in constraints])
        self.__covariant__ = bool(covariant)
        self.__contravariant__ = bool(contravariant)
        self.__infer_variance__ = bool(infer_variance)
        self.__module__ = "__main__"

    def __typing_subst__(self, arg): return arg
    def __repr__(self): return ("+" if self.__covariant__ else "-" if self.__contravariant__ else "~") + self.__name__
    def __mro_entries__(self, bases): raise TypeError("Cannot subclass an instance of TypeVar")


class ParamSpec(TypeVar):
    """ParamSpec(name) -> the arguments of a function, which are filled in later"""

    def __init__(self, name, *, bound=None, covariant=False, contravariant=False):
        super().__init__(name, bound=bound, covariant=covariant, contravariant=contravariant)
        self.args = _Name(name + ".args")
        self.kwargs = _Name(name + ".kwargs")


class TypeVarTuple(TypeVar):
    """TypeVarTuple(name) -> any number of types, which are filled in later"""

    def __init__(self, name): super().__init__(name)
    def __repr__(self): return self.__name__
    def __iter__(self): yield Unpack[self]


class _Name(_Base):
    def __init__(self, name): self._name = name
    def __repr__(self): return self._name


class NewType(_Base):
    """NewType(name, tp) -> a function that returns its argument, as another name for a type"""

    def __init__(self, name, tp):
        self.__name__ = self.__qualname__ = name
        self.__supertype__ = tp
        self.__module__ = "__main__"

    def __call__(self, x): return x
    def __repr__(self): return self.__module__ + "." + self.__qualname__

    def __mro_entries__(self, bases):
        raise TypeError("Cannot subclass an instance of NewType. Perhaps you were looking for: `%s = NewType(%r, %s)`" % (
            self.__name__, self.__name__, self.__name__))


def _check_instantiable(alias):
    origin = alias.__origin__
    if alias._name and (origin in (list, dict, set, frozenset, tuple, type) or origin.__module__ == "collections.abc"):
        raise TypeError("Type %s cannot be instantiated; use %s() instead" % (alias._name, origin.__name__))


class _GenericAlias(_Base):
    # A type with arguments, such as List[int]
    def __init__(self, origin, args, name=None):
        self.__origin__ = origin
        self.__args__ = args
        self.__parameters__ = _parameters(args)
        self._name = name

    def _copy(self, args): return type(self)(self.__origin__, args, self._name)

    def __getitem__(self, params):
        if self.__origin__ in (Generic, Protocol):
            raise TypeError("Cannot subscript already-subscripted %r" % (self,))
        params = params if isinstance(params, tuple) else (params,)
        params = tuple([item if isinstance(item, list) else _check(item) for item in params])
        names = self.__parameters__
        if not names:
            raise TypeError("%r is not a generic class" % (self,))
        if len(names) == 1 and isinstance(names[0], ParamSpec) and not isinstance(params[0], (list, ParamSpec)):
            params = (list(params),)
        _check_count(self, params, names)
        return self._copy(tuple(_substitute(self.__args__, dict(zip(names, params)))))

    def __call__(self, *args, **kwargs):
        _check_instantiable(self)
        result = self.__origin__(*args, **kwargs)
        try:
            result.__orig_class__ = self
        except AttributeError:
            pass
        return result

    def __getattr__(self, name):
        if "__origin__" in self.__dict__ and not (name[:2] == name[-2:] == "__"):
            return getattr(self.__origin__, name)
        raise AttributeError(name)

    def __mro_entries__(self, bases):
        if self._name and self.__origin__ not in (Generic, Protocol):
            for base in bases[bases.index(self) + 1:]:
                if isinstance(base, _GenericAlias) or isinstance(base, type) and issubclass(base, Generic):
                    return (self.__origin__,)
            return (self.__origin__, Generic)
        if self.__origin__ is Generic:
            # Another base that is generic already has Generic in it
            for base in bases[bases.index(self) + 1:]:
                if isinstance(base, _GenericAlias) and base is not self or isinstance(base, type) and issubclass(base, Generic):
                    return ()
        return (self.__origin__,)

    def __instancecheck__(self, obj):
        raise TypeError("Subscripted generics cannot be used with class and instance checks")

    __subclasscheck__ = __instancecheck__

    def __eq__(self, other):
        if not isinstance(other, _GenericAlias):
            return NotImplemented
        return self.__origin__ == other.__origin__ and self.__args__ == other.__args__

    def __hash__(self): return hash((self.__origin__, self.__args__))

    def __repr__(self):
        name = "typing." + self._name if self._name else _type_repr(self.__origin__)
        return "%s[%s]" % (name, ", ".join([_type_repr(arg) for arg in self.__args__]) or "()")


def _check_count(alias, params, names):
    if len(params) != len(names):
        if any([isinstance(name, TypeVarTuple) for name in names]):
            return
        raise TypeError("Too %s arguments for %s; actual %d, expected %d" % (
            "many" if len(params) > len(names) else "few", alias, len(params), len(names)))


class _UnionGenericAlias(_GenericAlias):
    def _copy(self, args): return Union[args]

    def __eq__(self, other):
        if not isinstance(other, (_UnionGenericAlias, _UnionType)):
            return NotImplemented
        return set(self.__args__) == set(other.__args__)

    def __hash__(self): return hash(frozenset(self.__args__))
    def __instancecheck__(self, obj): return isinstance(obj, self.__args__)
    def __subclasscheck__(self, cls): return issubclass(cls, self.__args__)

    def __repr__(self):
        args = self.__args__
        if len(args) == 2 and type(None) in args:
            return "typing.Optional[%s]" % _type_repr(args[0] if args[1] is type(None) else args[1])
        return super().__repr__()


class _CallableAlias(_GenericAlias):
    def _copy(self, args):
        if len(args) == 2 and isinstance(args[0], list):
            args = tuple(args[0]) + args[1:]
        return _CallableAlias(self.__origin__, args, self._name)

    def __repr__(self):
        args = self.__args__
        if len(args) == 2 and (args[0] is ... or isinstance(args[0], ParamSpec)):
            return super().__repr__()
        return "typing.Callable[[%s], %s]" % (", ".join([_type_repr(arg) for arg in args[:-1]]), _type_repr(args[-1]))


class _LiteralAlias(_GenericAlias):
    def __eq__(self, other):
        if not isinstance(other, _LiteralAlias):
            return NotImplemented
        return set([(arg, type(arg)) for arg in self.__args__]) == set([(arg, type(arg)) for arg in other.__args__])

    def __hash__(self): return hash(frozenset([(arg, type(arg)) for arg in self.__args__]))

    def __repr__(self): return "typing.Literal[%s]" % ", ".join([repr(arg) for arg in self.__args__])


class _AnnotatedAlias(_GenericAlias):
    def __init__(self, origin, metadata):
        super().__init__(origin, (origin,), "Annotated")
        self.__metadata__ = metadata

    def _copy(self, args): return _AnnotatedAlias(args[0], self.__metadata__)

    def __eq__(self, other):
        if not isinstance(other, _AnnotatedAlias):
            return NotImplemented
        return self.__origin__ == other.__origin__ and self.__metadata__ == other.__metadata__

    def __hash__(self): return hash((self.__origin__, self.__metadata__))

    def __repr__(self):
        return "typing.Annotated[%s, %s]" % (_type_repr(self.__origin__), ", ".join([repr(item) for item in self.__metadata__]))


class _Generic(_Base):
    # A type without its arguments, such as List
    def __init__(self, name, origin, count):
        self._name = name
        self.__origin__ = origin
        self._count = count
        self.__module__ = "typing"
        self.__doc__ = "A generic version of %s.%s." % (origin.__module__, origin.__qualname__)

    def __getitem__(self, params):
        params = params if isinstance(params, tuple) else (params,)
        params = tuple([_check(item) for item in params])
        if self._count >= 0 and len(params) != self._count:
            raise TypeError("Too %s arguments for %r; actual %d, expected %d" % (
                "many" if len(params) > self._count else "few", self, len(params), self._count))
        return _GenericAlias(self.__origin__, params, self._name)

    def __call__(self, *args, **kwargs):
        _check_instantiable(self)
        return self.__origin__(*args, **kwargs)

    def __getattr__(self, name):
        if "__origin__" in self.__dict__ and not (name[:2] == name[-2:] == "__"):
            return getattr(self.__origin__, name)
        raise AttributeError(name)

    def __mro_entries__(self, bases): return (self.__origin__,)
    def __instancecheck__(self, obj): return isinstance(obj, self.__origin__)
    def __subclasscheck__(self, cls): return issubclass(cls, self.__origin__)
    def __repr__(self): return "typing." + self._name


class _TupleType(_Generic):
    def __getitem__(self, params):
        params = params if isinstance(params, tuple) else (params,)
        return _GenericAlias(tuple, tuple([_check(item) for item in params]), "Tuple")


class _CallableType(_Generic):
    def __getitem__(self, params):
        if not isinstance(params, tuple) or len(params) != 2:
            raise TypeError("Callable must be used as Callable[[arg, ...], result].")
        args, result = params
        if isinstance(args, list):
            args = tuple([_check(item) for item in args])
        else:
            args = (args,)
        return _CallableAlias(_abc.Callable, args + (_check(result),), "Callable")


class _Form(_Base):
    # A name that is not a type, such as Optional
    def __init__(self, name, get=None):
        self._name = name
        self._get = get

    def __getitem__(self, params):
        if self._get is None:
            raise TypeError("%r is not subscriptable" % (self,))
        return self._get(self, params)

    def __call__(self, *args, **kwargs): raise TypeError("Cannot instantiate %r" % (self,))
    def __mro_entries__(self, bases): raise TypeError("Cannot subclass %r" % (self,))
    def __instancecheck__(self, obj): raise TypeError("%r cannot be used with isinstance()" % (self,))
    def __subclasscheck__(self, cls): raise TypeError("%r cannot be used with issubclass()" % (self,))
    def __repr__(self): return "typing." + self._name


def _single(form, arg):
    return _GenericAlias(form, (_check(arg, "%r accepts only single type." % (form,)),), form._name)


def _union(form, params):
    if params == ():
        raise TypeError("Cannot take a Union of no types.")
    params = params if isinstance(params, tuple) else (params,)
    args = []
    for item in params:
        item = _check(item, "Union[arg, ...]: each arg must be a type.")
        for part in item.__args__ if isinstance(item, (_UnionGenericAlias, _UnionType)) else (item,):
            if part not in args:
                args.append(part)
    if len(args) == 1:
        return args[0]
    return _UnionGenericAlias(Union, tuple(args), "Union")


def _optional(form, arg):
    return Union[_check(arg, "typing.Optional requires a single type."), type(None)]


def _literal(form, params):
    args = []
    for item in params if isinstance(params, tuple) else (params,):
        for part in item.__args__ if isinstance(item, _LiteralAlias) else (item,):
            if (part, type(part)) not in [(arg, type(arg)) for arg in args]:
                args.append(part)
    return _LiteralAlias(Literal, tuple(args), "Literal")


def _annotated(form, params):
    if not isinstance(params, tuple) or len(params) < 2:
        raise TypeError("Annotated[...] should be used with at least two arguments (a type and an annotation).")
    origin = _check(params[0], "Annotated[t, ...]: t must be a type.")
    metadata = tuple(params[1:])
    if isinstance(origin, _AnnotatedAlias):
        return _AnnotatedAlias(origin.__origin__, origin.__metadata__ + metadata)
    return _AnnotatedAlias(origin, metadata)


def _concatenate(form, params):
    params = params if isinstance(params, tuple) else (params,)
    return _GenericAlias(form, tuple([_check(item) for item in params]), form._name)


Union = _Form("Union", _union)
Optional = _Form("Optional", _optional)
Literal = _Form("Literal", _literal)
Annotated = _Form("Annotated", _annotated)
ClassVar = _Form("ClassVar", _single)
Final = _Form("Final", _single)
Required = _Form("Required", _single)
NotRequired = _Form("NotRequired", _single)
TypeGuard = _Form("TypeGuard", _single)
Unpack = _Form("Unpack", _single)
Concatenate = _Form("Concatenate", _concatenate)
NoReturn = _Form("NoReturn")
Never = _Form("Never")
Self = _Form("Self")
LiteralString = _Form("LiteralString")
TypeAlias = _Form("TypeAlias")


class _AnyMeta(type):
    def __instancecheck__(self, obj):
        if self is Any:
            raise TypeError("typing.Any cannot be used with isinstance()")
        return super().__instancecheck__(obj)

    def __repr__(self): return "typing.Any" if self is Any else super().__repr__()


class Any(metaclass=_AnyMeta):
    """Every type"""

    def __new__(cls, *args, **kwargs):
        if cls is Any:
            raise TypeError("Any cannot be instantiated")
        return super().__new__(cls)


class Generic:
    """The base class for a class with type variables, as in class Stack(Generic[T])"""

    def __class_getitem__(cls, params):
        params = params if isinstance(params, tuple) else (params,)
        params = tuple([item if isinstance(item, list) else _check(item) for item in params])
        if cls in (Generic, Protocol):
            if not params:
                raise TypeError("Parameter list to %s[...] cannot be empty" % cls.__qualname__)
            for item in params:
                if not isinstance(item, (TypeVar, _GenericAlias)):
                    raise TypeError("Parameters to %s[...] must all be type variables or parameter specification variables." % cls.__name__)
            if len(set(params)) != len(params):
                raise TypeError("Parameters to %s[...] must all be unique" % cls.__name__)
            return _GenericAlias(cls, params, cls.__name__)
        names = getattr(cls, "__parameters__", ())
        if not names:
            raise TypeError("%r is not a generic class" % (cls,))
        _check_count(cls, params, names)
        return _GenericAlias(cls, params)

    def __init_subclass__(cls, *args, **kwargs):
        super().__init_subclass__(*args, **kwargs)
        bases = cls.__dict__.get("__orig_bases__", ())
        found = _parameters(bases)
        for base in bases:
            if isinstance(base, _GenericAlias) and base.__origin__ is Generic:
                missing = [item for item in found if item not in base.__parameters__]
                if missing:
                    raise TypeError("Some type variables (%s) are not listed in Generic[%s]" % (
                        ", ".join([str(item) for item in missing]), ", ".join([str(item) for item in base.__parameters__])))
                found = base.__parameters__
        cls.__parameters__ = tuple(found)


_not_members = frozenset("""__abstractmethods__ __annotations__ __dict__ __doc__ __init__ __module__ __new__ __slots__
    __subclasshook__ __weakref__ __class_getitem__ __match_args__ __static_attributes__ __orig_bases__ __parameters__
    __qualname__ _is_protocol _is_runtime_protocol _abc_registry _abc_children __init_subclass__ __hash__""".split())


def _protocol_members(cls):
    names = set()
    for base in cls.__mro__:
        if base.__name__ in ("Protocol", "Generic", "object") or not base.__dict__.get("_is_protocol", False):
            continue
        for name in list(base.__dict__) + list(base.__dict__.get("__annotations__", ())):
            if name not in _not_members and not name.startswith("_abc_"):
                names.add(name)
        if "__hash__" in base.__dict__ and "__eq__" not in base.__dict__:
            names.add("__hash__")
    return names


class _ProtocolMeta(_ABCMeta):
    def __call__(cls, *args, **kwargs):
        if cls.__dict__.get("_is_protocol", False):
            raise TypeError("Protocols cannot be instantiated")
        return super().__call__(*args, **kwargs)

    def _checked(cls):
        if cls is Protocol or not cls.__dict__.get("_is_protocol", False):
            return False
        if not cls.__dict__.get("_is_runtime_protocol", False):
            raise TypeError("Instance and class checks can only be used with @runtime_checkable protocols")
        return True

    def __instancecheck__(cls, instance):
        if not cls._checked():
            return super().__instancecheck__(instance)
        if super().__instancecheck__(instance):
            return True
        for name in _protocol_members(cls):
            try:
                value = getattr(instance, name)
            except AttributeError:
                return False
            if value is None and callable(getattr(cls, name, None)):
                return False
        return True

    def __subclasscheck__(cls, subclass):
        if not cls._checked():
            return super().__subclasscheck__(subclass)
        members = _protocol_members(cls)
        for name in members:
            if not callable(getattr(cls, name, None)):
                raise TypeError("Protocols with non-method members don't support issubclass()")
        return super().__subclasscheck__(subclass) or all([getattr(subclass, name, None) is not None for name in members])


class Protocol(Generic, metaclass=_ProtocolMeta):
    """The base class for a class that only says which methods there have to be"""

    _is_protocol = True
    _is_runtime_protocol = False

    def __init_subclass__(cls, *args, **kwargs):
        super().__init_subclass__(*args, **kwargs)
        if "_is_protocol" not in cls.__dict__:
            cls._is_protocol = any([base is Protocol for base in cls.__bases__])
        if cls._is_protocol:
            for base in cls.__bases__:
                if not (base in (object, Generic) or base.__module__ in ("collections.abc", "abc") or
                        base.__dict__.get("_is_protocol", False)):
                    raise TypeError("Protocols can only inherit from other protocols, got %r" % (base,))


def runtime_checkable(cls):
    """runtime_checkable(cls) -> cls, a protocol that can be used with isinstance()"""
    if not isinstance(cls, _ProtocolMeta) or not cls.__dict__.get("_is_protocol", False):
        raise TypeError("@runtime_checkable can be only applied to protocol classes, got %r" % (cls,))
    cls._is_runtime_protocol = True
    return cls


runtime = runtime_checkable

List = _Generic("List", list, 1)
Dict = _Generic("Dict", dict, 2)
Set = _Generic("Set", set, 1)
FrozenSet = _Generic("FrozenSet", frozenset, 1)
Type = _Generic("Type", type, 1)
Tuple = _TupleType("Tuple", tuple, -1)
Callable = _CallableType("Callable", _abc.Callable, 2)
Deque = _Generic("Deque", _deque, 1)
DefaultDict = _Generic("DefaultDict", _defaultdict, 2)
OrderedDict = _Generic("OrderedDict", _OrderedDict, 2)
Counter = _Generic("Counter", _Counter, 1)
ChainMap = _Generic("ChainMap", _ChainMap, 2)
Iterable = _Generic("Iterable", _abc.Iterable, 1)
Iterator = _Generic("Iterator", _abc.Iterator, 1)
Reversible = _Generic("Reversible", _abc.Reversible, 1)
Container = _Generic("Container", _abc.Container, 1)
Collection = _Generic("Collection", _abc.Collection, 1)
Hashable = _Generic("Hashable", _abc.Hashable, 0)
Sized = _Generic("Sized", _abc.Sized, 0)
AbstractSet = _Generic("AbstractSet", _abc.Set, 1)
MutableSet = _Generic("MutableSet", _abc.MutableSet, 1)
Mapping = _Generic("Mapping", _abc.Mapping, 2)
MutableMapping = _Generic("MutableMapping", _abc.MutableMapping, 2)
Sequence = _Generic("Sequence", _abc.Sequence, 1)
MutableSequence = _Generic("MutableSequence", _abc.MutableSequence, 1)
Generator = _Generic("Generator", _abc.Generator, 3)
Awaitable = _Generic("Awaitable", _abc.Awaitable, 1)
Coroutine = _Generic("Coroutine", _abc.Coroutine, 3)
AsyncIterable = _Generic("AsyncIterable", _abc.AsyncIterable, 1)
AsyncIterator = _Generic("AsyncIterator", _abc.AsyncIterator, 1)
AsyncGenerator = _Generic("AsyncGenerator", _abc.AsyncGenerator, 2)
KeysView = _Generic("KeysView", _abc.KeysView, 1)
ItemsView = _Generic("ItemsView", _abc.ItemsView, 2)
ValuesView = _Generic("ValuesView", _abc.ValuesView, 1)
MappingView = _Generic("MappingView", _abc.MappingView, 1)
AnyStr = TypeVar("AnyStr", bytes, str)


class _Context(metaclass=_ABCMeta):
    def __enter__(self): return self

    @_abstractmethod
    def __exit__(self, exc_type, exc_value, traceback): return None


_Context.__name__ = _Context.__qualname__ = "AbstractContextManager"
ContextManager = _Generic("ContextManager", _Context, 1)


@runtime_checkable
class SupportsInt(Protocol):
    @_abstractmethod
    def __int__(self) -> int: pass


@runtime_checkable
class SupportsFloat(Protocol):
    @_abstractmethod
    def __float__(self) -> float: pass


@runtime_checkable
class SupportsIndex(Protocol):
    @_abstractmethod
    def __index__(self) -> int: pass


@runtime_checkable
class SupportsAbs(Protocol):
    @_abstractmethod
    def __abs__(self): pass


@runtime_checkable
class SupportsRound(Protocol):
    @_abstractmethod
    def __round__(self, ndigits=0): pass


class IO(Generic[AnyStr]):
    """A file"""


class TextIO(IO[str]):
    """A file with text"""


class BinaryIO(IO[bytes]):
    """A file with bytes"""


def _make_named(name, fields, defaults, module):
    result = _namedtuple(name, [field for field, _ in fields], defaults=defaults, module=module)
    result.__annotations__ = {field: _check(kind, "field %s annotation must be a type" % field) for field, kind in fields}
    return result


class _NamedTupleMeta(type):
    def __new__(cls, typename, bases, ns):
        kinds = ns.get("__annotations__", {})
        defaults = []
        for name in kinds:
            if name in ns:
                defaults.append(ns[name])
            elif defaults:
                raise TypeError("Non-default namedtuple field %s cannot follow default field" % name)
        result = _make_named(typename, list(kinds.items()), defaults, ns.get("__module__"))
        for name, value in ns.items():
            if name in ("__new__", "__init__", "__slots__", "__getnewargs__", "_fields", "_field_defaults", "_make", "_replace", "_asdict"):
                raise AttributeError("Cannot overwrite NamedTuple attribute " + name)
            if name not in kinds and name not in ("__module__", "__annotations__", "__classcell__", "__orig_bases__", "__qualname__"):
                setattr(result, name, value)
        result.__qualname__ = ns.get("__qualname__", typename)
        return result


def NamedTuple(typename, fields=None, **kwargs):
    """NamedTuple(typename, fields) -> a namedtuple with types. It is a base class as well."""
    fields = list(fields) if fields is not None else list(kwargs.items())
    return _make_named(typename, fields, None, "__main__")


_named_tuple = type.__new__(_NamedTupleMeta, "NamedTuple", (), {"__module__": "typing"})
NamedTuple.__mro_entries__ = lambda bases: (_named_tuple,)


class _TypedDictMeta(type):
    def __new__(cls, name, bases, ns, total=True):
        result = type.__new__(_TypedDictMeta, name, (dict,), dict(ns))
        kinds, required, optional = {}, set(), set()
        for base in bases:
            kinds.update(base.__dict__.get("__annotations__", {}))
            required |= base.__dict__.get("__required_keys__", frozenset())
            optional |= base.__dict__.get("__optional_keys__", frozenset())
        for key, kind in ns.get("__annotations__", {}).items():
            kind = _check(kind, "TypedDict('Name', {f0: t0, f1: t1, ...}); each t must be a type")
            kinds[key] = kind
            origin = getattr(kind, "__origin__", None)
            if origin is Required or total and origin is not NotRequired:
                required.add(key)
                optional.discard(key)
            else:
                optional.add(key)
                required.discard(key)
        result.__annotations__ = kinds
        result.__required_keys__ = frozenset(required)
        result.__optional_keys__ = frozenset(optional)
        result.__total__ = total
        return result

    def __init__(cls, name, bases, ns, total=True): pass
    def __call__(cls, *args, **kwargs): return dict(*args, **kwargs)
    def __instancecheck__(cls, obj): raise TypeError("TypedDict does not support instance and class checks")

    __subclasscheck__ = __instancecheck__


def TypedDict(typename, fields={}, *, total=True):
    """TypedDict(typename, fields) -> a dict with these keys. It is a base class as well."""
    return _TypedDictMeta.__new__(_TypedDictMeta, typename, (), {"__annotations__": dict(fields), "__module__": "__main__"}, total)


_typed_dict = type.__new__(_TypedDictMeta, "TypedDict", (dict,), {"__module__": "typing"})
TypedDict.__mro_entries__ = lambda bases: (_typed_dict,)


def is_typeddict(tp):
    """is_typeddict(tp) -> whether it is a TypedDict"""
    return isinstance(tp, _TypedDictMeta) and tp is not _typed_dict


def cast(typ, val):
    """cast(typ, val) -> val"""
    return val


def get_origin(tp):
    """get_origin(tp) -> the type without its arguments: list for List[int]"""
    if isinstance(tp, _AnnotatedAlias):
        return Annotated
    if isinstance(tp, _UnionType):
        return _UnionType
    if tp is Generic:
        return Generic
    if isinstance(tp, type):
        return None
    return getattr(tp, "__origin__", None)


def get_args(tp):
    """get_args(tp) -> the arguments of the type: (int,) for List[int]"""
    if isinstance(tp, _AnnotatedAlias):
        return (tp.__origin__,) + tp.__metadata__
    if isinstance(tp, type) or isinstance(tp, _Generic):
        return ()
    args = getattr(tp, "__args__", ())
    if get_origin(tp) is _abc.Callable and not (len(args) == 2 and (args[0] is ... or isinstance(args[0], ParamSpec))):
        return (list(args[:-1]), args[-1])
    return args


def _evaluate(kind, globalns, localns):
    if isinstance(kind, str):
        kind = ForwardRef(kind)
    if isinstance(kind, ForwardRef):
        return _evaluate(_check(kind._evaluate(globalns, localns)), globalns, localns)
    if isinstance(kind, (_GenericAlias, _ItemAlias, _UnionType)) and not isinstance(kind, _LiteralAlias):
        args = tuple([_evaluate(arg, globalns, localns) for arg in kind.__args__])
        if all([a is b for a, b in zip(args, kind.__args__)]):
            return kind
        if isinstance(kind, _ItemAlias):
            return _ItemAlias(kind.__origin__, args)
        if isinstance(kind, _UnionType):
            return Union[args]
        return kind._copy(args)
    return kind


def _strip(kind):
    # The type without Annotated, Required and NotRequired
    if isinstance(kind, _AnnotatedAlias):
        return _strip(kind.__origin__)
    if get_origin(kind) in (Required, NotRequired):
        return _strip(kind.__args__[0])
    if isinstance(kind, (_GenericAlias, _ItemAlias, _UnionType)) and not isinstance(kind, _LiteralAlias):
        args = tuple([_strip(arg) for arg in kind.__args__])
        if all([a is b for a, b in zip(args, kind.__args__)]):
            return kind
        if isinstance(kind, _ItemAlias):
            return _ItemAlias(kind.__origin__, args)
        return Union[args] if isinstance(kind, _UnionType) else kind._copy(args)
    return kind


def get_type_hints(obj, globalns=None, localns=None, include_extras=False):
    """get_type_hints(obj) -> a dict of the annotations, where text is replaced by the type"""
    hints = {}
    if isinstance(obj, type):
        for base in reversed(obj.__mro__):
            names = globalns if globalns is not None else _globals_of(base)
            for name, kind in base.__dict__.get("__annotations__", {}).items():
                hints[name] = _evaluate(type(None) if kind is None else kind, names, localns if localns is not None else dict(base.__dict__))
    else:
        while hasattr(obj, "__wrapped__"):
            obj = obj.__wrapped__
        kinds = getattr(obj, "__annotations__", None)
        if kinds is None:
            raise TypeError("%r is not a module, class, method, or function." % (obj,))
        names = globalns if globalns is not None else _globals_of(obj)
        for name, kind in kinds.items():
            hints[name] = _evaluate(type(None) if kind is None else kind, names, localns)
    return hints if include_extras else {name: _strip(kind) for name, kind in hints.items()}


_overloads = {}


def _overload_dummy(*args, **kwds):
    """Helper for @overload to raise when called."""
    raise NotImplementedError(
        "You should not call an overloaded function. A series of @overload-decorated functions outside a stub module "
        "should always be followed by an implementation that is not @overload-ed.")


def overload(func):
    """overload(func) -> only the types of a function that has more kinds of arguments"""
    _overloads.setdefault((func.__module__, func.__qualname__), []).append(func)
    return _overload_dummy


def get_overloads(func):
    """get_overloads(func) -> the functions that are given to overload()"""
    return list(_overloads.get((func.__module__, func.__qualname__), []))


def clear_overloads():
    """clear_overloads() forgets what is given to overload()"""
    _overloads.clear()


def final(f):
    """final(f) -> f, which a subclass should not replace"""
    try:
        f.__final__ = True
    except (AttributeError, TypeError):
        pass
    return f


def override(method):
    """override(method) -> method, which replaces the one of a base class"""
    try:
        method.__override__ = True
    except (AttributeError, TypeError):
        pass
    return method


def no_type_check(arg):
    """no_type_check(arg) -> arg, whose annotations are not types"""
    try:
        arg.__no_type_check__ = True
    except (AttributeError, TypeError):
        pass
    return arg


def dataclass_transform(**options):
    """dataclass_transform() -> a decorator for functions that work as dataclass()"""
    def decorator(cls_or_fn):
        cls_or_fn.__dataclass_transform__ = options
        return cls_or_fn
    return decorator


def assert_never(arg):
    """assert_never(arg) is for code that is never reached"""
    raise AssertionError("Expected code to be unreachable, but got: %r" % (arg,))


def assert_type(val, typ):
    """assert_type(val, typ) -> val"""
    return val


def reveal_type(obj):
    """reveal_type(obj) -> obj"""
    return obj
