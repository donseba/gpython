# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import operator as o, bisect, heapq, copy, statistics as st, types, random
from collections import *
def t(f):
    try: print(f())
    except Exception as e: print(type(e).__name__, e)
for n in "add sub mul truediv floordiv mod pow lshift rshift and_ or_ xor eq ne lt le gt ge is_ is_not concat countOf contains".split():
    a = (7, 2) if n not in ("concat","countOf","contains") else ([1,2], [2]) if n == "concat" else ([1,2,2], 2)
    print(n, getattr(o, n)(*a))
print(o.neg(3), o.pos(3), o.inv(3), o.not_(0), o.truth([]), o.index(4), o.abs(-3), o.indexOf([1,2], 2), o.length_hint([1]), o.length_hint(3, 5), o.call(max, 1, 2))
t(lambda: o.indexOf([1], 5))
g = o.itemgetter(1); print(g([4,5]), g, o.itemgetter(0, 2)("abc"), sorted([(1,3),(2,1)], key=g), o.itemgetter("a")({"a": 1}), o.itemgetter(slice(0,2))([1,2,3]))
class A:
    def __init__(s): s.x = 1; s.n = s
    def m(s, a, b=2): return a, b
print(o.attrgetter("x")(A()), o.attrgetter("n.x", "x")(A()), o.attrgetter("x"), o.methodcaller("m", 1, b=3)(A()), o.methodcaller("upper")("a"), o.methodcaller("m", 1, b=3))
t(lambda: o.attrgetter(3)); l = [1]; print(o.iadd(l, [2]) is l, o.iadd(1, 2), o.__add__(1, 2)); d = {}; o.setitem(d, 1, 2); print(d, o.getitem(d, 1)); o.delitem(d, 1); print(d)
l = [1,3,3,5]
print(bisect.bisect(l, 3), bisect.bisect_left(l, 3), bisect.bisect_right(l, 9), bisect.bisect(l, 3, 0, 2), bisect.bisect_left([(1,"a"),(2,"b")], 2, key=lambda p: p[0])); bisect.insort(l, 4); bisect.insort_left(l, 3); print(l)
t(lambda: bisect.bisect(l, 3, -1))
p = [("a", 3), ("b", 1)][::-1]; bisect.insort(p, ("c", 2), key=lambda q: q[1]); print(p)
h = [5,2,8,1,9,3]; heapq.heapify(h); print(h); heapq.heappush(h, 0); print(h, heapq.heappop(h), h, heapq.heapreplace(h, 7), h, heapq.heappushpop(h, 1), h)
print([heapq.heappop(h) for _ in range(len(h))]); t(lambda: heapq.heappop([])); t(lambda: heapq.heappush((), 1))
print(heapq.nsmallest(2, [5,1,3]), heapq.nlargest(2, [5,1,3]), heapq.nlargest(2, ["aa","b","ccc"], key=len), heapq.nsmallest(0, [1]), heapq.nsmallest(-1, [1]), list(heapq.merge([1,4],[2,3],[0,9])), list(heapq.merge([4,1],[3,2], reverse=True)), list(heapq.merge(["a","ccc"],["bb"], key=len)))
t(lambda: heapq.heapify([1, "a"])); random.seed(1); h = []
for i in range(300): heapq.heappush(h, (i * 7919) % 1009)
print(h[:20], [heapq.heappop(h) for _ in range(300)] == sorted((i * 7919) % 1009 for i in range(300)))
# copy
a = [1, [2, 3], {"k": [4]}, (5, [6]), {7}]; b = copy.copy(a); c = copy.deepcopy(a); a[1].append(9); a[2]["k"].append(1); a[3][1].append(2)
print(b, c, b[1] is a[1], c[1] is a[1]); x = []; x.append(x); y = copy.deepcopy(x); print(y[0] is y, y is not x)
class N:
    def __init__(s, v): s.v = v; s.k = []
    def __repr__(s): return f"N({s.v!r}, {s.k!r})"
n = N([1]); n.k.append(n.v); m = copy.deepcopy(n); print(m, m.v is m.k[0], m.v is n.v, copy.copy(n).v is n.v)
class Cp:
    def __copy__(s): return "c"
    def __deepcopy__(s, memo): return "d"
print(copy.copy(Cp()), copy.deepcopy([Cp(), 1]))
class L(list): pass
l = L([1,[2]]); l.z = [3]; m = copy.deepcopy(l); print(m, m.z, type(m), m.z is l.z, m[1] is l[1]); m = copy.copy(l); print(m, m.z is l.z, type(m))
class D(dict): pass
d = D(a=[1]); d.q = 1; m = copy.deepcopy(d); print(m, m.q, type(m), m["a"] is d["a"])
P = namedtuple("P", "x y"); p = P(1, [2]); m = copy.deepcopy(p); print(m, m.y is p.y, copy.copy(p), type(m))
for v in (Counter("aab"), OrderedDict([(1, [2])]), defaultdict(list, {1: [2]}), deque([1, [2]], 3), ChainMap({1: 2}), {1, 2}, frozenset([1]), 3, "a", None, len, int, 1.5, b"a", range(3), True): print(copy.copy(v), copy.deepcopy(v), type(copy.deepcopy(v)) is type(v))
e = ValueError("x", 1); print(repr(copy.copy(e)), repr(copy.deepcopy(e))); t(lambda: copy.copy(x for x in ())); t(lambda: copy.deepcopy([(x for x in ())]))
t_ = (1, (2, 3)); print(copy.deepcopy(t_) is t_, copy.copy(t_) is t_); f = lambda: 1; print(copy.deepcopy(f) is f)
# statistics
for data in ([1,2,3,4], [1.5, 2.5, 4], [1, 2, 2, 9], [0.1]*10, [10**20, 1, -10**20], [5, 5], [1, 2.0], [True, 3]):
    print(data, *[getattr(st, n)(data) for n in "mean fmean median median_low median_high median_grouped mode multimode variance pvariance stdev pstdev".split()], st.quantiles(data), st.quantiles(data, n=3, method="inclusive"))
t(lambda: st.mean([])); t(lambda: st.median([])); t(lambda: st.mode([])); t(lambda: st.variance([1])); t(lambda: st.stdev([1])); t(lambda: st.pvariance([])); t(lambda: st.quantiles([1])); t(lambda: st.mean(["a"])); t(lambda: st.fmean([])); t(lambda: st.mode("aabbb")); t(lambda: st.median(["b", "a", "c"]))
print(st.geometric_mean([1,2,4]), st.harmonic_mean([40, 60]), st.harmonic_mean([40, 60], weights=[5, 30]), st.fmean([1,2], [3,1]), st.covariance([1,2,3],[1,5,7]), st.correlation([1,2,3],[1,5,7]), st.correlation([1,2,3],[1,50,7], method="ranked"), st.linear_regression([1,2,3],[2,4,7]), st.variance([1,2,3], 2), st.pvariance([1,2,3], 2.0), st.harmonic_mean([0,1]))
N2 = st.NormalDist(100, 15); print(N2, N2.cdf(115), N2.pdf(100), *[round(x, 9) for x in [N2.inv_cdf(0.9), N2.inv_cdf(0.001), N2.inv_cdf(1e-15)] + N2.quantiles(4)], N2.zscore(130), N2 + 5, N2 * 2, N2 + N2, -N2, N2.mean, N2.variance, N2.overlap(st.NormalDist(110, 10)), st.NormalDist.from_samples([1,2,3]), N2 == st.NormalDist(100, 15), 200 - N2)
t(lambda: N2.inv_cdf(2)); print(st.mean([float("inf"), 1]), st.mean(range(5)), st.stdev([2, 4, 4, 4, 5, 5, 7, 9]), st.pstdev([2, 4, 4, 4, 5, 5, 7, 9]), issubclass(st.StatisticsError, ValueError))
# types
s = types.SimpleNamespace(a=1, b="x"); s.c = 2; print(s, s == types.SimpleNamespace(a=1, b="x", c=2), s.a)
m = types.MappingProxyType({"a": 1}); print(m["a"], len(m), "a" in m, repr(m), dict(m), m.get("z")); 
def f(): m["b"] = 1
t(f); print(isinstance(f, types.FunctionType), isinstance(A().m, types.MethodType), isinstance((i for i in ()), types.GeneratorType), isinstance(len, types.BuiltinFunctionType), types.NoneType, isinstance(random, types.ModuleType), types.UnionType, types.new_class("Z", (int,), {}, lambda ns: ns.update(q=3)).q)
