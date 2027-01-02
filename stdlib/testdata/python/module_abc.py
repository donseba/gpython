# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

from abc import *
import collections.abc as c
from collections import deque, OrderedDict, Counter, defaultdict
def t(f):
    try: print(f())
    except Exception as e: print(type(e).__name__, e)
class Shape(ABC):
    @abstractmethod
    def area(self): ...
    @property
    @abstractmethod
    def name(self): ...
    def hi(self): return f"{self.name} {self.area()}"
t(lambda: Shape())
class Sq(Shape):
    def area(self): return 4
t(Sq)
class Sq2(Sq):
    name = "sq"
t(lambda: Sq2().hi()); print(sorted(Shape.__abstractmethods__), Sq2.__abstractmethods__)
class One(ABC):
    @abstractmethod
    def f(self): pass
t(One)
class Dog: pass
Shape.register(Dog); t(lambda: (isinstance(Dog(), Shape), issubclass(Dog, Shape), isinstance(3, Shape)))
class H(ABC):
    @classmethod
    def __subclasshook__(cls, C): return True if hasattr(C, "quack") else NotImplemented
class Du: quack = 1
t(lambda: (isinstance(Du(), H), isinstance(1, H)))
objs = [[], {}, "", 1, 1.5, range(3), (x for x in ()), set(), frozenset(), b"", len, None, iter([]), {}.keys(), {}.values(), {}.items(), lambda:1, (), deque(), OrderedDict(), Counter(), defaultdict(int), int, zip(), enumerate([]), map(str, []), True, Dog(), Dog, object()]
for n in sorted(c.__all__ if hasattr(c, "__all__") else ["Awaitable","Iterable","Iterator","Callable","Hashable","Sized","Container","Collection","Generator","Reversible","Sequence","MutableSequence","Set","MutableSet","Mapping","MutableMapping","KeysView","ItemsView","ValuesView","MappingView"]):
    if n in ("Awaitable","Coroutine","AsyncIterable","AsyncIterator","AsyncGenerator","ByteString","Buffer"): continue
    print(n, [int(isinstance(o, getattr(c, n))) for o in objs])
class It:
    def __iter__(self): return iter([1])
class Nx(It):
    def __next__(self): return 1
class Sz:
    def __len__(self): return 0
class No:
    __hash__ = None
    def __eq__(self, o): return True
print([isinstance(x, k) for x in (It(), Nx(), Sz(), No()) for k in (c.Iterable, c.Iterator, c.Sized, c.Hashable, c.Collection)])
class Low(c.Mapping):
    def __init__(self, d): self.d = d
    def __getitem__(self, k): return self.d[k.lower()]
    def __iter__(self): return iter(self.d)
    def __len__(self): return len(self.d)
m = Low({"a": 1, "b": 2})
print(m["A"], "B" in m, "z" in m, m.get("q", 5), list(m.keys()), list(m.items()), list(m.values()), m == {"a":1,"b":2}, dict(m), type(m.keys()), isinstance(m, c.Mapping), {**m})
class MM(c.MutableMapping):
    def __init__(self): self.d = {}
    def __getitem__(self, k): return self.d[k]
    def __setitem__(self, k, v): self.d[k] = v
    def __delitem__(self, k): del self.d[k]
    def __iter__(self): return iter(self.d)
    def __len__(self): return len(self.d)
m = MM(); m.update(a=1, b=2); m.update({"c": 3}); m.update([("d", 4)]); print(m.pop("a"), m.pop("zz", 0), m.setdefault("q", 7), m.popitem(), len(m), m.keys() & {"c"}, m.items() | {("x", 1)} >= {("x",1)})
t(lambda: m.pop("nope"))
class Sq(c.Sequence):
    def __getitem__(self, i): return [1,2,3,2][i]
    def __len__(self): return 4
s = Sq(); print(list(s), 2 in s, 9 in s, s.index(2), s.count(2), list(reversed(s)))
t(lambda: s.index(44))
class ML(c.MutableSequence):
    def __init__(self): self.l = []
    def __getitem__(self, i): return self.l[i]
    def __setitem__(self, i, v): self.l[i] = v
    def __delitem__(self, i): del self.l[i]
    def __len__(self): return len(self.l)
    def insert(self, i, v): self.l.insert(i, v)
l = ML(); l.append(1); l.extend([2,3,4]); l += [5]; l.reverse(); l.remove(3); print(list(l), l.pop(), len(l)); l.clear(); print(list(l))
class SS(c.Set):
    def __init__(self, it): self.s = list(dict.fromkeys(it))
    def __contains__(self, x): return x in self.s
    def __iter__(self): return iter(self.s)
    def __len__(self): return len(self.s)
a, b = SS([1,2,3]), SS([2,3,4])
print(list(a&b), list(a|b), list(a-b), list(a^b), a<=b, SS([2])<=a, a=={1,2,3}, a.isdisjoint([7]), type({2,9}&a))
t(lambda: c.Mapping())
t(lambda: c.Callable[[int], str]); t(lambda: c.Callable[..., int]); t(lambda: c.Iterable[int]); t(lambda: c.Callable[[], int] | None)
print(c.Iterable, c.Mapping.__name__, c.Mapping.__module__)
for i in ({}.keys(), {1:2}.items(), {1:2}.values()): print(type(i), i)
class Rv:
    def __reversed__(self): return "rv"
print(reversed(Rv())); t(lambda: reversed({1})); t(lambda: reversed(5)); print(list(reversed({1:2,3:4})), list(reversed("añb")), list(reversed((1,2))), list(reversed(range(0,10,3))))
