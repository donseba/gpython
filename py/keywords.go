// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package py

// Keywords are the keyword arguments of a call, in their order. A Go function that gets
// them as a StringDict does not know the order.
type Keywords struct {
	Names  []string
	Values []Object
}

// Len returns the number of arguments.
func (k Keywords) Len() int { return len(k.Names) }

// Add adds an argument. The name can not be there yet.
func (k *Keywords) Add(name string, value Object) {
	k.Names = append(k.Names, name)
	k.Values = append(k.Values, value)
}

// Has reports whether there is an argument with a name.
func (k Keywords) Has(name string) bool {
	for _, other := range k.Names {
		if other == name {
			return true
		}
	}
	return false
}

// StringDict returns the arguments for a Go function, or nil when there are none.
func (k Keywords) StringDict() StringDict {
	if len(k.Names) == 0 {
		return nil
	}
	kwargs := make(StringDict, len(k.Names))
	for i, name := range k.Names {
		kwargs[name] = k.Values[i]
	}
	return kwargs
}

// Dict returns the arguments as the dict that a script gets for **kwargs.
func (k Keywords) Dict() *Dict {
	d := NewDict()
	for i, name := range k.Names {
		_ = d.Set(String(name), k.Values[i]) // a str always has a hash
	}
	return d
}

// KeywordsOf returns the arguments of a call by Go. They are sorted, as a StringDict has no order.
func KeywordsOf(kwargs StringDict) Keywords {
	var k Keywords
	if len(kwargs) == 0 {
		return k
	}
	for _, key := range kwargs.Keys() {
		name := string(key.(String))
		k.Add(name, kwargs[name])
	}
	return k
}

// I_callKeywords is a callable for which the order of the keyword arguments matters.
type I_callKeywords interface {
	CallKeywords(args Tuple, keywords Keywords) (Object, error)
}

// CallKeywords is Call with keyword arguments that have an order.
func CallKeywords(fn Object, args Tuple, keywords Keywords) (Object, error) {
	if I, ok := fn.(I_callKeywords); ok && keywords.Len() > 0 {
		return I.CallKeywords(args, keywords)
	}
	return Call(fn, args, keywords.StringDict())
}

// callSpecialKeywords is callSpecial with keyword arguments that have an order.
func callSpecialKeywords(fn Object, args Tuple, keywords Keywords) (Object, error) {
	if m, ok := fn.(*Method); ok && m.self == nil && len(args) > 0 {
		return m.callKeywords(args[0], args[1:], keywords)
	}
	return CallKeywords(fn, args, keywords)
}

// CallKeywords calls a Go function.
func (m *Method) CallKeywords(args Tuple, keywords Keywords) (Object, error) {
	self := Object(m.Module)
	if m.unbound {
		if len(args) == 0 {
			return nil, ExceptionNewf(TypeError, "descriptor '%s' needs an argument", m.Name)
		}
		self, args = args[0], args[1:]
	}
	return m.callKeywords(self, args, keywords)
}

func (m *Method) callKeywords(self Object, args Tuple, keywords Keywords) (res Object, err error) {
	if f, ok := m.method.(func(self Object, args Tuple, keywords Keywords) (Object, error)); ok {
		defer m.wrongType(&err)
		self, args = m.nativeCall(self, args)
		return f(self, args, keywords)
	}
	return m.CallWithKeywords(self, args, keywords.StringDict())
}

// CallKeywords calls the method with its object as the first argument.
func (bm *BoundMethod) CallKeywords(args Tuple, keywords Keywords) (Object, error) {
	if m, ok := bm.Method.(*Method); ok {
		return m.callKeywords(bm.Self, args, keywords)
	}
	return CallKeywords(bm.Method, append(Tuple{bm.Self}, args...), keywords)
}

// CallKeywords calls a function of a script.
func (f *Function) CallKeywords(args Tuple, keywords Keywords) (Object, error) {
	return VmEvalKeywords(f.Context, f.Code, f.Globals, f.Code.NewLocals(), args, keywords, f.Defaults, f.KwDefaults, f.Closure)
}

// CallKeywords makes a value of the type.
func (a *GenericAlias) CallKeywords(args Tuple, keywords Keywords) (Object, error) {
	return CallKeywords(a.Origin, args, keywords)
}
