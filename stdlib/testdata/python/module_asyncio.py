import asyncio
from asyncio import *
log = []
async def work(n, d, fail=None):
    print("start", n)
    try: await asyncio.sleep(d)
    except asyncio.CancelledError: print("cancelled", n); raise
    if fail: raise fail
    print("end", n); return n
async def basics():
    print(await asyncio.gather(work("a", .03), work("b", .01), work("c", .02)))
    t = asyncio.create_task(work("d", .01), name="dd"); print(t.get_name(), t.done()); await t; print(t.done(), t.result())
    for v in (ValueError("x"),):
        try: await asyncio.gather(work("e", .01, v), work("f", .02))
        except ValueError as e: print("got", repr(e))
    await asyncio.sleep(.03)
    r = await asyncio.gather(work("g", .01, KeyError(1)), work("h", 0), return_exceptions=True); print(r)
    try: await asyncio.wait_for(work("i", 1), .01)
    except asyncio.TimeoutError as e: print("timeout", repr(e))
    print(await asyncio.wait_for(work("j", .001), 1))
    try:
        async with asyncio.timeout(.01) as tm: await asyncio.sleep(1)
    except TimeoutError: print("timeout2", tm.expired())
    t = asyncio.create_task(work("k", 1)); await asyncio.sleep(0); print(t.cancel()); 
    try: await t
    except asyncio.CancelledError as e: print("c", t.cancelled(), repr(e))
    t = asyncio.create_task(work("never", 1)); t.cancel("msg")
    try: await t
    except asyncio.CancelledError as e: print("c", repr(e))
    return "done"
print(asyncio.run(basics()))
async def groups():
    async with asyncio.TaskGroup() as tg:
        a = tg.create_task(work(1, .02)); b = tg.create_task(work(2, .01))
    print(a.result(), b.result())
    try:
        async with asyncio.TaskGroup() as tg:
            tg.create_task(work(3, .5)); tg.create_task(work(4, .01, ValueError("four"))); 
            await asyncio.sleep(1)
    except ExceptionGroup as eg: print(eg, repr(eg), eg.exceptions, eg.message, eg.split(ValueError), eg.subgroup(KeyError))
    try:
        async with asyncio.TaskGroup() as tg:
            tg.create_task(work(5, .5)); await asyncio.sleep(0); raise KeyError("body")
    except BaseExceptionGroup as eg: print(type(eg).__name__, eg.exceptions)
asyncio.run(groups())
async def queues():
    q = asyncio.Queue(2); out = []
    async def prod(n):
        for i in range(3): await q.put((n, i)); print("put", n, i)
    async def cons():
        while True:
            v = await q.get(); await asyncio.sleep(0); print("got", v); q.task_done()
    ps = [asyncio.create_task(prod(n)) for n in "ab"]; cs = [asyncio.create_task(cons()) for _ in range(2)]
    await asyncio.gather(*ps); await q.join()
    for c in cs: c.cancel()
    print(await asyncio.gather(*cs, return_exceptions=True), q.empty(), q.qsize(), q.full(), q.maxsize)
    try: q.get_nowait()
    except asyncio.QueueEmpty as e: print(repr(e))
    p = asyncio.PriorityQueue(); [p.put_nowait(x) for x in (3,1,2)]; print([await p.get() for _ in range(3)])
    p = asyncio.LifoQueue(1); p.put_nowait(1)
    try: p.put_nowait(2)
    except asyncio.QueueFull as e: print(repr(e))
asyncio.run(queues())
async def locks():
    l = asyncio.Lock()
    async def u(n):
        async with l: print("in", n, l.locked()); await asyncio.sleep(.001); print("out", n)
    await asyncio.gather(*[u(i) for i in range(3)]); print(l.locked())
    s = asyncio.Semaphore(2); act = 0; top = 0
    async def v():
        nonlocal act, top
        async with s: act += 1; top = max(top, act); await asyncio.sleep(.001); act -= 1
    await asyncio.gather(*[v() for i in range(6)]); print(top, s.locked())
    e = asyncio.Event()
    async def w(n): await e.wait(); print("ev", n)
    ts = [asyncio.create_task(w(i)) for i in range(2)]; await asyncio.sleep(0); e.set(); await asyncio.gather(*ts); print(e.is_set())
    c = asyncio.Condition(); items = []
    async def x(): 
        async with c: await c.wait_for(lambda: items); print("item", items.pop())
    t = asyncio.create_task(x()); await asyncio.sleep(0)
    async with c: items.append(5); c.notify()
    await t
    try: l.release()
    except RuntimeError as er: print(er)
    b = asyncio.BoundedSemaphore(1)
    try: b.release()
    except ValueError as er: print(er)
asyncio.run(locks())
async def waits():
    ts = [asyncio.create_task(work(n, n/100)) for n in (1, 2, 3)]
    d, p = await asyncio.wait(ts, return_when=asyncio.FIRST_COMPLETED); print(len(d), len(p), d.pop().result())
    d, p = await asyncio.wait(p); print(len(d), len(p))
    for c in asyncio.as_completed([work("x", .02), work("y", .01)]): print("as", await c)
    f = asyncio.get_running_loop().create_future(); asyncio.get_running_loop().call_later(.01, f.set_result, 42); print(f, await f, f)
    try: f.set_result(3)
    except asyncio.InvalidStateError as e: print("inv")
    t = asyncio.create_task(work("sh", .02))
    try: await asyncio.wait_for(asyncio.shield(t), .005)
    except TimeoutError: print("shielded", t.cancelled())
    print(await t, asyncio.current_task().get_name()[:5], len(asyncio.all_tasks()), asyncio.iscoroutinefunction(work), asyncio.iscoroutine(3))
    asyncio.get_running_loop().call_soon(print, "soon"); print("before"); await asyncio.sleep(0)
    print(await asyncio.to_thread(len, "abc"), await asyncio.sleep(0, "res"), await asyncio.sleep(.001, "res2"))
    asyncio.create_task(work("left", 5)); await asyncio.sleep(0)
asyncio.run(waits())
async def one(): return 1
def t(f):
    try: print(f())
    except BaseException as e: print(type(e).__name__, str(e).split(" at 0x")[0], e.__class__.__module__)
t(lambda: asyncio.run(3)); t(lambda: asyncio.run(one)); t(lambda: asyncio.create_task(3)); t(asyncio.get_running_loop)
async def nest(): 
    c = one()
    try: asyncio.run(c)
    finally: c.close()
t(lambda: asyncio.run(nest())); 
async def bad(): raise ZeroDivisionError("z")
t(lambda: asyncio.run(bad()))
async def sysx(): raise SystemExit(3)
t(lambda: asyncio.run(sysx()))
async def agen(n):
    for i in range(n): await asyncio.sleep(.001); yield i
async def ag(): print([i async for i in agen(3)], [i * 2 async for i in agen(4) if i % 2]); await asyncio.create_task(3)
t(lambda: asyncio.run(ag()))
async def badw():
    for v in (3, None, [one()]):
        try: await asyncio.wait(v)
        except Exception as e: print(type(e).__name__, e)
        if v and v != 3: v[0].close()
    try: await asyncio.gather(1)
    except Exception as e: print(type(e).__name__, e)
    t = asyncio.current_task(); print(repr(t)[:23])
t(lambda: asyncio.run(badw()))
loop = asyncio.new_event_loop(); print(loop.run_until_complete(one()), loop.is_running(), loop.is_closed()); loop.close(); print(loop.is_closed())
with asyncio.Runner() as r: print(r.run(one()), r.run(one()))
async def order():
    async def p(n):
        for i in range(3): print(n, i); await asyncio.sleep(0)
    await asyncio.gather(p("A"), p("B"), p("C"))
asyncio.run(order())
from collections.abc import *
import typing
async def f(): pass
async def g(): yield
c=f(); a=g()
for v in (c,a,3):
    print([isinstance(v,t) for t in (Awaitable,Coroutine,AsyncIterable,AsyncIterator,AsyncGenerator)])
c.close()
print(typing.Awaitable[int], typing.AsyncGenerator[int,str], typing.Coroutine[int,str,int], typing.AsyncIterator[int], Awaitable[int])
class N(AsyncIterator):
    n=0
    async def __anext__(s):
        s.n+=1
        if s.n>3: raise StopAsyncIteration
        return s.n
async def m(): return [x async for x in N()]
try: m().send(None)
except StopIteration as e: print(e.value)
e=ExceptionGroup("a",[ValueError(1),ExceptionGroup("b",[KeyError(2),TypeError()])])
print(e.split(KeyError), e.subgroup(lambda x: isinstance(x,TypeError)), e.subgroup((ValueError,KeyError)), e.split(OSError))
for a in ((),("x",),("x",[]),("x",3),(3,[ValueError()]),("x",[3]),("x",[KeyboardInterrupt()])):
    for c in (ExceptionGroup,BaseExceptionGroup):
        try: print(repr(c(*a)))
        except Exception as x: print(type(x).__name__, x)
print(ExceptionGroup.__mro__, e.args, str(e), isinstance(e,Exception))
class G(ExceptionGroup):
    def derive(s,x): return G(s.message,x)
print(repr(G("q",(ValueError(),KeyError())).split(KeyError)))
