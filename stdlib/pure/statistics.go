// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The exact sums of the statistics module

package pure

import (
	"math"
	"math/big"

	"github.com/donseba/gpython/py"
)

var statisticsMethods = []*py.Method{
	py.MustNewMethod("_mean", mean, 0, "_mean(values) -> the average"),
	py.MustNewMethod("_variance", variance, 0, "_variance(values, mean, freedom, root)"),
	py.MustNewMethod("_harmonic", harmonic, 0, "_harmonic(values, weights)"),
	py.MustNewMethod("_sumprod", sumProduct, 0, "_sumprod(x, y)"),
	py.MustNewMethod("_inverse_normal", inverseNormal, 0, "_inverse_normal(p)"),
}

// numbers are values as fractions. One of them can be infinite or not a number, then the
// result is rest.
type numbers struct {
	values  []*big.Rat
	integer bool // all of them are ints
	special bool
	rest    float64
}

func (n *numbers) add(v py.Object) error {
	r := new(big.Rat)
	switch x := py.Native(v).(type) {
	case py.Int:
		r.SetInt64(int64(x))
	case *py.BigInt:
		r.SetInt((*big.Int)(x))
	case py.Bool:
		if x {
			r.SetInt64(1)
		}
	case py.Float:
		n.integer = false
		if f := float64(x); math.IsInf(f, 0) || math.IsNaN(f) {
			n.special = true
			n.rest += f
		} else {
			r.SetFloat64(f)
		}
	default:
		return py.ExceptionNewf(py.TypeError, "can't convert type '%s' to numerator/denominator", v.Type().Name)
	}
	n.values = append(n.values, r)
	return nil
}

func newNumbers(v py.Object) (*numbers, error) {
	items, err := py.SequenceTuple(v)
	if err != nil {
		return nil, err
	}
	n := &numbers{integer: true}
	for _, item := range items {
		if err := n.add(item); err != nil {
			return nil, err
		}
	}
	return n, nil
}

// sum adds the fractions. It adds the numbers with the same denominator first, as adding
// fractions is slow.
func sum(values []*big.Rat) *big.Rat {
	parts := map[string]*big.Rat{}
	for _, v := range values {
		key := v.Denom().String()
		part, ok := parts[key]
		if !ok {
			part = new(big.Rat)
			parts[key] = part
		}
		num := new(big.Int)
		if part.Sign() != 0 {
			// The denominator of part can be smaller than that of v
			num.Mul(part.Num(), new(big.Int).Quo(v.Denom(), part.Denom()))
		}
		part.SetFrac(num.Add(num, v.Num()), v.Denom())
	}
	out := new(big.Rat)
	for _, part := range parts {
		out.Add(out, part)
	}
	return out
}

// result returns an int when the values were ints and the result is one as well.
func (n *numbers) result(r *big.Rat) py.Object {
	if n.integer && r.IsInt() {
		return (*py.BigInt)(new(big.Int).Set(r.Num())).MaybeInt()
	}
	f, _ := r.Float64()
	return py.Float(f)
}

func mean(self, values py.Object) (py.Object, error) {
	n, err := newNumbers(values)
	if err != nil {
		return nil, err
	}
	if n.special {
		return py.Float(n.rest), nil
	}
	total := sum(n.values)
	return n.result(total.Quo(total, new(big.Rat).SetInt64(int64(len(n.values))))), nil
}

func variance(self py.Object, args py.Tuple) (py.Object, error) {
	var values, average, freedom, root py.Object
	if err := py.UnpackTuple(args, nil, "_variance", 4, 4, &values, &average, &freedom, &root); err != nil {
		return nil, err
	}
	n, err := newNumbers(values)
	if err != nil {
		return nil, err
	}
	count := len(n.values)
	less, err := py.IndexInt(freedom)
	if err != nil {
		return nil, err
	}
	var middle *big.Rat
	if average != py.None {
		if err := n.add(average); err != nil {
			return nil, err
		}
		middle = n.values[count]
		n.values = n.values[:count]
	}
	if n.special {
		return py.Float(math.NaN()), nil
	}
	if middle == nil {
		middle = sum(n.values)
		middle.Quo(middle, new(big.Rat).SetInt64(int64(count)))
	}
	// The sum of (x - middle)**2 is that of x*x, less 2*middle*x, and middle*middle each
	squares := make([]*big.Rat, count)
	for i, v := range n.values {
		squares[i] = new(big.Rat).Mul(v, v)
	}
	total := sum(squares)
	twice := new(big.Rat).Mul(middle, sum(n.values))
	total.Sub(total, twice.Add(twice, twice))
	square := new(big.Rat).Mul(middle, middle)
	total.Add(total, square.Mul(square, new(big.Rat).SetInt64(int64(count))))
	total.Quo(total, new(big.Rat).SetInt64(int64(count-less)))
	if root == py.True {
		const precision = 300
		f := new(big.Float).SetPrec(precision).SetRat(total)
		out, _ := f.Sqrt(f).Float64()
		return py.Float(out), nil
	}
	return n.result(total), nil
}

func harmonic(self py.Object, args py.Tuple) (py.Object, error) {
	var values, weights py.Object
	if err := py.UnpackTuple(args, nil, "_harmonic", 2, 2, &values, &weights); err != nil {
		return nil, err
	}
	n, err := newNumbers(values)
	if err != nil {
		return nil, err
	}
	w, err := newNumbers(weights)
	if err != nil {
		return nil, err
	}
	if n.special || w.special {
		return py.Float(math.NaN()), nil
	}
	parts := make([]*big.Rat, len(n.values))
	for i, v := range n.values {
		parts[i] = new(big.Rat).Quo(w.values[i], v)
	}
	total := sum(w.values)
	out, _ := total.Quo(total, sum(parts)).Float64()
	return py.Float(out), nil
}

func sumProduct(self py.Object, args py.Tuple) (py.Object, error) {
	var a, b py.Object
	if err := py.UnpackTuple(args, nil, "_sumprod", 2, 2, &a, &b); err != nil {
		return nil, err
	}
	x, err := newNumbers(a)
	if err != nil {
		return nil, err
	}
	y, err := newNumbers(b)
	if err != nil {
		return nil, err
	}
	if x.special || y.special {
		return py.Float(x.rest * y.rest), nil
	}
	parts := make([]*big.Rat, min(len(x.values), len(y.values)))
	for i := range parts {
		parts[i] = new(big.Rat).Mul(x.values[i], y.values[i])
	}
	f, _ := sum(parts).Float64()
	return py.Float(f), nil
}

// inverseNormal is the algorithm AS241 of Michael Wichura.
func inverseNormal(self, value py.Object) (py.Object, error) {
	p, err := py.FloatAsFloat64(value)
	if err != nil {
		return nil, err
	}
	poly := func(r float64, c ...float64) float64 {
		out := 0.0
		for _, v := range c {
			out = float64(out*r) + v
		}
		return out
	}
	q := p - 0.5
	if math.Abs(q) <= 0.425 {
		r := 0.180625 - float64(q*q)
		num := poly(r, 2.50908_09287_30122_6727e+3, 3.34305_75583_58812_8105e+4, 6.72657_70927_00870_0853e+4, 4.59219_53931_54987_1457e+4,
			1.37316_93765_50946_1125e+4, 1.97159_09503_06551_4427e+3, 1.33141_66789_17843_7745e+2, 3.38713_28727_96366_6080e+0) * q
		den := poly(r, 5.22649_52788_52854_5610e+3, 2.87290_85735_72194_2674e+4, 3.93078_95800_09271_0610e+4, 2.12137_94301_58659_5867e+4,
			5.39419_60214_24751_1077e+3, 6.87187_00749_20579_0830e+2, 4.23133_30701_60091_1252e+1, 1.0)
		return py.Float(num / den), nil
	}
	r := p
	if q > 0 {
		r = 1 - p
	}
	r = math.Sqrt(-math.Log(r))
	var num, den float64
	if r <= 5 {
		r -= 1.6
		num = poly(r, 7.74545_01427_83414_07640e-4, 2.27238_44989_26918_45833e-2, 2.41780_72517_74506_11770e-1, 1.27045_82524_52368_38258e+0,
			3.64784_83247_63204_60504e+0, 5.76949_72214_60691_40550e+0, 4.63033_78461_56545_29590e+0, 1.42343_71107_49683_57734e+0)
		den = poly(r, 1.05075_00716_44416_84324e-9, 5.47593_80849_95344_94600e-4, 1.51986_66563_61645_71966e-2, 1.48103_97642_74800_74590e-1,
			6.89767_33498_51000_04550e-1, 1.67638_48301_83803_84940e+0, 2.05319_16266_37758_82187e+0, 1.0)
	} else {
		r -= 5
		num = poly(r, 2.01033_43992_92288_13265e-7, 2.71155_55687_43487_57815e-5, 1.24266_09473_88078_43860e-3, 2.65321_89526_57612_30930e-2,
			2.96560_57182_85048_91230e-1, 1.78482_65399_17291_33580e+0, 5.46378_49111_64114_36990e+0, 6.65790_46435_01103_77720e+0)
		den = poly(r, 2.04426_31033_89939_78564e-15, 1.42151_17583_16445_88870e-7, 1.84631_83175_10054_68180e-5, 7.86869_13114_56132_59100e-4,
			1.48753_61290_85061_48525e-2, 1.36929_88092_27358_05310e-1, 5.99832_20655_58879_37690e-1, 1.0)
	}
	out := num / den
	if q < 0 {
		out = -out
	}
	return py.Float(out), nil
}
