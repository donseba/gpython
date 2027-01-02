// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Property object

package py

// A python Property object
type Property struct {
	Fget func(self Object) (Object, error)
	Fset func(self, value Object) error
	Fdel func(self Object) error
	Doc  string

	name string // in the class

	// The functions of a property that is made by a script
	get, set, del Object
}

var PropertyType = NewTypeX("property", "property(fget=None, fset=None, fdel=None, doc=None) -> an attribute that calls functions", PropertyNew, nil)

func init() {
	// The functions, for a script that looks at them
	for name, get := range map[string]func(p *Property) Object{
		"fget":    func(p *Property) Object { return p.get },
		"fset":    func(p *Property) Object { return p.set },
		"fdel":    func(p *Property) Object { return p.del },
		"__doc__": func(p *Property) Object { return String(p.Doc) },
		"__isabstractmethod__": func(p *Property) Object {
			for _, fn := range []Object{p.get, p.set, p.del} {
				if fn != nil && isAbstract(fn) {
					return True
				}
			}
			return False
		},
	} {
		PropertyType.Dict[name] = &Property{Fget: func(self Object) (Object, error) {
			if value := get(self.(*Property)); value != nil && value != Object(String("")) {
				return value, nil
			}
			return None, nil
		}}
	}
	for _, t := range []*Type{ClassMethodType, StaticMethodType} {
		t.Dict["__isabstractmethod__"] = &Property{Fget: func(self Object) (Object, error) {
			switch x := self.(type) {
			case *ClassMethod:
				return NewBool(isAbstract(x.Callable)), nil
			case *StaticMethod:
				return NewBool(isAbstract(x.Callable)), nil
			}
			return False, nil
		}}
	}

	change := func(name, doc string, set func(p *Property, fn Object)) {
		PropertyType.Dict[name] = MustNewMethod(name, func(self Object, fn Object) (Object, error) {
			p, ok := self.(*Property)
			if !ok {
				return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a 'property' object", name)
			}
			next := *p
			set(&next, fn)
			return newProperty(next.get, next.set, next.del, next.Doc), nil
		}, 0, doc)
	}
	change("getter", "getter(function) -> the property with another function to get the value", func(p *Property, fn Object) { p.get = fn })
	change("setter", "setter(function) -> the property with a function to set the value", func(p *Property, fn Object) { p.set = fn })
	change("deleter", "deleter(function) -> the property with a function to delete the value", func(p *Property, fn Object) { p.del = fn })
}

// isAbstract returns whether a function is marked by abc.abstractmethod.
func isAbstract(fn Object) bool {
	value, err := GetAttrString(fn, "__isabstractmethod__")
	return err == nil && value == True
}

// PropertyNew makes the property of a script.
func PropertyNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var get, set, del, doc Object = None, None, None, None
	err := ParseTupleAndKeywords(args, kwargs, "|OOOO:property", []string{"fget", "fset", "fdel", "doc"}, &get, &set, &del, &doc)
	if err != nil {
		return nil, err
	}
	text, _ := doc.(String)
	return newProperty(get, set, del, string(text)), nil
}

func newProperty(get, set, del Object, doc string) *Property {
	p := &Property{Doc: doc, get: get, set: set, del: del}
	if get != nil && get != None {
		p.Fget = func(self Object) (Object, error) { return Call(get, Tuple{self}, nil) }
	}
	if set != nil && set != None {
		p.Fset = func(self, value Object) error {
			_, err := Call(set, Tuple{self, value}, nil)
			return err
		}
	}
	if del != nil && del != None {
		p.Fdel = func(self Object) error {
			_, err := Call(del, Tuple{self}, nil)
			return err
		}
	}
	return p
}

// Type of this object
func (o *Property) Type() *Type {
	return PropertyType
}

func (p *Property) missing(instance Object, function string) error {
	class := instance.Type().Name
	if m, ok := p.get.(*Method); ok && m.Module == nil {
		return ExceptionNewf(AttributeError, "can't set attribute") // a field of a namedtuple
	}
	switch {
	case p.get == nil && p.set == nil && p.del == nil && p.Fget != nil:
		return ExceptionNewf(AttributeError, "attribute of '%s' objects is not writable", class)
	case p.name == "":
		return ExceptionNewf(AttributeError, "property of '%s' object has no %s", class, function)
	}
	return ExceptionNewf(AttributeError, "property '%s' of '%s' object has no %s", p.name, class, function)
}

func (p *Property) M__get__(instance, owner Object) (Object, error) {
	if instance == None {
		return p, nil // from the class
	}
	if p.Fget == nil {
		return nil, p.missing(instance, "getter")
	}
	return p.Fget(instance)
}

func (p *Property) M__set__(instance, value Object) (Object, error) {
	if p.Fset == nil {
		return nil, p.missing(instance, "setter")
	}
	return None, p.Fset(instance, value)
}

func (p *Property) M__delete__(instance Object) (Object, error) {
	if p.Fdel == nil {
		return nil, p.missing(instance, "deleter")
	}
	return None, p.Fdel(instance)
}

// Interfaces
var _ I__get__ = (*Property)(nil)
var _ I__set__ = (*Property)(nil)
var _ I__delete__ = (*Property)(nil)

// Functions returns the functions of a script that the property calls.
func (p *Property) Functions() []Object {
	var out []Object
	for _, fn := range []Object{p.get, p.set, p.del} {
		if fn != nil {
			out = append(out, fn)
		}
	}
	return out
}
