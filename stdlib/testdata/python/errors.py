# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

def t(s):
    try: exec(s)
    except BaseException as e: print(s, '->', type(e).__name__, e, e.args)
for s in """5 .foo
'a' + 5
5 + 'a'
[1] + 5
(1,) + [1]
x = 1; x += 'a'
-'a'
abs('a')
~1.5
int([])
int('x')
float('x')
None + 1
None.foo
None[0]
None()
len(5)
for x in 5: pass
a, b = 1
a, b = 1, 2, 3
a, b = [1]
{}['x']
[][1]
()[0]
'abc'[9]
[1]['a']
'a'['b']
{[]: 1}
foo
import foo
import math; math.foo
class A: pass\\nA.x
class A: pass\\nA().x
class A: pass\\nA(1)
class A:\\n def f(self): pass\\nA().f(1)
def f(a, b): pass\\nf()
def f(a, b): pass\\nf(1)
def f(a): pass\\nf(1, 2)
def f(a): pass\\nf(b=1)
def f(a): pass\\nf(1, a=2)
def f(): x = y; y = 1\\nf()
print('a' < 1)
[1].remove(5)
[1, 'a'].sort()
1/0
1//0
1%0
1.0/0
'a' * 'b'
'a'.foo()
[1].add(2)
raise ValueError('bad')
raise KeyError('k')
assert False
assert False, 'msg'
'%d' % 'a'
chr(-1)
ord('ab')
5()
'abc'.index('z')
[1,2].index(5)
next(iter([]))
int('5', 99)
sum(['a'])
max([])
round('a')
range('a')
open('/nope')
x: int = undefined
del zz
'a' in 5
5 in 'a'
isinstance(1, 2)
issubclass(1, int)
type(1j)
{}.foo = 1
(1).x = 2
import math; math.sqrt(-1)
import math; math.sqrt('a')
import json; json.loads('{')
2 ** 'a'
x = [1]; x[0.5]
x = (1,); x[0] = 2
'abc'[0] = 'x'
'{} {}'.format(1)
'{a}'.format(b=1)
int(None)
list(5)
dict([1])
set([[]])
"".join([1])
"a".join(5)
print(1, foo=2)
sorted(5)
enumerate(5)
zip(1)
f'{1:q}'
import os.foo
from foo.bar import x
super().x
lambda: 1 + zzz
(lambda: 1)(2)
raise 5
raise
return_ = 1; return_.x
""".splitlines(): t(s.replace('\\n', '\n'))

print(ascii('é€😀a\n\x7f'), ascii(['é']), '%a' % 'é', f"{'é'!a}", repr('\xa0é'))
