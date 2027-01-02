# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

class M(int):
    def __repr__(s): return 'r'
m = M(5)
print(format(m), format(m, ''), f'{m}', '{}'.format(m), str(m), '%s' % m)

import json, functools, math, re, random, itertools, collections, enum, typing, dataclasses, time, datetime, string
def t(f):
    try: print(f())
    except Exception as e: print(type(e).__name__, e)
class S(str): pass
class I(int): pass
class L(list): pass
class D(dict): pass
class F(float): pass
class C(enum.IntEnum): A = 1
class SE(enum.StrEnum): B = "b"
t(lambda: json.dumps([S("a"), I(3), L([1]), D(a=1), F(1.5), C.A, SE.B, {S("k"): I(1)}, {C.A: 1}]))
t(lambda: json.loads(S("[1]")))
d = {S("a"): 1}; print(d["a"], "a" in d, d)
def f(**k): return k
t(lambda: f(**{S("x"): 1})); t(lambda: setattr(f, S("zz"), 3)); print(f.zz, getattr(f, S("zz")))
t(lambda: S("-").join([S("a"), "b"])); t(lambda: "{:>4}|{!r}".format(S("a"), S("b"))); t(lambda: "%s %d %r" % (S("a"), I(3), S("c"))); t(lambda: range(I(3))[I(1)]); t(lambda: [1,2,3][I(1):I(2)]); t(lambda: math.sqrt(I(4))); t(lambda: round(F(1.25), I(1))); t(lambda: int(S("12"))); t(lambda: float(S("1.5"))); t(lambda: re.sub(S("a"), S("b"), S("aa"))); t(lambda: chr(I(65)) + "x" * I(2)); t(lambda: ord(S("a"))); t(lambda: S("a b").split(S(" "))); t(lambda: random.randint(I(1), I(1))); t(lambda: list(itertools.islice([1,2,3], I(2)))); t(lambda: datetime.date(I(2020), C.A, I(2))); t(lambda: sum([I(1), I(2)])); t(lambda: max(L([1,5]))); t(lambda: sorted(L([3,1]))); t(lambda: hex(I(255))); t(lambda: bytes(I(2))); t(lambda: divmod(I(7), I(2))); t(lambda: pow(I(2), I(3), I(5))); t(lambda: open(S("/nonexistent"))); t(lambda: isinstance(I(1), (int, str))); t(lambda: eval(S("1+1"))); t(lambda: complex(F(1.0), I(2))); t(lambda: [0]*I(2)); t(lambda: I(3) in {3}); t(lambda: {3: 1}[I(3)]); t(lambda: "abc".startswith((S("a"),))); t(lambda: "abc".replace(S("a"), S("z"), I(1))); t(lambda: "a".ljust(I(3), S("."))); t(lambda: enumerate(L("ab"), I(1)).__next__()); t(lambda: collections.Counter(S("aab"))[S("a")]); t(lambda: datetime.timedelta(days=I(1)) * I(2)); t(lambda: list(zip(L([1]), S("a")))); t(lambda: print(S("x"), sep=S(""), end=S("\n")))
@functools.singledispatch
def g(x): return "obj"
@g.register
def _(x: int): return "int"
@g.register
def _(x: list): return "list"
@g.register(str)
def _(x): return "str"
@g.register
def _(x: float | complex): return "num"
print(g(1), g([1]), g("a"), g(None), g(1.5), g(I(1)), g(True))
def deco(h):
    @functools.wraps(h)
    def w(*a): return h(*a)
    return w
@deco
def k(x: int) -> str: "doc"
print(k.__annotations__, k.__name__, k.__doc__)
@functools.total_ordering
@dataclasses.dataclass
class V:
    a: int
    def __lt__(s, o): return s.a < o.a
print(V(1) >= V(0), sorted([V(2), V(1)]))
class O: pass
t(lambda: O(1)); 
class O2:
    def __init__(self): super().__init__(3)
t(O2)
class O3:
    def __new__(cls, x): return super().__new__(cls)
t(lambda: type(O3(1))); 
class O4:
    def __new__(cls, x): return super().__new__(cls, x)
t(lambda: O4(1))
class E(Exception):
    def __init__(self, a, b): super().__init__(a); self.b = b
t(lambda: E(1, 2).b); 
calls = []
print(sorted([3,1,2,5,4], key=lambda x: calls.append(x) or -x), len(calls)); calls.clear(); l = [3,1,2]; l.sort(key=lambda x: calls.append(x) or x); print(l, len(calls)); calls.clear(); print(max([1,2,3], key=lambda x: calls.append(x) or x), len(calls))
for a in (("a",), ("b",1), ("", 9), ("b", -2), (("x","b"), 1), ("b", 0, 0), (3,), (("a", 3),), ((3,),)):
    t(lambda: "abcb".startswith(*a)); t(lambda: "abcb".endswith(*a))
class Bad:
    def __lt__(s, o): raise ValueError("lt")
t(lambda: sorted([Bad(), Bad()])); t(lambda: [3, "a"].sort()); t(lambda: sorted([1,2], key=lambda x: 1/0))
class M(type):
    def __init__(c, n, b, d, **k): super().__init__(n, b, d)
    def __new__(m, n, b, d, **k): return super().__new__(m, n, b, d)
class Mm(metaclass=M, a=1): pass
print(type(Mm).__name__)
class P1:
    def __init__(self, **k): super().__init__(**k)
t(lambda: P1(a=1)); t(lambda: type(P1()))
e = enumerate("abc", 5); next(e); print(list(e), list(e))
