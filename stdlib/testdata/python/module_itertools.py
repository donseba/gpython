# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The itertools module

from itertools import *


def error(function, *args, **kwargs):
    # Print the result of a call, or its error
    try:
        print("no error:", repr(function(*args, **kwargs)))
    except Exception as e:
        print(type(e).__name__, e)


L = list
print(L(chain('ab', [1], ())), L(chain.from_iterable(['ab', 'c'])), L(islice(count(3), 4)))
print(L(islice(count(1, 0.5), 3)), L(islice(cycle('abc'), 7)), L(cycle([])))
print(L(repeat(5, 3)), L(repeat(5, 0)), L(repeat(1, -2)), L(map(pow, range(4), repeat(2))))
print(L(accumulate([1, 2, 3])), L(accumulate([1, 2, 3], lambda a, b: a * b)))
print(L(accumulate([1, 2], initial=10)), L(accumulate([])), L(accumulate([], initial=1)))
print(L(accumulate('abc')))
print(L(batched('abcdefg', 3)), L(batched([], 2)), L(compress('abcd', [1, 0, 1])))
print(L(dropwhile(lambda x: x < 3, [1, 3, 2])), L(takewhile(lambda x: x < 3, [1, 3, 2])))
print(L(filterfalse(lambda x: x % 2, range(5))), L(filterfalse(None, [0, 1, '', 2])))
print([(k, L(g)) for k, g in groupby('aaabbca')])
print([(k, L(g)) for k, g in groupby([1, 3, 2, 4, 5], key=lambda x: x % 2)])
print([k for k, g in groupby('aabb')], L(groupby([])))
g = groupby('aabb')
a = next(g)
b = next(g)
print(a[0], b[0], L(a[1]), L(b[1]))
g = groupby('aabb')
k, v = next(g)
print(next(v), next(g)[0], L(v))
print([L(islice(range(10), *a)) for a in ((3,), (2, 5), (2, None), (0, 10, 3), (1, 9, 4), (None,), (5, 2), (None, 3), (20, 30), (3, 3))])
i = iter(range(10))
print(L(islice(i, 3)), next(i), L(islice(i, 2, 4)), next(i), L(islice(i, 1, 1)), L(i))
print(L(pairwise('abcd')), L(pairwise('a')), L(starmap(pow, [(2, 3), (3, 2)])))
print(L(zip_longest('abc', [1], fillvalue='-')), L(zip_longest()), L(zip_longest([1, 2], [3, 4])))
a, b, c = tee(iter(range(4)), 3)
print(next(a), next(a), L(b), L(a), L(c), tee([], 0))
print(L(product('ab', [1, 2])), L(product([0, 1], repeat=2)), L(product()), L(product('ab', [])))
print(len(L(product(range(5), repeat=4))))
print(L(permutations('abc')), L(permutations('abc', 2)), L(permutations('ab', 3)))
print(L(permutations([])), len(L(permutations(range(6)))))
print(L(combinations('abcd', 2)), L(combinations('ab', 3)), L(combinations('ab', 0)))
print(L(combinations_with_replacement('abc', 2)), L(combinations_with_replacement('', 0)))
print(L(combinations_with_replacement('', 1)))
print(L(permutations(range(4), 3)) == sorted(permutations(range(4), 3)))
print(sum((1 for _ in combinations(range(12), 5))))
error(islice, [1], -1)
error(islice, [1], 'a')
error(islice, [1], 1, 2, 0)
error(islice, [1])
error(batched, 'a', 0)
error(tee, [], -1)
error(product, 'a', repeat=-1)
error(combinations, 'ab', -1)
error(permutations, 'ab', -1)
error(repeat, 1, 'a')
error(count, 'a')
c = chain([1, 2], [3])
print(next(c), L(c), L(c))
z = zip(count(), 'ab')
print(L(z))
