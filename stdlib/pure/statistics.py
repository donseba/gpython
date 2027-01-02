# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The statistics module. The sums are exact, and are written in Go.

from math import exp as _exp, log as _log, sqrt as _sqrt, pi as _pi, tau as _tau, erf as _erf, fabs as _fabs
from math import fsum as _fsum
from random import random as _random, seed as _seed
from collections import namedtuple as _namedtuple


class StatisticsError(ValueError):
    """There is not enough data, or it can not be used"""


def _data(data, name, least=1):
    values = list(data)
    if len(values) < least:
        if least == 1:
            raise StatisticsError("%s requires at least one data point" % name)
        raise StatisticsError("%s requires at least %s data points" % (name, {2: "two"}[least]))
    return values


def mean(data):
    """mean(data) -> the average"""
    values = _data(data, "mean")
    return _mean(values)


def fmean(data, weights=None):
    """fmean(data, weights=None) -> the average, as a float"""
    values = [float(value) for value in data]
    if weights is None:
        if not values:
            raise StatisticsError("fmean requires at least one data point")
        return _fsum(values) / len(values)
    weights = [float(weight) for weight in weights]
    if len(values) != len(weights):
        raise StatisticsError("data and weights must be the same length")
    total = _fsum(weights)
    if not total:
        raise StatisticsError("sum of weights must be non-zero")
    return _fsum([value * weight for value, weight in zip(values, weights)]) / total


def geometric_mean(data):
    """geometric_mean(data) -> the average of numbers that are multiplied, such as growth"""
    values = list(data)
    for value in values:
        if value <= 0:
            raise StatisticsError("geometric mean requires a non-empty dataset containing positive numbers")
    if not values:
        raise StatisticsError("geometric mean requires a non-empty dataset containing positive numbers")
    return _exp(fmean([_log(value) for value in values]))


def harmonic_mean(data, weights=None):
    """harmonic_mean(data, weights=None) -> the average of speeds and other rates"""
    values = list(data)
    if not values:
        raise StatisticsError("harmonic_mean requires at least one data point")
    if weights is None:
        if len(values) == 1:
            if values[0] < 0:
                raise StatisticsError("harmonic mean does not support negative values")
            return values[0]
        weights = [1] * len(values)
    else:
        weights = list(weights)
        if len(weights) != len(values):
            raise StatisticsError("Number of weights does not match data size")
    for value in values + weights:
        if value < 0:
            raise StatisticsError("harmonic mean does not support negative values")
    if 0 in values:
        return 0
    if not any(weights):
        raise StatisticsError("Weighted sum must be positive")
    return _harmonic(values, weights)


def median(data):
    """median(data) -> the middle value, or the average of the two middle values"""
    values = sorted(data)
    n = len(values)
    if n == 0:
        raise StatisticsError("no median for empty data")
    if n % 2 == 1:
        return values[n // 2]
    return (values[n // 2 - 1] + values[n // 2]) / 2


def median_low(data):
    """median_low(data) -> the middle value, or the smallest one of the two"""
    values = sorted(data)
    if not values:
        raise StatisticsError("no median for empty data")
    return values[(len(values) - 1) // 2]


def median_high(data):
    """median_high(data) -> the middle value, or the largest one of the two"""
    values = sorted(data)
    if not values:
        raise StatisticsError("no median for empty data")
    return values[len(values) // 2]


def median_grouped(data, interval=1.0):
    """median_grouped(data, interval=1) -> the median of values that are the middle of a group"""
    values = sorted(data)
    n = len(values)
    if not n:
        raise StatisticsError("no median for empty data")
    x = values[n // 2]
    below = len([value for value in values if value < x])
    same = values.count(x)
    return float(x) - float(interval) / 2.0 + float(interval) * (n / 2 - below) / same


def _counts(data):
    counts = {}
    for value in data:
        counts[value] = counts.get(value, 0) + 1
    return counts


def mode(data):
    """mode(data) -> the value that is there most often"""
    counts = _counts(data)
    if not counts:
        raise StatisticsError("no mode for empty data")
    return max(counts, key=counts.get)


def multimode(data):
    """multimode(data) -> a list of the values that are there most often"""
    counts = _counts(data)
    most = max(counts.values(), default=0)
    return [value for value, count in counts.items() if count == most]


def quantiles(data, *, n=4, method="exclusive"):
    """quantiles(data, *, n=4, method='exclusive') -> the values that divide the data in n equal parts"""
    if n < 1:
        raise StatisticsError("n must be at least 1")
    values = sorted(data)
    size = len(values)
    if size < 2:
        raise StatisticsError("must have at least two data points")
    if method == "inclusive":
        m = size - 1
        result = []
        for i in range(1, n):
            j, delta = divmod(i * m, n)
            result.append((values[j] * (n - delta) + values[j + 1] * delta) / n)
        return result
    if method == "exclusive":
        m = size + 1
        result = []
        for i in range(1, n):
            j = i * m // n
            j = 1 if j < 1 else size - 1 if j > size - 1 else j
            delta = i * m - j * n
            result.append((values[j - 1] * (n - delta) + values[j] * delta) / n)
        return result
    raise ValueError("Unknown method: %r" % (method,))


def variance(data, xbar=None):
    """variance(data, xbar=None) -> the variance of a part of the values"""
    return _variance(_data(data, "variance", 2), xbar, 1, False)


def pvariance(data, mu=None):
    """pvariance(data, mu=None) -> the variance of all values"""
    return _variance(_data(data, "pvariance"), mu, 0, False)


def stdev(data, xbar=None):
    """stdev(data, xbar=None) -> the standard deviation of a part of the values"""
    return _variance(_data(data, "stdev", 2), xbar, 1, True)


def pstdev(data, mu=None):
    """pstdev(data, mu=None) -> the standard deviation of all values"""
    return _variance(_data(data, "pstdev"), mu, 0, True)


def _pairs(x, y, name, proportional=False):
    x, y = list(x), list(y)
    if len(x) != len(y):
        raise StatisticsError("%s requires that both inputs have same number of data points" % name)
    if len(x) < 2:
        raise StatisticsError("%s requires at least two data points" % name)
    if not proportional:
        mean_x, mean_y = _fsum(x) / len(x), _fsum(y) / len(y)
        x = [value - mean_x for value in x]
        y = [value - mean_y for value in y]
    return x, y


def covariance(x, y):
    """covariance(x, y) -> how much x and y change together"""
    x, y = _pairs(x, y, "covariance")
    return _sumprod(x, y) / (len(x) - 1)


def _ranks(data):
    order = sorted(range(len(data)), key=data.__getitem__)
    result = [0.0] * len(data)
    i = 0
    while i < len(order):
        j = i
        while j + 1 < len(order) and data[order[j + 1]] == data[order[i]]:
            j += 1
        for k in range(i, j + 1):
            result[order[k]] = (i + j) / 2 + 1
        i = j + 1
    return result


def correlation(x, y, *, method="linear"):
    """correlation(x, y) -> a number from -1 to 1, how strongly x and y change together"""
    if method not in ("linear", "ranked"):
        raise ValueError("Unknown method: %r" % (method,))
    if method == "ranked":
        x, y = _ranks(list(x)), _ranks(list(y))
    x, y = _pairs(x, y, "correlation")
    both, xx, yy = _sumprod(x, y), _sumprod(x, x), _sumprod(y, y)
    if not xx * yy:
        raise StatisticsError("at least one of the inputs is constant")
    return both / _sqrt(xx * yy)


LinearRegression = _namedtuple("LinearRegression", ("slope", "intercept"), module="statistics")


def linear_regression(x, y, *, proportional=False):
    """linear_regression(x, y) -> the slope and intercept of the line that is closest to the points"""
    x, y = list(x), list(y)
    a, b = _pairs(x, y, "linear regression", proportional)
    xx = _sumprod(a, a)
    if not xx:
        raise StatisticsError("x is constant")
    slope = _sumprod(a, b) / xx
    intercept = 0.0 if proportional else _fsum(y) / len(y) - slope * (_fsum(x) / len(x))
    return LinearRegression(slope=slope, intercept=intercept)


class NormalDist:
    """NormalDist(mu=0.0, sigma=1.0) -> a normal distribution"""

    def __init__(self, mu=0.0, sigma=1.0):
        if sigma < 0.0:
            raise StatisticsError("sigma must be non-negative")
        self._mu = float(mu)
        self._sigma = float(sigma)

    @classmethod
    def from_samples(cls, data):
        values = list(data)
        return cls(fmean(values), stdev(values))

    def samples(self, n, *, seed=None):
        if seed is not None:
            _seed(seed)
        return [self.inv_cdf(_random() or 0.5) for _ in range(n)]

    def pdf(self, x):
        variance = self._sigma * self._sigma
        if not variance:
            raise StatisticsError("pdf() not defined when sigma is zero")
        diff = x - self._mu
        return _exp(diff * diff / (-2.0 * variance)) / _sqrt(_tau * variance)

    def cdf(self, x):
        if not self._sigma:
            raise StatisticsError("cdf() not defined when sigma is zero")
        return 0.5 * (1.0 + _erf((x - self._mu) / (self._sigma * 1.4142135623730951)))

    def inv_cdf(self, p):
        if p <= 0.0 or p >= 1.0:
            raise StatisticsError("p must be in the range 0.0 < p < 1.0")
        return self._mu + _inverse_normal(p) * self._sigma

    def quantiles(self, n=4): return [self.inv_cdf(i / n) for i in range(1, n)]

    def overlap(self, other):
        if not isinstance(other, NormalDist):
            raise TypeError("Expected another NormalDist instance")
        X, Y = self, other
        if (Y._sigma, Y._mu) < (X._sigma, X._mu):
            X, Y = Y, X
        x_var, y_var = X.variance, Y.variance
        if not x_var or not y_var:
            raise StatisticsError("overlap() not defined when sigma is zero")
        dv = y_var - x_var
        dm = _fabs(Y._mu - X._mu)
        if not dv:
            return 1.0 - _erf(dm / (2.0 * X._sigma * 1.4142135623730951))
        a = X._mu * y_var - Y._mu * x_var
        b = X._sigma * Y._sigma * _sqrt(dm * dm + dv * _log(y_var / x_var))
        x1, x2 = (a + b) / dv, (a - b) / dv
        return 1.0 - (_fabs(Y.cdf(x1) - X.cdf(x1)) + _fabs(Y.cdf(x2) - X.cdf(x2)))

    def zscore(self, x):
        if not self._sigma:
            raise StatisticsError("zscore() not defined when sigma is zero")
        return (x - self._mu) / self._sigma

    @property
    def mean(self): return self._mu

    @property
    def median(self): return self._mu

    @property
    def mode(self): return self._mu

    @property
    def stdev(self): return self._sigma

    @property
    def variance(self): return self._sigma * self._sigma

    def __add__(self, other):
        if isinstance(other, NormalDist):
            return NormalDist(self._mu + other._mu, _sqrt(self._sigma ** 2 + other._sigma ** 2))
        return NormalDist(self._mu + other, self._sigma)

    def __sub__(self, other):
        if isinstance(other, NormalDist):
            return NormalDist(self._mu - other._mu, _sqrt(self._sigma ** 2 + other._sigma ** 2))
        return NormalDist(self._mu - other, self._sigma)

    def __mul__(self, other): return NormalDist(self._mu * other, self._sigma * _fabs(other))
    def __truediv__(self, other): return NormalDist(self._mu / other, self._sigma / _fabs(other))
    def __pos__(self): return NormalDist(self._mu, self._sigma)
    def __neg__(self): return NormalDist(-self._mu, self._sigma)

    __radd__ = __add__
    __rmul__ = __mul__

    def __rsub__(self, other): return -(self - other)

    def __eq__(self, other):
        if not isinstance(other, NormalDist):
            return NotImplemented
        return self._mu == other._mu and self._sigma == other._sigma

    def __hash__(self): return hash((self._mu, self._sigma))
    def __repr__(self): return "NormalDist(mu=%r, sigma=%r)" % (self._mu, self._sigma)
