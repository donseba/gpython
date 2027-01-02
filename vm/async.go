// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The instructions of async functions

package vm

import "github.com/donseba/gpython/py"

// Replaces TOS by the iterator that await reads.
func do_GET_AWAITABLE(vm *Vm, arg int32) error {
	it, err := py.Awaitable(vm.TOP())
	if err != nil {
		return err
	}
	vm.SET_TOP(it)
	return nil
}

// Replaces TOS by its asynchronous iterator.
func do_GET_AITER(vm *Vm, arg int32) error {
	value := vm.TOP()
	method := py.LookupSpecial(value, "__aiter__")
	if method == nil {
		return py.ExceptionNewf(py.TypeError, "'async for' requires an object with __aiter__ method, got %s", value.Type().Name)
	}
	it, err := py.Call(method, nil, nil)
	if err != nil {
		return err
	}
	if py.LookupSpecial(it, "__anext__") == nil {
		return py.ExceptionNewf(py.TypeError, "'async for' received an object from __aiter__ that does not implement __anext__: %s", it.Type().Name)
	}
	vm.SET_TOP(it)
	return nil
}

// Pushes what has to be awaited for the next value of the asynchronous iterator TOS.
func do_GET_ANEXT(vm *Vm, arg int32) error {
	it := vm.TOP()
	method := py.LookupSpecial(it, "__anext__")
	if method == nil {
		return py.ExceptionNewf(py.TypeError, "'async for' requires an iterator with __anext__ method, got %s", it.Type().Name)
	}
	next, err := py.Call(method, nil, nil)
	if err != nil {
		if py.IsException(py.StopAsyncIteration, err) {
			vm.PUSH(py.StoppedAwaitable(err))
			return nil
		}
		return err
	}
	awaitable, err := py.Awaitable(next)
	if err != nil {
		return py.ExceptionNewf(py.TypeError, "'async for' received an invalid object from __anext__: %s", next.Type().Name)
	}
	vm.PUSH(awaitable)
	return nil
}

// Does YIELD_FROM for an asynchronous iterator. At the end it pushes whether there was a
// value, with the value below it.
func do_ASYNC_NEXT(vm *Vm, arg int32) error {
	sent := vm.POP()
	value, err := py.SendInto(vm.TOP(), sent)
	if err != nil {
		if finishYieldFrom(vm.frame, ASYNC_NEXT, err) {
			return nil
		}
		return err
	}
	vm.frame.Lasti--
	vm.retval = value
	vm.frame.Yielded = true
	vm.why = whyYield
	return nil
}

// finishYieldFrom changes the stack when the iterator that the instruction op reads is at
// its end. It returns false when err is another error.
func finishYieldFrom(frame *py.Frame, op OpCode, err error) bool {
	last := len(frame.Stack) - 1
	if value, ok := py.StopValue(err); ok {
		frame.Stack[last] = value
		if op == ASYNC_NEXT {
			frame.Stack = append(frame.Stack, py.True)
		}
		return true
	}
	if op == ASYNC_NEXT && py.IsException(py.StopAsyncIteration, err) {
		frame.Stack[last] = py.False
		return true
	}
	return false
}

// finishedYieldFrom goes to the instruction after the one that reads the iterator, when
// err is the end of that iterator.
func finishedYieldFrom(frame *py.Frame, err error) bool {
	if !finishYieldFrom(frame, OpCode(frame.Code.Code[frame.Lasti]), err) {
		return false
	}
	frame.Lasti++
	return true
}

// Marks TOS as a value that an async generator yields, and not one of what it awaits.
func do_ASYNC_GEN_WRAP(vm *Vm, arg int32) error {
	vm.SET_TOP(py.AsyncValue(vm.TOP()))
	return nil
}

// Replaces TOS by its __aexit__, and pushes what its __aenter__ returns.
func do_BEFORE_ASYNC_WITH(vm *Vm, arg int32) error {
	manager := vm.TOP()
	enter := py.LookupSpecial(manager, "__aenter__")
	if enter == nil {
		return py.ExceptionNewf(py.TypeError, "'%s' object does not support the asynchronous context manager protocol", manager.Type().Name)
	}
	exit := py.LookupSpecial(manager, "__aexit__")
	if exit == nil {
		return py.ExceptionNewf(py.TypeError, "'%s' object does not support the asynchronous context manager protocol (missed __aexit__ method)", manager.Type().Name)
	}
	vm.SET_TOP(exit)
	value, err := py.Call(enter, nil, nil)
	if err != nil {
		return err
	}
	vm.PUSH(value)
	return nil
}

// Starts the block of an async with. The value of __aenter__ is on the stack.
func do_SETUP_ASYNC_WITH(vm *Vm, delta int32) error {
	value := vm.POP()
	vm.frame.PushBlock(py.TryBlockSetupFinally, vm.frame.Lasti+delta, vm.STACK_LEVEL())
	vm.PUSH(value)
	return nil
}

// Finishes WITH_CLEANUP_START, when the result of __aexit__ is awaited.
func do_WITH_CLEANUP_FINISH(vm *Vm, arg int32) error {
	res := vm.POP()
	exc := vm.POP()
	if exc == py.None {
		return nil
	}
	silenced, err := py.ObjectIsTrue(res)
	if err != nil {
		return err
	}
	if silenced {
		vm.PUSH(py.Int(whySilenced))
	}
	return nil
}
