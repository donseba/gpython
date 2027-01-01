# What is found in a class is remembered. These scripts change classes after that.
def read(o):
    try:
        return o.x
    except AttributeError:
        return "none"
def call(o, *args):
    try:
        return o.m(*args)
    except AttributeError:
        return "none"
def write(o, value):
    o.x = value

class A: pass
class B(A): pass
class C(B): pass
objects = [A(), B(), C()]
def show(title):
    # twice, so that the second time uses what is remembered
    for i in range(2):
        print(title, [read(o) for o in objects], [call(o) for o in objects])

show("nothing")
A.m = lambda self: "A"
show("method in A")
B.m = lambda self: "B"
show("method in B")
B.m = lambda self: "new B"
show("other method in B")
B.m = 5
try:
    call(objects[2])
except TypeError as e:
    print(type(e).__name__)
B.m = staticmethod(lambda: "static")
show("static")
B.m = classmethod(lambda cls: cls.__name__)
show("class method")
B.m = property(lambda self: lambda: "property")
show("property")
del B.m
show("without B")
del A.m
show("without A")

A.x = 1
show("class value")
A.x += 1
show("class value + 1")
write(objects[1], "own")
show("own value")
C.x = property(lambda self: "from property")
show("property for x")
try:
    write(objects[2], 1)
except AttributeError as e:
    print(type(e).__name__)
C.x = property(lambda self: self.y, lambda self, v: setattr(self, "y", v * 2))
write(objects[2], 21)
show("setter")
del C.x
show("property removed")
print(sorted(objects[2].__dict__.items()), sorted(objects[1].__dict__.items()))
del objects[1].x
show("own value removed")
objects[1].__dict__["x"] = "dict"
show("in __dict__")
objects[1].m = lambda: "own method"
show("own method")

class Data:
    def __get__(self, o, t): return "data"
    def __set__(self, o, v): print("set", v)
class NoData:
    def __get__(self, o, t): return "no data"
A.x = NoData()
show("descriptor")
A.x = Data()
show("data descriptor")
write(objects[1], 3)
del A.x
show("no descriptor")

A.__getattr__ = lambda self, name: "missing " + name if name == "x" else (lambda: "missing " + name)
show("__getattr__")
del A.__getattr__
A.__getattribute__ = lambda self, name: "all " + name if name == "x" else (lambda: "all " + name)
show("__getattribute__")
del A.__getattribute__
show("removed")
def log(self, name, value):
    print("log", name, value)
    object.__setattr__(self, name, value)
B.__setattr__ = log
for o in objects: write(o, "w")
del B.__setattr__
for o in objects: write(o, "v")
show("written")

# A class attribute that changes all the time
class Counter:
    count = 0
    def __init__(self):
        Counter.count += 1
        self.number = self.count
    def up(self):
        self.__class__.count += 1
        return self.count
print([Counter().number for i in range(5)], Counter().up(), Counter.count)

# Many classes with the same names, more than are remembered
classes = [type("K%d" % i, (A,), {"m": (lambda i: lambda self: i)(i), "v": i}) for i in range(600)]
print(sum(call(k()) for k in classes), sum(k().v for k in classes), sum(call(k()) for k in classes))
for k in classes[::2]:
    k.m = lambda self: 1
print(sum(call(k()) for k in classes))

# The class of an object, and methods that change their own class
class First:
    def m(self):
        First.m = lambda self: "second time"
        return "first time"
f = First()
print([call(f) for i in range(3)])
class Many:
    def __init__(self):
        for i in range(50):
            setattr(self, "a%d" % i, i)
    def total(self):
        return sum(getattr(self, "a%d" % i) for i in range(50))
print(Many().total(), Many().a49)
class P:
    def m(self): return "P"
class Q(P):
    def m(self): return "Q" + super().m()
print(call(Q()), call(P()))
P.m = lambda self: "changed"
print(call(Q()), call(P()))
