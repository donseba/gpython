# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Truth values, and a bool as a number




class A:

    def __init__(s, v):
        s.v = v

    def __bool__(s):
        return s.v != 0
a = A(0)
print(bool(a), not a, 1 if a else 2, 'x' + 'y' if a else 'z', (a and 1) is a)
if a:
    print('wrong')
b = True
print(int(True), int(b and 3 > 2))
try:
    print(int(1 < 2))
except Exception as e:
    print(e)
class B:

    def __len__(s):
        return 0
print(1 if B() else 2, not B(), [1 for _ in [1] if B()], all([A(0)]), any([A(0)]))
print(list(filter(None, [A(0), B()])))
class C:

    def __bool__(s):
        return 1
try:
    print(not C())
except TypeError as e:
    print(e)
class D:

    def __index__(s):
        return 7

    def __float__(s):
        return 1.5
class E:

    def __int__(s):
        return 9
print(int(D()), float(D()), int(E()), float(True), complex(True), True + 1, True * 2.5, round(True))
print(divmod(True, 2), int(2.9), int(-2.9), int(2 ** 70), int(), int('7'), int(b'8'))
print(sum([True, True]), hash(True), abs(True), -True, ~True, True // 1, True == 1, str(int(True)))
print('%d' % True, '%f' % True, f'{True:d}', [1, 2][True], range(True), bin(True), pow(True, 2))
print(max(True, 0), float(False), min(1.5, True), int(None or 0), True < 2, True & 3, True | False)
print(True ^ True, 5 - True)
for v in ([], None, {}, object, 'x'):
    try:
        print(int(v))
    except Exception as e:
        print(type(e).__name__, e)
while D():
    print('loop')
    break
print(True | False, True & True, True ^ True, True + True, True - 1, 1 - True, 2 * True, True * 3)
print(True / 2, 3 // True, True % 2, True ** 2, 2 ** True, True << 3, 1 << True, True < False)
print(True <= 1, False > -1, 5 & True, 4 | True, divmod(7, True), True + 1.5, 1.5 * True)
print(2 ** 70 + True, True - 2 ** 70, [1] * True, True * 'a', type(True + False), type(True | False))
print(type(True | 0), True == 1.0, True != 0, True < 1.5)
b = True
b += 1
print(b)
b = True
b |= False
print(b)
b &= 0
print(b)
try:
    True + 'a'
except TypeError as e:
    print(e)
