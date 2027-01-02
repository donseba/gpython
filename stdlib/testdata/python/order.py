import json, functools, collections, dataclasses, enum
def f(**k): return k
def g(z, *a, y=1, **k): return z, a, y, k, locals()
def t(f):
    try: print(f())
    except Exception as e: print(type(e).__name__, e)
print(f(b=1,a=2), dict(b=1,a=2), dict({"x":1}, z=1, b=2), f(**{"q":1,"b":2}, a=3), dict(**f(z=1,c=2), a=1))
t(lambda: g(1, 2, q=1, b=2, y=3))
class A:
    zz = 1
    def m(s): pass
    aa = 2
    def __init__(s, **k):
        s.z=1; s.a=2; s.k=k
    def __call__(s, **k): return k
    @classmethod
    def c(cls, **k): return k
    @staticmethod
    def s(**k): return k
a=A(y=1,b=2); print(vars(a), a(n=1,b=2), A.c(r=1,a=2), A.s(r=1,a=2), a.__dict__ == {"a":2,"z":1,"k":{"b":2,"y":1}}, type(vars(a)))
a.b = 3; del a.z; a.z = 4; print(vars(a), list(a.__dict__), json.dumps(vars(a)), len(a.__dict__), "b" in vars(a), {**vars(a)}, vars(a) | {"o": 1})
a.__dict__["new"] = 5; a.__dict__.update(y=1, c=2); print(a.new, a.__dict__.pop("a"), vars(a), a.__dict__.copy(), dict(a.__dict__))
t(lambda: a.a)
b = A(); print(vars(b)); b.q = 1; c = A(); c.r = 1; print(vars(b), vars(c)); d=A(); d.q=1; d.z2=1; print(vars(d), vars(b))
print([k for k in vars(A) if not k.startswith("__")])
class B:
    def __init_subclass__(cls, **k): print(k)
class C(B, y=1, b=2): pass
class M(type):
    def __new__(m, n, bb, d, **k): print(k); return super().__new__(m, n, bb, d)
    def __init__(c, n, bb, d, **k): print(k)
    @classmethod
    def __prepare__(m, n, bb, **k): print(k); return {}
    def __call__(c, *a, **k): print(k, 1); return super().__call__(*a, **k)
class C2(metaclass=M, y=1, b=2):
    def __init__(s, **k): print(k)
C2(z=1,a=2)
class D(dict): pass
class D2(dict):
    def __init__(s, *a, **k): super().__init__(*a, **k); s.u = 1; s.b = 2
print(D(z=1,a=2), D2({"m":1}, z=1,a=2), vars(D2()), collections.OrderedDict(z=1,a=2), collections.Counter(z=1,a=1), collections.defaultdict(int, z=1, a=2))
o = {}; o.update(z=1,a=2); print(o)
q = collections.Counter(z=1); q.update(y=1,a=1); print(q)
p = functools.partial(f, z=1, a=2); print(p(y=1, b=2), p.keywords)
@functools.wraps(f)
def w(*a, **k): return f(*a, **k)
print(w(z=1,a=2), w.__dict__.keys())
@functools.lru_cache
def l(**k): return k
print(l(z=1,a=2))
def h():
    z = 1; a = 2
    def i(): return z
    return locals()
print(list(h()))
t(lambda: f(**{1:2})); t(lambda: f(a=1, **{"a":2})); t(lambda: g(1, z=2)); t(lambda: h(x=1)); t(lambda: g(y=1))
k = f(a=1); k[1] = 2; print(k)
@dataclasses.dataclass
class P:
    y: int
    b: int = 2
print(vars(P(1)), dataclasses.replace(P(1), b=5, y=2)); import types
print(types.SimpleNamespace(z=1,a=2))
x = A(); x.__dict__ = {"v": 1, "a": 2}; print(vars(x), x.v)
exec("zz=1\naa=2\nprint([k for k in locals() if k[0]!='_'])", {})
x = type("T", (), dict(z=1, a=2)); print([k for k in vars(x) if k[0] != "_"])
e = ValueError(1); e.zz = 1; e.aa = 2; print(vars(e))
def fn(): pass
fn.z = 1; fn.a = 2; print(fn.__dict__, vars(fn))
