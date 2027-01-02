// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package py

// attrOrder has the names of the attributes of an object in the order in which they were
// set, as a StringDict has no order.
type attrOrder struct {
	names []string
	slots map[*Slot]Object // the values of __slots__
	link  *attrOrder       // for an object that shares its __dict__ with another one
}

// add adds a new name. Most objects of a class get the same attributes in the same order,
// so they use the names of the class as long as these are right.
func (o *attrOrder) add(name string, class *Type) {
	if o.link != nil {
		o.link.add(name, nil)
		return
	}
	n := len(o.names)
	if class == nil || class.Flags&TPFLAGS_HEAPTYPE == 0 {
		o.names = append(o.names, name)
		return
	}
	shared := class.instanceNames
	if n < len(shared) && shared[n] == name && (n == 0 || &shared[0] == &o.names[0]) {
		o.names = shared[: n+1 : n+1]
		return
	}
	isLast := n == len(shared) && (n == 0 || &shared[0] == &o.names[0])
	if isLast {
		class.instanceNames = append(shared, name)
		o.names = class.instanceNames[: n+1 : n+1]
		return
	}
	o.names = append(o.names, name) // makes a copy when the names are shared
}

func (o *attrOrder) remove(name string) {
	if o.link != nil {
		o.link.remove(name)
		return
	}
	if n := len(o.names) - 1; n >= 0 && o.names[n] == name {
		o.names = o.names[:n:n]
		return
	}
	for i, other := range o.names {
		if other == name {
			// The names can be shared, so they are copied
			o.names = append(o.names[:i:i], o.names[i+1:]...)
			return
		}
	}
}

// Attributes is the dict with the attributes of an object, such as x.__dict__. Changing
// it changes the object.
type Attributes struct {
	StringDict
	order *attrOrder
	class *Type
}

// attributesOf returns the __dict__ of an object.
func attributesOf(values StringDict, order *attrOrder, class *Type) *Attributes {
	if order.link != nil {
		order = order.link
	}
	return &Attributes{StringDict: values, order: order, class: class}
}

// share returns the attributes for an object of which the __dict__ is set to value. All
// objects that get the same dict share it.
func (o *attrOrder) share(value Object) (StringDict, error) {
	switch d := value.(type) {
	case *Attributes:
		if d.order != o {
			o.names, o.link = nil, d.order
		}
		return d.StringDict, nil
	case *Dict:
		if d.attributes == nil {
			a := &Attributes{StringDict: NewStringDict(), order: &attrOrder{}}
			if err := updateMapping(a, d); err != nil {
				return nil, err
			}
			d.attributes = a
		}
		o.names, o.link = nil, d.attributes.order
		return d.attributes.StringDict, nil
	case StringDict:
		*o = attrOrder{names: NewAttributes(d, nil).order.names, slots: o.slots}
		return d, nil
	}
	return nil, ExceptionNewf(TypeError, "__dict__ must be set to a dictionary, not a '%s'", value.Type().Name)
}

// NewAttributes returns values as a dict in which the keys have the order of names. Names
// that are not in values are ignored, and the other keys of values come first.
func NewAttributes(values StringDict, names []string) *Attributes {
	order := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, name := range names {
		if _, ok := values[name]; ok && !seen[name] {
			seen[name] = true
			order = append(order, name)
		}
	}
	a := &Attributes{StringDict: values, order: &attrOrder{names: order}}
	if len(order) < len(values) {
		var others []string
		for _, key := range values.Keys() {
			if name := string(key.(String)); !seen[name] {
				others = append(others, name)
			}
		}
		a.order.names = append(others, order...)
	}
	return a
}

// Keys returns the names in their order.
func (a *Attributes) Keys() []Object {
	if len(a.order.names) != len(a.StringDict) {
		// Go code has changed the StringDict
		a.order.names = NewAttributes(a.StringDict, a.order.names).order.names
	}
	keys := make([]Object, len(a.order.names))
	for i, name := range a.order.names {
		if _, ok := a.StringDict[name]; !ok {
			a.order.remove(name)
			return a.Keys()
		}
		keys[i] = String(name)
	}
	return keys
}

// Set sets an attribute.
func (a *Attributes) Set(key, value Object) error {
	n := len(a.StringDict)
	if err := a.StringDict.Set(key, value); err != nil {
		return err
	}
	if len(a.StringDict) != n {
		a.order.add(string(Native(key).(String)), a.class)
	}
	return nil
}

// Delete removes an attribute, and reports whether it was there.
func (a *Attributes) Delete(key Object) (bool, error) {
	ok, err := a.StringDict.Delete(key)
	if ok {
		a.order.remove(string(Native(key).(String)))
	}
	return ok, err
}

func (a *Attributes) M__str__() (Object, error)  { return containerRepr(a) }
func (a *Attributes) M__repr__() (Object, error) { return containerRepr(a) }
func (a *Attributes) M__iter__() (Object, error) { return NewIterator(Tuple(a.Keys())), nil }
func (a *Attributes) M__delitem__(key Object) (Object, error) {
	return mappingDelItem(a, key)
}
func (a *Attributes) M__setitem__(key, value Object) (Object, error) { return None, a.Set(key, value) }
func (a *Attributes) M__eq__(other Object) (Object, error)           { return mappingIsEqual(a, other, true) }
func (a *Attributes) M__ne__(other Object) (Object, error)           { return mappingIsEqual(a, other, false) }
func (a *Attributes) M__or__(other Object) (Object, error)           { return mergeDicts(a, other) }
func (a *Attributes) M__ror__(other Object) (Object, error)          { return mergeDicts(other, a) }
func (a *Attributes) M__ior__(other Object) (Object, error)          { return a, updateMapping(a, other) }

// setAttribute sets an attribute of an instance of a class of a script.
func (t *Type) setAttribute(name string, value Object) {
	n := len(t.Dict)
	t.Dict[name] = value
	if len(t.Dict) != n {
		t.attrs.add(name, t.ObjectType)
	}
}
