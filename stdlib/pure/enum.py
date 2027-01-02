# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The enum module

from types import MappingProxyType as _MappingProxyType

property = property


class _Nothing:
    def __repr__(self): return "<not given>"


_nothing = _Nothing()


def _is_special(name):
    # __x__ and _x_
    return len(name) > 2 and name[0] == name[-1] == "_" and (name[1] != "_" or len(name) > 4 and name[:2] == name[-2:] == "__")


def _is_descriptor(value):
    return hasattr(value, "__get__") or hasattr(value, "__set__") or hasattr(value, "__delete__")


class member:
    """member(value) makes a member of a value that would not be one, such as a function"""
    def __init__(self, value): self.value = value


class nonmember:
    """nonmember(value) keeps a value that would be a member as it is"""
    def __init__(self, value): self.value = value


class auto:
    """auto() -> the next value, for a member of an enum"""
    def __init__(self, value=_nothing): self.value = value
    def __repr__(self): return "auto(%r)" % (self.value,)


class _EnumDict(dict):
    # The names in the body of an enum, which finds the members and gives auto() its value

    def __init__(self):
        super().__init__()
        self._members = {}
        self._values = []
        self._ignored = []
        self._generate = None

    def __setitem__(self, key, value):
        if _is_special(key):
            if key == "_generate_next_value_":
                if self._members:
                    raise TypeError("_generate_next_value_ must be defined before members")
                self._generate = value.__func__ if isinstance(value, staticmethod) else value
                value = staticmethod(self._generate)
            elif key == "_ignore_":
                self._ignored = value.replace(",", " ").split() if isinstance(value, str) else list(value)
        elif key in self._members:
            raise TypeError("%r already defined as %r" % (key, self[key]))
        elif key in self._ignored or key.startswith("__"):
            pass
        elif isinstance(value, nonmember):
            value = value.value
        elif isinstance(value, member) or not _is_descriptor(value):
            if key in self:
                raise TypeError("%r already defined as %r" % (key, self[key]))
            if isinstance(value, member):
                value = value.value
            if isinstance(value, auto):
                value = self._next(key, value)
            elif type(value) is tuple and any([isinstance(item, auto) for item in value]):
                value = tuple([self._next(key, item) if isinstance(item, auto) else item for item in value])
            self._members[key] = value
            self._values.append(value)
        super().__setitem__(key, value)

    def _next(self, key, item):
        if item.value is _nothing:
            item.value = self._generate(key, 1, len(self._members), self._values[:])
        return item.value


class EnumType(type):
    """The metaclass of Enum"""

    @classmethod
    def __prepare__(metacls, cls, bases, **kwds):
        names = _EnumDict()
        if bases:
            _, first = _find_bases(cls, bases)
            names._generate = first._generate_next_value_
        return names

    def __new__(metacls, cls, bases, classdict, *, boundary=None, **kwds):
        if not bases or Enum is None:
            return super().__new__(metacls, cls, bases, dict(classdict), **kwds)
        member_type, first = _find_bases(cls, bases)
        if not isinstance(classdict, _EnumDict):
            names = metacls.__prepare__(cls, bases)
            for key, value in classdict.items():
                names[key] = value
            classdict = names
        members = classdict._members
        for name in ("mro", ""):
            if name in members:
                raise ValueError("invalid enum member name(s) %r" % name)
        namespace = {key: value for key, value in classdict.items()
                     if key not in members and key not in classdict._ignored and key != "_ignore_"}

        # The __new__ of the class makes the members. After that Enum.__new__ finds them.
        new = namespace.pop("__new__", None)
        if isinstance(new, staticmethod):
            new = new.__func__
        if new is None:
            new = getattr(first, "_new_member_", None)
        own_new = new is not None
        if new is None:
            new = member_type.__new__
        namespace["_member_names_"] = []
        namespace["_member_map_"] = {}
        namespace["_value2member_map_"] = {}
        namespace["_unhashable_"] = []
        namespace["_member_type_"] = member_type
        namespace["_new_member_"] = new if own_new else None
        is_flag = Flag is not None and issubclass(first, Flag)
        if Flag is None and cls == "Flag":
            is_flag = True
        if is_flag:
            namespace["_boundary_"] = boundary or getattr(first, "_boundary_", None)
            namespace["_flag_mask_"] = 0
            namespace["_singles_mask_"] = 0

        # A type such as int has its own texts, but a member shows its name
        if ReprEnum is not None and ReprEnum in bases:
            namespace.setdefault("__str__", _data_str)
            namespace.setdefault("__format__", _data_format)
        enum_class = super().__new__(metacls, cls, bases, namespace, **kwds)
        if member_type is not object:
            for name in ("__repr__", "__str__", "__format__"):
                found = None
                for parent in enum_class.__mro__:
                    if name in parent.__dict__ or parent is member_type:
                        if parent is not member_type and parent.__module__ != "builtins":
                            found = parent.__dict__[name]
                            break
                if found is not None and name not in namespace:
                    type.__setattr__(enum_class, name, found)
        if "__new__" not in enum_class.__dict__:
            type.__setattr__(enum_class, "__new__", Enum.__new__)
        for name, value in members.items():
            enum_class._add_member(name, value, new, own_new)
        return enum_class

    def __init__(cls, *args, **kwds):
        pass

    def _add_member(cls, name, value, new, own_new):
        member_type = cls._member_type_
        args = value if isinstance(value, tuple) else (value,)
        if member_type is tuple:
            args = (args,)
        if own_new or member_type is not object:
            item = new(cls, *args)
        else:
            item = object.__new__(cls)
        if "_value_" not in item.__dict__:
            item._value_ = value if member_type is object else member_type(*args)
        value = item._value_
        item._name_ = name
        item.__objclass__ = cls
        item._sort_order_ = len(cls._member_names_)
        item.__init__(*args)

        found = cls._find(value)
        if found is not None:
            item = found
        elif Flag is not None and issubclass(cls, Flag) and isinstance(value, int):
            type.__setattr__(cls, "_flag_mask_", cls._flag_mask_ | value)
            if value > 0 and value & (value - 1) == 0:
                type.__setattr__(cls, "_singles_mask_", cls._singles_mask_ | value)
                cls._member_names_.append(name)
        else:
            cls._member_names_.append(name)
        cls._member_map_[name] = item
        type.__setattr__(cls, name, item)
        if found is None:
            cls._remember(value, item)

    def _remember(cls, value, item):
        try:
            cls._value2member_map_.setdefault(value, item)
        except TypeError:
            cls._unhashable_.append((value, item))

    def _find(cls, value):
        try:
            return cls._value2member_map_.get(value)
        except TypeError:
            for other, item in cls._unhashable_:
                if other == value:
                    return item
        return None

    def __call__(cls, value, names=_nothing, *values, module=None, qualname=None, type=None, start=1, boundary=None):
        if cls._member_map_:
            if names is not _nothing:
                value = (value, names) + values
            return cls.__new__(cls, value)
        if names is _nothing:
            if type is None:
                raise TypeError("%r has no members; specify `names=()` if you meant to create a new, empty, enum" % cls)
            names = ()
        return cls._create(value, names, module, qualname, type, start, boundary)

    def _create(cls, class_name, names, module, qualname, type, start, boundary):
        bases = (cls,) if type is None else (type, cls)
        namespace = cls.__class__.__prepare__(class_name, bases)
        if isinstance(names, str):
            names = names.replace(",", " ").split()
        names = list(names.items()) if isinstance(names, dict) else list(names)
        if names and isinstance(names[0], str):
            values = []
            for i, name in enumerate(names):
                values.append(cls._generate_next_value_(name, start, i, values[:]))
            names = list(zip(names, values))
        for name, value in names:
            namespace[name] = value
        namespace["__module__"] = module or "__main__"
        namespace["__qualname__"] = qualname or class_name
        return cls.__class__.__new__(cls.__class__, class_name, bases, namespace, boundary=boundary)

    def __contains__(cls, value):
        return isinstance(value, cls) or cls._find(value) is not None

    def __getitem__(cls, name): return cls._member_map_[name]
    def __iter__(cls): return iter([cls._member_map_[name] for name in cls._member_names_])
    def __reversed__(cls): return iter([cls._member_map_[name] for name in reversed(cls._member_names_)])
    def __len__(cls): return len(cls._member_names_)
    def __bool__(cls): return True

    @property
    def __members__(cls): return _MappingProxyType(cls._member_map_)

    def __dir__(cls): return ["__class__", "__doc__", "__members__", "__module__", "__name__"] + list(cls._member_map_)

    def __repr__(cls):
        if Flag is not None and issubclass(cls, Flag):
            return "<flag %r>" % cls.__name__
        return "<enum %r>" % cls.__name__

    def __setattr__(cls, name, value):
        if name in cls.__dict__.get("_member_map_", {}):
            raise AttributeError("cannot reassign member %r" % name)
        super().__setattr__(name, value)

    def __delattr__(cls, name):
        if name in cls.__dict__.get("_member_map_", {}):
            raise AttributeError("%r cannot delete member %r." % (cls.__name__, name))
        super().__delattr__(name)


EnumMeta = EnumType


def _find_bases(cls, bases):
    # The type of the values, such as int, and the enum that the class is based on
    first = bases[-1]
    if not isinstance(first, EnumType):
        raise TypeError("new enumerations should be created as `EnumName([mixin_type, ...] [data_type,] enum_type)`")
    for base in bases:
        if isinstance(base, EnumType) and base._member_map_:
            raise TypeError("<enum %r> cannot extend %r" % (cls, base))
    for base in bases:
        for parent in base.__mro__:
            if parent is object:
                continue
            if isinstance(parent, EnumType):
                if parent._member_type_ is not object:
                    return parent._member_type_, first
            elif parent in (int, str, float, bytes, tuple, complex, frozenset, list, dict, set) or "__new__" in parent.__dict__:
                return base if "__new__" in parent.__dict__ and parent is not base and not isinstance(base, EnumType) else parent, first
    return object, first


def _data_str(self): return str(self._value_)
def _data_format(self, spec): return format(self._value_, spec)


Enum = Flag = ReprEnum = None


class Enum(metaclass=EnumType):
    """The base class for a class with a fixed set of values"""

    _member_names_ = []
    _member_map_ = {}
    _value2member_map_ = {}
    _unhashable_ = []
    _member_type_ = object
    _new_member_ = None

    def __new__(cls, value):
        if type(value) is cls:
            return value
        found = cls._find(value)
        if found is not None:
            return found
        if not cls._member_map_:
            raise TypeError("%r has no members defined" % cls)
        result = cls._missing_(value)
        if isinstance(result, cls):
            return result
        error = ValueError("%r is not a valid %s" % (value, cls.__qualname__))
        if result is None:
            raise error
        raise TypeError("error in %s._missing_: returned %r instead of None or a valid member" % (cls.__name__, result)) from error

    def __init__(self, *args, **kwds): pass

    @staticmethod
    def _generate_next_value_(name, start, count, last_values):
        if not last_values:
            return start
        try:
            return max(last_values) + 1
        except TypeError:
            raise TypeError("unable to sort non-numeric values") from None

    @classmethod
    def _missing_(cls, value): return None

    def __repr__(self): return "<%s.%s: %r>" % (self.__class__.__name__, self._name_, self._value_)
    def __str__(self): return "%s.%s" % (self.__class__.__name__, self._name_)
    def __format__(self, spec): return format(str(self), spec)
    def __hash__(self): return hash(self._name_)
    def __copy__(self): return self
    def __deepcopy__(self, memo): return self

    def __dir__(self):
        names = ["__class__", "__doc__", "__module__", "name", "value"]
        for cls in self.__class__.__mro__:
            if cls is not object and cls is not Enum:
                names += [name for name in cls.__dict__ if name[0] != "_" and name not in cls.__dict__.get("_member_map_", ())]
        return names

    @property
    def name(self): return self._name_

    @name.setter
    def name(self, value): raise AttributeError("<enum 'Enum'> cannot set attribute 'name'")

    @property
    def value(self): return self._value_

    @value.setter
    def value(self, value): raise AttributeError("<enum 'Enum'> cannot set attribute 'value'")


class ReprEnum(Enum):
    """An Enum whose members have the text of their value"""


class IntEnum(int, ReprEnum):
    """An Enum whose members are ints as well"""


class StrEnum(str, ReprEnum):
    """An Enum whose members are strings as well"""

    def __new__(cls, *values):
        if len(values) > 3:
            raise TypeError("too many arguments for str(): %r" % (values,))
        if not isinstance(values[0], str):
            raise TypeError("%r is not a string" % (values[0],))
        item = str.__new__(cls, *values)
        item._value_ = str(*values)
        return item

    @staticmethod
    def _generate_next_value_(name, start, count, last_values): return name.lower()


class FlagBoundary(StrEnum):
    """What a Flag does with a value that has other bits than its members"""
    STRICT = auto()
    CONFORM = auto()
    EJECT = auto()
    KEEP = auto()


STRICT, CONFORM, EJECT, KEEP = FlagBoundary


class Flag(Enum, boundary=STRICT):
    """An Enum whose members can be combined with |, & and ^"""

    @staticmethod
    def _generate_next_value_(name, start, count, last_values):
        if not last_values:
            return start if start is not None else 1
        try:
            return 2 ** max(last_values).bit_length()
        except (TypeError, AttributeError):
            raise TypeError("invalid flag value %r" % (last_values[-1],)) from None

    @classmethod
    def _missing_(cls, value):
        if not isinstance(value, int):
            raise ValueError("%r is not a valid %s" % (value, cls.__qualname__))
        mask = cls._flag_mask_
        every = (1 << mask.bit_length()) - 1
        if value < 0 and not -every - 1 <= value or value & ~mask if value >= 0 else ~value & ~mask:
            if cls._boundary_ is STRICT:
                size = max(value.bit_length(), mask.bit_length())
                raise ValueError("%r invalid value %r\n    given %s\n  allowed %s" % (
                    cls, value, _bits(value, size), _bits(mask, size)))
            if cls._boundary_ is CONFORM:
                value &= mask
            elif cls._boundary_ is EJECT:
                return value
        if value < 0:
            value = max(every + 1, 1 << value.bit_length()) + value if cls._boundary_ is KEEP else mask & value
        found = cls._find(value)
        if found is not None:
            return found
        if cls._member_type_ is object:
            item = object.__new__(cls)
        else:
            item = (cls._new_member_ or cls._member_type_.__new__)(cls, value)
        item._value_ = value
        item.__objclass__ = cls
        names = [cls._member_map_[name]._name_ for name in cls._member_names_ if cls._member_map_[name]._value_ & value]
        rest = value & ~cls._singles_mask_
        if rest and names:
            names.append(str(rest))
        item._name_ = "|".join(names) or None
        cls._remember(value, item)
        return item

    def _number_of(self, other):
        if isinstance(other, self.__class__):
            return other._value_
        if self._member_type_ is not object and isinstance(other, self._member_type_):
            return other
        return None

    def __contains__(self, other):
        if not isinstance(other, self.__class__):
            raise TypeError("unsupported operand type(s) for 'in': %r and %r" % (type(other).__qualname__, self.__class__.__qualname__))
        return other._value_ & self._value_ == other._value_

    def __iter__(self):
        for name in self._member_names_:
            item = self._member_map_[name]
            if item._value_ & self._value_:
                yield item

    def __len__(self): return bin(self._value_).count("1")
    def __bool__(self): return bool(self._value_)

    def __repr__(self):
        name = self.__class__.__name__
        if self._name_ is None:
            return "<%s: %r>" % (name, self._value_)
        return "<%s.%s: %r>" % (name, self._name_, self._value_)

    def __str__(self):
        if self._name_ is None:
            return "%s(%r)" % (self.__class__.__name__, self._value_)
        return "%s.%s" % (self.__class__.__name__, self._name_)

    def __or__(self, other):
        other = self._number_of(other)
        return NotImplemented if other is None else self.__class__(self._value_ | other)

    def __and__(self, other):
        other = self._number_of(other)
        return NotImplemented if other is None else self.__class__(self._value_ & other)

    def __xor__(self, other):
        other = self._number_of(other)
        return NotImplemented if other is None else self.__class__(self._value_ ^ other)

    def __invert__(self):
        if self._boundary_ in (EJECT, KEEP):
            return self.__class__(~self._value_)
        return self.__class__(self._singles_mask_ & ~self._value_)

    __ror__ = __or__
    __rand__ = __and__
    __rxor__ = __xor__


def _bits(value, size):
    text = bin(value & ((1 << size) - 1))[2:]
    return "0b%d %s" % (1 if value < 0 else 0, "0" * (size - len(text)) + text)


class IntFlag(int, ReprEnum, Flag, boundary=KEEP):
    """A Flag whose members are ints as well"""

    __or__ = __ror__ = Flag.__or__
    __and__ = __rand__ = Flag.__and__
    __xor__ = __rxor__ = Flag.__xor__
    __invert__ = Flag.__invert__
    __contains__ = Flag.__contains__


def unique(enumeration):
    """unique(enumeration) -> enumeration, and an error when two members have the same value"""
    duplicates = ["%s -> %s" % (name, item._name_) for name, item in enumeration._member_map_.items() if name != item._name_]
    if duplicates:
        raise ValueError("duplicate values found in %r: %s" % (enumeration, ", ".join(duplicates)))
    return enumeration


class EnumCheck(StrEnum):
    """What verify() looks at"""
    CONTINUOUS = "no skipped integer values"
    NAMED_FLAGS = "multi-flag aliases may not contain unnamed flags"
    UNIQUE = "one name per value"


CONTINUOUS, NAMED_FLAGS, UNIQUE = EnumCheck


class verify:
    """verify(*checks) -> a decorator that checks an enum"""

    def __init__(self, *checks): self.checks = checks

    def __call__(self, enumeration):
        for check in self.checks:
            if check is UNIQUE:
                duplicates = ["%s -> %s" % (name, item._name_) for name, item in enumeration._member_map_.items() if name != item._name_]
                if duplicates:
                    raise ValueError("aliases found in %r: %s" % (enumeration, ", ".join(duplicates)))
            elif check is CONTINUOUS:
                values = sorted([item._value_ for item in enumeration])
                if values:
                    if issubclass(enumeration, Flag):
                        expected = [1 << i for i in range(values[0].bit_length() - 1, values[-1].bit_length())]
                    else:
                        expected = range(values[0], values[-1] + 1)
                    missing = [str(value) for value in expected if value not in values]
                    if missing:
                        raise ValueError("invalid %s %r: missing values %s" % (
                            "flag" if issubclass(enumeration, Flag) else "enum", enumeration.__name__, ", ".join(missing)))
            elif check is NAMED_FLAGS:
                for name, item in enumeration._member_map_.items():
                    if item._value_ & ~enumeration._singles_mask_:
                        raise ValueError("invalid Flag %r: alias %s is missing value %#x [use enum.show_flag_values(value) for details]" % (
                            enumeration.__name__, name, item._value_ & ~enumeration._singles_mask_))
        return enumeration
