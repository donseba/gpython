# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

class Stack(list):
    def __init__(self, *items, name="s"):
        super().__init__(items)
        self.name = name
    def push(self, x):
        self.append(x)
        return self
    def peek(self): return self[-1]
s = Stack(1, 2, name="q")
s.push(3).push(4)
print(s, len(s), s.peek(), s.name, type(s).__name__, isinstance(s, list), s == [1, 2, 3, 4], [1,2,3,4] == s)
print(s[1:3], type(s[1:3]), s + [5], type(s + [5]), 3 in s, sum(s), sorted(s, reverse=True), list(s), s.__dict__)
s += [9]; print(type(s), s); s *= 2; print(type(s), len(s))
s.sort(); print(s, bool(s), bool(Stack()), repr(s), str(s), f"{s}")
for x in s: print(x, end=' ')
print()
s[0] = 100; del s[1]; print(s, s.pop(), s.index(100))
class D(dict):
    def __missing__(self, key): return key * 2
    def __getattr__(self, n):
        try: return self[n]
        except KeyError: raise AttributeError(n)
    def __setitem__(self, k, v):
        super().__setitem__(k, v)
        self.last = k if hasattr(self, '__dict__') else None
d = D(a=1, b=2)
d['c'] = 3
print(d, d['zz'], d.a, d.last, len(d), 'a' in d, list(d), d.get('q'), type(d), isinstance(d, dict), dict(d), {**d})
print(d.items(), d.keys(), d == {'a': 1, 'b': 2, 'c': 3}, sorted(d), d | {'x': 1})
class Name(str):
    def __new__(cls, v, lang='nl'):
        o = super().__new__(cls, v.strip())
        o.lang = lang
        return o
    def shout(self): return self.upper() + '!'
n = Name('  jan ', lang='it')
print(n, repr(n), n.lang, n.shout(), len(n), n + 'x', 'x' + n, n == 'jan', 'jan' == n, n[0], n[::-1], type(n), isinstance(n, str), type(n.upper()))
print({n: 1}['jan'], {'jan': 2}[n], hash(n) == hash('jan'), 'an' in n, n in 'de jan', '-'.join([n, n]), '%s|%5s' % (n, n), f'{n:>6}|', n.startswith('j'), 'jan piet'.split(n), 'jan'.startswith(n), n * 2, n < 'k', sorted([n, 'a']))
class Meter(int):
    def __repr__(self): return f'{int(self)}m'
    def __add__(self, o): return Meter(int(self) + int(o))
    __radd__ = __add__
m = Meter(5)
print(m, [m], m + 3, type(m + 3), 3 + m, m * 2, type(m * 2), m == 5, m > 4, -m, abs(m), float(m), int(m), sum([m, m]), range(m), [1,2,3,4,5,6,7][m], hash(m) == hash(5), m.bit_length(), divmod(m, 2), m ** 2, m // 2, 7 % m, round(m), bool(Meter(0)), m in [5], str(m), '%d' % m, f'{m:03}', f'{m}', max(m, 3))
class T(tuple):
    def __new__(cls, *a): return super().__new__(cls, a)
    @property
    def x(self): return self[0]
t = T(3, 4)
print(t, t.x, len(t), t == (3, 4), t + (1,), a := [*t], hash(t) == hash((3, 4)), {t: 1}[(3, 4)], isinstance(t, tuple))
a, b = t; print(a, b)
class F(float): pass
print(F(2.5), F('1.5') * 2, type(F(1) + 1), F(2) == 2, F(2).is_integer(), F(1)/3)
class S(set):
    def add(self, x): super().add(x * 2)
s = S([1, 2]); s.add(5); print(s, len(s), 10 in s, s | {1}, type(s | {1}), s == {1, 2, 10})
class FS(frozenset): pass
print(FS([1]), hash(FS([1])) == hash(frozenset([1])), FS([1]) == {1})
class B(bytes): pass
print(B(b'ab'), B(b'ab')[0], B(b'ab') == b'ab')

class L(list):
    def __contains__(self, x): return super().__contains__(x) or x == 99
    def __iter__(self): return super().__iter__()
    def __reversed__(self): return super().__reversed__()
    def __setitem__(self, i, v): super().__setitem__(i, v*2)
    def __delitem__(self, i): super().__delitem__(i)
    def __add__(self, o): return L(super().__add__(o))
    def __mul__(self, o): return L(super().__mul__(o))
    def __iadd__(self, o): return super().__iadd__(o)
    def __imul__(self, o): return super().__imul__(o)
    def __eq__(self, o): return super().__eq__(o)
    def __lt__(self, o): return super().__lt__(o)
    def __len__(self): return super().__len__()
    def __repr__(self): return "L" + super().__repr__()
def t(f):
    try: print(f())
    except Exception as e: print(type(e).__name__, e)
l = L([1,2,3])
t(lambda: 2 in l); t(lambda: 99 in l); t(lambda: 5 in l); t(lambda: list(iter(l))); t(lambda: list(reversed(l)))
l[0] = 5; t(lambda: l)
t(lambda: l+[1]); t(lambda: l*2); t(lambda: l==[10,2,3]); t(lambda: l<[11]); t(lambda: len(l))
def g():
    global l
    l += [4]; l *= 2; return l
t(g)
class S(str):
    def __contains__(self, x): return super().__contains__(x.upper())
    def __iter__(self): return (c*2 for c in super().__iter__())
    def __add__(self, o): return S(super().__add__(o))
    def __mod__(self, o): return super().__mod__(o)
    def __hash__(self): return super().__hash__()
    def __eq__(self, o): return super().__eq__(o)
    def __str__(self): return super().__str__()
    def __format__(self, s): return super().__format__(s)
    def __len__(self): return super().__len__()
    def __getitem__(self, i): return super().__getitem__(i)
s = S("AB%s")
t(lambda: "a" in s); t(lambda: list(s)); t(lambda: s+"x"); t(lambda: s%3); t(lambda: hash(s)==hash("AB%s")); t(lambda: s=="AB%s"); t(lambda: str(s)); t(lambda: f"{s:>8}"); t(lambda: len(s)); t(lambda: s[1])
class D(dict):
    def __contains__(self, k): return super().__contains__(k.lower())
    def __iter__(self): return super().__iter__()
    def __reversed__(self): return super().__reversed__()
    def __or__(self, o): return D(super().__or__(o))
    def __ior__(self, o): return super().__ior__(o)
    def __getitem__(self, k): return super().__getitem__(k.lower())
    def __delitem__(self, k): super().__delitem__(k.lower())
    def __eq__(self, o): return super().__eq__(o)
d = D(a=1,b=2)
t(lambda: "A" in d); t(lambda: list(d)); t(lambda: list(reversed(d))); t(lambda: d|{"c":3}); t(lambda: d["A"]); t(lambda: d=={"a":1,"b":2})
del d["A"]; d |= {"z": 3}; t(lambda: d)
class I(int):
    def __add__(self, o): return I(super().__add__(o))
    def __radd__(self, o): return I(super().__radd__(o))
    def __sub__(self, o): return I(super().__sub__(o))
    def __neg__(self): return I(super().__neg__())
    def __lt__(self, o): return super().__lt__(o)
    def __bool__(self): return super().__bool__()
    def __int__(self): return super().__int__()
    def __float__(self): return super().__float__()
    def __index__(self): return super().__index__()
    def __divmod__(self, o): return super().__divmod__(o)
    def __pow__(self, o): return super().__pow__(o)
    def __abs__(self): return super().__abs__()
    def __round__(self, n=None): return super().__round__()
    def __and__(self, o): return super().__and__(o)
    def __truediv__(self, o): return super().__truediv__(o)
    def __add(self): pass
i = I(7)
for f in (lambda: i+1, lambda: 1+i, lambda: i-1, lambda: -i, lambda: i<8, lambda: bool(i), lambda: int(i), lambda: float(i), lambda: [0]*10==[0]*10 and list(range(10))[i], lambda: divmod(i,2), lambda: i**2, lambda: abs(i), lambda: round(i), lambda: i&3, lambda: i/2): t(f)
class St(set):
    def __contains__(self, x): return super().__contains__(x)
    def __iter__(self): return super().__iter__()
    def __or__(self, o): return St(super().__or__(o))
    def __sub__(self, o): return super().__sub__(o)
    def __le__(self, o): return super().__le__(o)
st = St([1,2])
t(lambda: 1 in st); t(lambda: sorted(st)); t(lambda: st|{3}); t(lambda: st-{1}); t(lambda: st<={1,2})
class T(tuple):
    def __contains__(self, x): return super().__contains__(x)
    def __iter__(self): return super().__iter__()
    def __add__(self, o): return super().__add__(o)
    def __getitem__(self, i): return super().__getitem__(i)
    def __hash__(self): return super().__hash__()
    def __lt__(self, o): return super().__lt__(o)
tt = T((1,2))
t(lambda: 1 in tt); t(lambda: list(tt)); t(lambda: tt+(3,)); t(lambda: tt[0]); t(lambda: hash(tt)==hash((1,2))); t(lambda: tt<(2,))
print([1,2].__contains__(1), (1,).__contains__(1), list([1,2].__reversed__()), list("ab".__iter__()), range(3).__len__(), list(iter([1]).__iter__()), iter([5]).__next__(), (x for x in [7]).__next__(), b"a".__contains__(97), [3].__eq__([3]), (1).__add__(2), "a".__lt__("b"))
