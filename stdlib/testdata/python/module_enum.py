# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

from enum import *
def t(f):
    try: print(f())
    except Exception as e: print(type(e).__name__, e)
class Color(Enum):
    RED = 1
    GREEN = 2
    BLUE = 3
    ROUGE = 1
    def light(self): return self.name.lower() + "!"
    @classmethod
    def first(cls): return cls.RED
    @property
    def double(self): return self.value * 2
k = Color.RED
print(k, repr(k), k.name, k.value, type(k), Color, list(Color), len(Color), Color.ROUGE is k, Color(2), Color["BLUE"])
print(Color.__members__, k.light(), Color.first(), k.double, k == Color.RED, k == 1, k != Color.GREEN, k in Color, hash(k) == hash(Color.RED), {k: 1}[Color.ROUGE])
t(lambda: Color(9)); t(lambda: Color["X"]); t(lambda: Color.X); t(lambda: k < Color.GREEN)
def f(): Color.RED = 5
t(f)
def f(): del Color.RED
t(f)
def f(): k.value = 5
t(f)
def f():
    class X(Color): pass
t(f)
def f():
    class X(Enum):
        A = 1
        A = 2
t(f)
t(lambda: isinstance(k, Color)); t(lambda: f"{k} {k!r} {k:>12}"); t(lambda: "%s" % k); t(lambda: 1 in Color); t(lambda: 77 in Color); t(lambda: list(reversed(Color))); t(lambda: bool(Color))
class A(Enum):
    X = auto(); Y = auto(); Z = 10; W = auto()
print([(a.name, a.value) for a in A])
class P(IntEnum):
    LOW = 1; HIGH = 5; MID = auto()
print(P.LOW, repr(P.LOW), P.LOW < P.HIGH, P.LOW + 1, sorted(P), P(5), P.LOW == 1, f"{P.LOW}", "%d" % P.HIGH, [10,20][P.LOW], int(P.MID), max(P), type(P.LOW + P.HIGH), isinstance(P.LOW, int))
class S(StrEnum):
    AA = auto(); B = "bee"
print(S.AA, repr(S.AA), S.B.upper(), S.B == "bee", f"{S.B}", S("bee"), "x" + S.AA, len(S.B))
class C(str, Enum):
    A = "a"; B = "b"
print(C.A, repr(C.A), C.A == "a", C("b"), f"{C.A}", C.A.value, "".join([C.A, C.B]))
class F(Flag):
    R = auto(); W = auto(); X = auto(); RW = R | W
print(F.R, repr(F.R), F.R | F.W, repr(F.R | F.X), F.RW, F.R in F.RW, F.X in F.RW, ~F.R, F(0), repr(F(0)), bool(F(0)), F(5), list(F), list(F.RW), F.RW & F.W, F.R ^ F.RW, F.RW.value, len(F.RW), F(7), [x.name for x in F])
t(lambda: F(99)); t(lambda: F.R | 1); t(lambda: 1 in F.R)
class IF(IntFlag):
    R = 4; W = 2; X = 1
print(IF.R | IF.W, repr(IF.R | IF.W), IF.R | 8, repr(IF(8)), repr(IF(12)), IF.R + 1, ~IF.R, repr(~IF.R), IF.R & 4, IF(7), IF.R == 4, repr(IF(0)), IF.R | 1)
class Planet(Enum):
    EARTH = (5.97e24, 6.37e6)
    MARS = (6.42e23, 3.39e6)
    def __init__(self, mass, radius): self.mass = mass; self.radius = radius
    @property
    def g(self): return round(6.67e-11 * self.mass / self.radius ** 2, 2)
print(Planet.EARTH.g, Planet.MARS, Planet.EARTH.value, Planet((6.42e23, 3.39e6)))
class Co(Enum):
    def __new__(cls, code, label):
        o = object.__new__(cls); o._value_ = code; o.label = label; return o
    NL = ("nl", "Nederlands"); EN = ("en", "English")
print(Co.NL, Co("en").label, Co.NL.value)
class M(Enum):
    A = 1
    @classmethod
    def _missing_(cls, v): return cls.A if v == "one" else None
print(M("one")); t(lambda: M("x"))
@unique
class U(Enum): A = 1; B = 2
def f():
    @unique
    class V(Enum): A = 1; B = 1
t(f)
An = Enum("An", "CAT DOG"); print(list(An), An.CAT, An("x") if False else An(1))
An = Enum("An", ["A", "B"], start=5); print(list(An)); print(list(Enum("Q", {"a": 1, "b": "z"})), list(IntEnum("I", "x y")))
class N(Enum):
    def _generate_next_value_(name, start, count, last): return name.lower()
    NORTH = auto(); SOUTH = auto()
print(list(N))
class Cb(Enum):
    F = member(lambda x: x); G = nonmember(5)
    class In: pass
print(len(Cb), Cb.G, Cb.F.value(3))
class Shape(Enum):
    A = [1,2]; B = [3]
print(Shape([3]), Shape.A)
class Base(Enum):
    def hi(self): return "hi " + self.name
class Der(Base):
    Q = 1
print(Der.Q.hi(), isinstance(Der.Q, Base))
class Mix: 
    def mix(self): return "mix"
class MX(Mix, Enum):
    A = 1
print(MX.A.mix(), MX.A)
import copy
print(copy.copy(k) is k, copy.deepcopy([k])[0] is k)
class Str(Enum):
    A = 1
    def __str__(self): return "custom"
print(Str.A, repr(Str.A), f"{Str.A}")
@verify(UNIQUE, CONTINUOUS)
class Ok(IntEnum): A = 1; B = 2
def f():
    @verify(CONTINUOUS)
    class Bad(IntEnum): A = 1; B = 4
t(f)
class E0(Enum): pass
t(lambda: E0(1)); print(list(E0))
class Ord(Enum):
    A = 1; B = 2
    def __lt__(self, o): return self.value < o.value
print(Ord.A < Ord.B, sorted([Ord.B, Ord.A]))
print(Color.RED.__class__, Color.RED.__class__.__name__, Color.__name__, EnumMeta is EnumType, Color.__doc__, type(Color))
print(CONFORM, repr(STRICT))
class Cf(Flag, boundary=CONFORM): A = 1; B = 2
print(Cf(7), repr(Cf(8)))
class Tt(tuple, Enum):
    A = (1, 2)
print(Tt.A, Tt.A[0], repr(Tt.A))
class Fl(float, Enum):
    HALF = 0.5
print(Fl.HALF * 2, Fl.HALF, repr(Fl.HALF))
print(Color.GREEN is Color(Color.GREEN), dir(Color.RED)[-3:])
