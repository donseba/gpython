# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

class Meta(type):
    def __new__(mcs, name, bases, ns, **kw):
        cls = super().__new__(mcs, name, bases, ns)
        cls.tag = name.lower()
        cls.kw = kw
        return cls
    def __init__(cls, name, bases, ns, **kw): super().__init__(name, bases, ns)
    def __call__(cls, *a, **k):
        o = super().__call__(*a, **k)
        o.made = True
        return o
    def __iter__(cls): return iter([1, 2])
    def __len__(cls): return 7
    def __contains__(cls, x): return x == 3
    def __getitem__(cls, k): return k
    def hello(cls): return 'hi ' + cls.__name__
    @property
    def prop(cls): return cls.__name__ * 2
    def __repr__(cls): return '<M %s>' % cls.__name__
class A(metaclass=Meta, x=1):
    def __init__(self, v): self.v = v
class B(A): pass
print(A.tag, A.kw, A(1).made, type(A).__name__, list(A), len(A), 3 in A, A['q'], A.hello(), B.hello(), B.tag, type(B) is Meta, A.prop, A, B, [A], isinstance(A, Meta), isinstance(A, type))
try: A(1).hello()
except AttributeError as e: print(e)
class Sing(type):
    inst = {}
    def __call__(cls, *a):
        if cls not in cls.inst: cls.inst[cls] = super().__call__(*a)
        return cls.inst[cls]
class C(metaclass=Sing): pass
print(C() is C())
class P:
    subs = []
    def __init_subclass__(cls, tag=None, **kw):
        super().__init_subclass__(**kw)
        cls.tag = tag
        P.subs.append(cls.__name__)
class Q(P, tag='q'): pass
class R(Q): pass
print(P.subs, Q.tag, R.tag)
try:
    class X(tag=1): pass
except TypeError as e: print(e)
class Ordered(type):
    @classmethod
    def __prepare__(mcs, name, bases, **kw): return {'pre': 1}
    def __new__(mcs, name, bases, ns):
        c = super().__new__(mcs, name, bases, dict(ns))
        c.names = [k for k in ns if not k.startswith('__')]
        return c
class O(metaclass=Ordered):
    z = 1
    a = 2
    def m(self): pass
    b = 3
print(O.names, O.pre)
class V:
    zz = 1
    aa = 2
    def f(self): pass
print([k for k in V.__dict__ if not k.startswith('__')], [k for k in vars(V) if k[0] != '_'])
T = type('T', (V,), {'x': 5, 'get': lambda s: s.x})
print(T, T().get(), T.__name__, T.__bases__, T.__mro__)
try: class_ = type('U', (int, str), {})
except TypeError as e: print(e)
class Desc:
    def __set_name__(self, o, n): self.n = n; print('set', o.__name__, n)
    def __get__(self, i, o): return self.n if i else self
class W: d = Desc()
print(W().d)
class G:
    def __class_getitem__(cls, k): return (cls.__name__, k)
print(G[int], G[1, 2])
try: V[0]
except TypeError as e: print(e)
def mk(name, bases, ns, **k): return (name, bases, sorted(x for x in ns if x[0] != '_'))
class Z(metaclass=mk): q = 1
print(Z)
class M1(type): pass
class M2(type): pass
class K1(metaclass=M1): pass
class K2(metaclass=M2): pass
try:
    class K3(K1, K2): pass
except TypeError as e: print(e)
class I(type):
    def __instancecheck__(cls, o): return o == 5
    def __subclasscheck__(cls, o): return o is int
class J(metaclass=I): pass
print(isinstance(5, J), isinstance(6, J), issubclass(int, J), issubclass(str, J), isinstance(6, (str, J)))
class Num(int):
    def __new__(cls, v): return super().__new__(cls, v * 2)
print(Num(4), Num(4) + 1, type(Num(4)))
class L2(list):
    def __getitem__(self, i): return 'item'
    def __len__(self): return 99
    def __iter__(self): return iter('xy')
    def __contains__(self, x): return True
l = L2([1, 2]); i = 0
print(l[0], l[i], len(l), list(l), 5 in l, l)
class E1(Exception):
    def __init__(self, a, b): super().__init__(a); self.b = b
try: raise E1('m', 2)
except E1 as e: print(e, e.b, repr(e), e.args)
