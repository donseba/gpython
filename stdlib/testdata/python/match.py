from dataclasses import dataclass
from enum import Enum
import collections
class Color(Enum):
    RED = 1
    BLUE = 2
@dataclass
class Point:
    x: int
    y: int
class Node:
    __match_args__ = ("left", "right")
    def __init__(s, l, r): s.left, s.right = l, r
NT = collections.namedtuple("NT", "a b")
def f(v):
    match v:
        case 0 | 1 | -1: return "small"
        case 2.5 | 1+2j | -3-1j: return "num"
        case "a" | b"b": return "text"
        case None: return "none"
        case True | False: return "bool"
        case Color.RED: return "red"
        case Point(0, 0): return "origin"
        case Point(x, y=0): return f"x={x}"
        case Point(x=px, y=py) if px == py: return f"diag {px}"
        case Point(): return "point"
        case NT(a, b): return f"nt {a} {b}"
        case Node(Node(a, _), None) | Node(a, Node()): return f"node {a}"
        case []: return "empty"
        case [x]: return f"one {x}"
        case ["go", ("n" | "s") as d, *rest]: return f"go {d} {rest}"
        case [1, *_, 9]: return "1..9"
        case [first, *mid, last] if len(mid) > 2: return f"{first} {mid} {last}"
        case (a, b): return f"pair {a} {b}"
        case {"type": "circle", "r": float(r) | int(r)}: return f"circle {r}"
        case {"k": [a, {"z": b}], **rest}: return f"{a} {b} {rest}"
        case {1: _, Color.BLUE.value: v2}: return f"ints {v2}"
        case {}: return "dict"
        case str(s) if s.isupper(): return f"upper {s}"
        case str() | bytes(): return "str"
        case int(n): return f"int {n}"
        case list(l): return f"list {l}"
        case _: return "other"
for v in (0, 1, -1, 2.5, 1+2j, -3-1j, "a", b"b", None, True, Color.RED, Color.BLUE, Point(0,0), Point(3,0), Point(2,2), Point(1,2), NT(1,2), Node(Node(1,2),None), Node(5,Node(1,1)), Node(1,2), [], (), [7], ["go","n",1,2], ["go","x",1], [1,2,3,9], [1,2,3,4,5], (1,2), range(2), {"type":"circle","r":2}, {"type":"circle","r":"2"}, {"k":[1,{"z":2}],"m":3}, {1:1,2:2}, {}, {"q":1}, "ABC", "abc", b"q", 42, [1,2,3], {1,2}, collections.deque([1,2]), collections.defaultdict(int), 1.0, collections.OrderedDict(k=1)):
    print(repr(v)[:30] if not isinstance(v, Node) else "Node", "->", f(v))
match = 5; case = 3
print(match, case, match + 1, [match for match in range(2)])
match (case):
    case 3: print("three")
def match(x): return x
match (4)
print(match(4)); match[0:1] if 0 else None
match -1, 2:
    case a, b: print(a, b)
match *[1,2], 3:
    case [*x]: print(x)
case = {"a": 1}
match case:
    case {"a": case}: print(case)
class T:
    def g(self, v):
        match v:
            case {"x": self.q}: return 1
            case [self.q, *_]: return "q"
            case self.q: return 2
        return 3
    q = 9
print(T().g(9), T().g({"x": 9}), T().g([9]), T().g(1))
def t(s):
    try: exec(s, globals())
    except SyntaxError as e: print("SyntaxError", e.msg, e.lineno, e.offset)
    except Exception as e: print(type(e).__name__, e)
P = "match v:\n case "
v = 3
for s in ("x: pass\n case 2: pass", "_: pass\n case 2: pass", "x|1: pass", "1|x: pass", "(x, x): pass", "1|(x, y)|(x, y): pass", "(1|[x,y]|[y,z]): pass", "[*a, *b]: pass", "{'a':1,'a':2}: pass", "{'a':1, **_}: pass", "{**r, 'a':1}: pass", "int(a, x=1, x=2): pass", "int(x=1, 2): pass", "1 as _: pass", "1 as a.b: pass", "x+1: pass", "f'a': pass", "1+2: pass", "1j+2j: pass", "*a: pass", "int(1,2): pass", "nope(1): pass", "v(): pass", "foo.bar: pass", "-x: pass", "f(): pass", "1\n  pass", "1:\n pass", "1 if: pass", "1: pass\n else: pass", "{x: 1}: pass", "{1: 2, 1: 3}: pass", "{'a': 1, 'b': 2} | {'a': 1} : print('m')","int() as z: print(z)", "(int() | str()) as z: print(z)", "[int()]: pass"): print(s.split("\n")[0], end=" -> "); t(P + s); print()
for s in ("match v\n case 1: pass", "match v:\ncase 1: pass", "match v:\n  pass", "match v: case 1: pass", "match:\n case 1: pass", "match v:", "match = 3", "match.x", "case 1: pass", "match v:\n case 1: pass\n x=1", "match v, :\n case [3]: print('ok')", "match (v):\n  case 3: print('ok')", "match [v]:\n  case [3]: print('ok')", "match {1:2}:\n  case {1:2}: print('ok')", "match not v:\n  case False: print('ok')", "match lambda: 1:\n case _: print('ok')", "match v if v else 2:\n\n # c\n case 3: # d\n  print('ok')", "match x := 4:\n case y: print(x, y)"): print(repr(s), end=" -> "); t(s); print()
class Bad: __match_args__ = ["a"]
class Bad2: __match_args__ = (1,)
t("match Bad():\n case Bad(1): pass"); t("match Bad2():\n case Bad2(1): pass"); t("match P(1):\n case int(1, 2): pass"); t("match Point(1,2):\n case Point(1,2,3): pass"); t("match Point(1,2):\n case Point(1,x=1): pass")
for i in range(5):
    match i:
        case 1: continue
        case 3: break
        case n if n % 2: print("odd", n)
        case n: print("even", n)
def gen():
    for x in [1, "a", None]:
        match x:
            case int(): yield (yield x)
            case str() as s: yield s
print(list(gen()))
try:
    match v:
        case 3:
            try: raise ValueError(1)
            finally: print("fin")
except ValueError as e: print(e)
