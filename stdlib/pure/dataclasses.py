# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The dataclasses module

from abc import update_abstractmethods as _update_abstractmethods
from copy import deepcopy as _deepcopy
from types import GenericAlias as _GenericAlias, MappingProxyType as _MappingProxyType


class FrozenInstanceError(AttributeError):
    """A field of a frozen dataclass was changed"""


class _Name:
    def __init__(self, name): self.name = name
    def __repr__(self): return self.name


class _MissingType:
    def __repr__(self): return "<dataclasses._MISSING_TYPE object>"


class _KwOnlyType:
    def __repr__(self): return "<dataclasses._KW_ONLY_TYPE object>"


MISSING = _MissingType()
KW_ONLY = _KwOnlyType()
_FIELD = _Name("_FIELD")
_FIELD_CLASSVAR = _Name("_FIELD_CLASSVAR")
_FIELD_INITVAR = _Name("_FIELD_INITVAR")
_FIELDS = "__dataclass_fields__"
_PARAMS = "__dataclass_params__"


class InitVar:
    """InitVar[type] is for a field that is only an argument of __init__ and __post_init__"""

    def __init__(self, type): self.type = type

    def __repr__(self):
        name = self.type.__name__ if isinstance(self.type, type) else repr(self.type)
        return "dataclasses.InitVar[%s]" % name

    def __class_getitem__(cls, type): return InitVar(type)


class Field:
    """What is known of a field of a dataclass"""

    def __init__(self, default, default_factory, init, repr, hash, compare, metadata, kw_only):
        self.name = None
        self.type = None
        self.default = default
        self.default_factory = default_factory
        self.init = init
        self.repr = repr
        self.hash = hash
        self.compare = compare
        self.metadata = _MappingProxyType({} if metadata is None else metadata)
        self.kw_only = kw_only
        self._field_type = None

    def __repr__(self):
        names = ("name", "type", "default", "default_factory", "init", "repr", "hash", "compare", "metadata", "kw_only", "_field_type")
        return "Field(" + ",".join(["%s=%r" % (name, getattr(self, name)) for name in names]) + ")"

    def __set_name__(self, owner, name):
        method = getattr(type(self.default), "__set_name__", None)
        if method:
            method(self.default, owner, name)

    __class_getitem__ = classmethod(_GenericAlias)


class _Params:
    _names = ("init", "repr", "eq", "order", "unsafe_hash", "frozen", "match_args", "kw_only", "slots", "weakref_slot")

    def __init__(self, *options): self.__dict__.update(zip(self._names, options))

    def __repr__(self):
        return "_DataclassParams(" + ",".join(["%s=%r" % (name, getattr(self, name)) for name in self._names]) + ")"


def field(*, default=MISSING, default_factory=MISSING, init=True, repr=True, hash=None, compare=True, metadata=None, kw_only=MISSING):
    """field(...) -> the options of a field of a dataclass"""
    if default is not MISSING and default_factory is not MISSING:
        raise ValueError("cannot specify both default and default_factory")
    return Field(default, default_factory, init, repr, hash, compare, metadata, kw_only)


def _is_type(annotation, name, module):
    # An annotation can be text, as in "ClassVar[int]" and "typing.ClassVar"
    if isinstance(annotation, str):
        head = annotation.split("[")[0].strip()
        return head == name or head == module + "." + name or head.endswith("." + name)
    return False


def _is_classvar(annotation):
    if _is_type(annotation, "ClassVar", "typing"):
        return True
    return repr(annotation).split("[")[0] == "typing.ClassVar" and type(annotation).__module__ == "typing"


def _is_initvar(annotation):
    return annotation is InitVar or isinstance(annotation, InitVar) or _is_type(annotation, "InitVar", "dataclasses")


def _make_field(cls, name, annotation, kw_only):
    default = getattr(cls, name, MISSING)
    if isinstance(default, Field):
        result = default
    else:
        result = field(default=default)
    result.name = name
    result.type = annotation
    result._field_type = _FIELD
    if _is_classvar(annotation):
        result._field_type = _FIELD_CLASSVAR
    elif _is_initvar(annotation):
        result._field_type = _FIELD_INITVAR
    if result._field_type in (_FIELD_CLASSVAR, _FIELD_INITVAR) and result.default_factory is not MISSING:
        raise TypeError("field %s cannot have a default factory" % name)
    if result._field_type is _FIELD_CLASSVAR:
        if result.kw_only is not MISSING:
            raise TypeError("field %s is a ClassVar but specifies kw_only" % name)
    elif result.kw_only is MISSING:
        result.kw_only = kw_only
    if result._field_type is _FIELD and type(result.default).__hash__ is None or isinstance(result.default, (list, dict, set)):
        raise ValueError("mutable default %s for field %s is not allowed: use default_factory" % (type(result.default), name))
    return result


def _function(cls, name, args, body, values=None):
    # Make a method from text, so that it has its own arguments
    names = dict(values or {})
    names["_MISSING"] = MISSING
    exec("def %s(%s):\n%s" % (name, ", ".join(args), "\n".join(["    " + line for line in body])), names)
    function = names[name]
    function.__qualname__ = "%s.%s" % (cls.__qualname__, name)
    function.__module__ = cls.__module__
    return function


def _init(cls, fields, frozen, has_post_init, self_name):
    std = [f for f in fields if f.init and not f.kw_only]
    kw = [f for f in fields if f.init and f.kw_only]
    seen = None
    for f in std:
        if f.default is not MISSING or f.default_factory is not MISSING:
            seen = f
        elif seen is not None:
            raise TypeError("non-default argument %r follows default argument" % f.name)
    values = {"_setattr": object.__setattr__}
    args = [self_name]
    for f in std + kw:
        if kw and f is kw[0]:
            args.append("*")
        if f.default is not MISSING:
            values["_default_" + f.name] = f.default
            args.append("%s=_default_%s" % (f.name, f.name))
        elif f.default_factory is not MISSING:
            args.append("%s=_MISSING" % f.name)
        else:
            args.append(f.name)
    body = []
    for f in fields:
        value = None
        if f.default_factory is not MISSING:
            values["_factory_" + f.name] = f.default_factory
            value = "_factory_%s()" % f.name
            if f.init:
                value = "%s if %s is _MISSING else %s" % (value, f.name, f.name)
        elif f.init:
            value = f.name
        if value is None or f._field_type is _FIELD_INITVAR:
            continue
        if frozen:
            body.append("_setattr(%s, %r, %s)" % (self_name, f.name, value))
        else:
            body.append("%s.%s = %s" % (self_name, f.name, value))
    if has_post_init:
        body.append("%s.__post_init__(%s)" % (self_name, ", ".join([f.name for f in fields if f._field_type is _FIELD_INITVAR])))
    init = _function(cls, "__init__", args, body or ["pass"], values)
    init.__annotations__ = {f.name: f.type for f in std + kw}
    init.__annotations__["return"] = None
    return init


_showing = []


def _repr(self):
    if id(self) in _showing:
        return "..."
    _showing.append(id(self))
    try:
        return self.__class__.__qualname__ + "(" + ", ".join(
            ["%s=%r" % (f.name, getattr(self, f.name)) for f in fields(self) if f.repr]) + ")"
    finally:
        _showing.pop()


def _set_new(cls, name, value):
    if name in cls.__dict__:
        return True
    setattr(cls, name, value)
    return False


def _process(cls, *options):
    setattr(cls, _PARAMS, _Params(*options))
    return _build(cls, *options)


def _build(cls, init, repr, eq, order, unsafe_hash, frozen, match_args, kw_only, slots, weakref_slot):
    fields = {}
    frozen_bases = []
    for base in cls.__mro__[-1:0:-1]:
        inherited = getattr(base, _FIELDS, None) if _FIELDS in base.__dict__ else None
        if inherited is not None:
            fields.update(inherited)
            frozen_bases.append(getattr(base, _PARAMS).frozen)
    own = []
    for name, annotation in cls.__dict__.get("__annotations__", {}).items():
        if annotation is KW_ONLY or _is_type(annotation, "KW_ONLY", "dataclasses"):
            if kw_only is KW_ONLY:
                raise TypeError("%r is KW_ONLY, but KW_ONLY has already been specified" % name)
            kw_only = KW_ONLY
        else:
            own.append(_make_field(cls, name, annotation, kw_only is KW_ONLY or kw_only is True))
    for f in own:
        fields[f.name] = f
        if isinstance(cls.__dict__.get(f.name), Field):
            if f.default is MISSING:
                delattr(cls, f.name)
            else:
                setattr(cls, f.name, f.default)
    for name, value in cls.__dict__.items():
        if isinstance(value, Field) and name not in cls.__dict__.get("__annotations__", {}):
            raise TypeError("%r is a field but has no type annotation" % name)
    if frozen_bases:
        if any(frozen_bases) and not frozen:
            raise TypeError("cannot inherit non-frozen dataclass from a frozen one")
        if not all(frozen_bases) and frozen:
            raise TypeError("cannot inherit frozen dataclass from a non-frozen one")

    class_hash = cls.__dict__.get("__hash__", MISSING)
    has_hash = not (class_hash is MISSING or class_hash is None and "__eq__" in cls.__dict__)
    if order and not eq:
        raise ValueError("eq must be true if order is true")
    setattr(cls, _FIELDS, fields)

    used = [f for f in fields.values() if f._field_type in (_FIELD, _FIELD_INITVAR)]
    normal = [f for f in fields.values() if f._field_type is _FIELD]
    if init:
        self_name = "__dataclass_self__" if "self" in fields else "self"
        _set_new(cls, "__init__", _init(cls, used, frozen, hasattr(cls, "__post_init__"), self_name))
    if repr:
        _set_new(cls, "__repr__", _function(cls, "__repr__", ["self"], ["return _repr(self)"], {"_repr": _repr}))

    compared = [f.name for f in normal if f.compare]
    mine, theirs = ["(%s)" % "".join(["%s.%s, " % (who, name) for name in compared]) for who in ("self", "other")]
    if eq:
        _set_new(cls, "__eq__", _function(cls, "__eq__", ["self", "other"], [
            "if other.__class__ is self.__class__:",
            "    return %s == %s" % (mine, theirs),
            "return NotImplemented"]))
    if order:
        for name, operator in (("__lt__", "<"), ("__le__", "<="), ("__gt__", ">"), ("__ge__", ">=")):
            if _set_new(cls, name, _function(cls, name, ["self", "other"], [
                    "if other.__class__ is self.__class__:",
                    "    return %s %s %s" % (mine, operator, theirs),
                    "return NotImplemented"])):
                raise TypeError("Cannot overwrite attribute %s in class %s. Consider using functools.total_ordering" % (name, cls.__name__))
    if frozen:
        guard = "if type(self) is cls or name in %r:" % (tuple([f.name for f in normal]),)
        for name, args, text in (("__setattr__", ["self", "name", "value"], "assign to"), ("__delattr__", ["self", "name"], "delete")):
            if _set_new(cls, name, _function(cls, name, args, [
                    guard,
                    "    raise FrozenInstanceError('cannot %s field ' + repr(name))" % text,
                    "super(cls, self).%s(%s)" % (name, ", ".join(args[1:]))],
                    {"cls": cls, "FrozenInstanceError": FrozenInstanceError})):
                raise TypeError("Cannot overwrite attribute %s in class %s" % (name, cls.__name__))

    if unsafe_hash or eq and frozen:
        if has_hash and unsafe_hash:
            raise TypeError("Cannot overwrite attribute __hash__ in class %s" % cls.__name__)
        if not has_hash:
            hashed = [f.name for f in normal if (f.compare if f.hash is None else f.hash)]
            cls.__hash__ = _function(cls, "__hash__", ["self"], [
                "return hash((%s))" % "".join(["self.%s, " % name for name in hashed])])
    elif eq and not has_hash:
        cls.__hash__ = None

    if not cls.__doc__:
        args = []
        for f in used:
            if f.init:
                text = f.name + ": " + (f.type.__name__ if isinstance(f.type, type) else str(f.type))
                if f.default is not MISSING:
                    text += " = %r" % (f.default,)
                elif f.default_factory is not MISSING:
                    text += " = <factory>"
                args.append(text)
        cls.__doc__ = "%s(%s)" % (cls.__name__, ", ".join(args))
    if match_args:
        _set_new(cls, "__match_args__", tuple([f.name for f in used if f.init and not f.kw_only]))
    if weakref_slot and not slots:
        raise TypeError("weakref_slot is True but slots is False")
    if slots:
        cls = _with_slots(cls, [f.name for f in normal])
    if "__abstractmethods__" in cls.__dict__:
        _update_abstractmethods(cls)
    return cls


def _with_slots(cls, names):
    # A new class, as __slots__ has to be there when a class is made
    if "__slots__" in cls.__dict__:
        raise TypeError("%s already specifies __slots__" % cls.__name__)
    inherited = []
    for base in cls.__mro__[1:-1]:
        inherited.extend(base.__dict__.get("__slots__", ()))
    namespace = dict(cls.__dict__)
    namespace["__slots__"] = tuple([name for name in names if name not in inherited])
    for name in names:
        namespace.pop(name, None)
    namespace.pop("__dict__", None)
    qualname = getattr(cls, "__qualname__", None)
    result = type(cls)(cls.__name__, cls.__bases__, namespace)
    if qualname is not None:
        result.__qualname__ = qualname
    _replace_class(cls, result)
    return result


def dataclass(cls=None, *, init=True, repr=True, eq=True, order=False, unsafe_hash=False, frozen=False,
              match_args=True, kw_only=False, slots=False, weakref_slot=False):
    """dataclass(cls) -> cls, with __init__ and other methods for the annotations in the class"""
    def wrap(cls):
        return _process(cls, init, repr, eq, order, unsafe_hash, frozen, match_args, kw_only, slots, weakref_slot)
    return wrap if cls is None else wrap(cls)


def fields(class_or_instance):
    """fields(class_or_instance) -> a tuple with the fields of a dataclass"""
    try:
        found = getattr(class_or_instance, _FIELDS)
    except AttributeError:
        raise TypeError("must be called with a dataclass type or instance") from None
    return tuple([f for f in found.values() if f._field_type is _FIELD])


def is_dataclass(obj):
    """is_dataclass(obj) -> whether it is a dataclass, or an instance of one"""
    return hasattr(obj if isinstance(obj, type) else type(obj), _FIELDS)


def _is_dataclass_instance(obj):
    return hasattr(type(obj), _FIELDS)


def _convert(value, whole, factory):
    if _is_dataclass_instance(value):
        return whole(value, factory)
    if isinstance(value, tuple) and hasattr(value, "_fields"):
        return type(value)(*[_convert(item, whole, factory) for item in value])
    if isinstance(value, (list, tuple)):
        return type(value)([_convert(item, whole, factory) for item in value])
    if isinstance(value, dict):
        pairs = [(_convert(key, whole, factory), _convert(item, whole, factory)) for key, item in value.items()]
        if hasattr(type(value), "default_factory"):
            result = type(value)(value.default_factory)
            for key, item in pairs:
                result[key] = item
            return result
        return type(value)(pairs)
    return _deepcopy(value)


def asdict(obj, *, dict_factory=dict):
    """asdict(obj) -> a dict of the fields, also of the dataclasses in it"""
    if not _is_dataclass_instance(obj):
        raise TypeError("asdict() should be called on dataclass instances")
    return _asdict(obj, dict_factory)


def _asdict(obj, factory):
    return factory([(f.name, _convert(getattr(obj, f.name), _asdict, factory)) for f in fields(obj)])


def astuple(obj, *, tuple_factory=tuple):
    """astuple(obj) -> a tuple of the fields, also of the dataclasses in it"""
    if not _is_dataclass_instance(obj):
        raise TypeError("astuple() should be called on dataclass instances")
    return _astuple(obj, tuple_factory)


def _astuple(obj, factory):
    return factory([_convert(getattr(obj, f.name), _astuple, factory) for f in fields(obj)])


def make_dataclass(cls_name, fields, *, bases=(), namespace=None, init=True, repr=True, eq=True, order=False,
                   unsafe_hash=False, frozen=False, match_args=True, kw_only=False, slots=False,
                   weakref_slot=False, module=None):
    """make_dataclass(cls_name, fields) -> a new dataclass"""
    namespace = {} if namespace is None else dict(namespace)
    seen = set()
    annotations = {}
    for item in fields:
        if isinstance(item, str):
            name, kind = item, "typing.Any"
        elif len(item) == 2:
            name, kind = item
        elif len(item) == 3:
            name, kind, namespace[item[0]] = item
        else:
            raise TypeError("Invalid field: %r" % (item,))
        if not isinstance(name, str) or not name.isidentifier():
            raise TypeError("Field names must be valid identifiers: %r" % (name,))
        if name in seen:
            raise TypeError("Field name duplicated: %r" % name)
        seen.add(name)
        annotations[name] = kind
    namespace["__annotations__"] = annotations
    namespace["__module__"] = module or "types"
    cls = type(bases[0])(cls_name, tuple(bases), namespace) if bases else type(cls_name, (), namespace)
    return dataclass(cls, init=init, repr=repr, eq=eq, order=order, unsafe_hash=unsafe_hash, frozen=frozen,
                     match_args=match_args, kw_only=kw_only, slots=slots, weakref_slot=weakref_slot)


def replace(obj, **changes):
    """replace(obj, **changes) -> a new object with other values for some of the fields"""
    if not _is_dataclass_instance(obj):
        raise TypeError("replace() should be called on dataclass instances")
    for f in getattr(obj, _FIELDS).values():
        if f._field_type is _FIELD_CLASSVAR:
            continue
        if not f.init:
            if f.name in changes:
                raise ValueError("field %s is declared with init=False, it cannot be specified with replace()" % f.name)
            continue
        if f.name not in changes:
            if f._field_type is _FIELD_INITVAR and f.default is MISSING:
                raise ValueError("InitVar %r must be specified with replace()" % f.name)
            changes[f.name] = getattr(obj, f.name)
    return obj.__class__(**changes)
