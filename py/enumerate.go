// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package py

// A python Enumerate object. Start is the number of the next item.
type Enumerate struct {
	Iterable Object
	Start    Int
	depth    int
}

var EnumerateType = NewTypeX("enumerate", `enumerate(iterable, start=0)

Return an enumerate object.`,
	EnumerateNew, nil)

// Type of this object
func (e *Enumerate) Type() *Type {
	return EnumerateType
}

// EnumerateTypeNew
func EnumerateNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var iterable Object
	var start Object
	err := UnpackTuple(args, kwargs, "enumerate", 1, 2, &iterable, &start)
	if err != nil {
		return nil, err
	}

	if start == nil {
		start = Int(0)
	}
	startIndex, err := Index(start)
	if err != nil {
		return nil, err
	}
	iter, err := Iter(iterable)
	if err != nil {
		return nil, err
	}

	depth, err := iterDepth(iter)
	if err != nil {
		return nil, err
	}
	return &Enumerate{Iterable: iter, Start: startIndex, depth: depth}, nil
}

// An Enumerate is its own iterator
func (e *Enumerate) M__iter__() (Object, error) {
	return e, nil
}

func (e *Enumerate) M__next__() (Object, error) {
	value, err := Next(e.Iterable)
	if err != nil {
		return nil, err
	}
	index := e.Start
	e.Start++
	return Tuple{index, value}, nil
}

var _ I_iterator = (*Enumerate)(nil)
