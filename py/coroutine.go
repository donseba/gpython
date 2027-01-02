// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Coroutines and asynchronous generators

package py

import "fmt"

var (
	CoroutineType        = NewType("coroutine", "coroutine object")
	AsyncGeneratorType   = NewType("async_generator", "async generator object")
	coroutineWrapperType = NewType("coroutine_wrapper", "iterator of a coroutine")
	asyncStepType        = NewType("async_generator_asend", "")
	asyncValueType       = NewType("async_generator_wrapped_value", "")
	stoppedType          = NewType("anext_awaitable", "")

	StopAsyncIteration = ExceptionType.NewType("StopAsyncIteration", "Signal the end from iterator.__anext__().", nil, nil)
)

// LookupSpecial returns the special method of a value, or nil when it has none.
func LookupSpecial(v Object, name string) Object {
	if class := classOf(v); class != nil && class.Lookup(name) == nil {
		return nil
	}
	method, err := GetAttrString(v, name)
	if err != nil {
		return nil
	}
	return method
}

// Awaitable returns the iterator that await v reads.
func Awaitable(v Object) (Object, error) {
	switch x := v.(type) {
	case *Generator:
		if x.Code.Flags&(CO_COROUTINE|CO_ITERABLE_COROUTINE) != 0 {
			if x.VmAwaiting() {
				return nil, ExceptionNewf(RuntimeError, "coroutine is being awaited already")
			}
			return x, nil
		}
	case *asyncStep, *stopped, *nextOr:
		return x, nil
	}
	method := LookupSpecial(v, "__await__")
	if method == nil {
		return nil, ExceptionNewf(TypeError, "object %s can't be used in 'await' expression", v.Type().Name)
	}
	it, err := Call(method, nil, nil)
	if err != nil {
		return nil, err
	}
	if g, ok := it.(*Generator); ok && g.Code.Flags&CO_COROUTINE != 0 {
		return nil, ExceptionNewf(TypeError, "__await__() returned a coroutine")
	}
	if _, ok := it.(I__next__); !ok && LookupSpecial(it, "__next__") == nil {
		return nil, ExceptionNewf(TypeError, "__await__() returned non-iterator of type '%s'", it.Type().Name)
	}
	return it, nil
}

// VmAwaiting returns whether another coroutine waits for this one.
func (it *Generator) VmAwaiting() bool {
	return !it.done && it.Frame.Lasti != 0 && it.Code.Flags&CO_COROUTINE != 0 && VmYieldFrom(it.Frame) != nil
}

// SendInto sends a value to the iterator of a yield from or await.
func SendInto(it, value Object) (Object, error) {
	switch x := it.(type) {
	case *Generator:
		return x.Send(value)
	case *asyncStep:
		return x.send(value)
	case *nextOr:
		return x.send(value)
	}
	if value == None {
		return Next(it)
	}
	return Send(it, value)
}

// kind returns what messages call the generator.
func (it *Generator) kind() string {
	switch {
	case it.Code.Flags&CO_COROUTINE != 0:
		return "coroutine"
	case it.Code.Flags&CO_ASYNC_GENERATOR != 0:
		return "async generator"
	}
	return "generator"
}

func (it *Generator) M__repr__() (Object, error) {
	return String(fmt.Sprintf("<%s object %s at %p>", it.Type().Name, it.Code.FullName(), it)), nil
}

// coroutineWrapper is what coroutine.__await__() returns.
type coroutineWrapper struct{ *Generator }

func (o *coroutineWrapper) Type() *Type                { return coroutineWrapperType }
func (o *coroutineWrapper) M__iter__() (Object, error) { return o, nil }
func (o *coroutineWrapper) M__next__() (Object, error) { return o.Send(None) }
func (o *coroutineWrapper) M__repr__() (Object, error) {
	return String(fmt.Sprintf("<coroutine_wrapper object at %p>", o.Generator)), nil
}

// asyncValue is a value that an async generator yields. Everything else that comes out of
// its frame is for the event loop.
type asyncValue struct{ value Object }

func (o *asyncValue) Type() *Type { return asyncValueType }

// AsyncValue marks a value as one that an async generator yields.
func AsyncValue(v Object) Object { return &asyncValue{v} }

// stopped is an awaitable that raises an error.
type stopped struct{ err error }

func (o *stopped) Type() *Type                { return stoppedType }
func (o *stopped) M__iter__() (Object, error) { return o, nil }
func (o *stopped) M__next__() (Object, error) { return nil, o.err }

// StoppedAwaitable returns an awaitable that raises the error.
func StoppedAwaitable(err error) Object { return &stopped{err} }

// nextOr is what anext(it, default) returns. It is the default when there is no next value.
type nextOr struct{ awaitable, value Object }

// NextOr returns an awaitable with the value of another one, or a default at the end of the
// asynchronous iterator.
func NextOr(next, value Object) (Object, error) {
	awaitable, err := Awaitable(next)
	if err != nil {
		return nil, err
	}
	return &nextOr{awaitable, value}, nil
}

func (o *nextOr) Type() *Type                { return stoppedType }
func (o *nextOr) M__iter__() (Object, error) { return o, nil }
func (o *nextOr) M__next__() (Object, error) { return o.send(None) }

func (o *nextOr) send(value Object) (Object, error) {
	return o.finish(SendInto(o.awaitable, value))
}

func (o *nextOr) finish(res Object, err error) (Object, error) {
	if err != nil && IsException(StopAsyncIteration, err) {
		return nil, exceptionNew(StopIteration, Tuple{o.value})
	}
	return res, err
}

// AsyncGenerator is what a call of an async function with yield returns.
type AsyncGenerator struct {
	gen     *Generator
	running bool // whether a step of it is being awaited
	closed  bool
}

// NewAsyncGenerator makes the async generator for a frame.
func NewAsyncGenerator(frame *Frame) *AsyncGenerator {
	return &AsyncGenerator{gen: NewGenerator(frame)}
}

func (o *AsyncGenerator) Type() *Type { return AsyncGeneratorType }

func (o *AsyncGenerator) M__repr__() (Object, error) {
	return String(fmt.Sprintf("<async_generator object %s at %p>", o.gen.Code.FullName(), o)), nil
}

// asyncStep is what __anext__(), asend(), athrow() and aclose() of an async generator
// return.
type asyncStep struct {
	of      *AsyncGenerator
	name    string
	value   Object     // for asend
	thrown  *Exception // for athrow and aclose
	closing bool
	started bool
	done    bool
}

func (o *asyncStep) Type() *Type                { return asyncStepType }
func (o *asyncStep) M__iter__() (Object, error) { return o, nil }
func (o *asyncStep) M__next__() (Object, error) { return o.send(None) }

func (o *asyncStep) send(value Object) (Object, error) {
	if o.done {
		return nil, ExceptionNewf(RuntimeError, "cannot reuse already awaited %s", o.name)
	}
	gen := o.of.gen
	if !o.started {
		if o.of.running {
			o.done = true
			return nil, ExceptionNewf(RuntimeError, "%s: asynchronous generator is already running", o.method())
		}
		o.started = true
		if o.of.closed || gen.done {
			o.done = true
			if o.closing {
				return nil, StopIteration
			}
			return nil, StopAsyncIteration
		}
		o.of.running = true
		if o.thrown != nil {
			if gen.Frame.Lasti == 0 {
				gen.done = true
				if o.closing {
					return o.finish(nil, exceptionNew(GeneratorExit, nil))
				}
				return o.finish(nil, o.thrown)
			}
			return o.finish(gen.throw(o.thrown))
		}
		if gen.Frame.Lasti == 0 && o.value != None {
			o.of.running, o.done = false, true
			return nil, ExceptionNewf(TypeError, "can't send non-None value to a just-started async generator")
		}
		value = o.value
	}
	return o.finish(gen.Send(value))
}

func (o *asyncStep) method() string {
	switch {
	case o.closing:
		return "aclose()"
	case o.thrown != nil:
		return "athrow()"
	}
	return "anext()"
}

// finish looks at what came out of the frame: a value, or something for the event loop.
func (o *asyncStep) finish(res Object, err error) (Object, error) {
	if err == nil {
		value, ok := res.(*asyncValue)
		if !ok {
			return res, nil
		}
		o.of.running, o.done = false, true
		if o.closing {
			return nil, ExceptionNewf(RuntimeError, "async generator ignored GeneratorExit")
		}
		return nil, exceptionNew(StopIteration, Tuple{value.value})
	}
	o.of.running, o.done = false, true
	switch {
	case IsException(StopIteration, err):
		o.of.closed = true
		if o.closing {
			return nil, StopIteration
		}
		return nil, StopAsyncIteration
	case o.closing && (IsException(GeneratorExit, err) || IsException(StopAsyncIteration, err)):
		o.of.closed = true
		return nil, StopIteration
	}
	return nil, err
}

func (o *asyncStep) throw(args Tuple) (Object, error) {
	exception, err := thrownException(args)
	if err != nil {
		return nil, err
	}
	if o.done {
		return nil, ExceptionNewf(RuntimeError, "cannot reuse already awaited %s", o.name)
	}
	o.started, o.of.running = true, true
	return o.finish(o.of.gen.throw(exception))
}

func init() {
	methods := func(t *Type, prefix string, generator func(v Object) *Generator) {
		t.Dict["send"] = MustNewMethod("send", func(self Object, value Object) (Object, error) {
			return generator(self).Send(value)
		}, 0, "send(arg) -> send 'arg' into it, and return the next value that it waits for")
		t.Dict["throw"] = MustNewMethod("throw", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
			return generator(self).Throw(args, kwargs)
		}, 0, "throw(value) -> raise an exception in it")
		t.Dict["close"] = MustNewMethod("close", func(self Object) (Object, error) {
			return generator(self).Close()
		}, 0, "close() -> raise GeneratorExit in it")
	}
	methods(CoroutineType, "cr_", func(v Object) *Generator { return v.(*Generator) })
	methods(coroutineWrapperType, "", func(v Object) *Generator { return v.(*coroutineWrapper).Generator })
	CoroutineType.Dict["__await__"] = MustNewMethod("__await__", func(self Object) (Object, error) {
		return &coroutineWrapper{self.(*Generator)}, nil
	}, 0, "__await__() -> the iterator that await reads")

	attributes := func(t *Type, prefix string, generator func(v Object) *Generator) {
		for name, get := range map[string]func(g *Generator) Object{
			"__name__":      func(g *Generator) Object { return String(g.Code.Name) },
			"__qualname__":  func(g *Generator) Object { return String(g.Code.FullName()) },
			prefix + "code": func(g *Generator) Object { return g.Code },
			prefix + "running": func(g *Generator) Object {
				return NewBool(g.Running)
			},
			prefix + "suspended": func(g *Generator) Object {
				return NewBool(!g.done && !g.Running && g.Frame.Lasti != 0)
			},
		} {
			t.Dict[name] = &Property{Fget: func(self Object) (Object, error) {
				if g := generator(self); g != nil {
					return get(g), nil
				}
				return String(t.Name), nil // of the class
			}}
		}
	}
	plain := func(v Object) *Generator { g, _ := v.(*Generator); return g }
	attributes(GeneratorType, "gi_", plain)
	attributes(CoroutineType, "cr_", plain)
	attributes(AsyncGeneratorType, "ag_", func(v Object) *Generator {
		if g, ok := v.(*AsyncGenerator); ok {
			return g.gen
		}
		return nil
	})

	AsyncGeneratorType.Dict["__aiter__"] = MustNewMethod("__aiter__", func(self Object) (Object, error) {
		return self, nil
	}, 0, "")
	AsyncGeneratorType.Dict["__anext__"] = MustNewMethod("__anext__", func(self Object) (Object, error) {
		return &asyncStep{of: self.(*AsyncGenerator), name: "__anext__()/asend()", value: None}, nil
	}, 0, "")
	AsyncGeneratorType.Dict["asend"] = MustNewMethod("asend", func(self Object, value Object) (Object, error) {
		return &asyncStep{of: self.(*AsyncGenerator), name: "__anext__()/asend()", value: value}, nil
	}, 0, "asend(value) -> send a value into it, and return the next one")
	AsyncGeneratorType.Dict["athrow"] = MustNewMethod("athrow", func(self Object, args Tuple) (Object, error) {
		exception, err := thrownException(args)
		if err != nil {
			return nil, err
		}
		return &asyncStep{of: self.(*AsyncGenerator), name: "aclose()/athrow()", value: None, thrown: exception}, nil
	}, 0, "athrow(value) -> raise an exception in it")
	AsyncGeneratorType.Dict["aclose"] = MustNewMethod("aclose", func(self Object) (Object, error) {
		return &asyncStep{of: self.(*AsyncGenerator), name: "aclose()/athrow()", value: None, thrown: exceptionNew(GeneratorExit, nil), closing: true}, nil
	}, 0, "aclose() -> raise GeneratorExit in it")

	step := asyncStepType
	step.Dict["__await__"] = MustNewMethod("__await__", func(self Object) (Object, error) { return self, nil }, 0, "")
	step.Dict["send"] = MustNewMethod("send", func(self Object, value Object) (Object, error) {
		return self.(*asyncStep).send(value)
	}, 0, "")
	step.Dict["throw"] = MustNewMethod("throw", func(self Object, args Tuple) (Object, error) {
		return self.(*asyncStep).throw(args)
	}, 0, "")
	step.Dict["close"] = MustNewMethod("close", func(self Object) (Object, error) {
		self.(*asyncStep).done = true
		return None, nil
	}, 0, "")
}
