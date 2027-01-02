import copy, dataclasses
def t(f):
    try: print(f())
    except Exception as e: print(type(e).__name__, e)
class A:
    __slots__ = ("x", "y", "__p")
    def __init__(s, x): s.x = x; s.__p = 5
    def p(s): return s.__p
    def m(s): pass
a = A(1)
print(a.x, a.p(), A.x, A.__slots__, hasattr(a, "__dict__"), hasattr(a, "y"))
t(lambda: a.y); t(lambda: setattr(a, "z", 1)); t(lambda: setattr(a, "m", 1)); t(lambda: vars(a)); t(lambda: a.__dict__); t(lambda: delattr(a, "y")); t(lambda: delattr(a, "z"))
a.y = 2; del a.y; t(lambda: a.y); t(lambda: A.x.__name__)
class B(A): pass
b = B(2); b.q = 1; b.y = 3; print(vars(b), b.x, b.y)
class C(A): __slots__ = "w"
c = C(3); c.w = 1; t(lambda: setattr(c, "q", 1)); print(c.w, c.x)
class D: __slots__ = ("a", "__dict__")
d = D(); d.a = 1; d.b = 2; print(vars(d))
for s in ("class E:\n __slots__=('a',)\n a=1", "class E:\n __slots__=(1,)", "class E:\n __slots__=('a b',)", "class E(int):\n __slots__=('a',)", "class E(int): __slots__=()\nE(3).x=1", "class E(tuple): __slots__=()\nprint(E([1])); E().q=1", "class F: __slots__='a'\nclass G: __slots__='b'\nclass H(F,G): pass", "class E(list): __slots__=('a',)\ne=E([1]);e.a=2;print(e,e.a);e.b=1", "class E(Exception): __slots__=('a',)\ne=E(1);e.a=2;e.b=3;print(e.a,vars(e))", "class E(str): __slots__=('a',)\ne=E('q');e.a=1;print(e.a)", "class E: __slots__=[]\nE().x=1", "class E: __slots__={'a':'doc'}\ne=E();e.a=1;print(e.a)", "def f(a): pass\nf(1,**{'a':1,'b':2})", "def f(**k): pass\nf(a=1,**{'a':1})", "class Q:\n def m(s,**k): pass\nQ().m(a=1,**{'a':1})", "dict(a=1,**{'a':1})", "class Q: pass\nQ(a=1,**{'a':1})", "print(a=1,**{'a':1})", "class Q: pass\nQ().__dict__=3", "vars(3)"):
    try: exec(s, {})
    except Exception as e: print(type(e).__name__, e)
e = copy.copy(a); print(e.x, e.p()); e = copy.deepcopy(c); print(e.w, e.x, type(e).__name__)
@dataclasses.dataclass(slots=True)
class P:
    x: int
    y: list = dataclasses.field(default_factory=list)
p = P(1); print(p, P.__slots__, dataclasses.asdict(p), p == P(1), copy.deepcopy(p)); t(lambda: setattr(p, "z", 1))
@dataclasses.dataclass(slots=True, frozen=True)
class P: x: int
t(lambda: copy.copy(P(1))); t(lambda: copy.deepcopy(P(1))); t(lambda: setattr(P(1), "x", 2))
class Borg:
    shared = {}
    def __init__(s): s.__dict__ = s.shared
x, y = Borg(), Borg(); x.a = 1; y.b = 2; print(x.b, y.a, vars(x), vars(y))
class N:
    def __init__(s): s.__a = 1; s._b = 2
    def __f(s): return s.__a
    def g(s): return s.__f()
print(vars(N()), N().g(), [k for k in vars(N) if "f" in k][:1])
class L(list): pass
l = L(); l.z = 1; l.a = 2; print(vars(l)); del l.z; l.z = 3; print(vars(l)); l.__dict__ = {"u": 1}; print(l.u, vars(l))
x = Borg.__new__(Borg); x.__dict__ = y.__dict__; x.k = 1; print(vars(y))
for i in range(3):
    o = N(); setattr(o, "k%d" % i, i); print(vars(o))
