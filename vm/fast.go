// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vm

import "github.com/donseba/gpython/py"

// runFast runs the instructions of the frame that are simple, such as adding two small
// numbers. It stops at the first other one, and returns that. The function in the
// jumpTable has to do that instruction.
//
// The simple instructions can not give an error, and do not make large values. So they do
// not have to look at the limit for the memory.
func (vm *Vm) runFast() (opcode OpCode, arg int32, err error) {
	frame := vm.frame
	code := frame.Code.Code
	locals := frame.LocalVars
	stack := frame.Stack
	next := frame.Lasti
	steps := py.StepsPerCheck
loop:
	for {
		if steps--; steps == 0 {
			steps = py.StepsPerCheck
			if err = vm.limits.Steps(steps); err != nil {
				break
			}
		}
		opcode = OpCode(code[next])
		next++
		if opcode.HAS_ARG() {
			arg = int32(code[next]) | int32(code[next+1])<<8
			next += 2
		}
		n := len(stack)
		switch opcode {
		case LOAD_FAST:
			value := locals[arg]
			if value == nil {
				break loop
			}
			stack = append(stack, value)
		case LOAD_CONST:
			stack = append(stack, frame.Code.Consts[arg])
		case STORE_FAST:
			locals[arg] = stack[n-1]
			stack = stack[:n-1]
		case LOAD_GLOBAL:
			name := frame.Code.Names[arg]
			value, ok := frame.Globals[name]
			if !ok {
				if value, ok = frame.Builtins[name]; !ok {
					break loop
				}
			}
			stack = append(stack, value)
		case LOAD_NAME: // of a script, outside a function
			name := frame.Code.Names[arg]
			value, ok := frame.Locals[name]
			if !ok {
				break loop
			}
			stack = append(stack, value)
		case STORE_NAME:
			if frame.Locals == nil {
				break loop
			}
			frame.Locals[frame.Code.Names[arg]] = stack[n-1]
			stack = stack[:n-1]
		case POP_TOP:
			stack = stack[:n-1]
		case JUMP_ABSOLUTE:
			next = arg
		case JUMP_FORWARD:
			next += arg
		case POP_JUMP_IF_FALSE:
			value, ok := stack[n-1].(py.Bool)
			if !ok {
				break loop
			}
			if !value {
				next = arg
			}
			stack = stack[:n-1]
		case POP_JUMP_IF_TRUE:
			value, ok := stack[n-1].(py.Bool)
			if !ok {
				break loop
			}
			if value {
				next = arg
			}
			stack = stack[:n-1]
		case FOR_ITER:
			numbers, ok := stack[n-1].(*py.RangeIterator)
			if !ok {
				break loop
			}
			value, more := numbers.Following()
			if !more {
				break loop
			}
			stack = append(stack, value)
		case LOAD_ATTR:
			value, ok := vm.limits.InstanceAttr(stack[n-1], frame.Code.Names[arg])
			if !ok {
				break loop
			}
			stack[n-1] = value
		case STORE_ATTR:
			if !vm.limits.SetInstanceAttr(stack[n-1], frame.Code.Names[arg], stack[n-2]) {
				break loop
			}
			stack = stack[:n-2]
		case BINARY_SUBSCR:
			list, ok := stack[n-2].(*py.List)
			if !ok || list.IsSubclassed() {
				break loop
			}
			i, ok := stack[n-1].(py.Int)
			if !ok || i < 0 || int64(i) >= int64(len(list.Items)) {
				break loop
			}
			stack[n-2] = list.Items[i]
			stack = stack[:n-1]
		case STORE_SUBSCR:
			list, ok := stack[n-2].(*py.List)
			if !ok || list.IsSubclassed() {
				break loop
			}
			i, ok := stack[n-1].(py.Int)
			if !ok || i < 0 || int64(i) >= int64(len(list.Items)) {
				break loop
			}
			list.Items[i] = stack[n-3]
			stack = stack[:n-3]
		case COMPARE_OP, BINARY_ADD, INPLACE_ADD, BINARY_SUBTRACT, INPLACE_SUBTRACT, BINARY_MULTIPLY, INPLACE_MULTIPLY, BINARY_MODULO:
			var value py.Object
			switch a := stack[n-2].(type) {
			case py.Int:
				b, ok := stack[n-1].(py.Int)
				if !ok {
					break loop
				}
				value = fastInt(opcode, arg, a, b)
			case py.Float:
				b, ok := stack[n-1].(py.Float)
				if !ok {
					break loop
				}
				value = fastFloat(opcode, arg, a, b)
			}
			if value == nil {
				break loop
			}
			stack[n-2] = value
			stack = stack[:n-1]
		default:
			break loop
		}
	}
	frame.Stack = stack
	frame.Lasti = next
	return opcode, arg, err
}

// fastInt calculates with small ints. It returns nil when the result can be a large one.
func fastInt(opcode OpCode, arg int32, a, b py.Int) py.Object {
	switch opcode {
	case BINARY_ADD, INPLACE_ADD:
		sum := a + b
		if (a^sum)&(b^sum) >= 0 {
			return sum
		}
	case BINARY_SUBTRACT, INPLACE_SUBTRACT:
		difference := a - b
		if (a^b)&(a^difference) >= 0 {
			return difference
		}
	case BINARY_MULTIPLY, INPLACE_MULTIPLY:
		if a == py.Int(int32(a)) && b == py.Int(int32(b)) {
			return a * b
		}
	case BINARY_MODULO:
		if a >= 0 && b > 0 {
			return a % b
		}
	case COMPARE_OP:
		switch arg {
		case PyCmp_LT:
			return py.NewBool(a < b)
		case PyCmp_LE:
			return py.NewBool(a <= b)
		case PyCmp_EQ:
			return py.NewBool(a == b)
		case PyCmp_NE:
			return py.NewBool(a != b)
		case PyCmp_GT:
			return py.NewBool(a > b)
		case PyCmp_GE:
			return py.NewBool(a >= b)
		}
	}
	return nil
}

func fastFloat(opcode OpCode, arg int32, a, b py.Float) py.Object {
	switch opcode {
	case BINARY_ADD, INPLACE_ADD:
		return a + b
	case BINARY_SUBTRACT, INPLACE_SUBTRACT:
		return a - b
	case BINARY_MULTIPLY, INPLACE_MULTIPLY:
		return a * b
	case COMPARE_OP:
		switch arg {
		case PyCmp_LT:
			return py.NewBool(a < b)
		case PyCmp_LE:
			return py.NewBool(a <= b)
		case PyCmp_GT:
			return py.NewBool(a > b)
		case PyCmp_GE:
			return py.NewBool(a >= b)
		}
	}
	return nil
}
