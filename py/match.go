// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// What the match statement needs to know about values

package py

// registered returns whether a class of a script is registered as a class of
// collections.abc, or is based on it.
func registered(v Object, name string) bool {
	class := classOf(v)
	if class == nil {
		return false
	}
	for _, base := range class.Mro {
		t, ok := base.(*Type)
		if !ok || t.Name != name {
			continue
		}
		if module, ok := t.Dict["__module__"].(String); ok && (module == "collections.abc" || module == "_collections_abc") {
			return true
		}
	}
	return false
}

// IsSequencePattern returns whether a value can match a pattern such as [a, b]. These are
// sequences that are not text.
func IsSequencePattern(v Object) bool {
	switch Native(v).(type) {
	case *List, Tuple, *Range, *Deque:
		return true
	}
	return registered(v, "Sequence")
}

// MatchMapping returns the values of the keys, or nil when v is not a mapping that has all
// of them. With rest there is a dict with the other keys at the end.
func MatchMapping(v Object, keys Tuple, rest bool) (Tuple, error) {
	mapping, isNative := v.(Mapping)
	if _, ok := v.(*Attributes); !ok && isNative {
		_, isNative = v.(*Dict)
		_, isText := v.(StringDict)
		isNative = isNative || isText
	}
	if !isNative && !registered(v, "Mapping") {
		return nil, nil
	}
	seen := NewDict()
	values := make(Tuple, 0, len(keys)+1)
	missing := Object(&List{})
	for _, key := range keys {
		if _, ok, err := seen.Get(key); err != nil {
			return nil, err
		} else if ok {
			text, err := ReprAsString(key)
			if err != nil {
				return nil, err
			}
			return nil, ExceptionNewf(ValueError, "mapping pattern checks duplicate key (%s)", text)
		}
		if err := seen.Set(key, True); err != nil {
			return nil, err
		}
		if isNative {
			value, ok, err := mapping.Get(key)
			if err != nil || !ok {
				return nil, err
			}
			values = append(values, value)
			continue
		}
		get, err := GetAttrString(v, "get")
		if err != nil {
			return nil, err
		}
		value, err := Call(get, Tuple{key, missing}, nil)
		if err != nil || value == missing {
			return nil, err
		}
		values = append(values, value)
	}
	if rest {
		others := NewDict()
		if err := updateMapping(others, v); err != nil {
			return nil, err
		}
		for _, key := range keys {
			if _, err := others.Delete(key); err != nil {
				return nil, err
			}
		}
		values = append(values, others)
	}
	return values, nil
}

// matchesItself returns whether the positional pattern of a class such as int(x) is the
// value.
func matchesItself(class *Type) bool {
	for _, t := range []*Type{BoolType, BytesType, DictType, FloatType, FrozenSetType, IntType, ListType, SetType, StringType, TupleType} {
		if t != nil && class.IsSubtype(t) {
			return true
		}
	}
	return false
}

// MatchClass returns the values of a pattern such as Point(x, y=0), or nil when v is not
// an instance of the class that has these attributes.
func MatchClass(v, class Object, positional int, names Tuple) (Tuple, error) {
	t, ok := class.(*Type)
	if !ok || t.IsInstance() {
		return nil, ExceptionNewf(TypeError, "called match pattern must be a class")
	}
	if is, err := IsInstance(v, class); err != nil || !is {
		return nil, err
	}
	seen := map[string]bool{}
	values := make(Tuple, 0, positional+len(names))
	attribute := func(name string) (bool, error) {
		if seen[name] {
			return false, ExceptionNewf(TypeError, "%s() got multiple sub-patterns for attribute '%s'", t.Name, name)
		}
		seen[name] = true
		value, err := GetAttrString(v, name)
		if err != nil {
			if IsException(AttributeError, err) {
				return false, nil
			}
			return false, err
		}
		values = append(values, value)
		return true, nil
	}
	if positional > 0 {
		given, err := GetAttrString(class, "__match_args__")
		itself := false
		if err != nil {
			if !IsException(AttributeError, err) {
				return nil, err
			}
			given, itself = Tuple{}, matchesItself(t)
		}
		args, ok := given.(Tuple)
		if !ok {
			return nil, ExceptionNewf(TypeError, "%s.__match_args__ must be a tuple (got %s)", t.Name, given.Type().Name)
		}
		allowed := len(args)
		if itself {
			allowed = 1
		}
		if positional > allowed {
			plural := "s"
			if allowed == 1 {
				plural = ""
			}
			return nil, ExceptionNewf(TypeError, "%s() accepts %d positional sub-pattern%s (%d given)", t.Name, allowed, plural, positional)
		}
		if itself {
			values = append(values, v)
		}
		for i := 0; i < positional && !itself; i++ {
			name, ok := Native(args[i]).(String)
			if !ok {
				return nil, ExceptionNewf(TypeError, "__match_args__ elements must be strings (got %s)", args[i].Type().Name)
			}
			if ok, err := attribute(string(name)); err != nil || !ok {
				return nil, err
			}
		}
	}
	for _, name := range names {
		if ok, err := attribute(string(name.(String))); err != nil || !ok {
			return nil, err
		}
	}
	return values, nil
}
