// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The deque of the collections module

package py

import "slices"

// Deque is a list that is fast at both ends.
type Deque struct {
	items  []Object // items[start:] are the values
	start  int
	maxLen int // or -1
	change int // counts the changes, so that an iterator notices them
	limits *Limits

	object *subclassed // of a class of a script, or nil
}

// DequeType is made in init, because it and the methods of Deque refer to each other.
var DequeType *Type

// NewDeque returns a deque without a maximum length.
func NewDeque(items []Object) *Deque { return &Deque{items: items, maxLen: -1} }

// Type of this Deque object
func (d *Deque) Type() *Type {
	if d.object != nil {
		return d.object.class
	}
	return DequeType
}

// Items returns the values, which are shared with the deque.
func (d *Deque) Items() []Object { return d.items[d.start:] }

func (d *Deque) len() int { return len(d.items) - d.start }

func (d *Deque) append(v Object) {
	if d.maxLen == 0 {
		return
	}
	d.change++
	if d.start > 16 && d.start > len(d.items)/2 {
		// Use the room at the start again
		d.items = append(d.items[:0:0], d.items[d.start:]...)
		d.start = 0
	}
	d.items = append(d.items, v)
	if d.maxLen > 0 && d.len() > d.maxLen {
		d.items[d.start] = nil
		d.start++
	}
}

func (d *Deque) appendLeft(v Object) {
	if d.maxLen == 0 {
		return
	}
	d.change++
	if d.start == 0 {
		room := len(d.items) + 8
		items := make([]Object, room+len(d.items), 2*room+len(d.items))
		copy(items[room:], d.items)
		d.items, d.start = items, room
	}
	d.start--
	d.items[d.start] = v
	if d.maxLen > 0 && d.len() > d.maxLen {
		d.items[len(d.items)-1] = nil
		d.items = d.items[:len(d.items)-1]
	}
}

func (d *Deque) pop(left bool) (Object, error) {
	if d.len() == 0 {
		return nil, ExceptionNewf(IndexError, "pop from an empty deque")
	}
	d.change++
	i := len(d.items) - 1
	if left {
		i = d.start
	}
	v := d.items[i]
	d.items[i] = nil
	if left {
		d.start++
	} else {
		d.items = d.items[:i]
	}
	return v, nil
}

func (d *Deque) extend(from Object, add func(v Object)) error {
	if from == Object(d) {
		from = Tuple(slices.Clone(d.Items()))
	}
	var failure error
	count := 0
	err := Iterate(from, func(v Object) bool {
		if failure = d.limits.nextItem(&count); failure == nil {
			add(v)
		}
		return failure != nil
	})
	if failure != nil {
		return failure
	}
	return err
}

// set replaces the values.
func (d *Deque) set(items []Object) {
	d.items, d.start = items, 0
	d.change++
}

func dequeNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var from, maxLen Object = Tuple{}, None
	if err := ParseTupleAndKeywords(args, kwargs, "|OO:deque", []string{"iterable", "maxlen"}, &from, &maxLen); err != nil {
		return nil, err
	}
	d := NewDeque(nil)
	if maxLen != None {
		n, err := IndexInt(maxLen)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, ExceptionNewf(ValueError, "maxlen must be non-negative")
		}
		d.maxLen = n
	}
	return d, d.extend(from, d.append)
}

func (d *Deque) index(key Object, text string) (int, error) {
	i, err := IndexInt(key)
	if err != nil {
		return 0, err
	}
	if i < 0 {
		i += d.len()
	}
	if i < 0 || i >= d.len() {
		return 0, ExceptionNewf(IndexError, "%s", text)
	}
	return d.start + i, nil
}

func (d *Deque) M__repr__() (Object, error) { return containerRepr(d) }
func (d *Deque) M__str__() (Object, error)  { return containerRepr(d) }
func (d *Deque) M__len__() (Object, error)  { return Int(d.len()), nil }
func (d *Deque) M__bool__() (Object, error) { return NewBool(d.len() > 0), nil }

func (d *Deque) M__getitem__(key Object) (Object, error) {
	i, err := d.index(key, "deque index out of range")
	if err != nil {
		return nil, err
	}
	return d.items[i], nil
}

func (d *Deque) M__setitem__(key, value Object) (Object, error) {
	i, err := d.index(key, "deque index out of range")
	if err != nil {
		return nil, err
	}
	d.items[i] = value
	return None, nil
}

func (d *Deque) M__delitem__(key Object) (Object, error) {
	i, err := d.index(key, "deque index out of range")
	if err != nil {
		return nil, err
	}
	d.items = slices.Delete(d.items, i, i+1)
	d.change++
	return None, nil
}

// find returns the position of the first value that is equal to v, or -1.
func (d *Deque) find(v Object) (int, error) {
	change := d.change
	for i, item := range d.Items() {
		equal, err := containerEq(item, v)
		if err != nil {
			return -1, err
		}
		if d.change != change {
			return -1, ExceptionNewf(RuntimeError, "deque mutated during iteration")
		}
		if equal {
			return i, nil
		}
	}
	return -1, nil
}

func (d *Deque) M__contains__(v Object) (Object, error) {
	i, err := d.find(v)
	return NewBool(i >= 0), err
}

func (d *Deque) M__eq__(other Object) (Object, error) {
	o, ok := other.(*Deque)
	if !ok {
		return NotImplemented, nil
	}
	equal, err := new(comparison).items(d.Items(), o.Items())
	return NewBool(equal), err
}

func (d *Deque) M__ne__(other Object) (Object, error) {
	res, err := d.M__eq__(other)
	if err != nil || res == NotImplemented {
		return res, err
	}
	return NewBool(res == False), nil
}

func (d *Deque) order(other Object, fn func(order int) bool) (Object, error) {
	o, ok := other.(*Deque)
	if !ok {
		return NotImplemented, nil
	}
	order, err := itemsCompare(d.Items(), o.Items())
	return NewBool(fn(order)), err
}

func (d *Deque) M__lt__(o Object) (Object, error) {
	return d.order(o, func(order int) bool { return order < 0 })
}
func (d *Deque) M__le__(o Object) (Object, error) {
	return d.order(o, func(order int) bool { return order <= 0 })
}
func (d *Deque) M__gt__(o Object) (Object, error) {
	return d.order(o, func(order int) bool { return order > 0 })
}
func (d *Deque) M__ge__(o Object) (Object, error) {
	return d.order(o, func(order int) bool { return order >= 0 })
}

func (d *Deque) copy() *Deque {
	out := NewDeque(slices.Clone(d.Items()))
	out.maxLen, out.limits = d.maxLen, d.limits
	return out
}

func (d *Deque) M__add__(other Object) (Object, error) {
	o, ok := other.(*Deque)
	if !ok {
		return nil, ExceptionNewf(TypeError, "can only concatenate deque (not \"%s\") to deque", other.Type().Name)
	}
	if err := d.limits.Alloc(sizeOf(d) + sizeOf(o)); err != nil {
		return nil, err
	}
	out := d.copy()
	return out, out.extend(o, out.append)
}

func (d *Deque) M__iadd__(other Object) (Object, error) {
	if err := d.limits.Alloc(sizeOf(other)); err != nil {
		return nil, err
	}
	return d, d.extend(other, d.append)
}

func (d *Deque) M__mul__(other Object) (Object, error) {
	if _, ok := intBits(other); !ok {
		return NotImplemented, nil
	}
	n, err := IndexInt(other)
	if err != nil {
		return nil, err
	}
	n = max(n, 0)
	if d.limits != nil {
		if err := d.limits.allocTimes(sizeOf(d), int64(n)); err != nil {
			return nil, err
		}
	}
	items := d.Items()
	out := NewDeque(nil)
	out.maxLen, out.limits = d.maxLen, d.limits
	if len(items) == 0 {
		return out, nil
	}
	for i := 0; i < n; i++ {
		for _, item := range items {
			out.append(item)
		}
	}
	return out, nil
}

func (d *Deque) M__rmul__(other Object) (Object, error) { return d.M__mul__(other) }

type dequeIterator struct {
	deque  *Deque
	next   int
	change int
	count  int
}

var dequeIteratorType = NewType("_deque_iterator", "iterator of a deque")

func (it *dequeIterator) Type() *Type                { return dequeIteratorType }
func (it *dequeIterator) M__iter__() (Object, error) { return it, nil }

func (it *dequeIterator) M__next__() (Object, error) {
	if it.change != it.deque.change {
		return nil, ExceptionNewf(RuntimeError, "deque mutated during iteration")
	}
	if err := it.deque.limits.nextItem(&it.count); err != nil {
		return nil, err
	}
	items := it.deque.Items()
	if it.next >= len(items) {
		return nil, StopIteration
	}
	it.next++
	return items[it.next-1], nil
}

func (d *Deque) M__iter__() (Object, error) {
	return &dequeIterator{deque: d, change: d.change}, nil
}

func init() {
	DequeType = NewType("deque", "deque([iterable[, maxlen]]) -> a list that is fast at both ends")
	DequeType.New = dequeNew
	DequeType.Dict["__module__"] = String("collections")
	DequeType.Dict["__hash__"] = None

	method := func(name, doc string, min, max int, fn func(d *Deque, args Tuple) (Object, error)) {
		DequeType.Dict[name] = MustNewMethod(name, func(self Object, args Tuple) (Object, error) {
			d, ok := self.(*Deque)
			if !ok {
				return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a 'collections.deque' object", name)
			}
			if err := checkArgs(name, args, min, max); err != nil {
				return nil, err
			}
			return fn(d, args)
		}, 0, doc)
	}

	method("append", "append(x) -> add x at the end", 1, 1, func(d *Deque, args Tuple) (Object, error) {
		d.append(args[0])
		return None, nil
	})
	method("appendleft", "appendleft(x) -> add x at the start", 1, 1, func(d *Deque, args Tuple) (Object, error) {
		d.appendLeft(args[0])
		return None, nil
	})
	method("pop", "pop() -> remove and return the last value", 0, 0, func(d *Deque, args Tuple) (Object, error) {
		return d.pop(false)
	})
	method("popleft", "popleft() -> remove and return the first value", 0, 0, func(d *Deque, args Tuple) (Object, error) {
		return d.pop(true)
	})
	method("extend", "extend(iterable) -> add values at the end", 1, 1, func(d *Deque, args Tuple) (Object, error) {
		if err := d.limits.Alloc(sizeOf(args[0])); err != nil {
			return nil, err
		}
		return None, d.extend(args[0], d.append)
	})
	method("extendleft", "extendleft(iterable) -> add values at the start, one by one", 1, 1, func(d *Deque, args Tuple) (Object, error) {
		if err := d.limits.Alloc(sizeOf(args[0])); err != nil {
			return nil, err
		}
		return None, d.extend(args[0], d.appendLeft)
	})
	method("clear", "clear() -> remove all values", 0, 0, func(d *Deque, args Tuple) (Object, error) {
		d.set(nil)
		return None, nil
	})
	method("copy", "copy() -> a new deque with the same values", 0, 0, func(d *Deque, args Tuple) (Object, error) {
		return d.copy(), nil
	})
	method("count", "count(x) -> how many values are equal to x", 1, 1, func(d *Deque, args Tuple) (Object, error) {
		n := 0
		for _, item := range slices.Clone(d.Items()) {
			equal, err := containerEq(item, args[0])
			if err != nil {
				return nil, err
			}
			if equal {
				n++
			}
		}
		return Int(n), nil
	})
	method("index", "index(x[, start[, stop]]) -> the position of the first value equal to x", 1, 3, func(d *Deque, args Tuple) (Object, error) {
		bounds := [2]int{0, d.len()}
		for n, arg := range args[1:] {
			i, err := IndexInt(arg)
			if err != nil {
				return nil, err
			}
			if i < 0 {
				i += d.len()
			}
			bounds[n] = max(0, min(i, d.len()))
		}
		for i := bounds[0]; i < bounds[1] && i < d.len(); i++ {
			equal, err := containerEq(d.Items()[i], args[0])
			if err != nil {
				return nil, err
			}
			if equal {
				return Int(i), nil
			}
		}
		text, err := ReprAsString(args[0])
		if err != nil {
			return nil, err
		}
		return nil, ExceptionNewf(ValueError, "%s is not in deque", text)
	})
	method("insert", "insert(i, x) -> add x before position i", 2, 2, func(d *Deque, args Tuple) (Object, error) {
		if d.maxLen >= 0 && d.len() >= d.maxLen {
			return nil, ExceptionNewf(IndexError, "deque already at its maximum size")
		}
		i, err := IndexInt(args[0])
		if err != nil {
			return nil, err
		}
		if i < 0 {
			i += d.len()
		}
		i = max(0, min(i, d.len()))
		d.items = slices.Insert(d.items, d.start+i, args[1])
		d.change++
		return None, nil
	})
	method("remove", "remove(x) -> remove the first value equal to x", 1, 1, func(d *Deque, args Tuple) (Object, error) {
		i, err := d.find(args[0])
		if err != nil {
			return nil, err
		}
		if i < 0 {
			return nil, ExceptionNewf(ValueError, "%s is not in deque", DebugRepr(args[0]))
		}
		return d.M__delitem__(Int(i))
	})
	method("reverse", "reverse() -> reverse the order of the values", 0, 0, func(d *Deque, args Tuple) (Object, error) {
		slices.Reverse(d.Items())
		d.change++
		return None, nil
	})
	method("rotate", "rotate(n=1) -> move n values from the end to the start", 0, 1, func(d *Deque, args Tuple) (Object, error) {
		n := 1
		if len(args) == 1 {
			var err error
			if n, err = IndexInt(args[0]); err != nil {
				return nil, err
			}
		}
		size := d.len()
		if size == 0 {
			return None, nil
		}
		n = (n%size + size) % size
		if n <= size-n {
			for ; n > 0; n-- {
				v, _ := d.pop(false)
				d.appendLeft(v)
			}
		} else {
			for n = size - n; n > 0; n-- {
				v, _ := d.pop(true)
				d.append(v)
			}
		}
		return None, nil
	})
	DequeType.Dict["maxlen"] = &Property{Fget: func(self Object) (Object, error) {
		if d := self.(*Deque); d.maxLen >= 0 {
			return Int(d.maxLen), nil
		}
		return None, nil
	}}
}
