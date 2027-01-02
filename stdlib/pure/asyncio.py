# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The asyncio module: an event loop for async functions that wait for time, for each other,
# and for locks and queues. There are no sockets, subprocesses and threads.

import heapq as _heapq
import types as _types
from collections import deque as _deque

__all__ = ("run", "Runner", "sleep", "gather", "wait", "wait_for", "as_completed", "shield", "timeout", "timeout_at",
           "create_task", "ensure_future", "current_task", "all_tasks", "iscoroutine", "iscoroutinefunction", "isfuture",
           "get_running_loop", "get_event_loop", "new_event_loop", "set_event_loop", "AbstractEventLoop", "to_thread",
           "Future", "Task", "TaskGroup", "Timeout", "Handle", "TimerHandle",
           "Lock", "Event", "Condition", "Semaphore", "BoundedSemaphore", "Queue", "LifoQueue", "PriorityQueue",
           "CancelledError", "TimeoutError", "InvalidStateError", "QueueEmpty", "QueueFull",
           "FIRST_COMPLETED", "FIRST_EXCEPTION", "ALL_COMPLETED")

TimeoutError = TimeoutError

FIRST_COMPLETED = "FIRST_COMPLETED"
FIRST_EXCEPTION = "FIRST_EXCEPTION"
ALL_COMPLETED = "ALL_COMPLETED"


class CancelledError(BaseException):
    """The future or task was cancelled."""


class InvalidStateError(Exception):
    """The operation is not allowed in this state."""


class QueueEmpty(Exception):
    """Raised when Queue.get_nowait() is called on an empty queue."""


class QueueFull(Exception):
    """Raised when Queue.put_nowait() is called on a full queue."""


for _class in (CancelledError, InvalidStateError):
    _class.__module__ = "asyncio.exceptions"
for _class in (QueueEmpty, QueueFull):
    _class.__module__ = "asyncio.queues"
del _class


# The event loop

_running = None  # the loop that runs now
_current = None  # the loop of set_event_loop()
_resolution = 1e-6


class Handle:
    """A callback that is scheduled"""

    def __init__(self, callback, args, loop):
        self._callback, self._args, self._loop = callback, args, loop
        self._cancelled = False

    def cancel(self):
        self._cancelled = True
        self._callback = self._args = None

    def cancelled(self): return self._cancelled

    def _run(self):
        try:
            self._callback(*self._args)
        except (SystemExit, KeyboardInterrupt):
            raise
        except BaseException as e:
            self._loop.call_exception_handler({"message": "Exception in callback %r" % (self._callback,), "exception": e})


class TimerHandle(Handle):
    def __init__(self, when, callback, args, loop):
        super().__init__(callback, args, loop)
        self._when = when

    def when(self): return self._when


class AbstractEventLoop:
    """The methods of an event loop"""


class _Loop(AbstractEventLoop):
    def __init__(self):
        self._ready = _deque()
        self._timers = []
        self._count = 0
        self._closed = self._stopping = False
        self._tasks = {}
        self._handler = None
        self._debug = False

    def __repr__(self):
        return "<_UnixSelectorEventLoop running=%s closed=%s debug=%s>" % (self.is_running(), self._closed, self._debug)

    def time(self): return _time()
    def is_running(self): return _running is self
    def is_closed(self): return self._closed
    def get_debug(self): return self._debug
    def set_debug(self, enabled): self._debug = enabled

    def _check_closed(self):
        if self._closed:
            raise RuntimeError("Event loop is closed")

    def call_soon(self, callback, *args, context=None):
        self._check_closed()
        handle = Handle(callback, args, self)
        self._ready.append(handle)
        return handle

    call_soon_threadsafe = call_soon

    def call_later(self, delay, callback, *args, context=None):
        if delay is None:
            raise TypeError("delay must not be None")
        return self.call_at(self.time() + delay, callback, *args)

    def call_at(self, when, callback, *args, context=None):
        if when is None:
            raise TypeError("when cannot be None")
        self._check_closed()
        handle = TimerHandle(when, callback, args, self)
        self._count += 1
        _heapq.heappush(self._timers, (when, self._count, handle))
        return handle

    def create_future(self): return Future(loop=self)

    def create_task(self, coro, *, name=None, context=None):
        self._check_closed()
        return Task(coro, loop=self, name=name)

    async def run_in_executor(self, executor, func, *args):
        return func(*args)

    def set_exception_handler(self, handler):
        if handler is not None and not callable(handler):
            raise TypeError("A callable object or None is expected, got %r" % (handler,))
        self._handler = handler

    def get_exception_handler(self): return self._handler

    def default_exception_handler(self, context):
        lines = [context.get("message") or "Unhandled exception in event loop"]
        for key in sorted(context):
            if key not in ("message", "exception"):
                lines.append("%s: %r" % (key, context[key]))
        _report("\n".join(lines) + "\n", context.get("exception"))

    def call_exception_handler(self, context):
        if self._handler is None:
            self.default_exception_handler(context)
        else:
            self._handler(self, context)

    def _run_once(self):
        ready, timers = self._ready, self._timers
        while timers and timers[0][2]._cancelled:
            _heapq.heappop(timers)
        if not ready and not self._stopping:
            if not timers:
                raise RuntimeError("all tasks are waiting for something that can not happen anymore")
            delay = timers[0][0] - _time()
            if delay > 0:
                _sleep(delay)
        now = _time() + _resolution
        while timers and timers[0][0] < now:
            handle = _heapq.heappop(timers)[2]
            if not handle._cancelled:
                ready.append(handle)
        for _ in range(len(ready)):
            handle = ready.popleft()
            if not handle._cancelled:
                handle._run()

    def run_forever(self):
        global _running
        self._check_closed()
        if self.is_running():
            raise RuntimeError("This event loop is already running")
        if _running is not None:
            raise RuntimeError("Cannot run the event loop while another loop is running")
        _running = self
        try:
            while True:
                self._run_once()
                if self._stopping:
                    break
        finally:
            self._stopping = False
            _running = None

    def stop(self): self._stopping = True

    def run_until_complete(self, future):
        self._check_closed()
        if self.is_running():
            raise RuntimeError("This event loop is already running")
        future = ensure_future(future, loop=self)

        def stop(future):
            self.stop()

        future.add_done_callback(stop)
        try:
            self.run_forever()
        except BaseException:
            if future.done() and not future.cancelled():
                future.exception()  # so it is not reported
            raise
        finally:
            future.remove_done_callback(stop)
        if not future.done():
            raise RuntimeError("Event loop stopped before Future completed.")
        return future.result()

    async def shutdown_asyncgens(self): pass
    async def shutdown_default_executor(self, timeout=None): pass

    def close(self):
        if self.is_running():
            raise RuntimeError("Cannot close a running event loop")
        if self._closed:
            return
        self._closed = True
        self._ready.clear()
        self._timers.clear()
        for task in list(self._tasks):
            task._report_exception()
        self._tasks.clear()


def get_running_loop():
    """get_running_loop() -> the event loop that runs now"""
    if _running is None:
        raise RuntimeError("no running event loop")
    return _running


def get_event_loop():
    """get_event_loop() -> the event loop that runs now, or the one of set_event_loop()"""
    global _current
    if _running is not None:
        return _running
    if _current is None:
        _current = _Loop()
    return _current


def set_event_loop(loop):
    global _current
    _current = loop


def new_event_loop():
    """new_event_loop() -> an event loop"""
    return _Loop()


# Futures and tasks

class Future:
    """A value that is not known yet"""

    _state = "PENDING"

    def __init__(self, *, loop=None):
        self._loop = get_event_loop() if loop is None else loop
        self._callbacks = []
        self._result = self._exception = self._message = None
        self._unseen = False  # whether nobody looked at the exception

    def _details(self): return []

    def __repr__(self):
        words = [type(self).__name__, self._state.lower()] + self._details()
        if self._state == "FINISHED":
            words.append("exception=%r" % self._exception if self._exception is not None else "result=%r" % (self._result,))
        return "<" + " ".join(words) + ">"

    def get_loop(self): return self._loop
    def done(self): return self._state != "PENDING"
    def cancelled(self): return self._state == "CANCELLED"

    def cancel(self, msg=None):
        self._unseen = False
        if self._state != "PENDING":
            return False
        self._message = msg
        self._finish("CANCELLED")
        return True

    def _finish(self, state):
        self._state = state
        callbacks, self._callbacks = self._callbacks, []
        for callback in callbacks:
            self._loop.call_soon(callback, self)

    def _cancelled_error(self):
        return CancelledError() if self._message is None else CancelledError(self._message)

    def result(self):
        if self._state == "CANCELLED":
            raise self._cancelled_error()
        if self._state != "FINISHED":
            raise InvalidStateError("Result is not ready.")
        self._unseen = False
        if self._exception is not None:
            raise self._exception
        return self._result

    def exception(self):
        if self._state == "CANCELLED":
            raise self._cancelled_error()
        if self._state != "FINISHED":
            raise InvalidStateError("Exception is not set.")
        self._unseen = False
        return self._exception

    def set_result(self, result):
        if self._state != "PENDING":
            raise InvalidStateError("%s: %r" % (self._state, self))
        self._result = result
        self._finish("FINISHED")

    def set_exception(self, exception):
        if self._state != "PENDING":
            raise InvalidStateError("%s: %r" % (self._state, self))
        if isinstance(exception, type):
            exception = exception()
        if isinstance(exception, StopIteration):
            error = RuntimeError("StopIteration interacts badly with generators and cannot be raised into a Future")
            error.__cause__ = error.__context__ = exception
            exception = error
        self._exception = exception
        self._unseen = True
        self._finish("FINISHED")

    def add_done_callback(self, callback, *, context=None):
        if self._state != "PENDING":
            self._loop.call_soon(callback, self)
        else:
            self._callbacks.append(callback)

    def remove_done_callback(self, callback):
        kept = [other for other in self._callbacks if other != callback]
        removed = len(self._callbacks) - len(kept)
        self._callbacks = kept
        return removed

    def __await__(self):
        if self._state == "PENDING":
            yield self
            if self._state == "PENDING":
                raise RuntimeError("await wasn't used with future")
        return self.result()

    __iter__ = __await__


class Task(Future):
    """An async function that runs at the same time as others"""

    def __init__(self, coro, *, loop=None, name=None, context=None, eager_start=False):
        super().__init__(loop=loop)
        if not iscoroutine(coro):
            raise TypeError("a coroutine was expected, got %r" % (coro,))
        loop = self._loop
        if name is None:
            name = "Task-%d" % _next_name()
        self._name = str(name)
        self._coro = coro
        self._waits_for = None
        self._must_cancel = False
        self._cancels = 0
        loop._tasks[self] = None
        loop.call_soon(self._step)

    def _details(self):
        name = getattr(self._coro, "__qualname__", type(self._coro).__name__)
        words = ["name=%r" % self._name, "coro=<%s() %s>" % (name, "done" if self.done() else "running")]
        if self._waits_for is not None:
            words.append("wait_for=%r" % self._waits_for)
        return words

    def get_name(self): return self._name
    def set_name(self, name): self._name = str(name)
    def get_coro(self): return self._coro
    def cancelling(self): return self._cancels

    def uncancel(self):
        if self._cancels > 0:
            self._cancels -= 1
        return self._cancels

    def set_result(self, result): raise RuntimeError("Task does not support set_result operation")
    def set_exception(self, exception): raise RuntimeError("Task does not support set_exception operation")

    def cancel(self, msg=None):
        self._unseen = False
        if self.done():
            return False
        self._cancels += 1
        if self._waits_for is not None and self._waits_for.cancel(msg=msg):
            return True
        self._must_cancel = True
        self._message = msg
        return True

    def _end(self):
        if not self._unseen:
            self._loop._tasks.pop(self, None)

    def _report_exception(self):
        if self._unseen:
            self._unseen = False
            self._loop.call_exception_handler({
                "message": "Task exception was never retrieved", "exception": self._exception, "future": self})

    def _step(self, exception=None):
        global _task
        if self._must_cancel:
            if not isinstance(exception, CancelledError):
                exception = self._cancelled_error()
            self._must_cancel = False
        self._waits_for = None
        before, _task = _task, self
        try:
            if exception is None:
                value = self._coro.send(None)
            else:
                value = self._coro.throw(exception)
        except StopIteration as e:
            if self._must_cancel:
                self._must_cancel = False
                Future.cancel(self, msg=self._message)
            else:
                Future.set_result(self, e.value)
            self._end()
        except CancelledError as e:
            Future.cancel(self, msg=e.args[0] if e.args else None)
            self._end()
        except (KeyboardInterrupt, SystemExit) as e:
            Future.set_exception(self, e)
            self._end()
            raise
        except BaseException as e:
            Future.set_exception(self, e)
            self._end()
        else:
            if value is None:
                self._loop.call_soon(self._step)
            elif isinstance(value, Future):
                if value is self:
                    self._loop.call_soon(self._step, RuntimeError("Task cannot await on itself: %r" % self))
                elif value._loop is not self._loop:
                    self._loop.call_soon(self._step, RuntimeError("Task %r got Future %r attached to a different loop" % (self, value)))
                else:
                    value.add_done_callback(self._wakeup)
                    self._waits_for = value
                    if self._must_cancel and value.cancel(msg=self._message):
                        self._must_cancel = False
            else:
                self._loop.call_soon(self._step, RuntimeError("Task got bad yield: %r" % (value,)))
        finally:
            _task = before

    def _wakeup(self, future):
        try:
            future.result()
        except BaseException as e:
            self._step(e)
        else:
            self._step()


Future.__module__ = Task.__module__ = "_asyncio"
_task = None  # the task that runs now
_names = 0


def _next_name():
    global _names
    _names += 1
    return _names


def isfuture(value):
    """isfuture(value) -> whether it is a Future or Task"""
    return isinstance(value, Future)


def iscoroutine(value):
    """iscoroutine(value) -> whether it is what a call of an async function returns"""
    return _is_coroutine(value)


def iscoroutinefunction(function):
    """iscoroutinefunction(function) -> whether it is made with async def"""
    return _is_coroutine_function(function)


async def _wrap(awaitable):
    return await awaitable


def ensure_future(value, *, loop=None):
    """ensure_future(value) -> a Task for a coroutine, or the value when it is a Future"""
    if isfuture(value):
        if loop is not None and loop is not value.get_loop():
            raise ValueError("The future belongs to a different loop than the one specified as the loop argument")
        return value
    if not iscoroutine(value):
        if not hasattr(type(value), "__await__"):
            raise TypeError("An asyncio.Future, a coroutine or an awaitable is required")
        value = _wrap(value)
    if loop is None:
        loop = get_event_loop()
    return loop.create_task(value)


def create_task(coro, *, name=None, context=None):
    """create_task(coro, *, name=None) -> a Task that runs the coroutine at the same time"""
    return get_running_loop().create_task(coro, name=name)


def current_task(loop=None):
    """current_task() -> the Task that runs now"""
    if loop is None:
        get_running_loop()
    return _task


def all_tasks(loop=None):
    """all_tasks() -> the tasks that are not done"""
    if loop is None:
        loop = get_running_loop()
    return {task for task in loop._tasks if not task.done()}


# Running

class Runner:
    """Runs async functions in the same event loop: with Runner() as runner: runner.run(f())"""

    def __init__(self, *, debug=None, loop_factory=None):
        self._factory = loop_factory
        self._debug = debug
        self._loop = None
        self._closed = False

    def __enter__(self):
        self.get_loop()
        return self

    def __exit__(self, kind, value, traceback): self.close()

    def get_loop(self):
        if self._closed:
            raise RuntimeError("Runner is closed")
        if self._loop is None:
            self._loop = new_event_loop() if self._factory is None else self._factory()
            if self._debug is not None:
                self._loop.set_debug(self._debug)
        return self._loop

    def run(self, coro, *, context=None):
        if not iscoroutine(coro):
            raise ValueError("a coroutine was expected, got %r" % (coro,))
        if _running is not None:
            raise RuntimeError("Runner.run() cannot be called from a running event loop")
        loop = self.get_loop()
        set_event_loop(loop)
        return loop.run_until_complete(loop.create_task(coro))

    def close(self):
        if self._loop is None or self._closed:
            self._closed = True
            return
        loop = self._loop
        try:
            tasks = all_tasks(loop)
            if tasks:
                for task in tasks:
                    task.cancel()
                loop.run_until_complete(_gather(tasks, True, loop))
                for task in tasks:
                    if not task.cancelled() and task.exception() is not None:
                        loop.call_exception_handler({
                            "message": "unhandled exception during asyncio.run() shutdown",
                            "exception": task.exception(), "task": task})
            loop.run_until_complete(loop.shutdown_asyncgens())
            loop.run_until_complete(loop.shutdown_default_executor())
        finally:
            loop.close()
            set_event_loop(None)
            self._loop = None
            self._closed = True


def run(main, *, debug=None, loop_factory=None):
    """run(main()) -> what the async function main returns"""
    if _running is not None:
        raise RuntimeError("asyncio.run() cannot be called from a running event loop")
    with Runner(debug=debug, loop_factory=loop_factory) as runner:
        return runner.run(main)


# Waiting

@_types.coroutine
def _once():
    yield


def _set_unless_done(future, result):
    if not future.done():
        future.set_result(result)


async def sleep(delay, result=None):
    """sleep(delay, result=None) waits for a number of seconds, while other tasks run"""
    if delay <= 0:
        await _once()
        return result
    if delay != delay:
        raise ValueError("Invalid delay: NaN (not a number)")
    loop = get_running_loop()
    future = loop.create_future()
    handle = loop.call_later(delay, _set_unless_done, future, result)
    try:
        return await future
    finally:
        handle.cancel()


async def to_thread(func, /, *args, **kwargs):
    """to_thread(func, *args, **kwargs) -> what the function returns. There are no threads, so
    other tasks wait for it."""
    await _once()
    return func(*args, **kwargs)


class _GatheringFuture(Future):
    def __init__(self, children, *, loop):
        super().__init__(loop=loop)
        self._children = children
        self._cancel_requested = False

    def cancel(self, msg=None):
        if self.done():
            return False
        cancelled = False
        for child in self._children:
            if child.cancel(msg=msg):
                cancelled = True
        if cancelled:
            self._cancel_requested = True
            self._message = msg
        return cancelled


def _gather(awaitables, return_exceptions, loop=None):
    if loop is None:
        loop = _running if _running is not None else get_event_loop()
    if not awaitables:
        outer = loop.create_future()
        outer.set_result([])
        return outer

    children, seen = [], {}
    for value in awaitables:
        key = id(value)
        if key not in seen:
            seen[key] = ensure_future(value, loop=None if isfuture(value) else loop)
        children.append(seen[key])
    left = len(seen)
    outer = _GatheringFuture(children, loop=loop)

    def done(future):
        nonlocal left
        left -= 1
        if outer.done():
            if not future.cancelled():
                future.exception()  # so it is not reported
            return
        if not return_exceptions:
            if future.cancelled():
                outer.set_exception(future._cancelled_error())
                return
            if future.exception() is not None:
                outer.set_exception(future.exception())
                return
        if left == 0:
            results = []
            for child in children:
                if child.cancelled():
                    results.append(CancelledError("" if child._message is None else child._message))
                else:
                    error = child.exception()
                    results.append(child.result() if error is None else error)
            if outer._cancel_requested:
                outer.set_exception(outer._cancelled_error())
            else:
                outer.set_result(results)

    for child in seen.values():
        child.add_done_callback(done)
    return outer


def gather(*coros_or_futures, return_exceptions=False):
    """gather(*awaitables) runs all of them at the same time -> a list with what they return"""
    return _gather(coros_or_futures, return_exceptions)


def shield(arg):
    """shield(awaitable) waits for it, but does not cancel it when the waiting is cancelled"""
    inner = ensure_future(arg)
    if inner.done():
        return inner
    outer = inner.get_loop().create_future()

    def inner_done(inner):
        if outer.cancelled():
            if not inner.cancelled():
                inner.exception()
        elif inner.cancelled():
            outer.cancel()
        elif inner.exception() is not None:
            outer.set_exception(inner.exception())
        else:
            outer.set_result(inner.result())

    def outer_done(outer):
        if not inner.done():
            inner.remove_done_callback(inner_done)

    inner.add_done_callback(inner_done)
    outer.add_done_callback(outer_done)
    return outer


async def wait(fs, *, timeout=None, return_when=ALL_COMPLETED):
    """wait(tasks, *, timeout=None, return_when=ALL_COMPLETED) -> the sets (done, pending)"""
    if isfuture(fs) or iscoroutine(fs):
        raise TypeError("expect a list of futures, not %s" % type(fs).__name__)
    if not fs:
        raise ValueError("Set of Tasks/Futures is empty.")
    if return_when not in (FIRST_COMPLETED, FIRST_EXCEPTION, ALL_COMPLETED):
        raise ValueError("Invalid return_when value: %s" % return_when)
    fs = set(fs)
    if any([iscoroutine(f) for f in fs]):
        raise TypeError("Passing coroutines is forbidden, use tasks explicitly.")
    loop = get_running_loop()
    waiter = loop.create_future()
    left = len(fs)
    handle = None if timeout is None else loop.call_later(timeout, _set_unless_done, waiter, None)

    def done(future):
        nonlocal left
        left -= 1
        if (left <= 0 or return_when == FIRST_COMPLETED or
                return_when == FIRST_EXCEPTION and not future.cancelled() and future.exception() is not None):
            if handle is not None:
                handle.cancel()
            _set_unless_done(waiter, None)

    for future in fs:
        future.add_done_callback(done)
    try:
        await waiter
    finally:
        if handle is not None:
            handle.cancel()
        for future in fs:
            future.remove_done_callback(done)
    finished, pending = set(), set()
    for future in fs:
        (finished if future.done() else pending).add(future)
    return finished, pending


def as_completed(fs, *, timeout=None):
    """as_completed(awaitables) gives what to await for the first one that is done, then the next"""
    if isfuture(fs) or iscoroutine(fs):
        raise TypeError("expect an iterable of futures, not %s" % type(fs).__name__)
    loop = get_event_loop()
    todo = {ensure_future(f, loop=loop): None for f in fs}
    done = Queue()
    handle = None

    def expired():
        for future in todo:
            future.remove_done_callback(finished)
            done.put_nowait(None)
        todo.clear()

    def finished(future):
        if not todo:
            return
        todo.pop(future, None)
        done.put_nowait(future)
        if not todo and handle is not None:
            handle.cancel()

    async def next_one():
        future = await done.get()
        if future is None:
            raise TimeoutError
        return future.result()

    for future in list(todo):
        future.add_done_callback(finished)
    if todo and timeout is not None:
        handle = loop.call_later(timeout, expired)
    for _ in range(len(todo)):
        yield next_one()


class Timeout:
    """async with timeout(seconds): raises TimeoutError when the block takes longer"""

    def __init__(self, when):
        self._state = "created"
        self._when = when
        self._handle = self._task = None

    def when(self): return self._when
    def expired(self): return self._state in ("expiring", "expired")

    def reschedule(self, when):
        if self._state != "active":
            if self._state == "created":
                raise RuntimeError("Timeout has not been entered")
            raise RuntimeError("Cannot change state of %s Timeout" % self._state)
        self._when = when
        if self._handle is not None:
            self._handle.cancel()
        if when is None:
            self._handle = None
        else:
            loop = get_running_loop()
            if when <= loop.time():
                self._handle = loop.call_soon(self._expire)
            else:
                self._handle = loop.call_at(when, self._expire)

    def __repr__(self):
        info = [""]
        if self._state == "active":
            info.append("when=%s" % (None if self._when is None else round(self._when, 3)))
        return "<Timeout [%s]%s>" % (self._state, " ".join(info))

    async def __aenter__(self):
        if self._state != "created":
            raise RuntimeError("Timeout has already been entered")
        task = current_task()
        if task is None:
            raise RuntimeError("Timeout should be used inside a task")
        self._state = "active"
        self._task = task
        self._cancels = task.cancelling()
        self.reschedule(self._when)
        return self

    async def __aexit__(self, kind, value, traceback):
        if self._handle is not None:
            self._handle.cancel()
            self._handle = None
        if self._state == "expiring":
            self._state = "expired"
            if self._task.uncancel() <= self._cancels and kind is CancelledError:
                raise TimeoutError from value
        elif self._state == "active":
            self._state = "finished"
        return None

    def _expire(self):
        self._task.cancel()
        self._state = "expiring"
        self._handle = None


def timeout(delay):
    """async with timeout(seconds): raises TimeoutError when the block takes longer"""
    return Timeout(None if delay is None else get_running_loop().time() + delay)


def timeout_at(when):
    """async with timeout_at(time): raises TimeoutError when the block is not done at that time"""
    return Timeout(when)


async def wait_for(fut, timeout):
    """wait_for(awaitable, timeout) -> its result, or TimeoutError when it takes longer"""
    if fut is not None and not isfuture(fut) and not iscoroutine(fut):
        if not hasattr(type(fut), "__await__"):
            raise TypeError("An asyncio.Future, a coroutine or an awaitable is required")
    if timeout is not None and timeout <= 0:
        fut = ensure_future(fut)
        if fut.done():
            return fut.result()
        fut.cancel()
        try:
            await wait([fut])
            return fut.result()
        except CancelledError as e:
            raise TimeoutError from e
    async with globals()["timeout"](timeout):
        return await fut


class TaskGroup:
    """async with TaskGroup() as group: group.create_task(f()) waits for all tasks at the end"""

    def __init__(self):
        self._entered = self._exiting = self._aborting = self._parent_cancelled = False
        self._loop = self._parent = self._base_error = self._waiter = None
        self._tasks = {}
        self._errors = []

    def __repr__(self):
        info = [""]
        if self._tasks:
            info.append("tasks=%d" % len(self._tasks))
        if self._errors:
            info.append("errors=%d" % len(self._errors))
        if self._aborting:
            info.append("cancelling")
        elif self._entered:
            info.append("entered")
        return "<TaskGroup%s>" % " ".join(info)

    async def __aenter__(self):
        if self._entered:
            raise RuntimeError("TaskGroup %r has already been entered" % self)
        self._entered = True
        self._loop = get_running_loop()
        self._parent = current_task()
        if self._parent is None:
            raise RuntimeError("TaskGroup %r cannot determine the parent task" % self)
        return self

    async def __aexit__(self, kind, value, traceback):
        self._exiting = True
        if isinstance(value, (SystemExit, KeyboardInterrupt)) and self._base_error is None:
            self._base_error = value
        cancelled = value if kind is CancelledError else None
        if self._parent_cancelled and self._parent.uncancel() == 0:
            cancelled = None
        if kind is not None and not self._aborting:
            self._abort()
        while self._tasks:
            if self._waiter is None:
                self._waiter = self._loop.create_future()
            try:
                await self._waiter
            except CancelledError as e:
                if not self._aborting:
                    cancelled = e
                    self._abort()
            self._waiter = None
        if self._base_error is not None:
            raise self._base_error
        if cancelled is not None and not self._errors:
            raise cancelled
        if kind is not None and kind is not CancelledError:
            self._errors.append(value)
        if self._errors:
            errors, self._errors = self._errors, []
            group = BaseExceptionGroup("unhandled errors in a TaskGroup", errors)
            raise group from None
        return None

    def create_task(self, coro, *, name=None, context=None):
        if not self._entered:
            raise RuntimeError("TaskGroup %r has not been entered" % self)
        if self._exiting and not self._tasks:
            raise RuntimeError("TaskGroup %r is finished" % self)
        if self._aborting:
            raise RuntimeError("TaskGroup %r is shutting down" % self)
        task = self._loop.create_task(coro, name=name)
        self._tasks[task] = None
        task.add_done_callback(self._done)
        return task

    def _abort(self):
        self._aborting = True
        for task in list(self._tasks):
            if not task.done():
                task.cancel()

    def _done(self, task):
        self._tasks.pop(task, None)
        if self._waiter is not None and not self._tasks:
            _set_unless_done(self._waiter, True)
        if task.cancelled():
            return
        error = task.exception()
        if error is None:
            return
        self._errors.append(error)
        if isinstance(error, (SystemExit, KeyboardInterrupt)) and self._base_error is None:
            self._base_error = error
        if self._parent.done():
            return
        if not self._aborting and not self._parent_cancelled:
            self._abort()
            self._parent_cancelled = True
            self._parent.cancel()


# Locks

class _ContextManager:
    async def __aenter__(self):
        await self.acquire()
        return None

    async def __aexit__(self, kind, value, traceback): self.release()


def _wake_up(waiters):
    for future in waiters:
        if not future.done():
            future.set_result(True)
            return True
    return False


async def _wait_in(waiters):
    future = get_running_loop().create_future()
    waiters.append(future)
    try:
        return await future
    finally:
        waiters.remove(future)


class Lock(_ContextManager):
    """async with lock: only one task at a time runs the block"""

    def __init__(self):
        self._waiters = _deque()
        self._locked = False

    def __repr__(self):
        return _describe(self, "locked" if self._locked else "unlocked")

    def locked(self): return self._locked

    async def acquire(self):
        if not self._locked and all([waiter.cancelled() for waiter in self._waiters]):
            self._locked = True
            return True
        try:
            await _wait_in(self._waiters)
        except CancelledError:
            if not self._locked:
                _wake_up(self._waiters)
            raise
        self._locked = True
        return True

    def release(self):
        if not self._locked:
            raise RuntimeError("Lock is not acquired.")
        self._locked = False
        _wake_up(self._waiters)


def _describe(value, state):
    if value._waiters:
        state += ", waiters:%d" % len(value._waiters)
    return "<asyncio.locks.%s object at %s [%s]>" % (type(value).__name__, hex(id(value)), state)


class Event:
    """Tasks can wait for an event until another one sets it"""

    def __init__(self):
        self._waiters = _deque()
        self._value = False

    def __repr__(self): return _describe(self, "set" if self._value else "unset")
    def is_set(self): return self._value
    def clear(self): self._value = False

    def set(self):
        if not self._value:
            self._value = True
            for future in self._waiters:
                _set_unless_done(future, True)

    async def wait(self):
        if self._value:
            return True
        await _wait_in(self._waiters)
        return True


class Condition(_ContextManager):
    """A lock with which tasks can wait until another one notifies them"""

    def __init__(self, lock=None):
        self._lock = Lock() if lock is None else lock
        self._waiters = _deque()
        self.locked, self.acquire, self.release = self._lock.locked, self._lock.acquire, self._lock.release

    def __repr__(self): return _describe(self, "locked" if self.locked() else "unlocked")

    async def wait(self):
        if not self.locked():
            raise RuntimeError("cannot wait on un-acquired lock")
        self.release()
        try:
            await _wait_in(self._waiters)
            return True
        finally:
            cancelled = None
            while True:
                try:
                    await self.acquire()
                    break
                except CancelledError as e:
                    cancelled = e
            if cancelled is not None:
                raise cancelled

    async def wait_for(self, predicate):
        result = predicate()
        while not result:
            await self.wait()
            result = predicate()
        return result

    def notify(self, n=1):
        if not self.locked():
            raise RuntimeError("cannot notify on un-acquired lock")
        for future in self._waiters:
            if n <= 0:
                break
            if not future.done():
                n -= 1
                future.set_result(False)

    def notify_all(self): self.notify(len(self._waiters))


class Semaphore(_ContextManager):
    """async with semaphore: at most value tasks at a time run the block"""

    def __init__(self, value=1):
        if value < 0:
            raise ValueError("Semaphore initial value must be >= 0")
        self._waiters = _deque()
        self._value = value

    def __repr__(self):
        return _describe(self, "locked" if self.locked() else "unlocked, value:%d" % self._value)

    def locked(self):
        return self._value == 0 or any([not waiter.cancelled() for waiter in self._waiters])

    async def acquire(self):
        if not self.locked():
            self._value -= 1
            return True
        future = get_running_loop().create_future()
        self._waiters.append(future)
        try:
            try:
                await future
            finally:
                self._waiters.remove(future)
        except CancelledError:
            if future.done() and not future.cancelled():
                self._value += 1
                self._next()
            raise
        self._next()
        return True

    def _next(self):
        while self._value > 0:
            for future in self._waiters:
                if not future.done():
                    self._value -= 1
                    future.set_result(True)
                    break
            else:
                return

    def release(self):
        self._value += 1
        self._next()


class BoundedSemaphore(Semaphore):
    """A Semaphore that can not be released more often than it is acquired"""

    def __init__(self, value=1):
        self._bound = value
        super().__init__(value)

    def release(self):
        if self._value >= self._bound:
            raise ValueError("BoundedSemaphore released too many times")
        super().release()


# Queues

class Queue:
    """Queue(maxsize=0) -> a queue for tasks that give values to other tasks"""

    def __init__(self, maxsize=0):
        self._maxsize = maxsize
        self._getters, self._putters = _deque(), _deque()
        self._unfinished = 0
        self._finished = Event()
        self._finished.set()
        self._init(maxsize)

    def _init(self, maxsize): self._queue = _deque()
    def _get(self): return self._queue.popleft()
    def _put(self, item): self._queue.append(item)

    def __repr__(self):
        return "<%s at %s maxsize=%r%s>" % (type(self).__name__, hex(id(self)), self._maxsize,
                                            " _queue=%r" % list(self._queue) if self._queue else "")

    @property
    def maxsize(self): return self._maxsize

    def qsize(self): return len(self._queue)
    def empty(self): return not self._queue
    def full(self): return 0 < self._maxsize <= self.qsize()

    async def put(self, item):
        while self.full():
            await self._wait(self._putters, self.full)
        self.put_nowait(item)

    async def get(self):
        while self.empty():
            await self._wait(self._getters, self.empty)
        return self.get_nowait()

    async def _wait(self, waiters, still):
        future = get_running_loop().create_future()
        waiters.append(future)
        try:
            await future
        except BaseException:
            future.cancel()
            if future in waiters:
                waiters.remove(future)
            if not still() and not future.cancelled():
                self._wake_up(waiters)
            raise

    def _wake_up(self, waiters):
        while waiters:
            future = waiters.popleft()
            if not future.done():
                future.set_result(None)
                break

    def put_nowait(self, item):
        if self.full():
            raise QueueFull
        self._put(item)
        self._unfinished += 1
        self._finished.clear()
        self._wake_up(self._getters)

    def get_nowait(self):
        if self.empty():
            raise QueueEmpty
        item = self._get()
        self._wake_up(self._putters)
        return item

    def task_done(self):
        if self._unfinished <= 0:
            raise ValueError("task_done() called too many times")
        self._unfinished -= 1
        if self._unfinished == 0:
            self._finished.set()

    async def join(self):
        if self._unfinished > 0:
            await self._finished.wait()


class PriorityQueue(Queue):
    """A Queue that gives the smallest item first"""

    def _init(self, maxsize): self._queue = []
    def _get(self): return _heapq.heappop(self._queue)
    def _put(self, item): _heapq.heappush(self._queue, item)


class LifoQueue(Queue):
    """A Queue that gives the newest item first"""

    def _init(self, maxsize): self._queue = []
    def _get(self): return self._queue.pop()
    def _put(self, item): self._queue.append(item)
