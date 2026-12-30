# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The datetime module. The current time and the local time zone come from Go, by _now and _local.

import re as _re
from collections import namedtuple as _namedtuple

MINYEAR = 1
MAXYEAR = 9999

_MONTHS = ["January", "February", "March", "April", "May", "June", "July", "August",
           "September", "October", "November", "December"]
_WEEKDAYS = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]

_DAY = 24 * 60 * 60                 # in seconds
_MILLION = 1000000                  # microseconds in a second
_EPOCH = 719163                     # the ordinal of 1970-01-01
_MAXORDINAL = 3652059               # the ordinal of 9999-12-31
_BEFORE_MONTH = [0, 0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334]


def _is_leap(year):
    return year % 4 == 0 and (year % 100 != 0 or year % 400 == 0)


def _days_in_month(year, month):
    if month == 2:
        return 29 if _is_leap(year) else 28
    return 30 if month in (4, 6, 9, 11) else 31


def _ordinal(year, month, day):
    # The number of the day, where 0001-01-01 is 1
    before = year - 1
    days = before * 365 + before // 4 - before // 100 + before // 400 + _BEFORE_MONTH[month] + day
    return days + 1 if month > 2 and _is_leap(year) else days


def _from_ordinal(n):
    if not 1 <= n <= _MAXORDINAL:
        raise OverflowError("date value out of range")
    year = (n - 1) * 400 // 146097 + 1
    # This can be one too much, near the end of a year
    while _ordinal(year, 1, 1) > n:
        year -= 1
    while year < MAXYEAR and _ordinal(year + 1, 1, 1) <= n:
        year += 1
    day = n - _ordinal(year, 1, 1) + 1
    month = min((day - 1) // 28 + 1, 12)
    while _ordinal(year, month, 1) > n:
        month -= 1
    return year, month, n - _ordinal(year, month, 1) + 1


def _iso_week1(year):
    # The ordinal of the monday of the first week, which is the week with january 4th
    day = _ordinal(year, 1, 4)
    return day - (day + 6) % 7


def _from_iso_week(year, week, day):
    if not MINYEAR <= year <= MAXYEAR:
        raise ValueError("Year is out of range: %d" % year)
    if not 1 <= week <= 53 or week == 53 and _iso_week1(year) + 52 * 7 >= _ordinal(year, 12, 29):
        raise ValueError("Invalid week: %d" % week)
    if not 1 <= day <= 7:
        raise ValueError("Invalid day: %d (range is [1, 7])" % day)
    return _from_ordinal(_iso_week1(year) + (week - 1) * 7 + day - 1)


def _int(value):
    if isinstance(value, int):
        return value
    if isinstance(value, (float, str)) or not hasattr(value, "__index__"):
        raise TypeError("'%s' object cannot be interpreted as an integer" % type(value).__name__)
    return value.__index__()


def _check_date(year, month, day):
    for i, (name, value) in enumerate((("year", year), ("month", month), ("day", day))):
        if value is None:
            raise TypeError("function missing required argument '%s' (pos %d)" % (name, i + 1))
    year, month, day = _int(year), _int(month), _int(day)
    if not MINYEAR <= year <= MAXYEAR:
        raise ValueError("year %d is out of range" % year)
    if not 1 <= month <= 12:
        raise ValueError("month must be in 1..12")
    if not 1 <= day <= _days_in_month(year, month):
        raise ValueError("day is out of range for month")
    return year, month, day


def _check_time(hour, minute, second, microsecond, tz, fold):
    hour, minute, second, microsecond = _int(hour), _int(minute), _int(second), _int(microsecond)
    if not 0 <= hour <= 23:
        raise ValueError("hour must be in 0..23")
    if not 0 <= minute <= 59:
        raise ValueError("minute must be in 0..59")
    if not 0 <= second <= 59:
        raise ValueError("second must be in 0..59")
    if not 0 <= microsecond <= 999999:
        raise ValueError("microsecond must be in 0..999999")
    if fold not in (0, 1):
        raise ValueError("fold must be either 0 or 1")
    if tz is not None and not isinstance(tz, tzinfo):
        raise TypeError("tzinfo argument must be None or of a tzinfo subclass, not type '%s'" % type(tz).__name__)
    return hour, minute, second, microsecond


def _name(value):
    cls = type(value)
    return "datetime." + cls.__qualname__ if cls.__module__ == "datetime" else cls.__qualname__


def _cannot_compare(a, b):
    raise TypeError("can't compare %s to %s" % (_name(a), _name(b)))


def _divide(a, b):
    # a / b, rounded to the nearest int, and to an even one when it is in the middle
    if b < 0:
        a, b = -a, -b
    result, rest = divmod(a, b)
    if 2 * rest > b or 2 * rest == b and result % 2:
        result += 1
    return result


def _ratio(value):
    # The int or float as a fraction
    if isinstance(value, int):
        return value, 1
    if value != value or value in (float("inf"), float("-inf")):
        raise (ValueError if value != value else OverflowError)(
            "cannot convert %s to integer ratio" % ("NaN" if value != value else "Infinity"))
    below = 1
    while value != int(value):
        value *= 2
        below *= 2
    return int(value), below


class timedelta:
    """timedelta(days=0, seconds=0, microseconds=0, milliseconds=0, minutes=0, hours=0, weeks=0)

    The time between two moments."""

    def __new__(cls, days=0, seconds=0, microseconds=0, milliseconds=0, minutes=0, hours=0, weeks=0):
        total, rest = 0, 0.0
        for name, value, size in (("days", days, _DAY * _MILLION), ("seconds", seconds, _MILLION),
                                  ("microseconds", microseconds, 1), ("milliseconds", milliseconds, 1000),
                                  ("minutes", minutes, 60 * _MILLION), ("hours", hours, 3600 * _MILLION),
                                  ("weeks", weeks, 7 * _DAY * _MILLION)):
            if isinstance(value, int):
                total += value * size
            elif isinstance(value, float):
                whole = int(value)
                total += whole * size
                rest += (value - whole) * size
            else:
                raise TypeError("unsupported type for timedelta %s component: %s" % (name, type(value).__name__))
        if rest:
            # Half a microsecond goes to an even number, together with the whole part
            whole = int(rest // 1)
            rest -= whole
            total += whole
            if rest > 0.5 or rest == 0.5 and total % 2:
                total += 1
        return cls._of(total)

    @classmethod
    def _of(cls, total):
        self = object.__new__(cls)
        days = total // (_DAY * _MILLION)
        if not -999999999 <= days <= 999999999:
            raise OverflowError("days=%d; must have magnitude <= 999999999" % days)
        self._total = total
        return self

    @property
    def days(self):
        return self._total // (_DAY * _MILLION)

    @property
    def seconds(self):
        return self._total // _MILLION % _DAY

    @property
    def microseconds(self):
        return self._total % _MILLION

    def total_seconds(self):
        """The time in seconds"""
        return self._total / _MILLION

    def __repr__(self):
        parts = []
        for name in ("days", "seconds", "microseconds"):
            value = getattr(self, name)
            if value:
                parts.append("%s=%d" % (name, value))
        return "%s(%s)" % (_name(self), ", ".join(parts) or "0")

    def __str__(self):
        minutes, second = divmod(self.seconds, 60)
        text = "%d:%02d:%02d" % (minutes // 60, minutes % 60, second)
        if self.days:
            text = "%d day%s, %s" % (self.days, "" if abs(self.days) == 1 else "s", text)
        if self.microseconds:
            text += ".%06d" % self.microseconds
        return text

    def __add__(self, other):
        return timedelta._of(self._total + other._total) if isinstance(other, timedelta) else NotImplemented

    __radd__ = __add__

    def __sub__(self, other):
        return timedelta._of(self._total - other._total) if isinstance(other, timedelta) else NotImplemented

    def __neg__(self):
        return timedelta._of(-self._total)

    def __pos__(self):
        return timedelta._of(self._total)

    def __abs__(self):
        return timedelta._of(abs(self._total))

    def __mul__(self, other):
        if not isinstance(other, (int, float)):
            return NotImplemented
        above, below = _ratio(other)
        return timedelta._of(_divide(self._total * above, below))

    __rmul__ = __mul__

    def __truediv__(self, other):
        if isinstance(other, timedelta):
            return self._total / other._total
        if not isinstance(other, (int, float)):
            return NotImplemented
        above, below = _ratio(other)
        return timedelta._of(_divide(self._total * below, above))

    def __floordiv__(self, other):
        if isinstance(other, timedelta):
            return self._total // other._total
        if not isinstance(other, int):
            return NotImplemented
        return timedelta._of(self._total // other)

    def __mod__(self, other):
        return timedelta._of(self._total % other._total) if isinstance(other, timedelta) else NotImplemented

    def __divmod__(self, other):
        return (self // other, self % other) if isinstance(other, timedelta) else NotImplemented

    def __eq__(self, other):
        return self._total == other._total if isinstance(other, timedelta) else NotImplemented

    def __ne__(self, other):
        return self._total != other._total if isinstance(other, timedelta) else NotImplemented

    def __lt__(self, other):
        return self._total < other._total if isinstance(other, timedelta) else NotImplemented

    def __le__(self, other):
        return self._total <= other._total if isinstance(other, timedelta) else NotImplemented

    def __gt__(self, other):
        return self._total > other._total if isinstance(other, timedelta) else NotImplemented

    def __ge__(self, other):
        return self._total >= other._total if isinstance(other, timedelta) else NotImplemented

    def __hash__(self):
        return hash(self._total)

    def __bool__(self):
        return self._total != 0


timedelta.min = timedelta(-999999999)
timedelta.max = timedelta(days=999999999, hours=23, minutes=59, seconds=59, microseconds=999999)
timedelta.resolution = timedelta(microseconds=1)


def _offset_text(offset, separator=":"):
    # An offset such as +01:00, with seconds only when it has these
    if offset is None:
        return ""
    total = abs(offset._total)
    minutes, second = divmod(total // _MILLION, 60)
    text = "%s%02d%s%02d" % ("-" if offset._total < 0 else "+", minutes // 60, separator, minutes % 60)
    if total % (60 * _MILLION):
        text += "%s%02d" % (separator, second)
        if total % _MILLION:
            text += ".%06d" % (total % _MILLION)
    return text


def _check_offset(name, offset):
    if offset is None:
        return None
    if not isinstance(offset, timedelta):
        raise TypeError("tzinfo.%s() must return None or a timedelta, not '%s'" % (name, type(offset).__name__))
    if abs(offset._total) >= _DAY * _MILLION:
        raise ValueError("offset must be a timedelta strictly between -timedelta(hours=24) and timedelta(hours=24).")
    return offset


class tzinfo:
    """The base class of time zones. A class for a time zone has to define utcoffset(), dst() and tzname()."""

    def tzname(self, dt):
        raise NotImplementedError("a tzinfo subclass must implement tzname()")

    def utcoffset(self, dt):
        raise NotImplementedError("a tzinfo subclass must implement utcoffset()")

    def dst(self, dt):
        raise NotImplementedError("a tzinfo subclass must implement dst()")

    def fromutc(self, dt):
        if not isinstance(dt, datetime):
            raise TypeError("fromutc: argument must be a datetime")
        if dt.tzinfo is not self:
            raise ValueError("fromutc: dt.tzinfo is not self")
        offset, dst = dt.utcoffset(), dt.dst()
        if offset is None or dst is None:
            raise ValueError("fromutc: non-None utcoffset() and dst() results required")
        # First to the standard time, and then to the summer time that is valid there
        dt += offset - dst
        return dt + dt.dst()


class timezone(tzinfo):
    """timezone(offset[, name]) -> a time zone with always the same offset"""

    def __new__(cls, offset, name=None):
        if not isinstance(offset, timedelta):
            raise TypeError("timezone() argument 1 must be datetime.timedelta, not %s" % type(offset).__name__)
        if name is not None and not isinstance(name, str):
            raise TypeError("timezone() argument 2 must be str, not %s" % type(name).__name__)
        if abs(offset._total) >= _DAY * _MILLION:
            raise ValueError("offset must be a timedelta strictly between -timedelta(hours=24)"
                             " and timedelta(hours=24), not %r." % offset)
        if name is None and not offset and hasattr(timezone, "utc"):
            return timezone.utc
        self = object.__new__(cls)
        self._offset = offset
        self._name = name
        return self

    def _check(self, name, dt):
        if dt is not None and not isinstance(dt, datetime):
            raise TypeError("%s(dt) argument must be a datetime instance or None, not %s" % (name, type(dt).__name__))

    def utcoffset(self, dt):
        self._check("utcoffset", dt)
        return self._offset

    def dst(self, dt):
        self._check("dst", dt)
        return None

    def tzname(self, dt):
        self._check("tzname", dt)
        if self._name is not None:
            return self._name
        return "UTC" + _offset_text(self._offset) if self._offset else "UTC"

    def fromutc(self, dt):
        if not isinstance(dt, datetime):
            raise TypeError("fromutc: argument must be a datetime instance, not %s" % type(dt).__name__)
        if dt.tzinfo is not self:
            raise ValueError("fromutc: dt.tzinfo is not self")
        return dt + self._offset

    def __repr__(self):
        if self is timezone.utc:
            return "datetime.timezone.utc"
        if self._name is None:
            return "%s(%r)" % (_name(self), self._offset)
        return "%s(%r, %r)" % (_name(self), self._offset, self._name)

    def __str__(self):
        return self.tzname(None)

    def __eq__(self, other):
        return self._offset == other._offset if isinstance(other, timezone) else NotImplemented

    def __hash__(self):
        return hash(self._offset)


timezone.utc = UTC = timezone(timedelta(0))
timezone.min = timezone(-timedelta(hours=23, minutes=59))
timezone.max = timezone(timedelta(hours=23, minutes=59))


_struct = _namedtuple("struct_time", ["tm_year", "tm_mon", "tm_mday", "tm_hour", "tm_min", "tm_sec",
                                      "tm_wday", "tm_yday", "tm_isdst"], module="time")
_IsoCalendar = _namedtuple("IsoCalendarDate", ["year", "week", "weekday"], module="datetime")


class struct_time(_struct):
    def __repr__(self):
        return "time." + super().__repr__()


class IsoCalendarDate(_IsoCalendar):
    def __repr__(self):
        return "datetime." + super().__repr__()


def _strftime(value, format, day, clock):
    # Write the format. day is a date, and clock a time or datetime.
    if not isinstance(format, str):
        raise TypeError("strftime() argument 1 must be str, not %s" % type(format).__name__)
    parts = format.split("%")
    out = [parts[0]]
    i = 1
    while i < len(parts):
        part = parts[i]
        i += 1
        if not part:
            # %% is one %, and what follows it is text
            out.append("%")
            if i < len(parts):
                out.append(parts[i])
                i += 1
            continue
        size = 1
        if len(part) > 1 and (part[0] == "-" or part[:2] == ":z"):
            size = 2
        text = _directive(value, part[size - 1], day, clock)
        if text is None:
            out.append("%" + part)
            continue
        if part[0] == "-":
            text = text.lstrip("0 ") or "0"
        elif part[0] == ":":
            text = _offset_text(value.utcoffset()) if hasattr(value, "utcoffset") else ""
        out.append(text)
        out.append(part[size:])
    return "".join(out)


def _directive(value, c, day, clock):
    weekday = day.weekday()
    if c == "Y":
        return "%04d" % day.year
    if c == "m":
        return "%02d" % day.month
    if c == "d":
        return "%02d" % day.day
    if c == "H":
        return "%02d" % clock.hour
    if c == "M":
        return "%02d" % clock.minute
    if c == "S":
        return "%02d" % clock.second
    if c == "f":
        return "%06d" % clock.microsecond
    if c == "y":
        return "%02d" % (day.year % 100)
    if c == "a":
        return _WEEKDAYS[weekday][:3]
    if c == "A":
        return _WEEKDAYS[weekday]
    if c in "bh":
        return _MONTHS[day.month - 1][:3]
    if c == "B":
        return _MONTHS[day.month - 1]
    if c == "e":
        return "%2d" % day.day
    if c == "I":
        return "%02d" % (clock.hour % 12 or 12)
    if c == "p":
        return "AM" if clock.hour < 12 else "PM"
    if c == "z":
        return _offset_text(value.utcoffset(), "") if hasattr(value, "utcoffset") else ""
    if c == "Z":
        return (value.tzname() or "") if hasattr(value, "tzname") else ""
    if c == "w":
        return str((weekday + 1) % 7)
    if c == "u":
        return str(weekday + 1)
    yday = _ordinal(day.year, day.month, day.day) - _ordinal(day.year, 1, 1)
    if c == "j":
        return "%03d" % (yday + 1)
    if c == "U":
        return "%02d" % ((yday + 7 - (weekday + 1) % 7) // 7)
    if c == "W":
        return "%02d" % ((yday + 7 - weekday) // 7)
    if c == "G":
        return "%04d" % day.isocalendar()[0]
    if c == "V":
        return "%02d" % day.isocalendar()[1]
    if c == "C":
        return "%02d" % (day.year // 100)
    if c == "n":
        return "\n"
    if c == "t":
        return "\t"
    if c in _COMPOSITES:
        return _strftime(value, _COMPOSITES[c], day, clock)
    return None


_COMPOSITES = {
    "c": "%a %b %e %H:%M:%S %Y",
    "x": "%m/%d/%y",
    "X": "%H:%M:%S",
    "D": "%m/%d/%y",
    "F": "%Y-%m-%d",
    "R": "%H:%M",
    "r": "%I:%M:%S %p",
    "T": "%H:%M:%S",
}


class date:
    """date(year, month, day)"""

    def __new__(cls, year=None, month=None, day=None):
        year, month, day = _check_date(year, month, day)
        self = object.__new__(cls)
        self._year, self._month, self._day = year, month, day
        return self

    @classmethod
    def today(cls):
        """The date of now"""
        return cls.fromtimestamp(_now() / _MILLION)

    @classmethod
    def fromtimestamp(cls, timestamp):
        """The local date of a number of seconds since 1970"""
        seconds = timestamp // 1
        return cls(*_from_ordinal(_EPOCH + int(seconds + _local(int(seconds))[0]) // _DAY))

    @classmethod
    def fromordinal(cls, n):
        """The date of a number of days, where 0001-01-01 is 1"""
        n = _int(n)
        if n < 1:
            raise ValueError("ordinal must be >= 1")
        if n > _MAXORDINAL:
            raise ValueError("year %d is out of range" % (n * 400 // 146097 + 1))
        return cls(*_from_ordinal(n))

    @classmethod
    def fromisoformat(cls, date_string):
        """The date of a text such as 2020-12-31"""
        if not isinstance(date_string, str):
            raise TypeError("fromisoformat: argument must be str")
        found = _ISO_DATE.fullmatch(date_string)
        if not found:
            raise ValueError("Invalid isoformat string: %r" % date_string)
        return cls(*_read_iso_date(found))

    @classmethod
    def fromisocalendar(cls, year, week, day):
        """The date of a year, week and weekday of ISO 8601"""
        return cls(*_from_iso_week(_int(year), _int(week), _int(day)))

    @property
    def year(self):
        return self._year

    @property
    def month(self):
        return self._month

    @property
    def day(self):
        return self._day

    def replace(self, year=None, month=None, day=None):
        """A copy with other values"""
        return type(self)(self._year if year is None else year, self._month if month is None else month,
                          self._day if day is None else day)

    def toordinal(self):
        return _ordinal(self._year, self._month, self._day)

    def weekday(self):
        """The day of the week, where monday is 0"""
        return (_ordinal(self._year, self._month, self._day) + 6) % 7

    def isoweekday(self):
        """The day of the week, where monday is 1"""
        return self.weekday() + 1

    def isocalendar(self):
        """The year, week and weekday of ISO 8601"""
        n = _ordinal(self._year, self._month, self._day)
        year = self._year
        if n < _iso_week1(year):
            year -= 1
        elif year < MAXYEAR and n >= _iso_week1(year + 1) or year == MAXYEAR and n >= _iso_week1(year) + 52 * 7:
            year += 1
        first = _iso_week1(year)
        return IsoCalendarDate(year, (n - first) // 7 + 1, (n - first) % 7 + 1)

    def isoformat(self):
        return "%04d-%02d-%02d" % (self._year, self._month, self._day)

    def __str__(self):
        return self.isoformat()

    def __repr__(self):
        return "%s(%d, %d, %d)" % (_name(self), self._year, self._month, self._day)

    def ctime(self):
        return _strftime(self, "%a %b %e %H:%M:%S %Y", self, _MIDNIGHT)

    def strftime(self, format):
        """The date in a format such as %d-%m-%Y"""
        return _strftime(self, format, self, _MIDNIGHT)

    def __format__(self, format):
        return self.strftime(format) if format else str(self)

    def _struct(self, hour=0, minute=0, second=0, dst=-1):
        n = _ordinal(self._year, self._month, self._day)
        return struct_time(self._year, self._month, self._day, hour, minute, second, (n + 6) % 7,
                           n - _ordinal(self._year, 1, 1) + 1, dst)

    def timetuple(self):
        return self._struct()

    def _compare(self, other):
        # The difference, or NotImplemented when other is not a date
        if not isinstance(other, date):
            return NotImplemented
        if isinstance(other, datetime):
            _cannot_compare(other, self)
        return self.toordinal() - other.toordinal()

    def __eq__(self, other):
        if not isinstance(other, date):
            return NotImplemented
        return not isinstance(other, datetime) and self.toordinal() == other.toordinal()

    def __ne__(self, other):
        return NotImplemented if not isinstance(other, date) else not self == other

    def __lt__(self, other):
        difference = self._compare(other)
        return difference if difference is NotImplemented else difference < 0

    def __le__(self, other):
        difference = self._compare(other)
        return difference if difference is NotImplemented else difference <= 0

    def __gt__(self, other):
        difference = self._compare(other)
        return difference if difference is NotImplemented else difference > 0

    def __ge__(self, other):
        difference = self._compare(other)
        return difference if difference is NotImplemented else difference >= 0

    def __hash__(self):
        return hash((self._year, self._month, self._day))

    def __add__(self, other):
        if not isinstance(other, timedelta):
            return NotImplemented
        return type(self)(*_from_ordinal(self.toordinal() + other.days))

    __radd__ = __add__

    def __sub__(self, other):
        if isinstance(other, timedelta):
            return self + timedelta(-other.days)
        if isinstance(other, date) and not isinstance(other, datetime):
            return timedelta(self.toordinal() - other.toordinal())
        return NotImplemented


date.min = date(1, 1, 1)
date.max = date(9999, 12, 31)
date.resolution = timedelta(1)


def _clock_text(value, timespec):
    # The hour, minute and so on as text
    if timespec == "auto":
        timespec = "microseconds" if value._microsecond else "seconds"
    text = "%02d" % value._hour
    if timespec == "hours":
        return text
    text += ":%02d" % value._minute
    if timespec == "minutes":
        return text
    text += ":%02d" % value._second
    if timespec == "seconds":
        return text
    if timespec == "milliseconds":
        return text + ".%03d" % (value._microsecond // 1000)
    if timespec == "microseconds":
        return text + ".%06d" % value._microsecond
    raise ValueError("Unknown timespec value")


def _clock_repr(value):
    # The last arguments in a repr
    parts = [value._hour, value._minute]
    if value._second or value._microsecond:
        parts.append(value._second)
    if value._microsecond:
        parts.append(value._microsecond)
    text = ", ".join([str(part) for part in parts])
    if value._tzinfo is not None:
        text += ", tzinfo=%r" % value._tzinfo
    if value._fold:
        text += ", fold=1"
    return text


_KEEP = object()        # for replace(), where None is a time zone


class time:
    """time(hour=0, minute=0, second=0, microsecond=0, tzinfo=None, *, fold=0)"""

    def __new__(cls, hour=0, minute=0, second=0, microsecond=0, tzinfo=None, *, fold=0):
        hour, minute, second, microsecond = _check_time(hour, minute, second, microsecond, tzinfo, fold)
        self = object.__new__(cls)
        self._hour, self._minute, self._second, self._microsecond = hour, minute, second, microsecond
        self._tzinfo, self._fold = tzinfo, fold
        return self

    @classmethod
    def fromisoformat(cls, time_string):
        """The time of a text such as 12:30:00"""
        if not isinstance(time_string, str):
            raise TypeError("fromisoformat: argument must be str")
        found = _ISO_TIME.fullmatch(time_string)
        if not found:
            raise ValueError("Invalid isoformat string: %r" % time_string)
        return cls(*_read_iso_time(found))

    @property
    def hour(self):
        return self._hour

    @property
    def minute(self):
        return self._minute

    @property
    def second(self):
        return self._second

    @property
    def microsecond(self):
        return self._microsecond

    @property
    def tzinfo(self):
        return self._tzinfo

    @property
    def fold(self):
        return self._fold

    def replace(self, hour=None, minute=None, second=None, microsecond=None, tzinfo=_KEEP, *, fold=None):
        """A copy with other values"""
        return type(self)(self._hour if hour is None else hour, self._minute if minute is None else minute,
                          self._second if second is None else second,
                          self._microsecond if microsecond is None else microsecond,
                          self._tzinfo if tzinfo is _KEEP else tzinfo, fold=self._fold if fold is None else fold)

    def utcoffset(self):
        return None if self._tzinfo is None else _check_offset("utcoffset", self._tzinfo.utcoffset(None))

    def dst(self):
        return None if self._tzinfo is None else _check_offset("dst", self._tzinfo.dst(None))

    def tzname(self):
        return None if self._tzinfo is None else self._tzinfo.tzname(None)

    def isoformat(self, timespec="auto"):
        return _clock_text(self, timespec) + _offset_text(self.utcoffset())

    def __str__(self):
        return self.isoformat()

    def __repr__(self):
        return "%s(%s)" % (_name(self), _clock_repr(self))

    def strftime(self, format):
        """The time in a format such as %H:%M"""
        return _strftime(self, format, _FIRST_DAY, self)

    def __format__(self, format):
        return self.strftime(format) if format else str(self)

    def _total(self, offset):
        total = ((self._hour * 60 + self._minute) * 60 + self._second) * _MILLION + self._microsecond
        return total if offset is None else total - offset._total

    def _compare(self, other):
        if not isinstance(other, time):
            return NotImplemented
        a, b = self.utcoffset(), other.utcoffset()
        if (a is None) != (b is None):
            raise TypeError("can't compare offset-naive and offset-aware times")
        return self._total(a) - other._total(b)

    def __eq__(self, other):
        if not isinstance(other, time):
            return NotImplemented
        a, b = self.utcoffset(), other.utcoffset()
        return (a is None) == (b is None) and self._total(a) == other._total(b)

    def __ne__(self, other):
        return NotImplemented if not isinstance(other, time) else not self == other

    def __lt__(self, other):
        difference = self._compare(other)
        return difference if difference is NotImplemented else difference < 0

    def __le__(self, other):
        difference = self._compare(other)
        return difference if difference is NotImplemented else difference <= 0

    def __gt__(self, other):
        difference = self._compare(other)
        return difference if difference is NotImplemented else difference > 0

    def __ge__(self, other):
        difference = self._compare(other)
        return difference if difference is NotImplemented else difference >= 0

    def __hash__(self):
        return hash(self._total(self.utcoffset()))


time.min = time(0, 0)
time.max = time(23, 59, 59, 999999)
time.resolution = timedelta(microseconds=1)
_MIDNIGHT = time()
_FIRST_DAY = date(1900, 1, 1)
_time = time            # datetime has a method with this name


class datetime(date):
    """datetime(year, month, day, hour=0, minute=0, second=0, microsecond=0, tzinfo=None, *, fold=0)"""

    def __new__(cls, year=None, month=None, day=None, hour=0, minute=0, second=0, microsecond=0, tzinfo=None, *, fold=0):
        year, month, day = _check_date(year, month, day)
        hour, minute, second, microsecond = _check_time(hour, minute, second, microsecond, tzinfo, fold)
        self = object.__new__(cls)
        self._year, self._month, self._day = year, month, day
        self._hour, self._minute, self._second, self._microsecond = hour, minute, second, microsecond
        self._tzinfo, self._fold = tzinfo, fold
        return self

    @classmethod
    def _of(cls, total, tz=None, fold=0):
        # total is in microseconds since 0001-01-01, minus one day
        days, rest = divmod(total, _DAY * _MILLION)
        year, month, day = _from_ordinal(days)
        seconds, microsecond = divmod(rest, _MILLION)
        minutes, second = divmod(seconds, 60)
        return cls(year, month, day, minutes // 60, minutes % 60, second, microsecond, tz, fold=fold)

    def _total(self):
        seconds = self.toordinal() * _DAY + (self._hour * 60 + self._minute) * 60 + self._second
        return seconds * _MILLION + self._microsecond

    @classmethod
    def _from_utc(cls, total, tz):
        # total is in microseconds since 1970
        epoch = _EPOCH * _DAY * _MILLION
        if tz is not None:
            if not isinstance(tz, tzinfo):
                raise TypeError("tzinfo argument must be None or of a tzinfo subclass, not type '%s'" % type(tz).__name__)
            return tz.fromutc(cls._of(epoch + total, tz))
        seconds = total // _MILLION
        offset, before = _local(seconds)[0], _local(seconds - _DAY)[0]
        # After the end of the summer time, the same hour comes for the second time
        fold = int(before > offset and _local(seconds + offset - before)[0] == before)
        return cls._of(epoch + total + offset * _MILLION, None, fold)

    @classmethod
    def now(cls, tz=None):
        """The date and time of now, in the local time zone or in tz"""
        return cls._from_utc(_now(), tz)

    @classmethod
    def today(cls):
        return cls._from_utc(_now(), None)

    @classmethod
    def utcnow(cls):
        return cls._of(_EPOCH * _DAY * _MILLION + _now())

    @classmethod
    def fromtimestamp(cls, timestamp, tz=None):
        """The date and time of a number of seconds since 1970"""
        above, below = _ratio(timestamp)
        return cls._from_utc(_divide(above * _MILLION, below), tz)

    @classmethod
    def utcfromtimestamp(cls, timestamp):
        above, below = _ratio(timestamp)
        return cls._of(_EPOCH * _DAY * _MILLION + _divide(above * _MILLION, below))

    @classmethod
    def combine(cls, date, time, tzinfo=_KEEP):
        """The datetime of a date and a time"""
        if not isinstance(date, _date):
            raise TypeError("combine() argument 1 must be datetime.date, not %s" % type(date).__name__)
        if not isinstance(time, _time):
            raise TypeError("combine() argument 2 must be datetime.time, not %s" % type(time).__name__)
        return cls(date.year, date.month, date.day, time.hour, time.minute, time.second, time.microsecond,
                   time.tzinfo if tzinfo is _KEEP else tzinfo, fold=time.fold)

    @classmethod
    def fromisoformat(cls, date_string):
        """The datetime of a text such as 2020-12-31T12:30:00+01:00"""
        if not isinstance(date_string, str):
            raise TypeError("fromisoformat: argument must be str")
        found = _ISO_DATETIME.fullmatch(date_string)
        if not found:
            raise ValueError("Invalid isoformat string: %r" % date_string)
        clock = _read_iso_time(found) if found["hour"] else ()
        return cls(*_read_iso_date(found), *clock)

    @classmethod
    def strptime(cls, date_string, format):
        """The datetime of a text in a format such as %d-%m-%Y %H:%M"""
        for i, value in enumerate((date_string, format)):
            if not isinstance(value, str):
                raise TypeError("strptime() argument %d must be str, not %s" % (i + 1, type(value).__name__))
        return cls(*_strptime(date_string, format))

    @property
    def hour(self):
        return self._hour

    @property
    def minute(self):
        return self._minute

    @property
    def second(self):
        return self._second

    @property
    def microsecond(self):
        return self._microsecond

    @property
    def tzinfo(self):
        return self._tzinfo

    @property
    def fold(self):
        return self._fold

    def replace(self, year=None, month=None, day=None, hour=None, minute=None, second=None, microsecond=None,
                tzinfo=_KEEP, *, fold=None):
        """A copy with other values"""
        return type(self)(self._year if year is None else year, self._month if month is None else month,
                          self._day if day is None else day, self._hour if hour is None else hour,
                          self._minute if minute is None else minute, self._second if second is None else second,
                          self._microsecond if microsecond is None else microsecond,
                          self._tzinfo if tzinfo is _KEEP else tzinfo, fold=self._fold if fold is None else fold)

    def date(self):
        return _date(self._year, self._month, self._day)

    def time(self):
        return _time(self._hour, self._minute, self._second, self._microsecond, fold=self._fold)

    def timetz(self):
        return _time(self._hour, self._minute, self._second, self._microsecond, self._tzinfo, fold=self._fold)

    def utcoffset(self):
        return None if self._tzinfo is None else _check_offset("utcoffset", self._tzinfo.utcoffset(self))

    def dst(self):
        return None if self._tzinfo is None else _check_offset("dst", self._tzinfo.dst(self))

    def tzname(self):
        return None if self._tzinfo is None else self._tzinfo.tzname(self)

    def _utc_seconds(self):
        # The seconds since 1970 in UTC of a local time. A time in the hour that is skipped
        # when the summer time starts, or comes twice when it ends, depends on fold.
        local = self._total() // _MILLION - _EPOCH * _DAY
        before = _local(local - _DAY)[0]
        after = _local(local + _DAY)[0]
        options = [local - offset for offset in (before, after) if _local(local - offset)[0] == offset]
        if not options:
            return local - (after if self._fold else before)
        return options[-1 if self._fold else 0]

    def timestamp(self):
        """The number of seconds since 1970"""
        offset = self.utcoffset()
        if offset is None:
            return (self._utc_seconds() * _MILLION + self._microsecond) / _MILLION
        return (self._total() - offset._total - _EPOCH * _DAY * _MILLION) / _MILLION

    def astimezone(self, tz=None):
        """The same moment in another time zone"""
        offset = self.utcoffset()
        if offset is None:
            seconds = self._utc_seconds()
            total = (seconds + _EPOCH * _DAY) * _MILLION + self._microsecond
        else:
            total = self._total() - offset._total
            seconds = total // _MILLION - _EPOCH * _DAY
        if tz is None:
            local, name = _local(seconds)
            tz = timezone(timedelta(seconds=local), name)
        elif not isinstance(tz, tzinfo):
            raise TypeError("tzinfo argument must be None or of a tzinfo subclass, not type '%s'" % type(tz).__name__)
        if tz is self._tzinfo:
            return self
        return tz.fromutc(type(self)._of(total, tz))

    def isoformat(self, sep="T", timespec="auto"):
        return date.isoformat(self) + sep + _clock_text(self, timespec) + _offset_text(self.utcoffset())

    def __str__(self):
        return self.isoformat(" ")

    def __repr__(self):
        return "%s(%d, %d, %d, %s)" % (_name(self), self._year, self._month, self._day, _clock_repr(self))

    def ctime(self):
        return _strftime(self, "%a %b %e %H:%M:%S %Y", self, self)

    def strftime(self, format):
        """The date and time in a format such as %d-%m-%Y %H:%M"""
        return _strftime(self, format, self, self)

    def timetuple(self):
        dst = self.dst()
        return self._struct(self._hour, self._minute, self._second, -1 if dst is None else int(bool(dst)))

    def utctimetuple(self):
        offset = self.utcoffset()
        value = self if not offset else self.replace(tzinfo=None) - offset
        return value._struct(value._hour, value._minute, value._second, 0)

    def _difference(self, other, doing):
        # In microseconds
        a, b = self.utcoffset(), other.utcoffset()
        if (a is None) != (b is None):
            raise TypeError("can't %s offset-naive and offset-aware datetimes" % doing)
        difference = self._total() - other._total()
        return difference if a is None else difference - a._total + b._total

    def _compare(self, other):
        if isinstance(other, datetime):
            return self._difference(other, "compare")
        if isinstance(other, date):
            _cannot_compare(self, other)
        return NotImplemented

    def __eq__(self, other):
        if not isinstance(other, datetime):
            return False if isinstance(other, date) else NotImplemented
        if (self.utcoffset() is None) != (other.utcoffset() is None):
            return False
        return self._difference(other, "compare") == 0

    def __hash__(self):
        offset = self.utcoffset()
        return hash(self._total() if offset is None else self._total() - offset._total)

    def __add__(self, other):
        if not isinstance(other, timedelta):
            return NotImplemented
        return type(self)._of(self._total() + other._total, self._tzinfo)

    __radd__ = __add__

    def __sub__(self, other):
        if isinstance(other, timedelta):
            return self + -other
        if isinstance(other, datetime):
            return timedelta._of(self._difference(other, "subtract"))
        return NotImplemented


_date = date            # datetime has a method with this name
datetime.min = datetime(1, 1, 1)
datetime.max = datetime(9999, 12, 31, 23, 59, 59, 999999)
datetime.resolution = timedelta(microseconds=1)


_ISO_DATE_TEXT = r"(?P<year>\d{4})(?:-(?P<month>\d\d)-(?P<day>\d\d)|(?P<month2>\d\d)(?P<day2>\d\d)" \
                 r"|-W(?P<week>\d\d)(?:-(?P<weekday>\d))?|W(?P<week2>\d\d)(?P<weekday2>\d)?)"
_ISO_TIME_TEXT = r"(?P<hour>\d\d)(?:(?P<colon>:?)(?P<minute>\d\d)(?:(?P=colon)(?P<second>\d\d)(?:[.,](?P<fraction>\d+))?)?)?" \
                 r"(?P<zone>Z|(?P<sign>[+-])(?P<zhour>\d\d)(?:(?P<zcolon>:?)(?P<zminute>\d\d)" \
                 r"(?:(?P=zcolon)(?P<zsecond>\d\d)(?:[.,](?P<zfraction>\d+))?)?)?)?"
_ISO_DATE = _re.compile(_ISO_DATE_TEXT, _re.ASCII)
_ISO_TIME = _re.compile("T?" + _ISO_TIME_TEXT, _re.ASCII)
_ISO_DATETIME = _re.compile(_ISO_DATE_TEXT + "(?:." + _ISO_TIME_TEXT + ")?", _re.ASCII | _re.DOTALL)


def _read_iso_date(found):
    year = int(found["year"])
    week = found["week"] or found["week2"]
    if week:
        return _from_iso_week(year, int(week), int(found["weekday"] or found["weekday2"] or 1))
    return year, int(found["month"] or found["month2"]), int(found["day"] or found["day2"])


def _microseconds(fraction):
    return int(((fraction or "") + "000000")[:6])


def _read_iso_time(found):
    tz = None
    if found["zone"] == "Z":
        tz = timezone.utc
    elif found["zone"]:
        offset = timedelta(hours=int(found["zhour"]), minutes=int(found["zminute"] or 0),
                           seconds=int(found["zsecond"] or 0), microseconds=_microseconds(found["zfraction"]))
        tz = timezone(-offset if found["sign"] == "-" else offset)
    return (int(found["hour"]), int(found["minute"] or 0), int(found["second"] or 0),
            _microseconds(found["fraction"]), tz)


def _names(values):
    return "|".join(values)


# What strptime accepts for each directive
_PATTERNS = {
    "a": _names([name[:3] for name in _WEEKDAYS]),
    "A": _names(_WEEKDAYS),
    "b": _names([name[:3] for name in _MONTHS]),
    "B": _names(_MONTHS),
    "d": r"3[01]|[12]\d|0[1-9]|[1-9]| [1-9]",
    "f": r"[0-9]{1,6}",
    "G": r"\d{4}",
    "H": r"2[0-3]|[01]\d|\d",
    "I": r"1[0-2]|0[1-9]|[1-9]",
    "j": r"36[0-6]|3[0-5]\d|[12]\d\d|0[1-9]\d|00[1-9]|[1-9]\d|0[1-9]|[1-9]",
    "m": r"1[0-2]|0[1-9]|[1-9]",
    "M": r"[0-5]\d|\d",
    "p": "AM|PM",
    "S": r"6[01]|[0-5]\d|\d",
    "u": "[1-7]",
    "U": r"5[0-3]|[0-4]\d|\d",
    "V": r"5[0-3]|0[1-9]|[1-4]\d|\d",
    "w": "[0-6]",
    "W": r"5[0-3]|[0-4]\d|\d",
    "y": r"\d\d",
    "Y": r"\d{4}",
    "z": r"[+-]\d\d:?[0-5]\d(?::?[0-5]\d(?:\.\d{1,6})?)?|(?-i:Z)",
}


def _strptime_pattern(format):
    parts = format.split("%")
    out = [parts[0]]
    i = 1
    while i < len(parts):
        part = parts[i]
        i += 1
        if not part:
            if i == len(parts):
                raise ValueError("stray %% in format '%s'" % format)
            out.append("%" + parts[i])
            i += 1
            continue
        c = part[0]
        if c in "cxX":
            composite = _COMPOSITES[c].replace("%e", "%d")
            out.append(None)
            out.append(_strptime_pattern(composite))
        elif c == "Z":
            out.append(None)
            out.append("(?P<Z>%s)" % _names(["utc", "gmt"] + sorted(set([_re.escape(_local(day * 182 * _DAY)[1].lower())
                                                                         for day in (0, 1)]))))
        elif c in _PATTERNS:
            out.append(None)
            out.append("(?P<%s>%s)" % (c, _PATTERNS[c]))
        else:
            raise ValueError("'%s' is a bad directive in format '%s'" % (c, format))
        out.append(part[1:])
    text, raw = "", False
    for part in out:
        if part is None:
            raw = True
        elif raw:
            text += part
            raw = False
        else:
            text += _re.sub(r"\s+", r"\\s+", _re.sub(r"[\\.^$*+?(){}\[\]|]", r"\\\g<0>", part))
    return text


def _strptime(text, format):
    # The arguments for datetime()
    found = _re.match(_strptime_pattern(format), text, _re.IGNORECASE)
    if not found:
        raise ValueError("time data %r does not match format %r" % (text, format))
    if found.end() != len(text):
        raise ValueError("unconverted data remains: %s" % text[found.end():])
    values = found.groupdict()

    def number(name, default=None):
        return int(values[name]) if values.get(name) is not None else default

    year = number("Y")
    if year is None and "y" in values:
        year = number("y")
        year += 2000 if year < 69 else 1900
    month, day = number("m", 1), number("d", 1)
    for name, size in (("b", 3), ("B", None)):
        if name in values:
            names = [month[:size].lower() for month in _MONTHS]
            month = names.index(values[name].lower()) + 1

    weekday = None          # where monday is 0
    for name, size in (("a", 3), ("A", None)):
        if name in values:
            weekday = [day[:size].lower() for day in _WEEKDAYS].index(values[name].lower())
    if "w" in values:
        weekday = (number("w") + 6) % 7
    if "u" in values:
        weekday = number("u") - 1

    iso_year, iso_week, yday = number("G"), number("V"), number("j")
    if iso_year is not None:
        if yday is not None:
            raise ValueError("Day of the year directive '%j' is not compatible with ISO year directive '%G'. Use '%Y' instead.")
        if iso_week is None or weekday is None:
            raise ValueError("ISO year directive '%G' must be used with the ISO week directive '%V' and a weekday"
                             " directive ('%A', '%a', '%w', or '%u').")
    elif iso_week is not None:
        if year is None or weekday is None:
            raise ValueError("ISO week directive '%V' must be used with the ISO year directive '%G' and a weekday"
                             " directive ('%A', '%a', '%w', or '%u').")
        raise ValueError("ISO week directive '%V' is incompatible with the year directive '%Y'. Use the ISO year '%G' instead.")
    if year is None:
        year = 1900

    week, monday = number("U"), False
    if "W" in values:
        week, monday = number("W"), True
    if iso_year is not None:
        year, month, day = _from_iso_week(iso_year, iso_week, weekday + 1)
    elif yday is not None:
        year, month, day = _from_ordinal(_ordinal(year, 1, 1) + yday - 1)
    elif week is not None and weekday is not None:
        # The first week starts at the first monday, or sunday
        first = _ordinal(year, 1, 1)
        start = first + (7 - (first + (6 if monday else 0)) % 7) % 7
        year, month, day = _from_ordinal(start + (week - 1) * 7 + (weekday if monday else (weekday + 1) % 7))

    hour = number("H", 0)
    if "I" in values:
        hour = number("I") % 12
        if (values.get("p") or "").lower() == "pm":
            hour += 12
    tz = None
    zone = values.get("z")
    if zone == "Z":
        tz = timezone.utc
    elif zone:
        digits = zone[1:].replace(":", "")
        offset = timedelta(hours=int(digits[:2]), minutes=int(digits[2:4]), seconds=int(digits[4:6] or 0),
                           microseconds=_microseconds(digits[7:]))
        tz = timezone(-offset if zone[0] == "-" else offset, values.get("Z"))
    return year, month, day, hour, number("M", 0), number("S", 0), _microseconds(values.get("f")), tz
