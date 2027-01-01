# The simple instructions have a fast path in the virtual machine. These are the cases
# at its edges, where the result has to be the same.
big = 2**63 - 1
small = -2**63

def ints(a, b):
    print(a + b, a - b, a * b, a < b, a <= b, a == b, a != b, a > b, a >= b)
    if b:
        print(a % b)
    x = a
    x += b
    y = a
    y -= b
    z = a
    z *= b
    print(x, y, z)

for a in (0, 1, -1, 7, -7, 2**31 - 1, 2**31, -2**31, -2**31 - 1, 2**32, big, small):
    for b in (0, 1, -1, 3, -3, 2**31, -2**31, big, small):
        ints(a, b)

def floats(a, b):
    print(a + b, a - b, a * b, a < b, a <= b, a == b, a != b, a > b, a >= b)

nan = float("nan")
for a in (0.0, -0.0, 1.5, 1e308, float("inf"), nan):
    for b in (0.0, 1.5, -2.25, 1e308, nan, 3, True):
        floats(a, b)
print(True + True, True < 2, 1 == 1.0, 5 % 2.5, nan == nan)
try:
    1 % 0
except ZeroDivisionError as e:
    print(type(e).__name__)

# Lists
def lists():
    items = [1, 2, 3]
    items[0] = items[2]
    items[-1] = 9
    items[True] = "b"
    print(items, items[1], items[-3], items[True])
    for i in (3, -4, 2**70):
        try:
            print(items[i])
        except IndexError as e:
            print(type(e).__name__)
        try:
            items[i] = 1
        except IndexError as e:
            print(type(e).__name__)
lists()

# Conditions that are not a bool
def conditions():
    for value in (0, 1, "", "a", [], [0], None, 0.0, True, False):
        print(1 if value else 2, 1 if not value else 2, value and 3, value or 4)
conditions()

# Loops over numbers
def loops():
    for r in (range(3), range(3, 0, -1), range(0), range(5, 1), range(0, 10, 4)):
        numbers = iter(r)
        for n in numbers:
            print(n, end=" ")
        print(list(numbers))
    numbers = iter(range(6))
    for n in numbers:
        if n == 2:
            break
    print(next(numbers), list(numbers))
    for n in range(3):
        for m in range(n):
            if m == 1:
                continue
            print(n, m)
    else:
        print("else", n)
loops()

# Names
def unset():
    print(later)
    later = 1
try:
    unset()
except UnboundLocalError as e:
    print("not set")
except NameError as e:
    print("not set")
len_before = len
def len(x):
    return "own"
print(len([1]))
del len
print(len([1, 2]))

# A frame is used again after a call. What outlives the call has to stay as it was.
def fib(n):
    return n if n < 2 else fib(n - 1) + fib(n - 2)
def counter(start):
    count = start
    def more(by=1):
        nonlocal count
        count += by
        return count
    return more
first, second = counter(10), counter(20)
print(first(), second(5), fib(12), first(), second())
def collect(*args, **kwargs):
    return args, kwargs
kept = [collect(i, i + 1, key=i) for i in range(4)]
print(kept, fib(5))
def numbers(n):
    for i in range(n):
        try:
            yield i, locals()["n"]
        except ValueError as e:
            yield "caught " + str(e)
one, two = numbers(3), numbers(4)
print(next(one), next(two), fib(6), next(one), one.throw(ValueError("x")), list(two), list(one))
def names(a, b=2):
    c = a + b
    return locals()
held = names(1)
names(5, 6)
print(sorted(held.items()))
def fail(n):
    here = "level %d" % n
    if n == 0:
        raise KeyError(here)
    try:
        fail(n - 1)
    finally:
        fib(4)
errors = []
for i in range(3):
    try:
        fail(i)
    except KeyError as e:
        errors.append(e)
fib(8)
for e in errors:
    print(repr(e))
def missing(a, b): pass
for args in ((), (1,), (1, 2, 3)):
    try:
        missing(*args)
    except TypeError as e:
        print(e)
print(fib(9))

# Methods
class Point:
    total = 0
    def __init__(self, x):
        self.x = x
    def move(self, by, *more, scale=1):
        self.x += by * scale
        return self.x, more
    @classmethod
    def make(cls, x): return cls(x)
    @staticmethod
    def double(x): return x * 2
p = Point(1)
move = p.move
print(p.move(2), move(3, 4, scale=2), p.move(*[1, 2]), p.move(**{"by": 1}), Point.move(p, 1), Point.make(4).x, p.double(3))
p.move = lambda by: "instance"
print(p.move(1), move(1))
try:
    move()
except TypeError as e:
    print(type(e).__name__)

# Special methods that are added to a class, and removed, after it is used
class Base: pass
class Child(Base): pass
c = Child()
c.a = 1
print(c.a)
def note(self, name, value):
    object.__setattr__(self, name, value * 10)
Base.__setattr__ = note
c.a = 2
print(c.a)
del Base.__setattr__
c.a = 3
print(c.a)
Base.__getattribute__ = lambda self, name: "every " + name
print(c.a, c.b)
del Base.__getattribute__
print(c.a, hasattr(c, "b"))
Child.a = "class"
print(c.a, Child.a)
Child.a = property(lambda self: "property")
print(c.a)
