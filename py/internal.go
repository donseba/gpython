// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Internal interface for use from Go
//
// See arithmetic.go for the auto generated stuff

package py

import (
	"fmt"
	"reflect"
)

// AttributeName converts an Object to a string, raising a TypeError
// if it wasn't a String
func AttributeName(keyObj Object) (string, error) {
	if key, ok := Native(keyObj).(String); ok {
		return string(key), nil
	}
	return "", ExceptionNewf(TypeError, "attribute name must be string, not '%s'", keyObj.Type().Name)
}

// Bool is called to implement truth value testing and the built-in
// operation bool(); should return False or True. When this method is
// not defined, __len__() is called, if it is defined, and the object
// is considered true if its result is nonzero. If a class defines
// neither __len__() nor __bool__(), all its instances are considered
// true.
func MakeBool(a Object) (Object, error) {
	if _, ok := a.(Bool); ok {
		return a, nil
	}

	res, err := ObjectIsTrue(a)
	if err != nil {
		return nil, err
	}
	return NewBool(res), nil
}

// Turns a into a go int if possible
func MakeGoInt(a Object) (int, error) {
	a, err := MakeInt(a)
	if err != nil {
		return 0, err
	}
	A, ok := a.(IGoInt)
	if ok {
		return A.GoInt()
	}
	return 0, ExceptionNewf(TypeError, "'%v' object cannot be interpreted as a go integer", a.Type().Name)
}

// Turns a into a go int64 if possible
func MakeGoInt64(a Object) (int64, error) {
	a, err := MakeInt(a)
	if err != nil {
		return 0, err
	}
	A, ok := a.(IGoInt64)
	if ok {
		return A.GoInt64()
	}
	return 0, ExceptionNewf(TypeError, "'%v' object cannot be interpreted as a go int64", a.Type().Name)
}

// Index the python Object returning an Int
//
// Will raise TypeError if Index can't be run on this object
func Index(a Object) (Int, error) {
	if fn, native := dispatch(a, "__index__"); fn == nil {
		a = native
	}
	if A, ok := a.(I__index__); ok {
		return A.M__index__()
	}

	if A, ok, err := TypeCall0(a, "__index__"); ok {
		if err != nil {
			return 0, err
		}

		if res, ok := A.(Int); ok {
			return res, nil
		}

		return 0, ExceptionNewf(TypeError, "__index__ returned non-int: (type %s)", A.Type().Name)
	}

	return 0, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", a.Type().Name)
}

// Index the python Object returning an int
//
// Will raise TypeError if Index can't be run on this object
//
// or IndexError if the Int won't fit!
func IndexInt(a Object) (int, error) {
	i, err := Index(a)
	if err != nil {
		return 0, err
	}
	intI := int(i)

	// Int might not fit in an int
	if Int(intI) != i {
		return 0, ExceptionNewf(IndexError, "cannot fit %d into an index-sized integer", i)
	}

	return intI, nil
}

// As IndexInt but if index is -ve addresses it from the end
//
// If index is out of range throws IndexError
func IndexIntCheck(a Object, max int) (int, error) {
	i, err := IndexInt(a)
	if err != nil && IsException(OverflowError, err) {
		return 0, ExceptionNewf(IndexError, "cannot fit 'int' into an index-sized integer")
	}
	if err != nil {
		return 0, err
	}
	if i < 0 {
		i += max
	}
	if i < 0 || i >= max {
		return 0, ExceptionNewf(IndexError, "index out of range")
	}
	return i, nil
}

// Returns the number of items of a sequence or mapping
func Len(self Object) (Object, error) {
	if isSubclassed(self) {
		fn, native := dispatch(self, "__len__")
		if fn != nil {
			res, _, err := callSpecial(fn, Tuple{self}, nil)
			return res, err
		}
		if native != self {
			return Len(native)
		}
	}
	if I, ok := self.(I__len__); ok {
		return I.M__len__()
	} else if res, ok, err := TypeCall0(self, "__len__"); ok {
		return res, err
	}
	return nil, ExceptionNewf(TypeError, "object of type '%s' has no len()", self.Type().Name)
}

// Return the result of not a
func Not(a Object) (Object, error) {
	b, err := MakeBool(a)
	if err != nil {
		return nil, err
	}
	switch b {
	case False:
		return True, nil
	case True:
		return False, nil
	}
	return nil, ExceptionNewf(TypeError, "bool() didn't return True or False")
}

// Calls function fnObj with args and kwargs in a new vm (or directly
// if Go code)
//
// kwargs should be nil if not required
//
// fnObj must be a callable type such as *py.Method or *py.Function
//
// The result is returned
func Call(fn Object, args Tuple, kwargs StringDict) (Object, error) {
	if I, ok := fn.(I__call__); ok {
		return I.M__call__(args, kwargs)
	}
	return nil, ExceptionNewf(TypeError, "'%s' object is not callable", fn.Type().Name)
}

// GetItem
func GetItem(self Object, key Object) (Object, error) {
	if isSubclassed(self) {
		fn, native := dispatch(self, "__getitem__")
		if fn != nil {
			res, _, err := callSpecial(fn, Tuple{self, key}, nil)
			return res, err
		}
		if native != self {
			return GetItem(native, key)
		}
	}
	if I, ok := self.(I__getitem__); ok {
		return I.M__getitem__(key)
	} else if res, ok, err := TypeCall1(self, "__getitem__", key); ok {
		return res, err
	}
	if class, ok := self.(*Type); ok && !class.IsInstance() {
		return typeItem(class, key)
	}
	return nil, ExceptionNewf(TypeError, "'%s' object is not subscriptable", self.Type().Name)
}

// SetItem
func SetItem(self Object, key Object, value Object) (Object, error) {
	if isSubclassed(self) {
		fn, native := dispatch(self, "__setitem__")
		if fn != nil {
			res, _, err := callSpecial(fn, Tuple{self, key, value}, nil)
			return res, err
		}
		if native != self {
			return nil, ExceptionNewf(TypeError, "'%s' object does not support item assignment", self.Type().Name)
		}
	}
	if I, ok := self.(I__setitem__); ok {
		return I.M__setitem__(key, value)
	} else if res, ok, err := TypeCall2(self, "__setitem__", key, value); ok {
		return res, err
	}

	return nil, ExceptionNewf(TypeError, "'%s' object does not support item assignment", self.Type().Name)
}

// Delitem
func DelItem(self Object, key Object) (Object, error) {
	if isSubclassed(self) {
		fn, native := dispatch(self, "__delitem__")
		if fn != nil {
			res, _, err := callSpecial(fn, Tuple{self, key}, nil)
			return res, err
		}
		if native != self {
			return nil, ExceptionNewf(TypeError, "'%s' object does not support item deletion", self.Type().Name)
		}
	}
	if I, ok := self.(I__delitem__); ok {
		return I.M__delitem__(key)
	} else if res, ok, err := TypeCall1(self, "__delitem__", key); ok {
		return res, err
	}
	return nil, ExceptionNewf(TypeError, "'%s' object does not support item deletion", self.Type().Name)
}

// readAttr reads a value that is found in a class: it calls the __get__ of a descriptor,
// which makes bound methods, reads properties etc.
func readAttr(value, instance, owner Object) (Object, error) {
	if I, ok := value.(I__get__); ok {
		return I.M__get__(instance, owner)
	}
	if classOf(value) != nil {
		if res, ok, err := TypeCall2(value, "__get__", instance, owner); ok {
			return res, err
		}
	}
	return value, nil
}

// isDataDescriptor reports whether a value of a class goes before the attributes of an instance.
func isDataDescriptor(value Object) bool {
	if _, ok := value.(I__set__); ok {
		return true
	}
	class := classOf(value)
	return class != nil && (class.Lookup("__set__") != nil || class.Lookup("__delete__") != nil)
}

// GetAttrString - returns the result or an err to be raised if not found
//
// If not found err will be an AttributeError
func GetAttrString(self Object, key string) (res Object, err error) {
	// Call __getattribute__ unconditionally if it exists
	if I, ok := self.(I__getattribute__); ok {
		return I.M__getattribute__(key)
	} else if findHooks(self).getAttribute {
		res, _, err = TypeCall1(self, "__getattribute__", Object(String(key)))
		return res, err
	}
	return getAttr(self, key)
}

// getAttr is object.__getattribute__.
func getAttr(self Object, key string) (res Object, err error) {
	object := subclassedOf(self)

	// The attributes of a class, which can come from its base classes
	if class, ok := self.(*Type); ok && !class.IsInstance() {
		switch key {
		case "__name__":
			return String(class.Name), nil
		case "__qualname__":
			if class.Qualname == "" {
				return String(class.Name), nil
			}
			return String(class.Qualname), nil
		case "__annotations__":
			// These are not those of a base class
			if value, ok := class.Dict[key]; ok {
				return value, nil
			}
			if class.Flags&TPFLAGS_HEAPTYPE == 0 {
				return nil, noAttribute(self, key)
			}
			return NewDict(), nil
		case "__mro__":
			if class == BoolType {
				return Tuple{BoolType, IntType, ObjectType}, nil // in Go it is another type
			}
			mro := class.Mro.Copy()
			if len(mro) == 0 {
				mro = Tuple{class}
			}
			if mro[len(mro)-1] != Object(ObjectType) {
				mro = append(mro, ObjectType)
			}
			return mro, nil
		case "__bases__":
			switch {
			case class == BoolType:
				return Tuple{IntType}, nil // in Go it is another type
			case len(class.Bases) > 0:
				return class.Bases.Copy(), nil
			case class.Base != nil:
				return Tuple{class.Base}, nil
			case class != ObjectType:
				return Tuple{ObjectType}, nil
			}
			return Tuple{}, nil
		}
		res = class.Lookup(key)
		meta := class.Type().NativeGetAttrOrNil(key)
		if res != nil && (meta == nil || !isDataDescriptor(meta)) {
			return readAttr(res, None, class)
		}
		if key == "__module__" && meta == nil {
			return String("builtins"), nil
		}
		if meta == nil && isSpecialName(key) {
			if method := nativeMethod(class, key); method != nil {
				return method, nil
			}
		}
	}
	if key == "__class__" {
		return self.Type(), nil
	}

	// Look up any __special__ methods as M__special__ and return a bound method
	if isSpecialName(key) && isSubclassed(self) {
		if fn, _ := dispatch(self, key); fn == nil {
			if method, err := boundNative(self, key); method != nil || err != nil {
				return method, err
			}
		}
	} else if isSpecialName(key) {
		objectValue := reflect.ValueOf(self)
		methodValue := objectValue.MethodByName("M" + key)
		if methodValue.IsValid() {
			return newBoundMethod(self, key, methodValue.Interface())
		}
	}

	if key == "__dict__" {
		switch x := self.(type) {
		case *Type:
			if x.IsInstance() {
				if x.ObjectType.noDict {
					return nil, noAttribute(self, key)
				}
				return attributesOf(x.Dict, &x.attrs, x.ObjectType), nil
			}
			attributes := NewDict() // changing it does not change the class
			for _, name := range x.names() {
				if err := attributes.Set(String(name), x.Dict[name]); err != nil {
					return nil, err
				}
			}
			return attributes, nil
		case *Exception:
			return attributesOf(x.GetDict(), &x.attrs, nil), nil
		case *Module:
			return x.Globals, nil
		}
		if object != nil {
			if object.class.noDict {
				return nil, noAttribute(self, key)
			}
			return attributesOf(object.dict, &object.attrs, object.class), nil
		}
	}

	// A descriptor in the type that can be set goes before the instance dictionary
	t := self.Type()
	value := t.NativeGetAttrOrNil(key)
	if value != nil && isDataDescriptor(value) {
		return readAttr(value, self, t)
	}

	// Look in the instance dictionary if it exists
	if object != nil {
		if res, ok := object.dict[key]; ok {
			return res, nil
		}
	}
	if I, ok := self.(IGetDict); ok {
		dict := I.GetDict()
		res, ok = dict[key]
		if ok {
			return res, err
		}
	}

	// Now use what is in type's dictionary etc
	if value != nil {
		return readAttr(value, self, t)
	}

	// And now only if not found call __getattr__
	if I, ok := self.(I__getattr__); ok {
		return I.M__getattr__(key)
	} else if res, ok, err = TypeCall1(self, "__getattr__", Object(String(key))); ok {
		return res, err
	}

	// Not found - return nil
	return nil, noAttribute(self, key)
}

// noAttribute is the error for an attribute that is not there.
func noAttribute(self Object, key string) error {
	switch x := self.(type) {
	case *Module:
		name, _ := x.Globals["__name__"].(String)
		return ExceptionNewf(AttributeError, "module '%s' has no attribute '%s'", string(name), key)
	case *Type:
		if !x.IsInstance() {
			return ExceptionNewf(AttributeError, "type object '%s' has no attribute '%s'", x.Name, key)
		}
	}
	return ExceptionNewf(AttributeError, "'%s' object has no attribute '%s'", self.Type().Name, key)
}

// GetAttrErr - returns the result or an err to be raised if not found
//
// If not found an AttributeError will be returned
func GetAttr(self Object, keyObj Object) (res Object, err error) {
	key, err := AttributeName(keyObj)
	if err != nil {
		return nil, err
	}
	return GetAttrString(self, key)
}

// SetAttrString
func SetAttrString(self Object, key string, value Object) (Object, error) {
	if t, ok := self.(*Type); ok && t.isBuiltin() {
		return nil, ExceptionNewf(TypeError, "can't set attributes of built-in/extension type '%s'", t.Name)
	}

	if class, ok := self.(*Type); ok && !class.IsInstance() && (key == "__name__" || key == "__qualname__") {
		name, ok := value.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "can only assign string to %s.%s, not '%s'", class.Name, key, value.Type().Name)
		}
		if key == "__name__" {
			class.Name = string(name)
		} else {
			class.Qualname = string(name)
		}
		return None, nil
	}

	// The __setattr__ of a script goes before everything else
	if findHooks(self).setAttr {
		res, _, err := TypeCall2(self, "__setattr__", String(key), value)
		return res, err
	}
	return setAttr(self, key, value)
}

// objectSetAttr and objectDelAttr are object.__setattr__ and object.__delattr__.
var (
	objectSetAttr = MustNewMethod("__setattr__", func(self Object, args Tuple) (Object, error) {
		if err := checkArgs("__setattr__", args, 2, 2); err != nil {
			return nil, err
		}
		key, err := AttributeName(args[0])
		if err != nil {
			return nil, err
		}
		if class, ok := self.(*Type); ok && class.isBuiltin() {
			return nil, ExceptionNewf(TypeError, "can't set attributes of built-in/extension type '%s'", class.Name)
		}
		return setAttr(self, key, args[1])
	}, 0, "Implement setattr(self, name, value).")
	objectDelAttr = MustNewMethod("__delattr__", func(self Object, args Tuple) (Object, error) {
		if err := checkArgs("__delattr__", args, 1, 1); err != nil {
			return nil, err
		}
		key, err := AttributeName(args[0])
		if err != nil {
			return nil, err
		}
		if class, ok := self.(*Type); ok && class.isBuiltin() {
			return nil, ExceptionNewf(TypeError, "can't set attributes of built-in/extension type '%s'", class.Name)
		}
		return None, deleteAttr(self, key)
	}, 0, "Implement delattr(self, name).")
)

func setAttr(self Object, key string, value Object) (Object, error) {
	// First look in type's dictionary etc for a property that could
	// be set - do this before looking in the instance dictionary
	setter := self.Type().NativeGetAttrOrNil(key)
	if setter != nil {
		// Call __set__ which writes properties etc
		if I, ok := setter.(I__set__); ok {
			return I.M__set__(self, value)
		}
		if classOf(setter) != nil {
			if _, ok, err := TypeCall2(setter, "__set__", self, value); ok {
				return None, err
			}
		}
	}

	// If we have __setattr__ then use that
	if I, ok := self.(I__setattr__); ok {
		return I.M__setattr__(key, value)
	}

	if class := classOf(self); class != nil && class.noDict {
		if setter != nil {
			return nil, ExceptionNewf(AttributeError, "'%s' object attribute '%s' is read-only", class.Name, key)
		}
		return nil, noAttribute(self, key)
	}
	if key == "__dict__" {
		switch x := self.(type) {
		case *Type:
			if x.IsInstance() {
				dict, err := x.attrs.share(value)
				if err == nil {
					x.Dict = dict
				}
				return None, err
			}
		case *Exception:
			dict, err := x.attrs.share(value)
			if err == nil {
				x.Dict = dict
			}
			return None, err
		}
		if object := subclassedOf(self); object != nil {
			dict, err := object.attrs.share(value)
			if err == nil {
				object.dict = dict
			}
			return None, err
		}
	}

	// Otherwise set the attribute in the instance dictionary if
	// possible
	if object := subclassedOf(self); object != nil {
		n := len(object.dict)
		object.dict[key] = value
		if len(object.dict) != n {
			object.attrs.add(key, object.class)
		}
		return None, nil
	}
	if I, ok := self.(IGetDict); ok {
		dict := I.GetDict()
		if dict == nil {
			return nil, ExceptionNewf(SystemError, "nil Dict in %s", self.Type().Name)
		}
		before := dict[key]
		n := len(dict)
		dict[key] = value
		if attrs := attrsOf(self); attrs != nil && len(dict) != n {
			attrs.add(key, classOf(self))
		}
		classChanged(self, key, before, value)
		if class, ok := self.(*Type); ok && key == "__abstractmethods__" && !class.IsInstance() {
			abstract, err := ObjectIsTrue(value)
			if err != nil {
				return nil, err
			}
			class.Flags &^= TPFLAGS_IS_ABSTRACT
			if abstract {
				class.Flags |= TPFLAGS_IS_ABSTRACT
			}
		}
		return None, nil
	}

	// If not blow up
	return nil, noAttribute(self, key)
}

// SetAttr
func SetAttr(self Object, keyObj Object, value Object) (Object, error) {
	key, err := AttributeName(keyObj)
	if err != nil {
		return nil, err
	}
	return SetAttrString(self, key, value)
}

// DeleteAttrString
func DeleteAttrString(self Object, key string) error {
	if t, ok := self.(*Type); ok && t.isBuiltin() {
		return ExceptionNewf(TypeError, "can't set attributes of built-in/extension type '%s'", t.Name)
	}

	// The __delattr__ of a script goes before everything else
	class := classOf(self)
	if t, ok := self.(*Type); ok && class == nil && t.Type().Flags&TPFLAGS_HEAPTYPE != 0 {
		class = t.Type() // the metaclass
	}
	if class != nil {
		if fn := class.Lookup("__delattr__"); fn != nil && fn != Object(objectDelAttr) {
			_, _, err := TypeCall1(self, "__delattr__", String(key))
			return err
		}
	}
	return deleteAttr(self, key)
}

func deleteAttr(self Object, key string) error {
	// First look in type's dictionary etc for a property that could
	// be set - do this before looking in the instance dictionary
	deleter := self.Type().NativeGetAttrOrNil(key)
	if deleter != nil {
		// Call __set__ which writes properties etc
		if I, ok := deleter.(I__delete__); ok {
			_, err := I.M__delete__(self)
			return err
		}
		if classOf(deleter) != nil {
			if _, ok, err := TypeCall1(deleter, "__delete__", self); ok {
				return err
			}
		}
	}

	// If we have __delattr__ then use that
	if I, ok := self.(I__delattr__); ok {
		_, err := I.M__delattr__(key)
		return err
	}

	// Otherwise delete the attribute from the instance dictionary
	// if possible
	if object := subclassedOf(self); object != nil {
		if _, ok := object.dict[key]; ok {
			delete(object.dict, key)
			object.attrs.remove(key)
			return nil
		}
	}
	if I, ok := self.(IGetDict); ok {
		dict := I.GetDict()
		if dict == nil {
			return ExceptionNewf(SystemError, "nil Dict in %s", self.Type().Name)
		}
		if before, ok := dict[key]; ok {
			delete(dict, key)
			if attrs := attrsOf(self); attrs != nil {
				attrs.remove(key)
			}
			classChanged(self, key, before, nil)
			return nil
		}
	}

	// If not blow up
	return noAttribute(self, key)
}

// DeleteAttr
func DeleteAttr(self Object, keyObj Object) error {
	key, err := AttributeName(keyObj)
	if err != nil {
		return err
	}
	return DeleteAttrString(self, key)
}

// Calls __str__ on the object
//
// Calls __repr__ on the object or returns a sensible default
func Repr(self Object) (Object, error) {
	if isSubclassed(self) {
		fn, native := dispatch(self, "__repr__")
		if fn != nil {
			res, _, err := callSpecial(fn, Tuple{self}, nil)
			return res, err
		}
		if native != self {
			return Repr(native)
		}
	}
	if I, ok := self.(I__repr__); ok {
		return I.M__repr__()
	} else if res, ok, err := TypeCall0(self, "__repr__"); ok {
		return res, err
	}
	return String(fmt.Sprintf("<%s instance at %p>", self.Type().Name, self)), nil
}

// DebugRepr - see Repr but returns the repr or error as a string
func DebugRepr(self Object) string {
	res, err := Repr(self)
	if err != nil {
		return fmt.Sprintf("Repr(%s) returned %v", self.Type().Name, err)
	}
	str, ok := res.(String)
	if !ok {
		return fmt.Sprintf("Repr(%s) didn't return a string", self.Type().Name)
	}
	return string(str)
}

// Calls __str__ on the object and if not found calls __repr__
func Str(self Object) (Object, error) {
	if object := subclassedOf(self); object != nil {
		if fn := object.class.scripted("__str__"); fn != nil {
			res, _, err := callSpecial(fn, Tuple{self}, nil)
			return res, err
		}
		return Repr(self)
	}
	if I, ok := self.(I__str__); ok {
		return I.M__str__()
	} else if res, ok, err := TypeCall0(self, "__str__"); ok {
		return res, err
	}
	return Repr(self)
}

// Returns object as a string
//
// Calls Str then makes sure the output is a string
func StrAsString(self Object) (string, error) {
	res, err := Str(self)
	if err != nil {
		return "", err
	}
	str, ok := res.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "result of __str__ must be string, not '%s'", res.Type().Name)
	}
	return string(str), nil
}

// Returns object as a string
//
// Calls Repr then makes sure the output is a string
func ReprAsString(self Object) (string, error) {
	res, err := Repr(self)
	if err != nil {
		return "", err
	}
	str, ok := res.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "result of __repr__ must be string, not '%s'", res.Type().Name)
	}
	return string(str), nil
}

// Returns an iterator object
//
// Call __Iter__ Returns an iterator object
//
// If object is sequence object, create an iterator
func Iter(self Object) (res Object, err error) {
	if isSubclassed(self) {
		fn, native := dispatch(self, "__iter__")
		if fn != nil {
			res, _, err := callSpecial(fn, Tuple{self}, nil)
			return res, err
		}
		if native != self {
			return Iter(native)
		}
	}
	if I, ok := self.(I__iter__); ok {
		return I.M__iter__()
	} else if res, ok, err = TypeCall0(self, "__iter__"); ok {
		return res, err
	}
	if ObjectIsSequence(self) {
		return NewIterator(self), nil
	}
	return nil, ExceptionNewf(TypeError, "'%s' object is not iterable", self.Type().Name)
}

// Callable returns whether the object can be called.
func Callable(value Object) bool {
	if t, ok := value.(*Type); ok && t.IsInstance() {
		return t.ObjectType.Lookup("__call__") != nil // an instance of a class
	}
	_, ok := value.(I__call__)
	return ok || special(value, "__call__") != nil
}
