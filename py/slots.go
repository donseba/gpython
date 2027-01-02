// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package py

import (
	"fmt"
	"strings"
)

// Slot is an attribute of a class with __slots__.
type Slot struct {
	name  string
	class *Type
}

var SlotType = NewType("member_descriptor", "")

// Type of this object
func (s *Slot) Type() *Type { return SlotType }

func (s *Slot) M__repr__() (Object, error) {
	return String(fmt.Sprintf("<member '%s' of '%s' objects>", s.name, s.class.Name)), nil
}

func (s *Slot) GetDict() StringDict {
	return StringDict{"__name__": String(s.name), "__objclass__": s.class}
}

// attrsOf returns where the slots of an object are.
func attrsOf(v Object) *attrOrder {
	if object := subclassedOf(v); object != nil {
		return &object.attrs
	}
	switch x := v.(type) {
	case *Type:
		if x.IsInstance() {
			return &x.attrs
		}
	case *Exception:
		return &x.attrs
	case *Function:
		return &x.attrs
	}
	return nil
}

func (s *Slot) of(instance Object) (*attrOrder, error) {
	attrs := attrsOf(instance)
	if attrs == nil || !instance.Type().IsSubtype(s.class) {
		return nil, ExceptionNewf(TypeError, "descriptor '%s' for '%s' objects doesn't apply to a '%s' object", s.name, s.class.Name, instance.Type().Name)
	}
	return attrs, nil
}

func (s *Slot) M__get__(instance, owner Object) (Object, error) {
	if instance == None {
		return s, nil // from the class
	}
	attrs, err := s.of(instance)
	if err != nil {
		return nil, err
	}
	if value, ok := attrs.slots[s]; ok {
		return value, nil
	}
	return nil, noAttribute(instance, s.name)
}

func (s *Slot) M__set__(instance, value Object) (Object, error) {
	attrs, err := s.of(instance)
	if err != nil {
		return nil, err
	}
	if attrs.slots == nil {
		attrs.slots = map[*Slot]Object{}
	}
	attrs.slots[s] = value
	return None, nil
}

func (s *Slot) M__delete__(instance Object) (Object, error) {
	attrs, err := s.of(instance)
	if err != nil {
		return nil, err
	}
	if _, ok := attrs.slots[s]; !ok {
		return nil, ExceptionNewf(AttributeError, "%s", s.name)
	}
	delete(attrs.slots, s)
	return None, nil
}

// readSlots reads the __slots__ of a class that is made. It returns the slots, and whether
// the objects can have other attributes as well.
func readSlots(class *Type, value Object, dict StringDict) (slots []*Slot, hasDict bool, err error) {
	var items []Object
	if name, ok := Native(value).(String); ok {
		items = []Object{name}
	} else if items, err = SequenceTuple(value); err != nil {
		return nil, false, err
	}
	for _, item := range items {
		text, ok := Native(item).(String)
		if !ok {
			return nil, false, ExceptionNewf(TypeError, "__slots__ items must be strings, not '%s'", item.Type().Name)
		}
		name := string(text)
		if !isIdentifier(name) {
			return nil, false, ExceptionNewf(TypeError, "__slots__ must be identifiers")
		}
		switch name {
		case "__dict__":
			hasDict = true
			continue
		case "__weakref__":
			continue
		}
		if strings.HasPrefix(name, "__") && !strings.HasSuffix(name, "__") {
			if private := strings.TrimLeft(class.Name, "_"); private != "" {
				name = "_" + private + name
			}
		}
		if _, ok := dict[name]; ok {
			return nil, false, ExceptionNewf(ValueError, "'%s' in __slots__ conflicts with class variable", name)
		}
		slots = append(slots, &Slot{name: name, class: class})
	}
	switch class.native {
	case nil, ListType, DictType, SetType, DequeType, StringType, FloatType, ComplexType, FrozenSetType:
	default:
		if len(slots) > 0 && class.native != OrderedDictType && class.native != DefaultDictType && class.native != CounterType {
			return nil, false, ExceptionNewf(TypeError, "nonempty __slots__ not supported for subtype of '%s'", class.native.Name)
		}
	}
	return slots, hasDict, nil
}

// slotBase returns the class that has the last slots of a class, or nil.
func (t *Type) slotBase() *Type {
	for _, base := range t.Mro {
		if class, ok := base.(*Type); ok && class.hasSlots {
			return class
		}
	}
	return nil
}
