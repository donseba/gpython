# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The heapq module. In a heap the item at i is not larger than those at 2*i+1 and 2*i+2,
# so the smallest one is the first.


def _up(heap, i):
    # Move the item at i to the front until the one above it is not larger
    item = heap[i]
    while i > 0:
        parent = (i - 1) // 2
        if not item < heap[parent]:
            break
        heap[i] = heap[parent]
        i = parent
    heap[i] = item


def _down(heap, i):
    # Move the smallest item below i up until the end, and put the item at i there
    end = len(heap)
    start = i
    item = heap[i]
    child = 2 * i + 1
    while child < end:
        if child + 1 < end and not heap[child] < heap[child + 1]:
            child += 1
        heap[i] = heap[child]
        i = child
        child = 2 * i + 1
    heap[i] = item
    while i > start:
        parent = (i - 1) // 2
        if not item < heap[parent]:
            break
        heap[i] = heap[parent]
        i = parent
    heap[i] = item


def _check(heap, name):
    if not isinstance(heap, list):
        raise TypeError("%s must be list, not %s" % (name, type(heap).__name__))


def heappush(heap, item):
    """heappush(heap, item) adds an item to the heap"""
    _check(heap, "heappush() argument 1")
    heap.append(item)
    _up(heap, len(heap) - 1)


def heappop(heap):
    """heappop(heap) -> the smallest item, which is removed from the heap"""
    _check(heap, "heappop() argument")
    if not heap:
        raise IndexError("index out of range")
    last = heap.pop()
    if not heap:
        return last
    first = heap[0]
    heap[0] = last
    _down(heap, 0)
    return first


def heapreplace(heap, item):
    """heapreplace(heap, item) -> the smallest item, which is replaced by item"""
    _check(heap, "heapreplace() argument 1")
    if not heap:
        raise IndexError("index out of range")
    first = heap[0]
    heap[0] = item
    _down(heap, 0)
    return first


def heappushpop(heap, item):
    """heappushpop(heap, item) -> the smallest one of item and the heap, after adding item"""
    _check(heap, "heappushpop() argument 1")
    if heap and heap[0] < item:
        item, heap[0] = heap[0], item
        _down(heap, 0)
    return item


def heapify(x):
    """heapify(x) makes a heap of a list"""
    _check(x, "heapify() argument")
    for i in reversed(range(len(x) // 2)):
        _down(x, i)


def merge(*iterables, key=None, reverse=False):
    """merge(*iterables, key=None, reverse=False) -> an iterator over the items of sorted iterables"""
    iterators = [iter(iterable) for iterable in iterables]
    heads = []
    for iterator in iterators:
        for value in iterator:
            heads.append([value if key is None else key(value), value, iterator])
            break
    while heads:
        best = 0
        for i in range(1, len(heads)):
            if (heads[best][0] < heads[i][0]) if reverse else (heads[i][0] < heads[best][0]):
                best = i
        head = heads[best]
        yield head[1]
        for value in head[2]:
            head[0] = value if key is None else key(value)
            head[1] = value
            break
        else:
            del heads[best]


def nsmallest(n, iterable, key=None):
    """nsmallest(n, iterable, key=None) -> the n smallest items, sorted"""
    return sorted(iterable, key=key)[:max(n, 0)]


def nlargest(n, iterable, key=None):
    """nlargest(n, iterable, key=None) -> the n largest items, sorted from large to small"""
    return sorted(iterable, key=key, reverse=True)[:max(n, 0)]
