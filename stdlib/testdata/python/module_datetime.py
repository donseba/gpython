# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The datetime module, without the local time zone

from datetime import *
import datetime as dtm
import json


def error(function, *args, **kwargs):
    # Print the result of a call, or its error
    try:
        print("no error:", repr(function(*args, **kwargs)))
    except Exception as e:
        print(type(e).__name__)


T = timedelta
for t in [T(), T(1), T(1, 2, 3), T(-1), T(hours=25), T(weeks=1, days=2, hours=3, minutes=4, seconds=5, milliseconds=6, microseconds=7), T(seconds=-1), T(days=1.5), T(seconds=0.1), T(microseconds=0.5), T(microseconds=1.5), T(microseconds=2.5), T(hours=-0.25), T(days=-2, seconds=1), T(days=0.1, seconds=0.33), T(milliseconds=1.0005)]:
    print(repr(t), t, t.days, t.seconds, t.microseconds, t.total_seconds(), bool(t), -t, abs(t), +t)
a, b = (T(hours=1), T(minutes=7))
print(a + b, a - b, a * 2, 3 * a, a * 1.5, a / 7, a / 2.5, a / b, a // b, a // 7, a % b, divmod(a, b))
print(a > b, a == T(minutes=60), a != b, {a: 1}[T(minutes=60)], sum([a, b], T()), max(a, b), T.min)
print(T.max, T.resolution, sorted([a, b]), a * 0.1, a * -1)
error(T, 'a')
error(lambda: a + 1)
error(lambda: a < 1)
print(a == 1, a != 1)
d = date(2024, 2, 29)
print(d, repr(d), d.year, d.month, d.day, d.weekday(), d.isoweekday(), d.isocalendar(), d.toordinal())
print(d.isoformat(), d.ctime(), d.replace(day=1), d.replace(2023, 1), d + T(1), d - T(60))
print(d - date(2023, 2, 28), T(2) + d, d + T(hours=47), d < date(2024, 3, 1), d == date(2024, 2, 29))
print(d.timetuple(), {d: 1}[date(2024, 2, 29)], date.min, date.max, date.resolution)
print(tuple(d.isocalendar()), d.isocalendar().week)
print(date.fromordinal(738000), date.fromordinal(1), date.fromordinal(3652059))
print(date.fromisocalendar(2020, 53, 5), date.fromisocalendar(2021, 1, 1))
print(all((date.fromordinal(n).toordinal() == n for n in range(1, 3652060, 9973))))
print(all((date.fromordinal(n).toordinal() == n for n in range(730000, 732000))))
print([date(y, 12, 31).isocalendar()[:] for y in range(2015, 2027)])
print([date(y, 1, 1).isocalendar()[1] for y in range(2015, 2027)], date.max.isocalendar())
print(date.min.isocalendar())
error(date, 2020, 13, 1)
error(date, 2021, 2, 29)
error(date, 0, 1, 1)
error(date, 10000, 1, 1)
error(date)
error(date, 2020)
error(date, 2020, 1)
error(date, 'a', 1, 1)
error(date, 2020, 1.0, 1)
error(date.fromordinal, 0)
error(date.fromordinal, 10 ** 7)
error(lambda: date.max + T(1))
error(lambda: date.min - T(1))
error(lambda: d < 1)
error(lambda: d + 1)
error(lambda: d - 1)
error(lambda: d < datetime(2020, 1, 1))
error(lambda: d == datetime(2024, 2, 29))
error(date.fromisocalendar, 2021, 53, 1)
error(date.fromisocalendar, 2021, 0, 1)
error(date.fromisocalendar, 2021, 1, 8)
print(d == 1, d != 1)
for s in ['2020-01-02', '20200102', '2020-W01-3', '2020W013', '2020-W01', '2020W01', '2020-1-2', 'x', '2020-13-01', '2020-02-30', '', '2020-01-02 ', '2020-W54-1', '2020-0102', '202001', '0000-01-01']:
    error(date.fromisoformat, s)
error(date.fromisoformat, 5)
t = time(1, 2, 3, 4)
print(t, repr(t), t.hour, t.minute, t.second, t.microsecond, t.tzinfo, t.fold, t.isoformat('minutes'))
print(t.isoformat(timespec='milliseconds'), t.isoformat('hours'), t.replace(hour=5), time())
print(repr(time()), time(1), repr(time(1, 2)), repr(time(1, 2, 3)), time.min, time.max)
print(time(1) < time(2), time(1) == time(1), bool(time()), repr(time(1, fold=1)))
print(repr(time(1, tzinfo=timezone.utc)), time(1, tzinfo=timezone(T(hours=2))))
print(time(3, tzinfo=timezone(T(hours=2))) == time(1, tzinfo=timezone.utc))
print(hash(time(1)) == hash(time(1)), t.strftime('%H-%M-%S.%f %I %p'), f'{t:%H:%M}', t.utcoffset())
error(time, 24)
error(time, 1, 60)
error(time, 1, 1, 60)
error(time, 1, 1, 1, 1000000)
error(time, fold=2)
error(lambda: time(1) < time(1, tzinfo=timezone.utc))
error(lambda: time(1) == time(1, tzinfo=timezone.utc))
error(lambda: time(1) < 5)
error(time(1).isoformat, 'x')
error(time, 1, tzinfo=5)
error(lambda: time(1) + T(1))
for s in ['01:02', '01', '0102', '010203', '01:02:03.5', '01:02:03,123456789', 'T01:02', '01:02Z', '01:02+01:00', '01:02-0130', '01:02:03+01:02:03.5', '1:2', '25:00', '01:0203', '01:02:03.', 'x', '01:02+25:00', '01:60']:
    error(time.fromisoformat, s)
T = timedelta
D = datetime
utc = timezone.utc
cet = timezone(T(hours=1), 'CET')
m5 = timezone(-T(hours=5, minutes=30))
x = D(2024, 2, 29, 13, 4, 5, 678900)
print(x, repr(x), x.date(), x.time(), x.year, x.hour, x.minute, x.second, x.microsecond)
print(x.isoformat(), x.isoformat(' ', 'minutes'), x.isoformat(timespec='milliseconds'), x.weekday())
print(x.isocalendar(), x.ctime(), x.timetuple(), x.replace(year=2020, tzinfo=utc), x + T(1, 1))
print(x - T(1), x - D(2024, 1, 1), x < D(2025, 1, 1), x == D(2024, 2, 29, 13, 4, 5, 678900), D.min)
print(D.max, D.resolution, repr(D(2020, 1, 1)), D(2020, 1, 1), repr(D(2020, 1, 1, 1, 1, 1)))
print(repr(D(2020, 1, 1, fold=1)), isinstance(x, date), {x: 1}[D(2024, 2, 29, 13, 4, 5, 678900)])
print(x.strftime('%Y-%m-%d %H:%M:%S.%f %y %a %A %b %B %d %j %U %W %w %u %G %V %I %p %% %z|%Z| %c | %x | %X %-d %e'))
print(x.strftime(''), x.strftime('abc%%d%'[:-1]), f'{x:%d/%m}', format(x), '{:%B}'.format(x))
print(x.date().strftime('%d %H:%M'), D(5, 1, 2).strftime('%Y %y').lstrip('0'))
print([D(2023, 1, k).strftime('%U %W %V %G %j') for k in (1, 2, 7, 8, 9)])
print(D(2024, 12, 31).strftime('%U %W %V %G %j'))
print([D(2020, 1, 1, h).strftime('%I%p') for h in (0, 1, 11, 12, 13, 23)])
y = D(2024, 7, 1, 12, tzinfo=cet)
print(y, repr(y), y.utcoffset(), y.tzname(), y.dst(), y.astimezone(utc), y.astimezone(m5))
print(y.timestamp(), y == y.astimezone(utc), hash(y) == hash(y.astimezone(utc)), y - y.astimezone(m5))
print(y.strftime('%z %Z %:z'), y.utctimetuple(), y.timetz(), y.time(), y.isoformat())
print(D(2020, 1, 1, tzinfo=m5), D.combine(date(2020, 1, 2), time(3, 4)))
print(D.combine(date(2020, 1, 2), time(3, tzinfo=utc)))
print(D.combine(date(2020, 1, 2), time(3), tzinfo=utc), y + T(1), y.replace(tzinfo=None))
print(y > D(2024, 7, 1, 11, 30, tzinfo=utc))
error(lambda: x < y)
error(lambda: x - y)
error(lambda: x == y)
error(lambda: x < date(2020, 1, 1))
error(lambda: x < 1)
error(lambda: x + 1)
error(lambda: x - 1)
error(D, 2020, 1)
error(D, 2020, 1, 1, 24)
error(D, 2020, 1, 1, tzinfo=1)
error(lambda: D.max + T(1))
error(x.isoformat, timespec='q')
error(D.combine, 1, 2)
print(x == 1, x != date(2024, 2, 29))
for z in [utc, cet, m5, timezone(T(0)), timezone(T(0), 'X'), timezone(T(seconds=3661)), timezone.min, timezone.max]:
    print(z, repr(z), z.utcoffset(None), z.tzname(None), z.dst(None), z == utc, z is utc)
error(timezone, T(1))
error(timezone, 1)
error(timezone, T(0), 5)
print(dtm.UTC is utc, dtm.MINYEAR, dtm.MAXYEAR, {cet: 1}[timezone(T(hours=1))])
print(D.fromtimestamp(0, utc), D.fromtimestamp(1.5, tz=utc), D.fromtimestamp(-1.25, utc))
print(D.fromtimestamp(1000000000.0, cet), D.fromtimestamp(1700000000.123456, utc))
print(D(1970, 1, 1, tzinfo=utc).timestamp(), D(2020, 1, 1, 0, 0, 0, 500000, tzinfo=utc).timestamp())
for s in ['2020-01-02', '2020-01-02T03', '2020-01-02 03:04', '2020-01-02T03:04:05', '20200102T030405', '2020-01-02T03:04:05.123', '2020-01-02T03:04:05.1234567', '2020-01-02T03:04:05Z', '2020-01-02T03:04:05+02:00', '2020-01-02x03:04', '2020-W01-3T03:04', '2020-01-02T03:04:05-00:30', '2020-01-02T', '2020-01-02T3', '2020-01-02T25:00', '2020-01-02T03:04:05+', 'x', '2020-01-02T03:04+0200', '2020-01-02T24:00', '2020-02-30T01:00']:
    error(D.fromisoformat, s)
for s, f in [('2020-01-02 03:04:05', '%Y-%m-%d %H:%M:%S'), ('1/2/20', '%d/%m/%y'), ('1/2/99', '%d/%m/%y'), ('Jan 5 2020', '%b %d %Y'), ('january 5, 2020', '%B %d, %Y'), ('3 PM', '%I %p'), ('12 am', '%I %p'), ('12:30 PM', '%I:%M %p'), ('5.25', '%S.%f'), ('2020 060', '%Y %j'), ('2020-01-02T03:04:05+0130', '%Y-%m-%dT%H:%M:%S%z'), ('03:04 -01:30', '%H:%M %z'), ('03 Z', '%H %z'), ('03 UTC', '%H %Z'), ('03 UTC +0000', '%H %Z %z'), ('Mon 2020 10', '%a %Y %W'), ('Sunday 2020 10', '%A %Y %U'), ('0 2020 10', '%w %Y %W'), ('2020 53 5', '%G %V %u'), ('Thu Jan  2 03:04:05 2020', '%c'), ('01/02/20 03:04:05', '%x %X'), ('100%', '%H0%%'), ('a.b 5', 'a.b %d'), ('a  5', 'a %d'), ('20200102', '%Y%m%d'), ('111', '%m%d'), ('2020', '%Y'), ('', ''), ('x', '%Y'), ('2020x', '%Y'), ('2020-13', '%Y-%m'), ('1', '%q'), ('1', '%'), ('30 2 2020', '%d %m %Y'), ('29 2', '%d %m'), ('2020 5', '%Y %V'), ('5', '%V'), ('2020', '%G'), ('61', '%S'), ('25', '%H'), ('a', 'b'), ('2020 01', '%G %j')]:
    error(D.strptime, s, f)
error(D.strptime, 1, 'a')
error(D.strptime, 'a', 1)
class E(date):

    def age(self, other):
        return other.year - self.year
e = E(2000, 1, 2)
print(e, repr(e), e.age(date(2024, 1, 1)), type(e + T(1)).__name__, type(e.replace(day=3)).__name__)
print(e == date(2000, 1, 2), type(E.fromisoformat('2020-01-01')).__name__)
class Z(tzinfo):

    def utcoffset(self, dt):
        return T(hours=2 if dt and 3 < dt.month < 11 else 1)

    def dst(self, dt):
        return T(hours=1 if dt and 3 < dt.month < 11 else 0)

    def tzname(self, dt):
        return 'S' if self.dst(dt) else 'W'
z = Z()
print(D(2024, 7, 1, 12, tzinfo=z), D(2024, 1, 1, 12, tzinfo=z).tzname())
print(D(2024, 7, 1, 12, tzinfo=utc).astimezone(z), D(2024, 1, 1, 12, tzinfo=utc).astimezone(z))
print(D(2024, 7, 1, tzinfo=z).timetuple().tm_isdst)
error(tzinfo().utcoffset, None)
print(D.now(utc).tzinfo)
print(json.dumps({'d': x}, default=str), sorted([D(2020, 1, 2), D(2020, 1, 1)]))
print((date(2024, 12, 25) - date(2024, 12, 1)).days)
