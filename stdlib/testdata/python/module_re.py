# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The re module

import re


def error(function, *args, **kwargs):
    # Print the result of a call, or its error
    try:
        print("no error:", repr(function(*args, **kwargs)))
    except Exception as e:
        print(type(e).__name__, e)


def show(p, s, fl=0):
    try:
        c = re.compile(p, fl)
        m = c.search(s)
        print(repr(p), repr(s), int(fl), m and (m.span(), m.groups(), m.regs, m.lastindex, m.lastgroup), c.findall(s), c.split(s), c.sub('<>', s), [x.span() for x in c.finditer(s)], c.match(s) is not None, c.fullmatch(s) is not None)
    except re.error as e:
        print(repr(p), 'error', e, e.pos, e.lineno, e.colno, e.msg)
for p, s in [('a', 'banana'), ('a*', 'baac'), ('a+?', 'aaa'), ('a*?', 'aa'), ('', 'ab'), ('x*', 'axb'), ('(a)|b', 'abc'), ('(a)(b)?', 'aab'), ('(?P<x>a)(?P<y>b)?', 'ab a'), ('^a', 'aa\na'), ('a$', 'aa\na\n'), ('\\bfoo\\b', 'foo food foo'), ('\\B', 'ab c'), ('\\b', ''), ('\\B', ''), ('\\d+', 'a12b345'), ('\\w+', 'héé_1 -x'), ('\\s', 'a b\tc\xa0d'), ('\\D\\W\\S', 'a-bc- d'), ('[a-c]+', 'abcdcba'), ('[^a-c]+', 'abxyc'), ('[\\d\\-x]+', '1-x9y'), ('[]a]', ']a'), ('[^]a]', ']ab'), ('[a-]', '-a'), ('[\\]\\\\]', ']\\'), ('a{2}', 'aaaaa'), ('a{2,}', 'aaaaa'), ('a{,2}', 'aaaaa'), ('a{1,2}?', 'aaa'), ('a{', 'a{'), ('a{x}', 'a{x}'), ('a{1', 'a{1'), ('{', '{'), ('(ab)*', 'ababx'), ('(?:ab){2,3}', 'abababab'), ('(a|ab)(c|bcd)(d*)', 'abcd'), ('(.)\\1', 'aabbc'), ('(?P<q>[\'\\"]).*?(?P=q)', 'x \'a"b\' "c"'), ('(?=a)', 'ba'), ('a(?!b)', 'abac'), ('(?<=a)b', 'bab'), ('(?<!a)b', 'bab'), ('(?<=ab|cd)x', 'abx cdx ax'), ('(a)?(?(1)b|c)', 'ab c b'), ('(?P<n>a)?(?(n)b)', 'ab'), ('(?>a+)b', 'aaab'), ('(?>a+)ab', 'aaab'), ('a++b', 'aab'), ('a++ab', 'aaab'), ('a?+a', 'a'), ('(?:ab)*+a', 'ababa'), ('(?i)AbC', 'abc ABC'), ('(?i:a)b', 'Ab AB'), ('(?s).+', 'a\nb'), ('.+', 'a\nb'), ('(?m)^.$', 'a\nb\ncc'), ('(?x) a  b # c\n c', 'abc'), ('(?x)a\\ b[ ]', 'a b '), ('(?a)\\w+', 'aé'), ('(?-i:a)B', 'aB'), ('((a)|b)*', 'ab'), ('(a*)*', 'aab'), ('(a*)+', 'b'), ('(?:a|b)*?c', 'abc'), ('(a|b)*?c', 'abc'), ('\\x41\\u0042\\103\\t', 'ABC\t'), ('\\0', '\x00'), ('|a', 'a'), ('a||b', 'b'), ('()', 'a'), ('(?:)*', 'a'), ('(?#hi)a(?#x)*', 'aa'), ('\\Aa\\Z', 'a'), ('a\\Z', 'a\n'), ('(a)(b)(c)(d)(e)(f)(g)(h)(i)(j)\\10', 'abcdefghijj'), ('[\\w.]+@[\\w.]+', 'x a.b@c.nl y'), ('(\\d+)-(\\d+)', '10-20 3-4'), ('é+', 'aéé€'), ('[à-ü]', 'é'), ('.', '😀a'), ('(?<=\\d{3})x', '123x'), ('(?=(a+))\\1b', 'aab'), ('(?!(a))b', 'b'), ('(a(?=b(c)))', 'abc'), ('(?:(a)|(b)|(c))+', 'abc'), ('(?:x|(y))*z', 'yxz'), ('(a){0}b', 'ab'), ('(?:a{2}){2}', 'aaaaa'), ('(?:a?){3}', 'aa'), ('(?:a?){3}b', 'aab'), ('(?:|a)+', 'aaa'), ('(?:|a)*?b', 'aab'), ('(a?)*?b', 'aab'), ('(a?b??)*', 'abab'), ('((a?)*)*c', 'aac'), ('^*', 'a'), ('$', 'a\n'), ('(?m)$', 'a\nb\n'), ('(?m)^', 'a\nb\n'), ('\\b\\w', 'ab cd'), ('a|b|cd|e', 'xcde'), ('(?<=^)a', 'aa'), ('(?<=(a))b', 'ab'), ('(?<!\\w)\\d', '1a2 3')]:
    show(p, s)
for p, s in [('ß', 'SS ß ẞ'), ('[a-z]+', 'ABC'), ('[^a]', 'aAb'), ('k', 'KK'), ('[k]', 'K'), ('(a)\\1', 'aA'), ('É', 'é'), ('\\w', 'Z'), ('[Z-a]', 'z')]:
    show(p, s, re.I)
show('^b', 'a\nb', re.M)
show('a b', 'ab', re.X)
show('a.c', 'a\nc', re.S)
show('é', 'É', re.I | re.A)
show('\\w\\b', 'é', re.A)
show('K', 'K', re.I | re.A)
for p in ['(', ')', 'a)', '(a', '[', '[a', '[]', '*', '+a', '?', 'a**', 'a*+*', 'a*??', 'a{2}{3}', '{2}', '(?', '(?P', '(?P<', '(?P<a', '(?P<>a)', '(?P<1>a)', '(?P<a>a)(?P<a>b)', '(?Px)', '(?P=a)', '(?P=', '(?z)', '(?<a)', '(?<', '(?i', '(?iz)', 'a(?i)b', '(?-)', '(?i-', '(?i-i', '(?-i)', '(?a-u:x)', '(?-a:x)', '(?L)a', '\\', 'a\\', '\\q', '[\\q]', '[\\', '[\\1', '[z-a]', '[\\d-z]', '[a-\\d]', '\\1', '(a)\\2', '(a\\1)', '\\x1', '\\u12', '\\U00110000', '[\\x1]', 'a{3,2}', '(?<=a*)b', '(?<=a|bc)', '(?(1)a|b|c)', '(?(1)a', '(?(x)a)', '(?(0)a)', '(?(-1)a)', '(?(1)a)', '(?#a', '\\400', '\\8', '^*', '$+', '\\b*', '(?:a', 'a\n(', '(?P<é>a)', '(?P<a b>a)', '(?(1', '(?=', '(?>a', '(?:a|*)', '(?P>a)', '(?P<a>', '(?P=a', '(?i)(?m)a', '(?u)a']:
    try:
        c = re.compile(p)
        print(repr(p), 'ok', c, c.groups, c.flags, c.groupindex)
    except re.error as e:
        print(repr(p), '|', e, '|', e.msg, e.pos, e.lineno, e.colno, e.pattern)
    except Exception as e:
        print(repr(p), type(e).__name__, e)
m = re.match('(?P<a>\\w+) (?P<b>\\w+)?(x)?', 'hello wereld!')
print(m, m.group(), m.group(0), m.group(1), m.group('b'), m.group(1, 'b', 3), m[0], m['a'], m[3])
print(m.groups(), m.groups(''), m.groups(default=1), m.groupdict(), m.groupdict(0), m.start())
print(m.end(), m.span(), m.span('b'), m.start(3), m.end(3), m.span(3), m.pos, m.endpos, m.string)
print(m.re, m.lastindex, m.lastgroup, bool(m), m.expand('\\2-\\1-\\g<a>-\\g<0>\\n\\3.'), m.regs)
error(m.group, 4)
error(m.group, 'z')
error(lambda: m[9])
error(m.span, -1)
error(m.expand, '\\5')
error(m.expand, '\\g<zz>')
p = re.compile('a+', re.I | re.M)
print(p, p.pattern, p.flags, p.search('xAaa', 2), p.match('xaa', 1), p.search('aaaa', 1, 3))
print(p.fullmatch('baab', 1, 3), p.findall('aabaa', 1), p.findall('aabaa', pos=1, endpos=4))
print(p.search('a', 5), re.compile(p) is p, p.search(string='a'))
error(re.compile, p, re.I)
print(re.compile('^b').match('ab', 1), re.compile('a$').search('ab', 0, 1))
print(re.compile('\\bb').search('ab', 1))
print(re.split(',', 'a,b,,c'), re.split('(,)', 'a,b'), re.split(',', 'a,b,c', 1))
print(re.split(',', 'a,b,c', maxsplit=1), re.split('', 'abc'), re.split('(x)|,', 'a,bxc'))
print(re.split('\\s+', ' a b '), re.split('b', 'ABC', flags=re.I), re.split('x', ''))
print(re.sub('a', 'b', 'aaa'), re.sub('a', 'b', 'aaa', 2), re.sub('a', 'b', 'aaa', count=1))
print(re.subn('a', 'b', 'aXa'), re.sub('x*', '-', 'abxd'), re.sub('(a)(b)?', '[\\1|\\2]', 'abaa'))
print(re.sub('a', lambda m: m.group().upper() + str(m.start()), 'aba'))
print(re.sub('(?P<x>.)', '\\g<x>\\g<x>', 'ab'), re.sub('a', '\\\\n\\n\\t', 'a'))
print(re.sub('a', '\\.\\-', 'a'), re.sub('(.)', '\\g<1>0', 'ab'), re.sub('a', '', 'banana'))
print(re.sub('A', 'x', 'a', flags=re.I), re.subn('z', '', 'abc'), re.sub('a', '\\101\\0', 'a'))
for t in ['\\1', '\\g<1', '\\g', '\\g<>', '\\g<a b>', '\\q', '\\', '\\g<x>', '\\g<-1>', '\\400', '\\x41', 'a\\g<9>']:
    error(re.sub, 'a', t, 'a')
error(re.sub, 'a', 5, 'a')
error(re.sub, 'a', lambda m: 5, 'a')
error(re.match, 'a', 5)
error(re.match, 5, 'a')
error(re.match, 'a', None)
error(re.sub, 'a', lambda m: 1 / 0, 'a')
error(re.compile, 'a', re.A | re.U)
print(re.escape('a.b*c d-e_é/\n'), re.findall('(a)(b)?', 'aba'), re.findall('a', 'aA', re.I))
print(list(re.finditer('a', 'aa')), next(re.finditer('a', 'ba')), re.fullmatch('a|ab', 'ab'))
print(re.fullmatch('a*?', 'aaa'), re.search('(?=b)', 'ab'))
print(type(re.compile('a')), type(m), re.error, issubclass(re.error, Exception))
print(isinstance(m, re.Match), isinstance(p, re.Pattern), re.compile('a' * 300))
print(re.match('a*', 'a' * 300))
def tok(s):
    spec = [('NUM', '\\d+(?:\\.\\d*)?'), ('ID', '[A-Za-z_]\\w*'), ('OP', '[-+*/=()]'), ('SKIP', '\\s+'), ('BAD', '.')]
    for m in re.finditer('|'.join(('(?P<%s>%s)' % x for x in spec)), s):
        if m.lastgroup != 'SKIP':
            yield (m.lastgroup, m.group())
print(list(tok('x1 = 3.14*(y+2) $')))
print(re.findall('<(\\w+)[^>]*>(.*?)</\\1>', '<b>x</b><i a=1>y<b></b></i>'))
print(re.findall('\\b\\w{4}\\b', 'deze zin heeft vier woorden echt'))
print(re.sub('(\\d)(?=(\\d{3})+$)', '\\1.', '1234567'))
print(re.match('^[\\w.+-]+@[\\w-]+\\.[\\w.]+$', 'a.b+c@d-e.co.nl'))
if (m := re.match('(a)', 'a')):
    print(m[1])
x = re.finditer('a', 'aa')
print(iter(x) is x, next(x), next(x), next(x, None), next(x, None))
print(hash(re.compile('a')) == hash(re.compile('a')), re.compile('a') == re.compile('a'))
print(re.compile('a') == re.compile('b'))
