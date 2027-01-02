// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The instructions of the match statement

package vm

import "github.com/donseba/gpython/py"

// Pushes a list for the values of the names in a pattern, and the value below it again.
func do_MATCH_START(vm *Vm, names int32) error {
	value := vm.TOP()
	vm.PUSH(py.NewListFromItems(make([]py.Object, names)))
	vm.PUSH(value)
	return nil
}

func do_LOAD_SMALL_INT(vm *Vm, value int32) error {
	vm.PUSH(py.Int(value))
	return nil
}

// Takes off a place in the list of MATCH_START and the value for it. The list is at that
// depth after that.
func do_MATCH_CAPTURE(vm *Vm, depth int32) error {
	i := vm.POP().(py.Int)
	value := vm.POP()
	vm.PEEK(int(depth)).(*py.List).Items[i] = value
	return nil
}

// Pushes whether TOS is a sequence with the number of items in size >> 1. With size & 1
// it can have more.
func do_MATCH_SEQUENCE(vm *Vm, size int32) error {
	value := vm.TOP()
	found := py.IsSequencePattern(value)
	if found {
		length, err := py.Len(value)
		if err != nil {
			return err
		}
		n, err := py.IndexInt(length)
		if err != nil {
			return err
		}
		want := int(size >> 1)
		found = n == want || size&1 != 0 && n > want
	}
	vm.PUSH(py.NewBool(found))
	return nil
}

// Replaces a sequence, and the number of items at its start and end, by these items.
func do_MATCH_ENDS(vm *Vm, arg int32) error {
	after, start := int(vm.POP().(py.Int)), int(vm.POP().(py.Int))
	value := vm.TOP()
	length, err := py.Len(value)
	if err != nil {
		return err
	}
	n, err := py.IndexInt(length)
	if err != nil {
		return err
	}
	items := make(py.Tuple, 0, start+after)
	for i := 0; i < start+after; i++ {
		at := i
		if i >= start {
			at = n - after + i - start
		}
		item, err := py.GetItem(value, py.Int(at))
		if err != nil {
			return err
		}
		items = append(items, item)
	}
	vm.SET_TOP(items)
	return nil
}

// Replaces a value and the keys of a pattern by the values of these keys, and whether it
// is a mapping that has all of them. With rest the last value is a dict with the others.
func do_MATCH_MAPPING(vm *Vm, rest int32) error {
	keys := vm.POP().(py.Tuple)
	values, err := py.MatchMapping(vm.TOP(), keys, rest != 0)
	if err != nil {
		return err
	}
	vm.pushMatch(values)
	return nil
}

// Replaces a value, a class and the names of attributes by the values of the attributes,
// and whether the value is an instance that has all of them.
func do_MATCH_CLASS(vm *Vm, positional int32) error {
	names := vm.POP().(py.Tuple)
	class := vm.POP()
	values, err := py.MatchClass(vm.TOP(), class, int(positional), names)
	if err != nil {
		return err
	}
	vm.pushMatch(values)
	return nil
}

func (vm *Vm) pushMatch(values py.Tuple) {
	if values == nil {
		vm.SET_TOP(py.None)
		vm.PUSH(py.False)
		return
	}
	vm.SET_TOP(values)
	vm.PUSH(py.True)
}
