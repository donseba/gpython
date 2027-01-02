// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The dicts of the collections module: defaultdict, OrderedDict and Counter
//
// These are a Dict with another class, so that all code that can use a dict can use
// them as well.

package py

import "sort"

func newDictType(name, doc string, new NewFunc) *Type {
	t := DictType.NewType(name, doc, new, nil)
	t.Dict["__module__"] = String("collections")
	return t
}

// These are made in init, because they and the methods of Dict refer to each other.
var (
	DefaultDictType *Type
	OrderedDictType *Type
	CounterType     *Type
)

func newKind(class *Type) *Dict {
	d := NewDict()
	d.class = class
	return d
}

// missing returns the value of a key that is not in the dict.
func (d *Dict) missing(key Object) (Object, error) {
	if d.object != nil {
		if fn := d.object.class.scripted("__missing__"); fn != nil {
			if _, err := hashKey(key); err != nil {
				return nil, err
			}
			return call1(fn, d, key)
		}
	}
	switch d.class {
	case CounterType:
		if _, err := hashKey(key); err != nil {
			return nil, err
		}
		return Int(0), nil
	case DefaultDictType:
		if d.factory == nil || d.factory == None {
			break
		}
		if err := d.limits.Entry(); err != nil {
			return nil, err
		}
		if err := d.limits.Call(d.factory, nil, nil); err != nil {
			return nil, err
		}
		value, err := Call(d.factory, nil, nil)
		if err != nil {
			return nil, err
		}
		d.limits.Watch(value)
		return value, d.Set(key, value)
	}
	return nil, keyError(key)
}

func defaultDictNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	d := newKind(DefaultDictType)
	d.factory = None
	if len(args) > 0 {
		if args[0] != None && !isCallable(args[0]) {
			return nil, ExceptionNewf(TypeError, "first argument must be callable or None")
		}
		d.factory = args[0]
		args = args[1:]
	}
	return d, fillDict(d, args, kwargs)
}

func isCallable(v Object) bool {
	if class := classOf(v); class != nil {
		return class.Lookup("__call__") != nil
	}
	_, ok := v.(I__call__)
	return ok
}

func fillDict(d *Dict, args Tuple, kwargs StringDict) error {
	if err := checkArgs(d.class.Name, args, 0, 1); err != nil {
		return err
	}
	if len(args) == 1 {
		if err := updateMapping(d, args[0]); err != nil {
			return err
		}
	}
	return updateMapping(d, kwargs)
}

func orderedDictNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	d := newKind(OrderedDictType)
	return d, fillDict(d, args, kwargs)
}

func counterNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	d := newKind(CounterType)
	return d, d.tally(args, KeywordsOf(kwargs), 1)
}

// first returns the position of the first item, or of the last one.
func (d *Dict) first(last bool) int {
	for n := range d.entries {
		if last {
			n = len(d.entries) - 1 - n
		}
		if d.entries[n].key != nil {
			return n
		}
	}
	return -1
}

func (d *Dict) popItem(last bool) (Object, error) {
	i := d.first(last)
	if i < 0 {
		return nil, ExceptionNewf(KeyError, "dictionary is empty")
	}
	entry := d.entries[i]
	_, err := d.Delete(entry.key)
	return Tuple{entry.key, entry.value}, err
}

// moveToEnd moves a key to the end, or to the start.
func (d *Dict) moveToEnd(key Object, last bool) error {
	value, ok, err := d.Get(key)
	if err != nil {
		return err
	}
	if !ok {
		return keyError(key)
	}
	if last {
		if _, err := d.Delete(key); err != nil {
			return err
		}
		return d.Set(key, value)
	}
	old := d.entries
	d.Clear()
	if err := d.Set(key, value); err != nil {
		return err
	}
	for _, entry := range old {
		if entry.key != nil {
			if _, ok, err := d.Get(entry.key); err != nil || ok {
				if err != nil {
					return err
				}
				continue
			}
			if err := d.Set(entry.key, entry.value); err != nil {
				return err
			}
		}
	}
	return nil
}

// sameOrder compares the keys of two ordered dicts, which are already equal as a dict.
func sameOrder(a, b *Dict) (bool, error) {
	return new(comparison).items(a.Keys(), b.Keys())
}

// add adds n to the count of key.
func (d *Dict) add(key, n Object) error {
	old, ok, err := d.Get(key)
	if err != nil {
		return err
	}
	if !ok {
		if err := d.limits.Entry(); err != nil {
			return err
		}
		old = Int(0)
	}
	total, err := Add(old, n)
	if err != nil {
		return err
	}
	return d.Set(key, total)
}

// tally adds the values, or subtracts them when sign is -1.
func (d *Dict) tally(args Tuple, keywords Keywords, sign Int) error {
	if err := checkArgs("Counter", args, 0, 1); err != nil {
		return err
	}
	sources := Tuple{}
	if len(args) == 1 && args[0] != None {
		sources = append(sources, args[0])
	}
	if keywords.Len() > 0 {
		sources = append(sources, keywords.Dict())
	}
	for _, source := range sources {
		m, isMapping := source.(Mapping)
		if class := classOf(source); class != nil && class.Lookup("keys") != nil {
			var err error
			if m, err = MakeMapping(source); err != nil {
				return err
			}
			isMapping = true
		}
		if isMapping {
			for _, key := range m.Keys() {
				n, _, err := m.Get(key)
				if err != nil {
					return err
				}
				if sign < 0 {
					if n, err = Neg(n); err != nil {
						return err
					}
				}
				if err := d.add(key, n); err != nil {
					return err
				}
			}
			continue
		}
		var failure error
		err := iterate(source, entrySize, func(item Object) bool {
			failure = d.add(item, sign)
			return failure != nil
		})
		if failure != nil {
			return failure
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// mostCommon returns the (key, count) pairs, the highest count first.
func (d *Dict) mostCommon() ([]Object, error) {
	if err := d.limits.allocTimes(entrySize, int64(d.count)); err != nil {
		return nil, err
	}
	items := make([]Object, 0, d.count)
	for _, entry := range d.entries {
		if entry.key != nil {
			items = append(items, Tuple{entry.key, entry.value})
		}
	}
	var failure error
	sort.SliceStable(items, func(i, j int) bool {
		if failure != nil {
			return false
		}
		less, err := Gt(items[i].(Tuple)[1], items[j].(Tuple)[1])
		if err != nil {
			failure = err
			return false
		}
		res, err := ObjectIsTrue(less)
		if err != nil {
			failure = err
		}
		return res
	})
	return items, failure
}

func isPositive(n Object) (bool, error) {
	res, err := Gt(n, Int(0))
	if err != nil {
		return false, err
	}
	return ObjectIsTrue(res)
}

// combine makes a new Counter of the counts of two others, without those that are not positive.
func (d *Dict) combine(other Object, both bool, fn func(a, b Object) (Object, error)) (Object, error) {
	o, ok := other.(*Dict)
	if !ok || d.class != CounterType || o.class != CounterType {
		return NotImplemented, nil
	}
	out := newKind(CounterType)
	out.limits = d.limits
	set := func(key Object) error {
		counts := [2]Object{Int(0), Int(0)}
		for i, from := range []*Dict{d, o} {
			n, ok, err := from.Get(key)
			if err != nil {
				return err
			}
			if ok {
				counts[i] = n
			}
		}
		n, err := fn(counts[0], counts[1])
		if err != nil {
			return err
		}
		if positive, err := isPositive(n); err != nil || !positive {
			return err
		}
		if err := d.limits.Entry(); err != nil {
			return err
		}
		return out.Set(key, n)
	}
	for _, key := range d.Keys() {
		if err := set(key); err != nil {
			return nil, err
		}
	}
	if both {
		for _, key := range o.Keys() {
			if _, ok, err := d.Get(key); err != nil {
				return nil, err
			} else if ok {
				continue
			}
			if err := set(key); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func higher(a, b Object) (Object, error) {
	res, err := Lt(a, b)
	if err != nil {
		return nil, err
	}
	if less, err := ObjectIsTrue(res); err != nil || !less {
		return a, err
	}
	return b, nil
}

func lower(a, b Object) (Object, error) {
	res, err := Lt(b, a)
	if err != nil {
		return nil, err
	}
	if less, err := ObjectIsTrue(res); err != nil || !less {
		return a, err
	}
	return b, nil
}

func (d *Dict) M__add__(other Object) (Object, error) { return d.combine(other, true, Add) }
func (d *Dict) M__sub__(other Object) (Object, error) { return d.combine(other, true, Sub) }
func (d *Dict) M__and__(other Object) (Object, error) { return d.combine(other, false, lower) }

func (d *Dict) copyKind() (*Dict, error) {
	out := NewDict()
	out.class, out.factory, out.limits = d.class, d.factory, d.limits
	return out, updateMapping(out, d)
}

func init() {
	DefaultDictType = newDictType("defaultdict", "defaultdict(default_factory=None, /, [...]) -> a dict that calls default_factory for the value of a new key", defaultDictNew)
	OrderedDictType = newDictType("OrderedDict", "OrderedDict([...]) -> a dict that can change the order of its keys", orderedDictNew)
	CounterType = newDictType("Counter", "Counter([iterable or mapping]) -> a dict that counts values", counterNew)

	method := func(t *Type, name, doc string, fn func(d *Dict, args Tuple, keywords Keywords) (Object, error)) {
		t.Dict[name] = MustNewMethod(name, func(self Object, args Tuple, keywords Keywords) (Object, error) {
			d, ok := self.(*Dict)
			if !ok || d.class != t {
				return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a '%s' object", name, t.Name)
			}
			return fn(d, args, keywords)
		}, 0, doc)
	}

	DefaultDictType.Dict["default_factory"] = &Property{
		Fget: func(self Object) (Object, error) { return self.(*Dict).factory, nil },
		Fset: func(self, value Object) error {
			self.(*Dict).factory = value
			return nil
		},
	}

	method(OrderedDictType, "popitem", "popitem(last=True) -> remove and return the last or the first pair", func(d *Dict, args Tuple, keywords Keywords) (Object, error) {
		var last Object = True
		if err := ParseTupleAndKeywords(args, keywords.StringDict(), "|O:popitem", []string{"last"}, &last); err != nil {
			return nil, err
		}
		atEnd, err := ObjectIsTrue(last)
		if err != nil {
			return nil, err
		}
		return d.popItem(atEnd)
	})
	method(OrderedDictType, "move_to_end", "move_to_end(key, last=True) -> move key to the end, or to the start", func(d *Dict, args Tuple, keywords Keywords) (Object, error) {
		var key, last Object = nil, True
		if err := ParseTupleAndKeywords(args, keywords.StringDict(), "O|O:move_to_end", []string{"key", "last"}, &key, &last); err != nil {
			return nil, err
		}
		atEnd, err := ObjectIsTrue(last)
		if err != nil {
			return nil, err
		}
		return None, d.moveToEnd(key, atEnd)
	})

	method(CounterType, "update", "update([other]) -> add the counts of other", func(d *Dict, args Tuple, keywords Keywords) (Object, error) {
		return None, d.tally(args, keywords, 1)
	})
	method(CounterType, "subtract", "subtract([other]) -> subtract the counts of other", func(d *Dict, args Tuple, keywords Keywords) (Object, error) {
		return None, d.tally(args, keywords, -1)
	})
	method(CounterType, "most_common", "most_common(n=None) -> the n pairs with the highest counts", func(d *Dict, args Tuple, keywords Keywords) (Object, error) {
		var n Object = None
		if err := ParseTupleAndKeywords(args, keywords.StringDict(), "|O:most_common", []string{"n"}, &n); err != nil {
			return nil, err
		}
		items, err := d.mostCommon()
		if err != nil {
			return nil, err
		}
		if n != None {
			count, err := IndexInt(n)
			if err != nil {
				return nil, err
			}
			items = items[:max(0, min(count, len(items)))]
		}
		return NewListFromItems(items), nil
	})
	method(CounterType, "elements", "elements() -> an iterator that repeats each key as often as its count", func(d *Dict, args Tuple, keywords Keywords) (Object, error) {
		if err := checkArgs("elements", args, 0, 0); err != nil {
			return nil, err
		}
		items := &counterElements{limits: d.limits}
		for _, entry := range d.entries {
			if entry.key != nil {
				n, err := IndexInt(entry.value)
				if err != nil {
					return nil, err
				}
				items.keys, items.counts = append(items.keys, entry.key), append(items.counts, n)
			}
		}
		return items, nil
	})
	method(CounterType, "total", "total() -> the sum of the counts", func(d *Dict, args Tuple, keywords Keywords) (Object, error) {
		var total Object = Int(0)
		for _, entry := range d.entries {
			if entry.key != nil {
				var err error
				if total, err = Add(total, entry.value); err != nil {
					return nil, err
				}
			}
		}
		return total, nil
	})
	CounterType.Dict["__delitem__"] = MustNewMethod("__delitem__", func(self Object, key Object) (Object, error) {
		return self.(*Dict).M__delitem__(key)
	}, 0, "Delete a key, without an error when it is not there.")
}

// counterElements is the iterator of Counter.elements().
type counterElements struct {
	limits *Limits
	keys   []Object
	counts []int
	count  int
}

var counterElementsType = NewType("chain", "the elements of a Counter")

func (it *counterElements) Type() *Type                { return counterElementsType }
func (it *counterElements) M__iter__() (Object, error) { return it, nil }

func (it *counterElements) M__next__() (Object, error) {
	if err := it.limits.nextItem(&it.count); err != nil {
		return nil, err
	}
	for len(it.keys) > 0 && it.counts[0] <= 0 {
		it.keys, it.counts = it.keys[1:], it.counts[1:]
	}
	if len(it.keys) == 0 {
		return nil, StopIteration
	}
	it.counts[0]--
	return it.keys[0], nil
}
