class A:
    __n = 0
    def __init__(self): self.__x = 1; A.__n += 1
    def __f(self, __y=3, *, __k=4): return self.__x + __y + __k
    def g(self): return self.__f(3), self.__f.__name__, self.__f.__qualname__, self.__class__.__name__
    @property
    def __p(self): return 7
    def h(self):
        __loc = self.__p
        def q(): return __loc
        class __In:
            __z = 1
            def r(s): return s.__z
        return q(), [__i for __i in range(2)], __In().r(), {k for k in locals()} - {"self"}
    @classmethod
    def n(cls): return cls.__n
class B(A):
    def __init__(self): super().__init__(); self.__x = 9
    def t(self): return self.__x
b = B(); print(vars(b), b.g(), b.h()[:3], b.t(), B.n())
try: b.__x
except AttributeError as e: print(e)
try: A().__f()
except AttributeError as e: print(e)
class _C:
    def f(self): self.__v = 1; return vars(self)
class __:
    def f(self): self.__v = 1; return vars(self)
print(_C().f(), __().f(), [k for k in vars(A) if k.startswith("_A")])
def glob():
    class G:
        def s(self):
            global __gg
            __gg = 3
    G().s(); return _G__gg
print(glob())
