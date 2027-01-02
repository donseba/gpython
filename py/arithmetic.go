// Automatically generated - DO NOT EDIT
// Regenerate with: go generate

// Arithmetic operations

package py

// Neg the python Object returning an Object
//
// Will raise TypeError if Neg can't be run on this object
func Neg(a Object) (Object, error) {

	if isSubclassed(a) {
		return subclassUnary(a, "__neg__", nativeNeg)
	}
	return nativeNeg(a)
}

// nativeNeg is Neg without the special methods of a class that is based on a type of Go
func nativeNeg(a Object) (Object, error) {
	if A, ok := a.(I__neg__); ok {
		res, err := A.M__neg__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall0(a, "__neg__"); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "bad operand type for unary -: '%s'", a.Type().Name)
}

// Pos the python Object returning an Object
//
// Will raise TypeError if Pos can't be run on this object
func Pos(a Object) (Object, error) {

	if isSubclassed(a) {
		return subclassUnary(a, "__pos__", nativePos)
	}
	return nativePos(a)
}

// nativePos is Pos without the special methods of a class that is based on a type of Go
func nativePos(a Object) (Object, error) {
	if A, ok := a.(I__pos__); ok {
		res, err := A.M__pos__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall0(a, "__pos__"); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "bad operand type for unary +: '%s'", a.Type().Name)
}

// Abs the python Object returning an Object
//
// Will raise TypeError if Abs can't be run on this object
func Abs(a Object) (Object, error) {

	if isSubclassed(a) {
		return subclassUnary(a, "__abs__", nativeAbs)
	}
	return nativeAbs(a)
}

// nativeAbs is Abs without the special methods of a class that is based on a type of Go
func nativeAbs(a Object) (Object, error) {
	if A, ok := a.(I__abs__); ok {
		res, err := A.M__abs__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall0(a, "__abs__"); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "bad operand type for abs(): '%s'", a.Type().Name)
}

// Invert the python Object returning an Object
//
// Will raise TypeError if Invert can't be run on this object
func Invert(a Object) (Object, error) {

	if isSubclassed(a) {
		return subclassUnary(a, "__invert__", nativeInvert)
	}
	return nativeInvert(a)
}

// nativeInvert is Invert without the special methods of a class that is based on a type of Go
func nativeInvert(a Object) (Object, error) {
	if A, ok := a.(I__invert__); ok {
		res, err := A.M__invert__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall0(a, "__invert__"); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "bad operand type for unary ~: '%s'", a.Type().Name)
}

// MakeComplex the python Object returning an Object
//
// Will raise TypeError if MakeComplex can't be run on this object
func MakeComplex(a Object) (Object, error) {

	if _, ok := a.(Complex); ok {
		return a, nil
	}

	if isSubclassed(a) {
		return subclassUnary(a, "__complex__", nativeMakeComplex)
	}
	return nativeMakeComplex(a)
}

// nativeMakeComplex is MakeComplex without the special methods of a class that is based on a type of Go
func nativeMakeComplex(a Object) (Object, error) {
	if A, ok := a.(I__complex__); ok {
		res, err := A.M__complex__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall0(a, "__complex__"); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "complex() first argument must be a string or a number, not '%s'", a.Type().Name)
}

// MakeInt the python Object returning an Object
//
// Will raise TypeError if MakeInt can't be run on this object
func MakeInt(a Object) (Object, error) {

	if _, ok := a.(Int); ok {
		return a, nil
	}

	if isSubclassed(a) {
		return subclassUnary(a, "__int__", nativeMakeInt)
	}
	return nativeMakeInt(a)
}

// nativeMakeInt is MakeInt without the special methods of a class that is based on a type of Go
func nativeMakeInt(a Object) (Object, error) {
	if A, ok := a.(I__int__); ok {
		res, err := A.M__int__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall0(a, "__int__"); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "int() argument must be a string, a bytes-like object or a real number, not '%s'", a.Type().Name)
}

// MakeFloat the python Object returning an Object
//
// Will raise TypeError if MakeFloat can't be run on this object
func MakeFloat(a Object) (Object, error) {

	if _, ok := a.(Float); ok {
		return a, nil
	}

	if isSubclassed(a) {
		return subclassUnary(a, "__float__", nativeMakeFloat)
	}
	return nativeMakeFloat(a)
}

// nativeMakeFloat is MakeFloat without the special methods of a class that is based on a type of Go
func nativeMakeFloat(a Object) (Object, error) {
	if A, ok := a.(I__float__); ok {
		res, err := A.M__float__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall0(a, "__float__"); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	switch t := a.(type) {
	case Bool:
		return MakeFloat(boolInt(t))
	case *Type:
		if t.IsInstance() && t.ObjectType.Lookup("__index__") != nil {
			n, err := Index(a)
			if err != nil {
				return nil, err
			}
			return MakeFloat(n)
		}
	}
	return nil, ExceptionNewf(TypeError, "float() argument must be a string or a real number, not '%s'", a.Type().Name)
}

// Add two python objects together returning an Object
//
// Will raise TypeError if can't be add can't be run on these objects
func Add(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__add__", "__radd__", nativeAdd)
	}
	return nativeAdd(a, b)
}

// nativeAdd is Add without the special methods of a class that is based on a type of Go
func nativeAdd(a, b Object) (Object, error) {
	// Try using a to add
	if A, ok := a.(I__add__); ok {
		res, err := A.M__add__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__add__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to radd if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__radd__); ok {
			res, err := B.M__radd__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__radd__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("+", a, b)
}

// Inplace add
func IAdd(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__iadd__", inplaceAdd, Add)
	}
	return inplaceAdd(a, b)
}

func inplaceAdd(a, b Object) (Object, error) {
	if A, ok := a.(I__iadd__); ok {
		res, err := A.M__iadd__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__iadd__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := Add(a, b)
	if err != nil {
		err = inplaceError(err, "+")
	}
	return res, err
}

// Sub two python objects together returning an Object
//
// Will raise TypeError if can't be sub can't be run on these objects
func Sub(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__sub__", "__rsub__", nativeSub)
	}
	return nativeSub(a, b)
}

// nativeSub is Sub without the special methods of a class that is based on a type of Go
func nativeSub(a, b Object) (Object, error) {
	// Try using a to sub
	if A, ok := a.(I__sub__); ok {
		res, err := A.M__sub__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__sub__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to rsub if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rsub__); ok {
			res, err := B.M__rsub__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rsub__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("-", a, b)
}

// Inplace sub
func ISub(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__isub__", inplaceSub, Sub)
	}
	return inplaceSub(a, b)
}

func inplaceSub(a, b Object) (Object, error) {
	if A, ok := a.(I__isub__); ok {
		res, err := A.M__isub__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__isub__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := Sub(a, b)
	if err != nil {
		err = inplaceError(err, "-")
	}
	return res, err
}

// Mul two python objects together returning an Object
//
// Will raise TypeError if can't be mul can't be run on these objects
func Mul(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__mul__", "__rmul__", nativeMul)
	}
	return nativeMul(a, b)
}

// nativeMul is Mul without the special methods of a class that is based on a type of Go
func nativeMul(a, b Object) (Object, error) {
	// Try using a to mul
	if A, ok := a.(I__mul__); ok {
		res, err := A.M__mul__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__mul__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to rmul if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rmul__); ok {
			res, err := B.M__rmul__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rmul__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("*", a, b)
}

// Inplace mul
func IMul(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__imul__", inplaceMul, Mul)
	}
	return inplaceMul(a, b)
}

func inplaceMul(a, b Object) (Object, error) {
	if A, ok := a.(I__imul__); ok {
		res, err := A.M__imul__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__imul__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := Mul(a, b)
	if err != nil {
		err = inplaceError(err, "*")
	}
	return res, err
}

// TrueDiv two python objects together returning an Object
//
// Will raise TypeError if can't be truediv can't be run on these objects
func TrueDiv(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__truediv__", "__rtruediv__", nativeTrueDiv)
	}
	return nativeTrueDiv(a, b)
}

// nativeTrueDiv is TrueDiv without the special methods of a class that is based on a type of Go
func nativeTrueDiv(a, b Object) (Object, error) {
	// Try using a to truediv
	if A, ok := a.(I__truediv__); ok {
		res, err := A.M__truediv__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__truediv__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to rtruediv if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rtruediv__); ok {
			res, err := B.M__rtruediv__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rtruediv__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("/", a, b)
}

// Inplace truediv
func ITrueDiv(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__itruediv__", inplaceTrueDiv, TrueDiv)
	}
	return inplaceTrueDiv(a, b)
}

func inplaceTrueDiv(a, b Object) (Object, error) {
	if A, ok := a.(I__itruediv__); ok {
		res, err := A.M__itruediv__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__itruediv__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := TrueDiv(a, b)
	if err != nil {
		err = inplaceError(err, "/")
	}
	return res, err
}

// FloorDiv two python objects together returning an Object
//
// Will raise TypeError if can't be floordiv can't be run on these objects
func FloorDiv(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__floordiv__", "__rfloordiv__", nativeFloorDiv)
	}
	return nativeFloorDiv(a, b)
}

// nativeFloorDiv is FloorDiv without the special methods of a class that is based on a type of Go
func nativeFloorDiv(a, b Object) (Object, error) {
	// Try using a to floordiv
	if A, ok := a.(I__floordiv__); ok {
		res, err := A.M__floordiv__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__floordiv__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to rfloordiv if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rfloordiv__); ok {
			res, err := B.M__rfloordiv__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rfloordiv__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("//", a, b)
}

// Inplace floordiv
func IFloorDiv(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__ifloordiv__", inplaceFloorDiv, FloorDiv)
	}
	return inplaceFloorDiv(a, b)
}

func inplaceFloorDiv(a, b Object) (Object, error) {
	if A, ok := a.(I__ifloordiv__); ok {
		res, err := A.M__ifloordiv__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__ifloordiv__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := FloorDiv(a, b)
	if err != nil {
		err = inplaceError(err, "//")
	}
	return res, err
}

// Mod two python objects together returning an Object
//
// Will raise TypeError if can't be mod can't be run on these objects
func Mod(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__mod__", "__rmod__", nativeMod)
	}
	return nativeMod(a, b)
}

// nativeMod is Mod without the special methods of a class that is based on a type of Go
func nativeMod(a, b Object) (Object, error) {
	// Try using a to mod
	if A, ok := a.(I__mod__); ok {
		res, err := A.M__mod__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__mod__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to rmod if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rmod__); ok {
			res, err := B.M__rmod__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rmod__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("%%", a, b)
}

// Inplace mod
func IMod(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__imod__", inplaceMod, Mod)
	}
	return inplaceMod(a, b)
}

func inplaceMod(a, b Object) (Object, error) {
	if A, ok := a.(I__imod__); ok {
		res, err := A.M__imod__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__imod__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := Mod(a, b)
	if err != nil {
		err = inplaceError(err, "%%")
	}
	return res, err
}

// DivMod two python objects together returning an Object
//
// Will raise TypeError if can't be divmod can't be run on these objects
func DivMod(a, b Object) (Object, Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return nativeDivMod(Native(a), Native(b))
	}
	return nativeDivMod(a, b)
}

// nativeDivMod is DivMod without the special methods of a class that is based on a type of Go
func nativeDivMod(a, b Object) (Object, Object, error) {
	// Try using a to divmod
	if A, ok := a.(I__divmod__); ok {
		res, res2, err := A.M__divmod__(b)
		if err != nil {
			return nil, nil, err
		}
		if res != NotImplemented {
			return res, res2, nil
		}
	}

	// Now using b to rdivmod if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rdivmod__); ok {
			res, res2, err := B.M__rdivmod__(a)
			if err != nil {
				return nil, nil, err
			}
			if res != NotImplemented {
				return res, res2, nil
			}
		}
	}
	return nil, nil, operandError("divmod", a, b)
}

// Lshift two python objects together returning an Object
//
// Will raise TypeError if can't be lshift can't be run on these objects
func Lshift(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__lshift__", "__rlshift__", nativeLshift)
	}
	return nativeLshift(a, b)
}

// nativeLshift is Lshift without the special methods of a class that is based on a type of Go
func nativeLshift(a, b Object) (Object, error) {
	// Try using a to lshift
	if A, ok := a.(I__lshift__); ok {
		res, err := A.M__lshift__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__lshift__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to rlshift if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rlshift__); ok {
			res, err := B.M__rlshift__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rlshift__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("<<", a, b)
}

// Inplace lshift
func ILshift(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__ilshift__", inplaceLshift, Lshift)
	}
	return inplaceLshift(a, b)
}

func inplaceLshift(a, b Object) (Object, error) {
	if A, ok := a.(I__ilshift__); ok {
		res, err := A.M__ilshift__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__ilshift__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := Lshift(a, b)
	if err != nil {
		err = inplaceError(err, "<<")
	}
	return res, err
}

// Rshift two python objects together returning an Object
//
// Will raise TypeError if can't be rshift can't be run on these objects
func Rshift(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__rshift__", "__rrshift__", nativeRshift)
	}
	return nativeRshift(a, b)
}

// nativeRshift is Rshift without the special methods of a class that is based on a type of Go
func nativeRshift(a, b Object) (Object, error) {
	// Try using a to rshift
	if A, ok := a.(I__rshift__); ok {
		res, err := A.M__rshift__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__rshift__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to rrshift if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rrshift__); ok {
			res, err := B.M__rrshift__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rrshift__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError(">>", a, b)
}

// Inplace rshift
func IRshift(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__irshift__", inplaceRshift, Rshift)
	}
	return inplaceRshift(a, b)
}

func inplaceRshift(a, b Object) (Object, error) {
	if A, ok := a.(I__irshift__); ok {
		res, err := A.M__irshift__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__irshift__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := Rshift(a, b)
	if err != nil {
		err = inplaceError(err, ">>")
	}
	return res, err
}

// And two python objects together returning an Object
//
// Will raise TypeError if can't be and can't be run on these objects
func And(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__and__", "__rand__", nativeAnd)
	}
	return nativeAnd(a, b)
}

// nativeAnd is And without the special methods of a class that is based on a type of Go
func nativeAnd(a, b Object) (Object, error) {
	// Try using a to and
	if A, ok := a.(I__and__); ok {
		res, err := A.M__and__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__and__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to rand if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rand__); ok {
			res, err := B.M__rand__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rand__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("&", a, b)
}

// Inplace and
func IAnd(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__iand__", inplaceAnd, And)
	}
	return inplaceAnd(a, b)
}

func inplaceAnd(a, b Object) (Object, error) {
	if A, ok := a.(I__iand__); ok {
		res, err := A.M__iand__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__iand__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := And(a, b)
	if err != nil {
		err = inplaceError(err, "&")
	}
	return res, err
}

// Xor two python objects together returning an Object
//
// Will raise TypeError if can't be xor can't be run on these objects
func Xor(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__xor__", "__rxor__", nativeXor)
	}
	return nativeXor(a, b)
}

// nativeXor is Xor without the special methods of a class that is based on a type of Go
func nativeXor(a, b Object) (Object, error) {
	// Try using a to xor
	if A, ok := a.(I__xor__); ok {
		res, err := A.M__xor__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__xor__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to rxor if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__rxor__); ok {
			res, err := B.M__rxor__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rxor__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("^", a, b)
}

// Inplace xor
func IXor(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__ixor__", inplaceXor, Xor)
	}
	return inplaceXor(a, b)
}

func inplaceXor(a, b Object) (Object, error) {
	if A, ok := a.(I__ixor__); ok {
		res, err := A.M__ixor__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__ixor__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := Xor(a, b)
	if err != nil {
		err = inplaceError(err, "^")
	}
	return res, err
}

// Or two python objects together returning an Object
//
// Will raise TypeError if can't be or can't be run on these objects
func Or(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__or__", "__ror__", nativeOr)
	}
	return nativeOr(a, b)
}

// nativeOr is Or without the special methods of a class that is based on a type of Go
func nativeOr(a, b Object) (Object, error) {
	// Try using a to or
	if A, ok := a.(I__or__); ok {
		res, err := A.M__or__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__or__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Now using b to ror if different in type to a
	if a.Type() != b.Type() {
		if B, ok := b.(I__ror__); ok {
			res, err := B.M__ror__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__ror__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	if union, err := typeUnion(a, b); union != nil || err != nil {
		return union, err
	}
	return nil, operandError("|", a, b)
}

// Inplace or
func IOr(a, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassInplace(a, b, "__ior__", inplaceOr, Or)
	}
	return inplaceOr(a, b)
}

func inplaceOr(a, b Object) (Object, error) {
	if A, ok := a.(I__ior__); ok {
		res, err := A.M__ior__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__ior__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := Or(a, b)
	if err != nil {
		err = inplaceError(err, "|")
	}
	return res, err
}

// Pow three python objects together returning an Object
//
// If c != None then it won't attempt to call __rpow__
//
// Will raise TypeError if can't be pow can't be run on these objects
func Pow(a, b, c Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		if c != None {
			return nativePow(Native(a), Native(b), Native(c))
		}
		return subclassBinary(a, b, "__pow__", "__rpow__", func(a, b Object) (Object, error) {
			return nativePow(a, b, None)
		})
	}
	return nativePow(a, b, c)
}

// nativePow is Pow without the special methods of a class that is based on a type of Go
func nativePow(a, b, c Object) (Object, error) {
	// Try using a to pow
	if A, ok := a.(I__pow__); ok {
		res, err := A.M__pow__(b, c)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if args := (Tuple{a, b, c}); true {
		if c == None {
			args = args[:2]
		}
		if res, ok, err := TypeCall(a, "__pow__", args, nil); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}

	// Now using b to rpow if different in type to a
	if c == None && a.Type() != b.Type() {
		if B, ok := b.(I__rpow__); ok {
			res, err := B.M__rpow__(a)
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		} else if res, ok, err := TypeCall1(b, "__rpow__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
	return nil, operandError("** or pow()", a, b)
}

// Inplace pow
func IPow(a, b, c Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return Pow(a, b, c)
	}
	return inplacePow(a, b, c)
}

func inplacePow(a, b, c Object) (Object, error) {
	if A, ok := a.(I__ipow__); ok {
		res, err := A.M__ipow__(b, c)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__ipow__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := Pow(a, b, c)
	if err != nil {
		err = inplaceError(err, "** or pow()")
	}
	return res, err
}

// Gt two python objects returning a boolean result
//
// Will raise TypeError if Gt can't be run on this object
func Gt(a Object, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__gt__", "__lt__", nativeGt)
	}
	return nativeGt(a, b)
}

func nativeGt(a Object, b Object) (Object, error) {
	// Try using a to gt
	if A, ok := a.(I__gt__); ok {
		res, err := A.M__gt__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__gt__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Try using b to lt with reversed parameters
	if B, ok := b.(I__lt__); ok {
		res, err := B.M__lt__(a)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(b, "__lt__", a); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "'>' not supported between instances of '%s' and '%s'", a.Type().Name, b.Type().Name)
}

// Ge two python objects returning a boolean result
//
// Will raise TypeError if Ge can't be run on this object
func Ge(a Object, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__ge__", "__le__", nativeGe)
	}
	return nativeGe(a, b)
}

func nativeGe(a Object, b Object) (Object, error) {
	// Try using a to ge
	if A, ok := a.(I__ge__); ok {
		res, err := A.M__ge__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__ge__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Try using b to le with reversed parameters
	if B, ok := b.(I__le__); ok {
		res, err := B.M__le__(a)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(b, "__le__", a); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "'>=' not supported between instances of '%s' and '%s'", a.Type().Name, b.Type().Name)
}

// Lt two python objects returning a boolean result
//
// Will raise TypeError if Lt can't be run on this object
func Lt(a Object, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__lt__", "__gt__", nativeLt)
	}
	return nativeLt(a, b)
}

func nativeLt(a Object, b Object) (Object, error) {
	// Try using a to lt
	if A, ok := a.(I__lt__); ok {
		res, err := A.M__lt__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__lt__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Try using b to gt with reversed parameters
	if B, ok := b.(I__gt__); ok {
		res, err := B.M__gt__(a)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(b, "__gt__", a); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "'<' not supported between instances of '%s' and '%s'", a.Type().Name, b.Type().Name)
}

// Le two python objects returning a boolean result
//
// Will raise TypeError if Le can't be run on this object
func Le(a Object, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__le__", "__ge__", nativeLe)
	}
	return nativeLe(a, b)
}

func nativeLe(a Object, b Object) (Object, error) {
	// Try using a to le
	if A, ok := a.(I__le__); ok {
		res, err := A.M__le__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__le__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Try using b to ge with reversed parameters
	if B, ok := b.(I__ge__); ok {
		res, err := B.M__ge__(a)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(b, "__ge__", a); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	return nil, ExceptionNewf(TypeError, "'<=' not supported between instances of '%s' and '%s'", a.Type().Name, b.Type().Name)
}

// Eq two python objects returning a boolean result
//
// Will raise TypeError if Eq can't be run on this object
func Eq(a Object, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__eq__", "__eq__", nativeEq)
	}
	return nativeEq(a, b)
}

func nativeEq(a Object, b Object) (Object, error) {
	// Try using a to eq
	if A, ok := a.(I__eq__); ok {
		res, err := A.M__eq__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__eq__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Try using b to eq with reversed parameters
	if B, ok := b.(I__eq__); ok {
		res, err := B.M__eq__(a)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(b, "__eq__", a); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Values without a comparison are only equal to themselves
	return NewBool(isSame(a, b) != bool(False)), nil
}

// Ne two python objects returning a boolean result
//
// Will raise TypeError if Ne can't be run on this object
func Ne(a Object, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__ne__", "__ne__", nativeNe)
	}
	return nativeNe(a, b)
}

func nativeNe(a Object, b Object) (Object, error) {
	// Try using a to ne
	if A, ok := a.(I__ne__); ok {
		res, err := A.M__ne__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__ne__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Try using b to ne with reversed parameters
	if B, ok := b.(I__ne__); ok {
		res, err := B.M__ne__(a)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(b, "__ne__", a); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Values without a comparison are only equal to themselves
	return NewBool(isSame(a, b) != bool(True)), nil
}
