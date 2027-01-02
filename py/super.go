// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Super object

package py

var SuperType = NewType("super", "super() -> the methods of the base classes, for use in a method")

// Super finds the attributes of a value in the classes after a class.
type Super struct {
	class *Type  // look after this class
	self  Object // the instance, or a class in a classmethod
	owner *Type  // the class of self
}

// NewSuper returns super(class, self)
func NewSuper(class, self Object) (*Super, error) {
	t, ok := class.(*Type)
	if !ok {
		return nil, ExceptionNewf(TypeError, "super() argument 1 must be type, not %s", class.Type().Name)
	}
	owner := self.Type()
	if !owner.IsSubtype(t) {
		if owner, ok = self.(*Type); !ok || !owner.IsSubtype(t) {
			return nil, ExceptionNewf(TypeError, "super(type, obj): obj must be an instance or subtype of type")
		}
	}
	return &Super{class: t, self: self, owner: owner}, nil
}

// Type of this object
func (s *Super) Type() *Type { return SuperType }

var superInit = MustNewMethod("__init__", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if e, ok := self.(*Exception); ok {
		e.Args = args.Copy()
	} else if t, ok := self.(*Type); ok && t.IsInstance() && len(args)+len(kwargs) != 0 {
		return nil, ExceptionNewf(TypeError, "object.__init__() takes exactly one argument (the instance to initialize)")
	}
	return None, nil
}, 0, "__init__()")

func (s *Super) M__getattribute__(name string) (Object, error) {
	mro := s.owner.Mro
	for i, class := range mro {
		if class != Object(s.class) {
			continue
		}
		for _, base := range mro[i+1:] {
			value, ok := base.(*Type).Dict[name]
			if !ok {
				continue
			}
			if s.self == Object(s.owner) {
				return readAttr(value, None, s.owner)
			}
			return readAttr(value, s.self, s.owner)
		}
	}
	if s.self != Object(s.owner) {
		if method, err := boundNative(s.self, name); method != nil || err != nil {
			return method, err
		}
		if method := objectMethod(s.self, name); method != nil {
			return method, nil
		}
	}
	if name == "__init__" {
		return NewBoundMethod(s.self, superInit), nil
	}
	return nil, ExceptionNewf(AttributeError, "'super' object has no attribute '%s'", name)
}

// objectMethod returns a special method of object, for a class that changes it and uses
// the one of object as well. It returns nil when there is none.
func objectMethod(self Object, name string) Object {
	var method interface{}
	switch name {
	case "__eq__":
		method = func(_, other Object) (Object, error) {
			if isSame(self, other) {
				return True, nil
			}
			return NotImplemented, nil
		}
	case "__ne__":
		method = func(_, other Object) (Object, error) {
			if isSame(self, other) {
				return False, nil
			}
			return NotImplemented, nil
		}
	case "__repr__":
		method = func(_ Object) (Object, error) { return objectRepr(self), nil }
	case "__str__":
		method = func(_ Object) (Object, error) { return Repr(self) }
	case "__getattribute__":
		method = func(_, key Object) (Object, error) {
			name, err := AttributeName(key)
			if err != nil {
				return nil, err
			}
			return getAttr(self, name)
		}
	default:
		return nil
	}
	return MustNewMethod(name, method, 0, "")
}
