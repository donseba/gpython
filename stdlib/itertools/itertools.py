# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The itertools module. The functions check their arguments at once, and return a
# generator that does the work.


def _index(value, text):
    if value is None:
        return None
    try:
        value = value.__index__()
    except AttributeError:
        raise ValueError(text)
    if value < 0:
        raise ValueError(text)
    return value


class chain:
    """chain(*iterables) -> the values of the first iterable, then those of the next one"""

    def __init__(self, *iterables):
        self._values = _chain(iterables)

    @classmethod
    def from_iterable(cls, iterables):
        self = cls()
        self._values = _chain(iterables)
        return self

    def __iter__(self):
        return self._values

    def __next__(self):
        return next(self._values)


def _chain(iterables):
    for iterable in iterables:
        for value in iterable:
            yield value


def count(start=0, step=1):
    """count(start=0, step=1) -> start, start+step, start+2*step, ..."""
    if isinstance(start, str) or isinstance(step, str):
        raise TypeError("a number is required")
    return _count(start, step)


def _count(value, step):
    while True:
        yield value
        value += step


def cycle(iterable):
    """cycle(iterable) -> the values, again and again"""
    return _cycle(iter(iterable))


def _cycle(values):
    saved = []
    for value in values:
        yield value
        saved.append(value)
    while saved:
        for value in saved:
            yield value


def repeat(object, times=None):
    """repeat(object[, times]) -> object, without end or the given number of times"""
    if times is not None:
        if isinstance(times, str):
            raise TypeError("'str' object cannot be interpreted as an integer")
        times = range(times)
    return _repeat(object, times)


def _repeat(object, times):
    if times is None:
        while True:
            yield object
    for _ in times:
        yield object


def accumulate(iterable, func=None, *, initial=None):
    """accumulate(iterable[, func, *, initial=None]) -> the running totals"""
    return _accumulate(iter(iterable), func, initial)


def _accumulate(values, func, total):
    if total is None:
        for total in values:
            break
        else:
            return
    yield total
    if func is None:
        for value in values:
            total = total + value
            yield total
    else:
        for value in values:
            total = func(total, value)
            yield total


def batched(iterable, n):
    """batched(iterable, n) -> tuples of n values, the last one can be shorter"""
    if n < 1:
        raise ValueError("n must be at least one")
    return _batched(iter(iterable), n)


def _batched(values, n):
    batch = []
    for value in values:
        batch.append(value)
        if len(batch) == n:
            yield tuple(batch)
            batch = []
    if batch:
        yield tuple(batch)


def compress(data, selectors):
    """compress(data, selectors) -> the values of data whose selector is true"""
    return (value for value, selected in zip(data, selectors) if selected)


def dropwhile(predicate, iterable):
    """dropwhile(predicate, iterable) -> the values from the first one for which predicate is false"""
    return _dropwhile(predicate, iter(iterable))


def _dropwhile(predicate, values):
    for value in values:
        if not predicate(value):
            yield value
            break
    for value in values:
        yield value


def takewhile(predicate, iterable):
    """takewhile(predicate, iterable) -> the values as long as predicate is true"""
    return _takewhile(predicate, iter(iterable))


def _takewhile(predicate, values):
    for value in values:
        if not predicate(value):
            return
        yield value


def filterfalse(predicate, iterable):
    """filterfalse(predicate, iterable) -> the values for which predicate is false"""
    if predicate is None:
        predicate = bool
    return (value for value in iterable if not predicate(value))


def groupby(iterable, key=None):
    """groupby(iterable, key=None) -> (key, values) pairs of values after each other with the same key"""
    return _groupby(iter(iterable), key)


def _groupby(values, key):
    ended = False
    current = found = None

    def advance():
        nonlocal current, found, ended
        for current in values:
            found = current if key is None else key(current)
            return
        ended = True

    def group(wanted, number):
        while not ended and number == groups and found == wanted:
            yield current
            advance()

    groups = 0
    advance()
    while not ended:
        wanted = found
        yield wanted, group(wanted, groups)
        while not ended and found == wanted:
            advance()
        groups += 1


def islice(iterable, *args):
    """islice(iterable, stop) or islice(iterable, start, stop[, step]) -> a slice of the values"""
    if not args:
        raise TypeError("islice expected at least 2 arguments, got 1")
    if len(args) > 3:
        raise TypeError("islice expected at most 4 arguments, got %d" % (len(args) + 1))
    start, step = 0, 1
    if len(args) == 1:
        stop = args[0]
        stop = _index(stop, "Stop argument for islice() must be None or an integer: 0 <= x <= sys.maxsize.")
    else:
        text = "Indices for islice() must be None or an integer: 0 <= x <= sys.maxsize."
        start = _index(args[0], text) or 0
        stop = _index(args[1], text)
        if len(args) == 3 and args[2] is not None:
            text = "Step for islice() must be a positive integer or None."
            step = _index(args[2], text)
            if step == 0:
                raise ValueError(text)
    return _islice(iter(iterable), start, stop, step)


def _islice(values, start, stop, step):
    if stop is not None and stop <= start:
        # The values before start are still read
        for _ in range(stop):
            next(values, None)
        return
    position = 0
    if start:
        for _ in values:
            position += 1
            if position == start:
                break
        else:
            return
    wanted = position
    if position == stop:
        return
    for value in values:
        if position == wanted:
            yield value
            wanted += step
        position += 1
        if position == stop:
            return


def pairwise(iterable):
    """pairwise(iterable) -> (first, second), (second, third), ..."""
    return _pairwise(iter(iterable))


def _pairwise(values):
    for previous in values:
        for value in values:
            yield previous, value
            previous = value


def starmap(function, iterable):
    """starmap(function, iterable) -> function(*values) for each of the values"""
    return (function(*values) for values in iterable)


def tee(iterable, n=2):
    """tee(iterable, n=2) -> n iterators over the same values"""
    if n < 0:
        raise ValueError("n must be >= 0")
    values = iter(iterable)
    # A list of [value, next], which the iterators follow each at their own pace
    link = [None, None]
    return tuple([_tee(values, link) for _ in range(n)])


def _tee(values, link):
    while True:
        if link[1] is None:
            for value in values:
                link[0], link[1] = value, [None, None]
                break
            else:
                return
        value, link = link
        yield value


def zip_longest(*iterables, fillvalue=None):
    """zip_longest(*iterables, fillvalue=None) -> like zip, until the longest one ends"""
    return _zip_longest([iter(iterable) for iterable in iterables], fillvalue)


def _zip_longest(iterators, fillvalue):
    active = len(iterators)
    while active:
        values = []
        for i, iterator in enumerate(iterators):
            value = fillvalue
            if iterator is not None:
                for value in iterator:
                    break
                else:
                    active -= 1
                    if not active:
                        return
                    iterators[i] = None
            values.append(value)
        yield tuple(values)


def product(*iterables, repeat=1):
    """product(*iterables, repeat=1) -> all combinations of a value of each iterable"""
    if repeat < 0:
        raise ValueError("repeat argument cannot be negative")
    return _product([tuple(iterable) for iterable in iterables] * repeat)


def _product(pools):
    if not all(pools):
        return
    size = len(pools)
    indices = [0] * size
    values = [pool[0] for pool in pools]
    while True:
        yield tuple(values)
        for i in range(size - 1, -1, -1):
            pool = pools[i]
            n = indices[i] = indices[i] + 1
            if n < len(pool):
                values[i] = pool[n]
                break
            indices[i] = 0
            values[i] = pool[0]
        else:
            return


def _length(r):
    if r < 0:
        raise ValueError("r must be non-negative")
    return r


def permutations(iterable, r=None):
    """permutations(iterable, r=None) -> all orders of r values"""
    pool = tuple(iterable)
    return _permutations(pool, len(pool) if r is None else _length(r))


def _permutations(pool, r):
    n = len(pool)
    if r > n:
        return
    indices = list(range(n))
    cycles = list(range(n, n - r, -1))
    yield tuple([pool[i] for i in indices[:r]])
    while True:
        for i in range(r - 1, -1, -1):
            cycles[i] -= 1
            if cycles[i] == 0:
                indices[i:] = indices[i + 1:] + indices[i:i + 1]
                cycles[i] = n - i
            else:
                j = n - cycles[i]
                indices[i], indices[j] = indices[j], indices[i]
                yield tuple([pool[i] for i in indices[:r]])
                break
        else:
            return


def combinations(iterable, r):
    """combinations(iterable, r) -> all choices of r values, in the order of the iterable"""
    return _combinations(tuple(iterable), _length(r))


def _combinations(pool, r):
    n = len(pool)
    if r > n:
        return
    indices = list(range(r))
    while True:
        yield tuple([pool[i] for i in indices])
        for i in range(r - 1, -1, -1):
            if indices[i] != i + n - r:
                break
        else:
            return
        indices[i] += 1
        for j in range(i + 1, r):
            indices[j] = indices[j - 1] + 1


def combinations_with_replacement(iterable, r):
    """combinations_with_replacement(iterable, r) -> all choices of r values, which can be used again"""
    return _combinations_with_replacement(tuple(iterable), _length(r))


def _combinations_with_replacement(pool, r):
    n = len(pool)
    if not n and r:
        return
    indices = [0] * r
    while True:
        yield tuple([pool[i] for i in indices])
        for i in range(r - 1, -1, -1):
            if indices[i] != n - 1:
                break
        else:
            return
        indices[i:] = [indices[i] + 1] * (r - i)
