import sys, types
class Y:
    def __init__(s, v): s.v = v
    def __await__(s):
        r = yield s.v
        return r
def run(c, vals=()):
    out = []; vals = list(vals)
    try:
        v = c.send(None)
        while True:
            out.append(v)
            x = vals.pop(0) if vals else None
            v = c.throw(x) if isinstance(x, BaseException) else c.send(x)
    except StopIteration as e: return out, e.value
    except BaseException as e: return out, type(e).__name__, str(e)
async def a(x):
    """doc"""
    y = await Y(x)
    return y
print(run(a(1), [5]), type(a), a.__doc__)
async def b():
    r = []
    for i in range(3): r.append(await a(i))
    return r
print(run(b(), "xyz"))
async def c():
    try: await a(1)
    except ValueError as e:
        print("caught", e); await Y("in except")
        raise KeyError(2) from e
    finally: await Y("fin")
print(run(c(), [ValueError("v")]))
class CM:
    def __init__(s, n, sup=False): s.n, s.sup = n, sup
    async def __aenter__(s): await Y("enter" + s.n); return s.n
    async def __aexit__(s, t, v, tb): await Y("exit" + s.n); print(t and t.__name__, v); return s.sup
async def d():
    async with CM("1") as x, CM("2") as y: await Y(x + y)
    async with CM("3", True): raise ValueError("gone")
    for i in range(3):
        async with CM("4"):
            if i == 0: continue
            break
    async with (CM("5") as z): return z
print(run(d()))
async def e():
    async with CM("6"): raise ValueError("stay")
print(run(e()))
class AI:
    def __init__(s, n): s.n = n
    def __aiter__(s): return s
    async def __anext__(s):
        if s.n == 0: raise StopAsyncIteration
        s.n -= 1; await Y("n"); return s.n
async def f():
    async for x in AI(3): print(x)
    else: print("else")
    async for x in AI(3):
        if x == 1: break
    else: print("no")
    async for x in AI(2):
        async for y in AI(1): print(x, y); continue
    return [x async for x in AI(3)], {x async for x in AI(2) if x}, {x: await a(x) async for x in AI(2)}, [await a(z) for z in (1,2)], [(x, y) async for x in AI(2) for y in range(2)], [y for x in (1,2) async for y in AI(x)]
print(run(f()))
async def g(n):
    try:
        for i in range(n):
            await Y("g"); r = yield i
            if r: print("got", r)
    finally: print("g done"); await Y("gf")
async def h():
    print([x async for x in g(3)])
    q = g(3); print(await q.asend(None), await q.asend("s")); 
    try: await q.athrow(ValueError("t"))
    except ValueError as e: print("thrown", e)
    try: await q.__anext__()
    except StopAsyncIteration: print("stop")
    q = g(2); await q.__anext__(); print(await q.aclose(), await q.aclose())
    q = g(2); print(await q.aclose())
    try: await anext(q)
    except StopAsyncIteration: print("stop2")
    print(await anext(q, "dflt"), await anext(z := aiter(g(1)))); await z.aclose()
    ge = (x * 2 async for x in g(2)); print(type(ge).__name__, [y async for y in ge])
    return 7
print(run(h()))
async def i1():
    async for x in [1]: pass
async def i2(): await 3
async def i3():
    async with 3: pass
async def i4(): raise StopIteration(1)
async def i5():
    yield 1
    raise StopAsyncIteration
async def i6():
    async for x in i5(): pass
async def i7():
    c = a(1); await c; await c
class Bad:
    def __await__(s): return 3
async def i8(): await Bad()
async def i9():
    async with CM("x"): await 3
for q in (i1, i2, i3, i4, i6, i7, i8, i9): print(q.__name__, run(q()))
co = a(1)
for s in ("next(co)", "iter(co)", "list(co)", "co.send(1)", "[x for x in co]", "with3()", "aiter(3)"):
    try: eval(s)
    except Exception as e2: print(type(e2).__name__, e2)
co.close(); 
try: co.send(None)
except RuntimeError as e2: print(e2)
co = a(2); print(co.send(None), co.close(), co.cr_running, co.__name__, co.__qualname__, str(co)[:22])
def gg():
    yield 1
    raise StopIteration
try: list(gg())
except RuntimeError as e2: print(e2, repr(e2.__cause__))
try:
    with 3: pass
except TypeError as e2: print(e2)
def t(s):
    try: exec(s, {})
    except SyntaxError as e: print("SyntaxError", e.msg, e.lineno, e.offset)
    except Exception as e: print(type(e).__name__, e)
for s in ("await x", "def f(): await x", "def f():\n async for x in y: pass", "async with x: pass", "def f(): return [x async for x in y]", "def f(): return [await x for x in y]", "def f(): return (x async for x in y)", "async def f(): yield from x", "async def f():\n yield 1\n return 2", "async def f():\n yield 1\n return", "async = 1", "await = 1", "async x", "async def f(): await", "async def f(): await x = 3", "async def f(): await x += 1", "class A:\n await x", "lambda: await x", "async def f(): return lambda: await x", "async def f(): return -await x ** 2, await x + 1, not await x", "async def f(): await await x", "async def f(): await -x", "async def f()\n pass", "async def f():\npass", "async for x in y:\n pass", "async def f():\n async for x in y\n  pass", "async if x: pass", "async def f(): return [[x async for x in y] for z in w]", "x = [x async for x in y]", "async def f(x=await y): pass", "async def f(): del await x", "async\ndef f(): pass"):
    print(repr(s), end=" -> "); t(s); print()
@types.coroutine
def old():
    x = yield "old"
    return x
async def usesold(): return await old()
print(run(usesold(), [3]))
class K:
    async def m(self): return await a(self.x)
    x = 4
    @staticmethod
    async def s(): return 1
    @classmethod
    async def cm(cls): return cls.x
    async def sup(self): return super().__repr__()[:3]
print(run(K().m(), "k"), run(K.s()), run(K.cm()), run(K().sup()))
class O:
    def __enter__(s): return s
    def __exit__(s, *a): print("exit")
with (O() as f1, O() as f2,
      ): print("files")
with (O()) as f1: pass
with (O(), 3)[0] as f1: pass
with (O() as f1): print("x")
