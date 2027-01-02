// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package py

import "sync/atomic"

// Reading an attribute of an object looks in its class, in all base classes, and in the
// object. A Context remembers what was found in the classes, so that it only has to look
// in the object. That is enough for nearly all attributes and methods.

// classVersion changes when a class of a script changes in a way that makes something wrong
// that is remembered. What was found before that is not used any more.
//
// It does not change for a class attribute that gets another value, as in C.count += 1,
// unless one of the values is a function. The value of such an attribute is not remembered.
var classVersion atomic.Uint64

func init() { classVersion.Store(1) }

// classChanged is called for every change of an attribute. The values are nil when there
// is none before or after the change.
func classChanged(self Object, key string, before, after Object) {
	class, ok := self.(*Type)
	if !ok || class.IsInstance() {
		return
	}
	_, wasFunction := before.(*Function)
	_, isFunction := after.(*Function)
	if before == nil || after == nil || wasFunction || isFunction || isSpecialName(key) {
		classVersion.Add(1)
	}
}

func isSpecialName(name string) bool {
	return len(name) >= 5 && name[:2] == "__" && name[len(name)-2:] == "__"
}

const attrCacheSize = 256 // a power of two

// attrCache has what is known about the attributes of classes.
type attrCache [attrCacheSize]struct {
	class    *Type
	name     string
	version  uint64
	method   *Function // the method with this name, or nil
	ordinary bool      // whether there is a method, or nothing in the class at all
	settable bool      // whether setting it only changes the object
}

// lookup returns what is known about an attribute of the instances of a class.
func (l *Limits) lookupAttr(class *Type, name string) (method *Function, ordinary, settable bool) {
	if l.attrs == nil {
		l.attrs = new(attrCache)
	}
	if class.id == 0 {
		class.id = lastClassID.Add(1)
	}
	index := class.id*31 + uint32(len(name))
	if len(name) > 0 {
		index += uint32(name[0])*7 + uint32(name[len(name)-1])*13
	}
	entry := &l.attrs[index%attrCacheSize]
	version := classVersion.Load()
	if entry.class == class && entry.version == version && entry.name == name {
		return entry.method, entry.ordinary, entry.settable
	}

	entry.class, entry.name, entry.version = class, name, version
	entry.method, entry.ordinary, entry.settable = nil, false, false
	if isSpecialName(name) {
		return nil, false, false
	}
	value := class.Lookup(name)
	method, isMethod := value.(*Function)
	if value != nil && !isMethod {
		return nil, false, false
	}
	setter := class.Lookup("__setattr__")
	entry.method = method
	entry.ordinary = class.Lookup("__getattribute__") == nil
	entry.settable = !class.noDict && (setter == nil || setter == Object(objectSetAttr))
	return entry.method, entry.ordinary, entry.settable
}

var lastClassID atomic.Uint32

// InstanceAttr reads an attribute of an instance of a class of a script. It returns false
// when GetAttrString has to be used, which can do everything.
func (l *Limits) InstanceAttr(self Object, name string) (Object, bool) {
	object, ok := self.(*Type)
	if !ok || l == nil || !object.IsInstance() || object.ObjectType.Flags&TPFLAGS_HEAPTYPE == 0 {
		return nil, false
	}
	method, ordinary, _ := l.lookupAttr(object.ObjectType, name)
	if !ordinary {
		return nil, false
	}
	if value, ok := object.Dict[name]; ok {
		return value, true
	}
	if method != nil {
		return NewBoundMethod(object, method), true
	}
	return nil, false // there can be a __getattr__
}

// SetInstanceAttr sets an attribute of an instance of a class of a script. It returns
// false, without setting it, when SetAttrString has to be used.
func (l *Limits) SetInstanceAttr(self Object, name string, value Object) bool {
	object, ok := self.(*Type)
	if !ok || l == nil || !object.IsInstance() || object.ObjectType.Flags&TPFLAGS_HEAPTYPE == 0 || object.Dict == nil {
		return false
	}
	if _, _, settable := l.lookupAttr(object.ObjectType, name); !settable {
		return false
	}
	object.setAttribute(name, value)
	return true
}
