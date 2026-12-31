# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The json module

from collections import OrderedDict, namedtuple, Counter, defaultdict
import json, math


def error(function, *args, **kwargs):
    # Print the result of a call, or its error
    try:
        print("no error:", repr(function(*args, **kwargs)))
    except Exception as e:
        print(type(e).__name__, e)


d = {'a': 1, 'b': [1.5, True, None, 'x"\n\té€😀\x7f/\\'], 'c': {}, 'd': [], 'e': (1, 2), 3: 4, None: 1, True: 2, 1.5: 0, 'big': 2 ** 80}
print(json.dumps(d))
print(json.dumps(d, indent=2))
print(json.dumps(d, ensure_ascii=False, separators=(',', ':')))
print(json.dumps([[], {}, [1, [2]]], indent='--'), json.dumps([1], indent=0))
print(json.dumps([1, 2], indent=1, separators=(';', '=')))
print(json.dumps({'b': 1, 'a': {'d': 1, 'c': 2}}, sort_keys=True), json.dumps('a'))
print(json.dumps(1e+100), json.dumps(1e+16), json.dumps(0.1), json.dumps(-0.0))
print(json.dumps([math.inf, -math.inf, math.nan]))
error(json.dumps, {1, 2})
error(json.dumps, object)
error(json.dumps, {(1, 2): 3})
print(json.dumps({(1, 2): 3, 'a': 1}, skipkeys=True))
error(json.dumps, {'b': 1, 2: 1}, sort_keys=True)
error(json.dumps, math.nan, allow_nan=False)
l = [1]
l.append(l)
error(json.dumps, l)
m = {}
m['m'] = m
error(json.dumps, m)
class A:

    def __init__(s):
        s.x = 1
print(json.dumps([A(), {1}], default=lambda o: sorted(o) if isinstance(o, set) else o.__dict__))
error(json.dumps, A(), default=lambda o: o)
error(json.dumps, 1j, default=lambda o: 1 / 0)
class E(json.JSONEncoder):

    def default(self, o):
        if isinstance(o, set):
            return list(o)
        return super().default(o)
print(json.dumps({'s': {1}}, cls=E), json.dumps({'s': {1}}, cls=E, indent=1), E().encode({2}))
error(json.dumps, A(), cls=E)
P = namedtuple('P', 'x y')
print(json.dumps(P(1, 2)), json.dumps(Counter('aab')), json.dumps(OrderedDict([('z', 1), ('a', 2)])))
print(json.dumps(defaultdict(int, a=1)), ''.join(json.JSONEncoder().iterencode([1])))
for s in ('1', ' [1, 2.5, -3e2, 1E5, 0, -0, 1.0] ', '{"a": {"b": null}, "c": [true, false]}', '"\\u00e9\\ud83d\\ude00\\n\\/\\b\\f"', '[]', '{}', '[ ]', '{ }', '"é"', 'NaN', '[Infinity, -Infinity]', '{"a":1,"a":2}', '123456789012345678901234567890', '1e999', '"\x7f"'):
    print(repr(json.loads(s)))
for s in ('', ' ', '[1,]', '[1', '[', '{', '{"a"', '{"a":', '{"a":1', '{"a":1,', '{"a":1,}', '{a:1}', "{'a':1}", '[1 2]', '1 2', '"abc', '"a\nb"', '"\\x"', '"\\u12"', '"\\u12g4"', 'nul', 'tru', '01', '-', '1.', '.5', '+1', '[1,,2]', '{"a" 1}', '{"a":1 "b"}', '\n\n  x', '{"é": x}', '"\\', '[1]]', '{"a":}', 'True', '1.e5', '1e', '-a', '--1', '{"a":1,,}', '[,]', '{,}', '\ufeff1', '"\\ud83d\\u"'):
    try:
        print('ok', repr(json.loads(s)))
    except json.JSONDecodeError as e:
        print(repr(s), e, '|', e.msg, e.pos, e.lineno, e.colno, e.doc == s, isinstance(e, ValueError))
error(json.loads, 5)
error(json.loads, None)
print(json.loads(b'{"a": "\xc3\xa9"}'), json.loads('{"a": 1}', object_hook=lambda d: ('h', d)))
print(json.loads('{"b": 1, "a": 2}', object_pairs_hook=OrderedDict))
print(json.loads('[1.5, 2]', parse_float=str, parse_int=lambda s: s + '!'))
print(json.loads('NaN', parse_constant=lambda s: s), json.loads('"a\nb"', strict=False))
print(json.JSONDecoder().raw_decode('[1] rest'), json.JSONDecoder().decode(' 1 '))
error(json.JSONDecoder().raw_decode, ' 1')
class F:

    def __init__(s):
        s.t = ''

    def write(s, t):
        s.t += t

    def read(s):
        return s.t
f = F()
json.dump({'a': [1]}, f)
print(f.t, json.load(f))
print(json.loads(json.dumps(d))['b'])
error(json.dumps, eval('[' * 90 + ']' * 90))
