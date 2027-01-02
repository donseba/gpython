// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Sequence operations

package py

// scriptIterable is an instance of a class that is based on a type of Go, but that has
// its own __iter__.
type scriptIterable struct{ Object }

// iterable returns the value of Go to take the items of, when v is an instance of a class
// that is based on a type such as list, and does not have its own __iter__.
func iterable(v Object) Object {
	if !isSubclassed(v) {
		return v
	}
	fn, native := dispatch(v, "__iter__")
	if fn != nil {
		return scriptIterable{v}
	}
	return native
}

// Converts a sequence object v into a Tuple
func SequenceTuple(v Object) (Tuple, error) {
	switch x := iterable(v).(type) {
	case Tuple:
		return x, nil
	case *List:
		return Tuple(x.Items).Copy(), nil
	default:
		t := Tuple{}
		err := Iterate(v, func(item Object) bool {
			t = append(t, item)
			return false
		})
		if err != nil {
			return nil, err
		}
		return t, nil
	}
}

// Converts a sequence object v into a List
func SequenceList(v Object) (*List, error) {
	switch x := iterable(v).(type) {
	case Tuple:
		return NewListFromItems(x), nil
	case *List:
		return x.Copy(), nil
	default:
		l := NewList()
		err := l.ExtendSequence(v)
		if err != nil {
			return nil, err
		}
		return l, nil
	}
}

// Converts a sequence object v into a Set
func SequenceSet(v Object) (*Set, error) {
	switch x := iterable(v).(type) {
	case Tuple:
		s := NewSet()
		return s, s.Update(x)
	case *List:
		s := NewSet()
		return s, s.Update(x.Items)
	default:
		s := NewSet()
		var failure error
		err := iterate(v, entrySize, func(item Object) bool {
			failure = s.Add(item)
			return failure != nil
		})
		if failure != nil {
			return nil, failure
		}
		if err != nil {
			return nil, err
		}
		return s, nil
	}
}

// Call __next__ for the python object
//
// # Returns the next object
//
// err == StopIteration or subclass when finished
func Next(self Object) (obj Object, err error) {
	if I, ok := self.(I__next__); ok {
		return I.M__next__()
	} else if obj, ok, err = TypeCall0(self, "__next__"); ok {
		return obj, err
	}
	return nil, ExceptionNewf(TypeError, "'%s' object is not iterable", self.Type().Name)
}

// Create an iterator from obj and iterate the iterator until finished
// calling the function passed in on each object.  The iteration is
// finished if the function returns true
func Iterate(obj Object, fn func(Object) bool) error {
	return iterate(obj, objectSize, fn)
}

// iterate is Iterate for code that keeps size bytes of every item. These are counted
// when the iterator runs code of a script, which can go on without end.
func iterate(obj Object, size int64, fn func(Object) bool) error {
	// Some easy cases
	switch x := iterable(obj).(type) {
	case Tuple:
		for _, item := range x {
			if fn(item) {
				break
			}
		}
	case *List:
		for _, item := range x.Items {
			if fn(item) {
				break
			}
		}
	case String:
		for _, item := range x {
			if fn(String(item)) {
				break
			}
		}
	case Bytes:
		for _, item := range x {
			if fn(Int(item)) {
				break
			}
		}
	default:
		iterator, err := Iter(obj)
		if err != nil {
			return err
		}
		limits, counted := iteratorLimits(iterator)
		count := 0
		for {
			count++
			if count%checkEvery == 0 {
				if err := limits.Alloc((size - counted) * checkEvery); err != nil {
					return err
				}
			}
			item, err := Next(iterator)
			if err != nil && IsException(StopIteration, err) {
				break
			}
			if err != nil {
				return err
			}
			if fn(item) {
				break
			}
		}
		// The rest, which the iterator has not counted either
		return limits.Alloc(size * int64(count%checkEvery))
	}
	return nil
}

// iteratorLimits returns the limits of the script that an iterator belongs to, and
// how many bytes of every item it counts by itself.
func iteratorLimits(iterator Object) (*Limits, int64) {
	switch it := iterator.(type) {
	case *Generator:
		if it.Frame != nil {
			return ContextLimits(it.Frame.Context), 0
		}
	case *RangeIterator:
		return it.limits, objectSize
	case *Map:
		return it.limits, objectSize
	case *Filter:
		return it.limits, objectSize
	case *CallIterator:
		return it.limits, objectSize
	case *Range:
		return it.limits, objectSize
	case *Enumerate:
		return iteratorLimits(it.Iterable)
	case *Zip:
		for _, inner := range it.itTuple {
			if limits, counted := iteratorLimits(inner); limits != nil {
				return limits, counted
			}
		}
	case *Type:
		if it.IsInstance() {
			if next, ok := it.Type().Lookup("__next__").(*Function); ok {
				return ContextLimits(next.Context), 0
			}
		}
	}
	return nil, 0
}

// Call send for the python object
func Send(self, value Object) (Object, error) {
	if I, ok := self.(I_send); ok {
		return I.Send(value)
	} else if res, ok, err := TypeCall1(self, "send", value); ok {
		return res, err
	}
	return nil, ExceptionNewf(TypeError, "'%s' object doesn't have send method", self.Type().Name)
}

// SequenceContains returns True if obj is in seq
func SequenceContains(seq, obj Object) (found bool, err error) {
	if isSubclassed(seq) {
		fn, native := dispatch(seq, "__contains__")
		if fn != nil {
			res, err := call1(fn, seq, obj)
			if err != nil {
				return false, err
			}
			return ObjectIsTrue(res)
		}
		if native != seq {
			return SequenceContains(native, obj)
		}
	}
	if _, ok := seq.(String); ok {
		obj = Native(obj)
	}
	if I, ok := seq.(I__contains__); ok {
		result, err := I.M__contains__(obj)
		if err != nil {
			return false, err
		}
		return result == True, nil
	} else if result, ok, err := TypeCall1(seq, "__contains__", obj); ok {
		if err != nil {
			return false, err
		}
		return ObjectIsTrue(result)
	}
	if !IsIterable(seq) {
		return false, ExceptionNewf(TypeError, "argument of type '%s' is not iterable", seq.Type().Name)
	}
	var loopErr error
	err = Iterate(seq, func(item Object) bool {
		var eq Object
		eq, loopErr = Eq(item, obj)
		if loopErr != nil {
			return true
		}
		if eq == True {
			found = true
			return true
		}
		return false
	})
	if err == nil {
		err = loopErr
	}
	return found, err
}

// IsIterable returns whether Iter can make an iterator of the object.
func IsIterable(v Object) bool {
	v = Native(v)
	if _, ok := v.(I__iter__); ok {
		return true
	}
	return special(v, "__iter__") != nil || special(v, "__getitem__") != nil
}
