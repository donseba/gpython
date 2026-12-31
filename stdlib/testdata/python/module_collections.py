# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The collections module

from collections import *


def error(function, *args, **kwargs):
    # Print the result of a call, or its error
    try:
        print("no error:", repr(function(*args, **kwargs)))
    except Exception as e:
        print(type(e).__name__, e)


c = Counter('abracadabra')
print(c, c['a'], c['z'], len(c), c.most_common(2), c.most_common(), c.total(), sorted(c.elements()))
print(dict(c), 'z' in c)
c.update('aaz')
c.subtract({'b': 5})
c.update(q=3)
print(c, c['b'], c.most_common(0))
del c['nope']
del c['a']
print(c)
a = Counter(a=3, b=1)
b = Counter(a=1, b=2, c=1)
print(a + b, a - b, a & b, a | b, a == b, a == Counter({'a': 3, 'b': 1}), a.copy())
print(type(a.copy()).__name__)
a += b
print(a)
a |= Counter(z=9)
print(a, Counter(), bool(Counter()), Counter([1, 1, 2]), Counter(a=0) == {'a': 0})
print(isinstance(a, dict), type(a), Counter)
error(Counter, 1)
error(Counter, [[]])
error(lambda: Counter() + 1)
print(Counter({'a': 1.5}) + Counter(a=1))
d = defaultdict(list)
d['a'].append(1)
d['a'].append(2)
d['b']
print(d, d['a'], dict(d), len(d), d.get('zz'), 'zz' in d, d.default_factory, sorted(d.items()))
d = defaultdict(int, {'x': 1}, y=2)
d['z'] += 5
print(d, d == {'x': 1, 'y': 2, 'z': 5}, d.copy(), type(d.copy()).__name__, d.pop('x'))
print(d.setdefault('k', 3), d)
error(defaultdict, 1)
error(lambda: defaultdict()['a'])
error(lambda: defaultdict(None)[1])
d = defaultdict(lambda: defaultdict(int))
d[1][2] += 1
print(d[1], {k: dict(v) for k, v in d.items()})
d = defaultdict(int, a=1) | {'b': 2}
print(d, type(d).__name__)
print(defaultdict(dict))
error(lambda: defaultdict(list)[[]])
o = OrderedDict([('a', 1), ('b', 2), ('c', 3)])
o.move_to_end('a')
print(o, list(o))
o.move_to_end('c', last=False)
print(o, o.popitem(), o.popitem(last=False), o)
print(OrderedDict([('a', 1), ('b', 2)]) == OrderedDict([('b', 2), ('a', 1)]))
print(OrderedDict(a=1, b=2) == dict(b=2, a=1), OrderedDict(), OrderedDict(a=1) == OrderedDict(a=1))
print([OrderedDict([('a', 1), ('b', 2)])] == [OrderedDict([('b', 2), ('a', 1)])])
print(OrderedDict(a=1) | {'b': 2})
error(o.move_to_end, 'zz')
error(OrderedDict().popitem)
q = deque([1, 2, 3])
q.append(4)
q.appendleft(0)
print(q, q.pop(), q.popleft(), q, len(q), q[0], q[-1], 2 in q, list(q), list(reversed(q)))
print(bool(deque()))
q.extend([4, 5])
q.extendleft([8, 9])
print(q)
q.rotate(2)
print(q)
q.rotate(-3)
print(q)
q.rotate()
print(q)
q.reverse()
print(q, q.count(4), q.index(4))
q.insert(1, 'x')
q.remove(4)
del q[0]
q[0] = 'y'
print(q, q.copy() == q, q.maxlen)
m = deque(range(10), maxlen=3)
print(m, m.maxlen)
m.append(1)
m.appendleft(2)
print(m, deque([1]) + deque([2]), deque([1, 2]) * 2, deque([1]) < deque([2]), deque() == [])
print(deque('ab', 0), m * 2)
m += [5]
print(m)
error(deque().pop)
error(deque().popleft)
error(lambda: deque([1])[3])
error(deque([1]).remove, 5)
error(deque, 5)
error(deque, [], -1)
error(m.insert, 0, 1)
error(deque([1]).index, 4)
def mut():
    q = deque([1, 2, 3])
    for x in q:
        q.append(x)
error(mut)
q = deque()
q.append(q)
print(q)
w = deque(range(5))
w.clear()
print(w)
print(deque([1, [2]]), type(q))
P = namedtuple('P', 'x y')
p = P(1, y=2)
print(p, p.x, p.y, p[0], p[-1], len(p), tuple(p), list(p), p == (1, 2), (1, 2) == p, p != (1, 2))
print(p == P(1, 2), p < (1, 3), (0, 5) < p, p + (3,), (3,) + p, p * 2, 1 in p, P._fields, p._asdict())
print(p._replace(x=9), P._make([5, 6]), hash(p) == hash((1, 2)))
x, y = p
print(x, y, {p: 1}[1, 2], {(1, 2): 3}[p], isinstance(p, tuple), '%s-%s' % p)
print('{0.x} {p.y}'.format(p, p=p), sorted([P(2, 1), P(1, 5)]), max(P(1, 1), P(3, 0)), p.count(1))
print(p.index(2), P, type(p).__name__, P.__name__, p[0:1], [*p], bool(p))
error(P, 1)
error(P)
error(P, 1, 2, 3)
error(P, 1, x=2)
error(P, 1, 2, z=1)
error(P._make, [1])
error(p._replace, q=1)
error(setattr, p, 'x', 5)
error(namedtuple, 'P', 'a a')
error(namedtuple, 'P', 'class')
error(namedtuple, 'P', '_a')
error(namedtuple, 'P', 'a-b')
error(namedtuple, '1P', 'a')
error(hash, P([], 1))
Q = namedtuple('Q', ['a', 'b', 'c'], defaults=[5, 6])
print(Q(1), Q(1, 2), Q(1, c=3), Q._field_defaults)
print(namedtuple('R', 'a a class _x', rename=True)._fields, namedtuple('E', '')(), Q.__doc__)
class V(namedtuple('V', 'x y')):
    """vec"""

    def norm(self):
        return (self.x ** 2 + self.y ** 2) ** 0.5

    def __add__(self, o):
        return V(self.x + o.x, self.y + o.y)

    @property
    def total(self):
        return self.x + self.y

    @classmethod
    def zero(cls):
        return cls(0, 0)
v = V(3, 4)
print(v, v.norm(), v + v, v.total, V.zero(), v._replace(x=1), type(v._replace(x=1)).__name__)
print(isinstance(v, V), v == (3, 4), sum([V(1, 2), V(3, 4)], V.zero()))
class W(namedtuple('W', 'x y')):

    def __new__(cls, x, y=10):
        return super().__new__(cls, x, y)
print(W(1), W(1, 2)._replace(y=3), W._make([1, 2]))
cm = ChainMap({'a': 1}, {'a': 2, 'b': 3})
print(cm, cm['a'], cm['b'], dict(cm), len(cm), sorted(cm), 'b' in cm, cm.get('z', 0))
print(cm.new_child({'a': 0}), cm.parents, cm.maps)
cm['c'] = 5
print(cm, list(cm.items()))
error(lambda: cm['zz'])
error(cm.__delitem__, 'b')
print(cm.pop('c'), cm.new_child(), cm == {'a': 1, 'b': 3})
