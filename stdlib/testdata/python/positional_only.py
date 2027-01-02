def f(a, b=2, /, c=3, *d, e=4, **k): return a,b,c,d,e,k
def t(s):
    try: print(eval(s) if not s.startswith("def") else exec(s))
    except SyntaxError as e: print("SyntaxError", e.msg, e.lineno, e.offset)
    except Exception as e: print(type(e).__name__, e)
def g(a, b, /): return a, b
def h(a, /, *, k): return a, k
for s in ("f(1)", "f(1,2,3,4,e=5,z=1)", "f(1,a=2,b=3)", "f(1,c=5)", "g(1,2)", "g(1,b=2)", "g(a=1,b=2)", "g()", "g(1)", "g(1,2,3)", "h(1,k=2)", "h(1,2)", "h(1)", "h(a=1,k=1)", "(lambda a,/,b=1: (a,b))(1,b=3)", "(lambda a,/: a)(a=3)", "(lambda *a,/: a)(3)",
  "def q(/, a): pass", "def q(a,/,b,/): pass", "def q(*a,/): pass", "def q(a,*,/): pass", "def q(a=1,/,b): pass", "def q(a,/,a): pass", "def q(a,/,): pass", "def q(a,/,**k): pass", "def q(a,*,b,/): pass", "def q(a, b=1, /, c): pass", "def q(a:int,/,b:str='1')->int: pass"): print(s, end=" -> "); t(s)
print(f.__code__.co_posonlyargcount, f.__code__.co_argcount, h.__code__.co_varnames)
class A:
    def m(self, /, **k): return k
    def n(self, x, /): return x
print(A().m(self=1)); 
try: A().n(x=1)
except TypeError as e: print(e)
