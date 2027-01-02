// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package functools provides the implementation of the python's 'functools' module.
package functools

import (
	"container/list"
	_ "embed"
	"slices"

	"github.com/donseba/gpython/py"
)

//go:embed functools.py
var source string

func init() {
	py.RegisterModule(&py.ModuleImpl{
		Info: py.ModuleInfo{
			Name:     "functools",
			Doc:      "Functions that use or return other functions.",
			FileDesc: "<functools>",
		},
		Methods: []*py.Method{
			py.MustNewMethod("_lru_cache", newCache, 0, "_lru_cache(function, maxsize, typed)"),
		},
		CodeSrc: source,
	})
}

// cache is a function that remembers its results. The least recently used result is
// forgotten first.
type cache struct {
	fn      py.Object
	maxSize int // or -1
	typed   bool
	entries *py.Dict   // the *entry of the arguments
	order   *list.List // of *entry, the last one is the least recently used
	hits    int
	misses  int
	dict    py.StringDict
	limits  *py.Limits
}

type entry struct {
	key, value py.Object
	element    *list.Element
}

var (
	cacheType = py.NewType("_lru_cache_wrapper", "a function that remembers its results")
	entryType = py.NewType("_lru_cache_entry", "a result of a function")

	// separator is between the positional and the keyword arguments in a key.
	separator = &entry{}
)

func (c *cache) Type() *py.Type         { return cacheType }
func (c *cache) GetDict() py.StringDict { return c.dict }
func (e *entry) Type() *py.Type         { return entryType }

func newCache(self py.Object, args py.Tuple) (py.Object, error) {
	var fn, maxSize, typed py.Object
	if err := py.UnpackTuple(args, nil, "lru_cache", 3, 3, &fn, &maxSize, &typed); err != nil {
		return nil, err
	}
	c := &cache{fn: fn, maxSize: -1, dict: py.StringDict{}, limits: py.ContextLimits(self.(*py.Module).Context)}
	if maxSize != py.None {
		n, err := py.IndexInt(maxSize)
		if err != nil {
			return nil, err
		}
		c.maxSize = n
	}
	isTyped, err := py.ObjectIsTrue(typed)
	if err != nil {
		return nil, err
	}
	c.typed = isTyped
	c.clear()
	return c, nil
}

func (c *cache) clear() {
	c.entries, c.order = py.NewDict(), list.New()
	c.hits, c.misses = 0, 0
}

// key returns the arguments as one value. args can be a part of the stack of the vm,
// so it is copied.
func (c *cache) key(args py.Tuple, keywords py.Keywords) py.Tuple {
	key := slices.Clone(args)
	if keywords.Len() > 0 {
		key = append(key, separator)
		for i, name := range keywords.Names {
			key = append(key, py.String(name), keywords.Values[i])
		}
	}
	if c.typed {
		for _, value := range key[:len(key):len(key)] {
			key = append(key, value.Type())
		}
	}
	return key
}

func (c *cache) M__call__(args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	return c.CallKeywords(args, py.KeywordsOf(kwargs))
}

func (c *cache) CallKeywords(args py.Tuple, keywords py.Keywords) (py.Object, error) {
	args = slices.Clone(args)
	if c.maxSize == 0 {
		c.misses++
		return c.call(args, keywords)
	}
	var key py.Object
	if len(args) == 1 && keywords.Len() == 0 && !c.typed {
		switch args[0].(type) {
		case py.Int, *py.BigInt, py.String:
			key = args[0] // as in CPython, where f(1) and f(1.0) are remembered apart
		}
	}
	if key == nil {
		key = c.key(args, keywords)
	}
	found, ok, err := c.entries.Get(key)
	if err != nil {
		return nil, err
	}
	if ok {
		c.hits++
		e := found.(*entry)
		c.order.MoveToFront(e.element)
		return e.value, nil
	}
	c.misses++
	value, err := c.call(args, keywords)
	if err != nil {
		return nil, err
	}

	// The function can have called itself with the same arguments
	if _, ok, err := c.entries.Get(key); err != nil || ok {
		return value, err
	}
	if err := c.limits.Entry(); err != nil {
		return nil, err
	}
	if c.maxSize > 0 && c.order.Len() >= c.maxSize {
		oldest := c.order.Remove(c.order.Back()).(*entry)
		if _, err := c.entries.Delete(oldest.key); err != nil {
			return nil, err
		}
	}
	e := &entry{key: key, value: value}
	e.element = c.order.PushFront(e)
	return value, c.entries.Set(key, e)
}

func (c *cache) call(args py.Tuple, keywords py.Keywords) (py.Object, error) {
	if err := c.limits.Call(c.fn, args, keywords.StringDict()); err != nil {
		return nil, err
	}
	return py.CallKeywords(c.fn, args, keywords)
}

// M__get__ makes a method of a cached function in a class.
func (c *cache) M__get__(instance, owner py.Object) (py.Object, error) {
	if instance == nil || instance == py.None {
		return c, nil
	}
	return py.NewBoundMethod(instance, c), nil
}

func (c *cache) M__repr__() (py.Object, error) {
	name, err := py.ReprAsString(c.fn)
	return py.String("<functools._lru_cache_wrapper of " + name + ">"), err
}

func init() {
	cacheType.Dict["__module__"] = py.String("functools")
	cacheType.Dict["_info"] = py.MustNewMethod("_info", func(self py.Object) (py.Object, error) {
		c := self.(*cache)
		var maxSize py.Object = py.None
		if c.maxSize >= 0 {
			maxSize = py.Int(c.maxSize)
		}
		return py.Tuple{py.Int(c.hits), py.Int(c.misses), maxSize, py.Int(c.order.Len())}, nil
	}, 0, "")
	cacheType.Dict["cache_clear"] = py.MustNewMethod("cache_clear", func(self py.Object) (py.Object, error) {
		self.(*cache).clear()
		return py.None, nil
	}, 0, "cache_clear() -> forget all results")
}
