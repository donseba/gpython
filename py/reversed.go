// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// reversed(), and the special methods that the types of Go do not have as M__x__

package py

// reversedIterator gives the items of a sequence from the end to the start.
type reversedIterator struct {
	seq Object
	pos int // of the next item, or -1 at the end
}

var reversedType = NewType("reversed", "The items of a sequence in reverse order")

func (r *reversedIterator) Type() *Type { return reversedType }

func (r *reversedIterator) M__iter__() (Object, error) { return r, nil }

func (r *reversedIterator) M__next__() (Object, error) {
	if r.pos < 0 {
		return nil, StopIteration
	}
	item, err := GetItem(r.seq, Int(r.pos))
	r.pos--
	if err != nil {
		r.pos = -1
		if IsException(IndexError, err) || IsException(StopIteration, err) {
			return nil, StopIteration // the sequence has become shorter
		}
		return nil, err
	}
	return item, nil
}

func notReversible(v Object) error {
	return ExceptionNewf(TypeError, "'%s' object is not reversible", v.Type().Name)
}

// Reversed returns an iterator over the items in reverse order.
func Reversed(v Object) (Object, error) {
	if fn, native := dispatch(v, "__reversed__"); fn == None {
		return nil, notReversible(v)
	} else if fn != nil {
		res, _, err := callSpecial(fn, Tuple{v}, nil)
		return res, err
	} else if !Is(native, v) {
		if items, _ := dispatch(v, "__getitem__"); items == nil {
			v = native
		}
	} else if fn := special(v, "__reversed__"); fn != nil && fn != None {
		res, _, err := callSpecial(fn, Tuple{v}, nil)
		return res, err
	}
	return reversed(v)
}

// reversed is Reversed without the __reversed__ of a class of a script.
func reversed(v Object) (Object, error) {
	switch x := v.(type) {
	case *Set, *FrozenSet:
		return nil, notReversible(v)
	case *Range:
		return Iter(x.Reversed())
	case String:
		// The position of a character is not known without reading the text before it
		items, err := SequenceTuple(x)
		if err != nil {
			return nil, err
		}
		return &reversedIterator{seq: items, pos: len(items) - 1}, nil
	case Mapping, *DictView:
		items, err := SequenceTuple(x)
		if err != nil {
			return nil, err
		}
		return &reversedIterator{seq: items, pos: len(items) - 1}, nil
	}
	if !ObjectIsSequence(v) {
		return nil, notReversible(v)
	}
	length, err := Len(v)
	if err != nil {
		if IsException(TypeError, err) {
			return nil, notReversible(v)
		}
		return nil, err
	}
	n, err := IndexInt(length)
	if err != nil {
		return nil, err
	}
	return &reversedIterator{seq: v, pos: n - 1}, nil
}

func init() {
	iter := MustNewMethod("__iter__", func(self Object) (Object, error) { return Iter(self) }, 0, "Implement iter(self).")
	for _, t := range []*Type{StringType, RangeType, TupleType, GeneratorType, IteratorType} {
		t.Dict["__iter__"] = iter
	}
	next := MustNewMethod("__next__", func(self Object) (Object, error) { return Next(self) }, 0, "Implement next(self).")
	for _, t := range []*Type{GeneratorType, IteratorType} {
		t.Dict["__next__"] = next
	}
	length := MustNewMethod("__len__", func(self Object) (Object, error) { return Len(self) }, 0, "Return len(self).")
	item := MustNewMethod("__getitem__", func(self, key Object) (Object, error) { return GetItem(self, key) }, 0, "Return self[key].")
	RangeType.Dict["__len__"], RangeType.Dict["__getitem__"] = length, item
	contains := MustNewMethod("__contains__", func(self, value Object) (Object, error) {
		if list, ok := self.(*List); ok {
			self = Tuple(list.Items) // without the __iter__ of a subclass
		}
		found, err := SequenceContains(self, value)
		return NewBool(found), err
	}, 0, "Return value in self.")
	for _, t := range []*Type{ListType, StringType, TupleType, BytesType, RangeType} {
		t.Dict["__contains__"] = contains
	}
	backwards := MustNewMethod("__reversed__", func(self Object) (Object, error) { return reversed(self) }, 0, "Return a reverse iterator.")
	for _, t := range []*Type{ListType, DictType, DequeType, RangeType, DictKeysType, DictValuesType, DictItemsType} {
		t.Dict["__reversed__"] = backwards
	}
	ObjectType.Dict["__format__"] = MustNewMethod("__format__", func(self, spec Object) (Object, error) {
		text, ok := Native(spec).(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "__format__() argument must be str, not %s", spec.Type().Name)
		}
		if classOf(self) == nil || !Is(Native(self), self) {
			return Format(Native(self), string(text))
		}
		if text != "" {
			return nil, ExceptionNewf(TypeError, "unsupported format string passed to %s.__format__", self.Type().Name)
		}
		return Str(self)
	}, 0, "Default object formatter.")
}
