# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

from dataclasses import *
from dataclasses import dataclass
import typing, copy
def t(f):
    try: print(f())
    except Exception as e: print(type(e).__name__, e)
@dataclass
class P:
    x: int
    y: int = 0
    tags: list = field(default_factory=list)
    def d(self): return self.x + self.y
p = P(1, 2)
print(p, p == P(1, 2), p != P(1, 3), p.d(), P(1).tags is P(1).tags, P(x=3), p == (1, 2), P.__doc__)
t(lambda: P()); t(lambda: P(1,2,3,4)); t(lambda: P(1, z=2)); t(lambda: hash(p)); t(lambda: p < p)
@dataclass(frozen=True, order=True)
class F:
    a: int
    b: str = "q"
f = F(1)
def g(): f.a = 2
t(g)
def g(): del f.a
t(g)
def g(): f.zz = 2
t(g)
print(f < F(2), f >= F(1), sorted([F(3), F(1, "z"), F(1, "a")]), hash(f) == hash(F(1)), {f: 1}[F(1, "q")])
t(lambda: f < 3)
print(asdict(p), astuple(p), replace(p, x=9), [x.name for x in fields(P)], is_dataclass(P), is_dataclass(p), is_dataclass(3))
@dataclass
class Q(P):
    z: str = "z"
    w: "typing.ClassVar[int]" = 5
    v: typing.ClassVar[int] = 6
print(Q(1), Q(1, 2, [], "k"), [x.name for x in fields(Q)], Q.w, Q.v)
@dataclass
class N:
    p: P
    l: list[P]
    d: dict[str, P]
n = N(P(1), [P(2)], {"a": P(3)})
print(n); print(asdict(n)); print(astuple(n)); c = copy.deepcopy(n); print(c == n, c.p is n.p); c = copy.copy(n); print(c.p is n.p)
@dataclass
class I:
    a: int
    b: int = field(init=False, repr=False)
    c: InitVar[int] = 3
    e: int = field(default=4, compare=False)
    def __post_init__(self, c): self.b = self.a * c
i = I(2, 5); print(i, i.b, i == I(2, 5, 9), I.c)
t(lambda: replace(i, b=3)); print(replace(i, a=7, c=1).b)
def g():
    @dataclass
    class B:
        a: int = 1
        b: int
t(g)
def g():
    @dataclass
    class B:
        a: list = []
t(g)
@dataclass
class K:
    a: int
    _: KW_ONLY
    b: int = 1
    c: int = field(kw_only=False, default=2)
print(K(1, b=3)); t(lambda: K(1, 2, 3)); print(K(1, 5))
@dataclass(kw_only=True)
class K2:
    a: int = 1
    b: int
print(K2(b=3)); t(lambda: K2(3))
@dataclass
class R:
    a: int
    def __repr__(self): return "own"
    def __eq__(self, o): return True
print(R(1), R(1) == R(2))
@dataclass(eq=False)
class E1: a: int
print(E1(1) == E1(1), hash(E1(1)) != None)
@dataclass(unsafe_hash=True)
class H1: a: int; b: int = field(hash=False, default=1)
print(hash(H1(1)) == hash(H1(1, 5)))
D = make_dataclass("D", ["a", ("b", int), ("c", int, 5)], namespace={"s": lambda self: self.a + self.b}); print(D(1, 2), D(1, 2).s())
@dataclass
class Self1:
    self: int
print(Self1(4))
@dataclass
class Tree:
    v: int
    kids: list["Tree"] = field(default_factory=list)
a = Tree(1); a.kids.append(a); print(a)
print(P.__dataclass_params__)
t(lambda: fields(3)); t(lambda: asdict(P)); t(lambda: replace(P))
def g():
    @dataclass
    class X(F): c: int = 1
t(g)
def g():
    @dataclass
    class X: a = field()
t(g)
def g():
    @dataclass(order=True)
    class X:
        a: int
        def __lt__(s, o): return 1
t(g)
T = typing.TypeVar("T")
@dataclass
class Box(typing.Generic[T]):
    item: T
print(Box[int](3), Box("a"), Box[int])
@dataclass
class Sup:
    a: int
    def f(self): return "Sup"
@dataclass
class Sub(Sup):
    b: int = 2
    def f(self): return super().f() + "!"
print(Sub(1).f(), P.__init__.__annotations__, P.__match_args__, P.__init__.__qualname__)
class Par:
    def __init__(self): self.par = 1
@dataclass
class Chi(Par):
    a: int
    def __post_init__(self): super().__init__()
print(Chi(2).par)
