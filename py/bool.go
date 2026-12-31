// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Bool objects

package py

type Bool bool

var (
	BoolType = NewType("bool", "bool(x) -> bool\n\nReturns True when the argument x is true, False otherwise.\nThe builtins True and False are the only two instances of the class bool.\nThe class bool is a subclass of the class int, and cannot be subclassed.")
	// Some well known bools
	False = Bool(false)
	True  = Bool(true)
)

// Type of this object
func (s Bool) Type() *Type {
	return BoolType
}

// Make a new bool - returns the canonical True and False values
func NewBool(t bool) Bool {
	if t {
		return True
	}
	return False
}

func (a Bool) M__bool__() (Object, error) {
	return a, nil
}

func (a Bool) M__index__() (Int, error) {
	if a {
		return Int(1), nil
	}
	return Int(0), nil
}

func (a Bool) M__int__() (Object, error) {
	return a.M__index__()
}

func (a Bool) M__round__(digits Object) (Object, error) {
	return boolInt(a).M__round__(digits)
}

func (a Bool) M__abs__() (Object, error)    { return boolInt(a), nil }
func (a Bool) M__pos__() (Object, error)    { return boolInt(a), nil }
func (a Bool) M__neg__() (Object, error)    { return -boolInt(a), nil }
func (a Bool) M__invert__() (Object, error) { return ^boolInt(a), nil }

func (a Bool) M__str__() (Object, error) {
	return a.M__repr__()
}

func (a Bool) M__repr__() (Object, error) {
	if a {
		return String("True"), nil
	}
	return String("False"), nil
}

// Convert an Object to an Bool
//
// Returns ok as to whether the conversion worked or not
func convertToBool(other Object) (Bool, bool) {
	switch b := other.(type) {
	case Bool:
		return b, true
	case Int:
		switch b {
		case 0:
			return False, true
		case 1:
			return True, true
		default:
			return False, false
		}
	case Float:
		switch b {
		case 0:
			return False, true
		case 1:
			return True, true
		default:
			return False, false
		}
	}
	return False, false
}

func (a Bool) M__eq__(other Object) (Object, error) {
	if b, ok := convertToBool(other); ok {
		return NewBool(a == b), nil
	}
	return False, nil
}

func (a Bool) M__ne__(other Object) (Object, error) {
	if b, ok := convertToBool(other); ok {
		return NewBool(a != b), nil
	}
	return True, nil
}

func notEq(eq Object, err error) (Object, error) {
	if err != nil {
		return nil, err
	}
	if eq == NotImplemented {
		return eq, nil
	}
	return Not(eq)
}

// Check interface is satisfied
var _ I__bool__ = Bool(false)
var _ I__index__ = Bool(false)
var _ I__str__ = Bool(false)
var _ I__repr__ = Bool(false)
var _ I__eq__ = Bool(false)
var _ I__ne__ = Bool(false)

func init() {
	BoolType.New = func(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
		var value Object = False
		if err := UnpackTuple(args, kwargs, "bool", 0, 1, &value); err != nil {
			return nil, err
		}
		res, err := ObjectIsTrue(value)
		return NewBool(res), err
	}
}

// In calculations a bool is the int 0 or 1.

func (a Bool) M__add__(other Object) (Object, error)            { return boolInt(a).M__add__(other) }
func (a Bool) M__radd__(other Object) (Object, error)           { return boolInt(a).M__radd__(other) }
func (a Bool) M__sub__(other Object) (Object, error)            { return boolInt(a).M__sub__(other) }
func (a Bool) M__rsub__(other Object) (Object, error)           { return boolInt(a).M__rsub__(other) }
func (a Bool) M__mul__(other Object) (Object, error)            { return boolInt(a).M__mul__(other) }
func (a Bool) M__rmul__(other Object) (Object, error)           { return boolInt(a).M__rmul__(other) }
func (a Bool) M__truediv__(other Object) (Object, error)        { return boolInt(a).M__truediv__(other) }
func (a Bool) M__rtruediv__(other Object) (Object, error)       { return boolInt(a).M__rtruediv__(other) }
func (a Bool) M__floordiv__(other Object) (Object, error)       { return boolInt(a).M__floordiv__(other) }
func (a Bool) M__rfloordiv__(other Object) (Object, error)      { return boolInt(a).M__rfloordiv__(other) }
func (a Bool) M__mod__(other Object) (Object, error)            { return boolInt(a).M__mod__(other) }
func (a Bool) M__rmod__(other Object) (Object, error)           { return boolInt(a).M__rmod__(other) }
func (a Bool) M__lshift__(other Object) (Object, error)         { return boolInt(a).M__lshift__(other) }
func (a Bool) M__rlshift__(other Object) (Object, error)        { return boolInt(a).M__rlshift__(other) }
func (a Bool) M__rshift__(other Object) (Object, error)         { return boolInt(a).M__rshift__(other) }
func (a Bool) M__rrshift__(other Object) (Object, error)        { return boolInt(a).M__rrshift__(other) }
func (a Bool) M__rand__(other Object) (Object, error)           { return boolInt(a).M__rand__(other) }
func (a Bool) M__rxor__(other Object) (Object, error)           { return boolInt(a).M__rxor__(other) }
func (a Bool) M__ror__(other Object) (Object, error)            { return boolInt(a).M__ror__(other) }
func (a Bool) M__rpow__(other Object) (Object, error)           { return boolInt(a).M__rpow__(other) }
func (a Bool) M__lt__(other Object) (Object, error)             { return boolInt(a).M__lt__(other) }
func (a Bool) M__le__(other Object) (Object, error)             { return boolInt(a).M__le__(other) }
func (a Bool) M__gt__(other Object) (Object, error)             { return boolInt(a).M__gt__(other) }
func (a Bool) M__ge__(other Object) (Object, error)             { return boolInt(a).M__ge__(other) }
func (a Bool) M__divmod__(other Object) (Object, Object, error) { return boolInt(a).M__divmod__(other) }
func (a Bool) M__rdivmod__(other Object) (Object, Object, error) {
	return boolInt(a).M__rdivmod__(other)
}
func (a Bool) M__pow__(other, modulus Object) (Object, error) {
	return boolInt(a).M__pow__(other, modulus)
}

func (a Bool) M__and__(other Object) (Object, error) {
	if b, ok := other.(Bool); ok {
		return NewBool(bool(a && b)), nil
	}
	return boolInt(a).M__and__(other)
}

func (a Bool) M__or__(other Object) (Object, error) {
	if b, ok := other.(Bool); ok {
		return NewBool(bool(a || b)), nil
	}
	return boolInt(a).M__or__(other)
}

func (a Bool) M__xor__(other Object) (Object, error) {
	if b, ok := other.(Bool); ok {
		return NewBool(bool(a != b)), nil
	}
	return boolInt(a).M__xor__(other)
}

func boolInt(b Bool) Int {
	if b {
		return 1
	}
	return 0
}
