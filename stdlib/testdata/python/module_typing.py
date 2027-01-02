# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

from typing import *
import typing, collections.abc
def t(f):
    try: print(f())
    except Exception as e: print(type(e).__name__, e)
T = TypeVar("T"); K = TypeVar("K"); V = TypeVar("V", bound=int); N = TypeVar("N", int, str)
for f in (lambda: List[int], lambda: Dict[str, int], lambda: Optional[int], lambda: Union[int, str], lambda: Union[int, None], lambda: Union[int], lambda: Union[int, str, int], lambda: Optional[List[int]],
  lambda: Tuple[int, ...], lambda: Tuple[()], lambda: Tuple[int, str], lambda: Callable[[int], str], lambda: Callable[..., int], lambda: Callable[[], None], lambda: Any, lambda: T, lambda: List[T], lambda: List[T][int], lambda: Dict[K, List[T]][str, int],
  lambda: Literal[1, "a", None], lambda: Final[int], lambda: ClassVar[int], lambda: Annotated[int, "x", 3], lambda: Type[int], lambda: Iterable[int], lambda: List, lambda: Set[int], lambda: FrozenSet[int], lambda: Deque[int], lambda: DefaultDict[str, int], lambda: Counter[str],
  lambda: Union[int, str] | None, lambda: Optional["Foo"], lambda: List["Foo"], lambda: NoReturn, lambda: Self, lambda: Never, lambda: TypeAlias, lambda: Sequence[int], lambda: Mapping[str, int], lambda: int | List[int], lambda: List[int] | None, lambda: None | List[int], lambda: T | int, lambda: Generator[int, None, str], lambda: Iterator, lambda: Hashable, lambda: TypeVar("Q", covariant=True), lambda: V.__bound__, lambda: N.__constraints__, lambda: Callable[[T], T][int], lambda: Union[T, None][int], lambda: list[T][int], lambda: dict[str, T][int], lambda: ParamSpec("P"), lambda: TypeGuard[int], lambda: Required[int], lambda: Tuple, lambda: Optional, lambda: Union, lambda: Callable, lambda: Generic[T], lambda: ContextManager[int], lambda: IO[str], lambda: TextIO, lambda: AnyStr, lambda: SupportsInt): t(f)
for f in (lambda: List[int, str], lambda: Dict[int], lambda: Optional[int, str], lambda: List[int](), lambda: isinstance([], List[int]), lambda: isinstance([], List), lambda: isinstance(1, Any), lambda: Any(), lambda: Union[()], lambda: isinstance(1, Union[int, str]), lambda: isinstance(1, Optional[str]), lambda: issubclass(int, Union[int, str]), lambda: List[3], lambda: Callable[int], lambda: Callable[int, str], lambda: Literal["a"] == Literal["a"], lambda: Union[int, str] == Union[str, int], lambda: List[int] == List[int], lambda: hash(List[int]) == hash(List[int]), lambda: {List[int]: 1}[List[int]], lambda: Union[int, str] == int | str, lambda: TypeVar("A", int), lambda: Optional(), lambda: isinstance(3, Callable), lambda: isinstance(len, Callable), lambda: isinstance([], Iterable), lambda: isinstance({}, Mapping), lambda: NoReturn[int], lambda: List[int][str]): t(f)
class Stack(Generic[T]):
    def __init__(self) -> None: self.items: List[T] = []
    def push(self, x: T) -> None: self.items.append(x)
    def pop(self) -> T: return self.items.pop()
s = Stack[int](); s.push(3); print(s.pop(), Stack[int], Stack.__parameters__, s.__orig_class__, Stack.__orig_bases__, Stack[int] is not None, isinstance(s, Stack), Stack.__mro__)
t(lambda: Stack[int, str]); t(lambda: isinstance(s, Stack[int]))
class Pair(Generic[K, V]):
    pass
class SP(Pair[str, V], Stack[V]): pass
print(Pair[int, str], SP.__parameters__, SP[int], SP.__bases__, SP.__mro__)
def f():
    class X(Pair[K, V], Generic[K]): pass
t(f)
class LL(List[int]): pass
print(LL([1]), LL.__mro__, LL.__orig_bases__); t(lambda: LL[int])
class DD(Dict[K, int]):
    def x(self): return 5
print(DD(a=1).x(), DD.__mro__)
class Emp(NamedTuple):
    """doc"""
    name: str
    age: int = 3
    def hi(self): return "hi " + self.name
e = Emp("Bob"); print(e, e.hi(), e.age, e == ("Bob", 3), Emp._fields, Emp._field_defaults, e._replace(age=4), e._asdict(), isinstance(e, tuple), Emp.__annotations__, Emp.__bases__, e[0], len(e), Emp.__doc__)
a, b = e; print(a, b); t(lambda: Emp()); t(lambda: Emp(1, 2, 3))
E2 = NamedTuple("E2", [("a", int), ("b", str)]); print(E2(1, "x"), E2.__annotations__)
class Mv(TypedDict):
    title: str
    year: int
class M2(Mv, total=False):
    extra: NotRequired[int]
    z: Required[int]
m: Mv = {"title": "x", "year": 1}; m2 = Mv(title="x", year=2); print(m2, type(m2), Mv.__annotations__, Mv.__total__, sorted(M2.__required_keys__), sorted(M2.__optional_keys__), is_typeddict(Mv), Mv.__name__)
t(lambda: isinstance({}, Mv)); print(TypedDict("TD", {"a": int})(a=1))
@runtime_checkable
class Qk(Protocol):
    def quack(self) -> str: ...
class Nq(Protocol):
    x: int
class Duck:
    def quack(self): return "q"
print(isinstance(Duck(), Qk), isinstance(3, Qk), issubclass(Duck, Qk)); t(lambda: isinstance(3, Nq)); t(lambda: Qk()); 
class Impl(Qk): pass
print(Impl().quack(), isinstance(Impl(), Qk), isinstance(5, SupportsInt), isinstance("a", SupportsInt), isinstance(5, SupportsIndex), isinstance(5, SupportsAbs))
UserId = NewType("UserId", int); print(UserId(5), UserId, UserId.__supertype__, UserId | None)
print(cast(int, "a"), TYPE_CHECKING)
@overload
def g(x: int) -> int: ...
@overload
def g(x: str) -> str: ...
def g(x): return x
print(g(3), len(get_overloads(g)))
def h(a: "int", b: Optional["str"] = None, *c: int, d: "List[int]" = ()) -> "Stack": pass
print(get_type_hints(h)); print(h.__annotations__)
class An:
    a: "int"; b: Annotated[int, 3]; c: "An"
    def m(self, x: "An") -> None: pass
print(get_type_hints(An), get_type_hints(An, include_extras=True), get_type_hints(An.m)); t(lambda: get_type_hints(3))
for x in (List[int], list[int], Union[int, str], int | str, Optional[int], Dict[str, int], Callable[[int], str], Callable[..., str], Literal[1, 2], int, List, Stack[int], Generic, Tuple[int, ...], collections.abc.Callable[[int], str], ClassVar[int]): print(get_origin(x), get_args(x))
@final
class Fin: pass
print(Fin.__final__); t(lambda: assert_never(3)); print(assert_type(3, int), List[int].__origin__, List[int].__args__, List.__origin__)
t(lambda: ForwardRef("x")); print(type(List[int]), type(T), type(Any), type(Optional[int]))
class Node(Generic[T]):
    nxt: "Optional[Node[T]]" = None
print(get_type_hints(Node))
class AnyC(Any): pass
print(AnyC(), isinstance(AnyC(), AnyC)) if 0 else None
def deco(fn: Callable[..., T]) -> Callable[..., T]: return fn
@deco
def zz(): return 1
print(zz())
class It(Iterable[int]):
    def __iter__(self): yield 1
print(list(It()), isinstance(It(), Iterable)); 
class It2(Iterable[int]): pass
t(It2)

from typing import List
print(list.__module__, List.__origin__ is list, List.__origin__ in (list, dict), list in (list,), int in (str, int))
