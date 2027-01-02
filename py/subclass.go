// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Classes of a script that are based on a type of Go, such as class Stack(list)
//
// An instance of a class that is based on a list, dict, set or deque is a *List, *Dict,
// *Set or *Deque with a class, so that all Go code can use it. The other types, such as
// str and int, are values in Go which have no room for a class. An instance of a class
// that is based on one of those is an ordinary instance with the value in it, see Native.

package py

import (
	"reflect"
	"strings"
)

// subclassed is the part of a list, dict, set or deque that is made by a class of a script.
type subclassed struct {
	class *Type
	dict  StringDict // the attributes
	attrs attrOrder
}

// natives are the types of Go that a script can use as a base class, with a value of
// each, to find the special methods. It is filled in init, as the types refer to it.
var natives map[*Type]Object

func init() {
	natives = map[*Type]Object{
		ListType:        NewList(),
		DictType:        NewDict(),
		DefaultDictType: NewDict(),
		OrderedDictType: NewDict(),
		CounterType:     NewDict(),
		SetType:         NewSet(),
		DequeType:       NewDeque(nil),
		FrozenSetType:   NewFrozenSet(),
		StringType:      String(""),
		BytesType:       Bytes{},
		IntType:         Int(0),
		FloatType:       Float(0),
		ComplexType:     Complex(0),
		TupleType:       Tuple{},
	}
	for t, sample := range natives {
		t.Flags |= TPFLAGS_BASETYPE
		t.Dict["__new__"] = &StaticMethod{Callable: MustNewMethod("__new__", func(self Object, args Tuple, keywords Keywords) (Object, error) {
			if len(args) == 0 {
				return nil, ExceptionNewf(TypeError, "%s.__new__(): not enough arguments", t.Name)
			}
			class, ok := args[0].(*Type)
			if !ok || class.IsInstance() {
				return nil, ExceptionNewf(TypeError, "%s.__new__(X): X is not a type object (%s)", t.Name, args[0].Type().Name)
			}
			if !class.IsSubtype(t) {
				return nil, ExceptionNewf(TypeError, "%s.__new__(%s): %s is not a subtype of %s", t.Name, class.Name, class.Name, t.Name)
			}
			return class.newInstance(class, args[1:], keywords)
		}, 0, "__new__(class, ...) -> a new instance of class")}
		if isContainer(sample) {
			t.Dict["__init__"] = MustNewMethod("__init__", func(self Object, args Tuple, keywords Keywords) (Object, error) {
				return None, fillContainer(self, t, args, keywords)
			}, 0, "__init__(...) -> set the values")
		}
	}
	TypeType.Flags |= TPFLAGS_BASETYPE
}

// nativeFunctions are the functions of builtins that only calculate with their arguments.
var nativeFunctions = map[string]bool{
	"abs": true, "bin": true, "chr": true, "compile": true, "divmod": true, "hex": true, "input": true,
	"oct": true, "open": true, "ord": true, "pow": true, "round": true,
}

// nativeModules are the modules with only such functions.
var nativeModules = map[string]bool{
	"binascii": true, "glob": true, "marshal": true, "math": true, "os": true, "re": true, "string": true, "tempfile": true, "time": true,
}

// setNative marks the functions that get the values of Go.
func setNative() {
	for t, sample := range natives {
		if isContainer(sample) || t == TupleType || t == FrozenSetType {
			continue
		}
		for name, value := range t.Dict {
			if method, ok := value.(*Method); ok && !isSpecialName(name) && name != "format" && name != "format_map" {
				method.native = true
			}
		}
	}
}

func isContainer(v Object) bool {
	switch v.(type) {
	case *List, *Dict, *Set, *Deque:
		return true
	}
	return false
}

// subclassedOf returns what a list, dict, set or deque has of a class of a script, or nil.
func subclassedOf(v Object) *subclassed {
	switch x := v.(type) {
	case *List:
		return x.object
	case *Dict:
		return x.object
	case *Set:
		return x.object
	case *Deque:
		return x.object
	}
	return nil
}

// isSubclassed reports whether v is an instance of a class that is based on a type of Go.
func isSubclassed(v Object) bool {
	switch x := v.(type) {
	case *Type:
		return x.value != nil
	case *List:
		return x.object != nil
	case *Dict:
		return x.object != nil
	case *Set:
		return x.object != nil
	case *Deque:
		return x.object != nil
	}
	return false
}

// Native returns the str, int, float, bytes, tuple etc. of an instance of a class of a
// script that is based on one of those types. Go code that looks at the Go type of its
// arguments needs it to accept such an instance. Other values are returned as they are.
func Native(v Object) Object {
	if t, ok := v.(*Type); ok && t.value != nil {
		return t.value
	}
	return v
}

// nativeArgs returns args with Native of each of them. It does not change args.
func nativeArgs(args Tuple) Tuple {
	for i, arg := range args {
		if t, ok := arg.(*Type); ok && t.value != nil {
			args = args.Copy()
			for ; i < len(args); i++ {
				args[i] = Native(args[i])
			}
			return args
		}
	}
	return args
}

// nativeBase returns the type of Go that a new class is based on, or nil.
func nativeBase(bases Tuple) (*Type, error) {
	var found *Type
	for _, base := range bases {
		b, ok := base.(*Type)
		if !ok {
			continue
		}
		native := b.native
		if _, ok := natives[b]; ok {
			native = b
		}
		switch {
		case native == nil, found != nil && found.IsSubtype(native):
		case found == nil, native.IsSubtype(found):
			found = native
		default:
			return nil, ExceptionNewf(TypeError, "multiple bases have instance lay-out conflict")
		}
	}
	return found, nil
}

// newSubclassed makes an instance of a class that is based on a type of Go.
func newSubclassed(class *Type, args Tuple, kwargs StringDict) (Object, error) {
	object := &subclassed{class: class, dict: StringDict{}}
	switch class.native {
	case ListType:
		return &List{object: object}, nil
	case SetType:
		s := NewSet()
		s.object = object
		return s, nil
	case DequeType:
		d := NewDeque(nil)
		d.object = object
		return d, nil
	case DictType, DefaultDictType, OrderedDictType, CounterType:
		d := NewDict()
		if class.native != DictType {
			d.class = class.native
			d.factory = None
		}
		d.object = object
		return d, nil
	}
	if class.native != StringType && class.native != BytesType {
		args = nativeArgs(args)
	}
	value, err := class.native.New(class.native, args, kwargs)
	if err != nil {
		return nil, err
	}
	instance := class.Alloc()
	instance.value = Native(value)
	return instance, nil
}

// fillContainer is the __init__ of a list, dict, set or deque.
func fillContainer(self Object, t *Type, args Tuple, keywords Keywords) error {
	value, err := t.newInstance(t, args, keywords)
	if err != nil {
		return err
	}
	ok := false
	switch x := self.(type) {
	case *List:
		if from, isList := value.(*List); isList {
			x.Items, ok = from.Items, true
		}
	case *Set:
		if from, isSet := value.(*Set); isSet {
			x.dict, ok = from.dict, true
		}
	case *Deque:
		if from, isDeque := value.(*Deque); isDeque {
			x.set(from.items)
			x.start, x.maxLen, ok = from.start, from.maxLen, true
		}
	case *Dict:
		from, isDict := value.(*Dict)
		if !isDict || x.class != from.class {
			break
		}
		ok = true
		if x.class == DefaultDictType {
			x.factory = from.factory
		}
		if x.Len() == 0 {
			x.entries, x.index, x.loose, x.count = from.entries, from.index, from.loose, from.count
			break
		}
		if err := updateMapping(x, from); err != nil {
			return err
		}
	}
	if !ok {
		return ExceptionNewf(TypeError, "descriptor '__init__' requires a '%s' object but received a '%s'", t.Name, self.Type().Name)
	}
	return nil
}

// hasNative reports whether a type of Go has a special method.
func (t *Type) hasNative(name string) bool {
	sample := natives[t]
	if _, ok := t.Dict[name]; ok && sample != nil {
		return true
	}
	switch name {
	case "__hash__", "__format__":
		return sample != nil
	}
	return sample != nil && reflect.ValueOf(sample).MethodByName("M"+name).IsValid()
}

// scripted looks for a special method in the classes of a script that go before the type
// of Go that the class is based on. It returns nil when the method of Go has to be used.
func (t *Type) scripted(name string) Object {
	native := false
	for _, base := range t.Mro {
		class := base.(*Type)
		if class.Flags&TPFLAGS_HEAPTYPE == 0 {
			if class == ObjectType {
				return nil
			}
			if class.hasNative(name) {
				return nil
			}
			native = true
			continue
		}
		if fn, ok := class.Dict[name]; ok {
			if native && fn == None {
				return nil
			}
			return fn
		}
	}
	return nil
}

// dispatch returns how to do an operation with an instance of a class that is based on
// a type of Go: with the special method of a script, or with the value of Go.
// For all other values it returns (nil, self).
func dispatch(self Object, name string) (fn, native Object) {
	if t, ok := self.(*Type); ok {
		if t.value == nil {
			return nil, self
		}
		if fn := t.ObjectType.scripted(name); fn != nil {
			return fn, self
		}
		return nil, t.value
	}
	if object := subclassedOf(self); object != nil {
		return object.class.scripted(name), self
	}
	return nil, self
}

// call1 calls a special method with an argument.
func call1(fn, self, arg Object) (Object, error) {
	res, _, err := callSpecial(fn, Tuple{self, arg}, nil)
	return res, err
}

// subclassUnary is a unary operator for which isSubclassed(a) is true.
func subclassUnary(a Object, name string, op func(a Object) (Object, error)) (Object, error) {
	fn, native := dispatch(a, name)
	if fn != nil {
		res, _, err := callSpecial(fn, Tuple{a}, nil)
		if err != nil || res != NotImplemented {
			return res, err
		}
		return nil, ExceptionNewf(TypeError, "bad operand type for %s(): '%s'", strings.Trim(name, "_"), a.Type().Name)
	}
	return op(native)
}

// subclassBinary is an operator for which isSubclassed(a) or isSubclassed(b) is true.
func subclassBinary(a, b Object, name, reflected string, op func(a, b Object) (Object, error)) (Object, error) {
	left, x := dispatch(a, name)
	right, y := dispatch(b, reflected)
	comparing := name == reflected || !strings.HasPrefix(reflected, "__r")

	if right != nil && a.Type() != b.Type() && (b.Type().IsSubtype(a.Type()) || comparing && left == nil && !isInstance(a)) {
		res, err := call1(right, b, a)
		if err != nil || res != NotImplemented {
			return res, err
		}
		right = nil
	}
	if left != nil {
		res, err := call1(left, a, b)
		if err != nil || res != NotImplemented {
			return res, err
		}
	} else {
		if isInstance(x) {
			y = b // the method of a script gets the instance itself
		}
		if _, ok := x.(String); ok && name == "__mod__" {
			y = b // it can have its own __str__
		}
		res, err := op(x, y)
		if err == nil || right == nil || !IsException(TypeError, err) {
			return res, err
		}
	}
	if right != nil {
		res, err := call1(right, b, a)
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	switch name {
	case "__eq__":
		return NewBool(isSame(a, b)), nil
	case "__ne__":
		return NewBool(!isSame(a, b)), nil
	}
	return nil, ExceptionNewf(TypeError, "unsupported operand type(s) for %s: '%s' and '%s'", strings.Trim(name, "_"), a.Type().Name, b.Type().Name)
}

// subclassInplace is an operator such as += for which isSubclassed(a) or isSubclassed(b) is true.
func subclassInplace(a, b Object, name string, inplace, op func(a, b Object) (Object, error)) (Object, error) {
	fn, native := dispatch(a, name)
	if fn != nil {
		res, err := call1(fn, a, b)
		if err != nil || res != NotImplemented {
			return res, err
		}
	} else if isContainer(native) || !isSubclassed(a) {
		if !isInstance(native) {
			b = Native(b)
		}
		return inplace(native, b)
	}
	return op(a, b)
}

func isInstance(v Object) bool {
	t, ok := v.(*Type)
	return ok && t.IsInstance()
}

// nativeMethod returns a special method of a type of Go as it is found in the class, such
// as dict.__setitem__. Its first argument is the dict. It returns nil when there is none.
func nativeMethod(class *Type, name string) Object {
	for _, base := range class.Mro {
		t := base.(*Type)
		if !t.hasNative(name) {
			continue
		}
		return MustNewMethod(name, func(_ Object, args Tuple, keywords Keywords) (Object, error) {
			if len(args) == 0 || !args[0].Type().IsSubtype(t) {
				return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a '%s' object", name, t.Name)
			}
			method, err := boundNative(args[0], name)
			if err != nil {
				return nil, err
			}
			return CallKeywords(method, args[1:], keywords)
		}, 0, "")
	}
	return nil
}

// boundNative returns a special method of the Go type of a value, or nil when there is none.
func boundNative(self Object, name string) (Object, error) {
	native := Native(self)
	if t, ok := native.(*Type); ok && t.IsInstance() {
		return nil, nil
	}
	method := reflect.ValueOf(native).MethodByName("M" + name)
	if !method.IsValid() {
		return nil, nil
	}
	return newBoundMethod(native, name, method.Interface())
}

// inplaceError changes the operator in an error, such as + into +=.
func inplaceError(err error, operator string) error {
	e, ok := err.(*Exception)
	if !ok || e.Base != TypeError {
		return err
	}
	args, ok := e.Args.(Tuple)
	if !ok || len(args) != 1 {
		return err
	}
	text, ok := args[0].(String)
	const start = "unsupported operand type(s) for "
	if !ok || !strings.HasPrefix(string(text), start+operator+": ") {
		return err
	}
	name := strings.TrimSuffix(operator, " or pow()")
	return ExceptionNewf(TypeError, "%s%s=%s", start, name, text[len(start)+len(operator):])
}

// IsSubclassed returns whether the list is of a class of a script that is based on list.
// That class can have its own __getitem__ etc.
func (l *List) IsSubclassed() bool { return l.object != nil }
