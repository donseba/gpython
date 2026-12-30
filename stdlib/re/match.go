// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package re

import (
	"unicode/utf8"

	"github.com/donseba/gpython/py"
)

type opcode uint8

const (
	opChar     opcode = iota
	opRepeat          // a repeat of one character, which does not need a loop
	opSplit           // continue at x, and at y when that fails
	opJump            // continue at x
	opSave            // store the position in slot x
	opClose           // group x ends
	opAssert          // an assertKind
	opBackref         // the text of group x
	opLoopInit        // start the counter in slot x
	opLoop            // do the body after this again, or continue at y
	opLook            // the code after this until y, without using text
	opAtomic          // the code after this until y, without trying again
	opCheck           // continue at y when group x has no text
	opMatch
)

type instruction struct {
	op       opcode
	set      *charSet
	x, y     int
	min, max int
	lazy     bool
	atomic   bool
	negative bool
	fold     bool
	ascii    bool
	assert   assertKind
}

type program struct {
	code   []instruction
	groups int
	slots  int // two for each group, one for the last closed group, two for each loop
	first  *charSet
}

func compile(p *parser, root *node) *program {
	out := &program{groups: p.groups, slots: 2*p.groups + 1}
	out.add(root)
	out.emit(instruction{op: opMatch})

	// The character that every match starts with, to skip the rest of the text faster
	for _, in := range out.code {
		if in.op == opChar || in.op == opRepeat && in.min > 0 {
			out.first = in.set
		}
		if in.op != opSave {
			break
		}
	}
	return out
}

func (p *program) emit(in instruction) int {
	p.code = append(p.code, in)
	return len(p.code) - 1
}

func (p *program) add(n *node) {
	switch n.kind {
	case nodeChar:
		p.emit(instruction{op: opChar, set: n.set})
	case nodeCat:
		for _, item := range n.items {
			p.add(item)
		}
	case nodeAlt:
		var jumps []int
		for i, item := range n.items {
			if i == len(n.items)-1 {
				p.add(item)
				break
			}
			split := p.emit(instruction{op: opSplit})
			p.code[split].x = len(p.code)
			p.add(item)
			jumps = append(jumps, p.emit(instruction{op: opJump}))
			p.code[split].y = len(p.code)
		}
		for _, jump := range jumps {
			p.code[jump].x = len(p.code)
		}
	case nodeRepeat:
		p.repeat(n)
	case nodeGroup:
		if n.group == 0 {
			p.add(n.items[0])
			return
		}
		p.emit(instruction{op: opSave, x: 2 * n.group})
		p.add(n.items[0])
		p.emit(instruction{op: opClose, x: n.group})
	case nodeBackref:
		p.emit(instruction{op: opBackref, x: n.group, fold: n.fold, ascii: n.ascii})
	case nodeAssert:
		p.emit(instruction{op: opAssert, assert: n.assert, ascii: n.ascii})
	case nodeLook, nodeAtomic:
		op := opAtomic
		if n.kind == nodeLook {
			op = opLook
		}
		start := p.emit(instruction{op: op, x: n.min, negative: n.negative})
		p.add(n.items[0])
		p.emit(instruction{op: opMatch})
		p.code[start].y = len(p.code)
	case nodeCondition:
		check := p.emit(instruction{op: opCheck, x: n.group})
		p.add(n.items[0])
		jump := p.emit(instruction{op: opJump})
		p.code[check].y = len(p.code)
		p.add(n.items[1])
		p.code[jump].x = len(p.code)
	}
}

func (p *program) repeat(n *node) {
	item := n.items[0]
	if n.max == 0 {
		return
	}
	if n.min == 1 && n.max == 1 {
		p.add(item)
		return
	}
	if item.kind == nodeChar {
		p.emit(instruction{op: opRepeat, set: item.set, min: n.min, max: n.max, lazy: n.lazy, atomic: n.atomic})
		return
	}
	start := -1
	if n.atomic {
		start = p.emit(instruction{op: opAtomic})
	}
	if n.min == 0 && n.max == 1 {
		split := p.emit(instruction{op: opSplit, lazy: n.lazy})
		p.code[split].x = len(p.code)
		p.add(item)
		p.code[split].y = len(p.code)
	} else {
		slot := p.slots
		p.slots += 2
		p.emit(instruction{op: opLoopInit, x: slot})
		loop := p.emit(instruction{op: opLoop, x: slot, min: n.min, max: n.max, lazy: n.lazy})
		p.add(item)
		p.emit(instruction{op: opJump, x: loop})
		p.code[loop].y = len(p.code)
	}
	if n.atomic {
		p.emit(instruction{op: opMatch})
		p.code[start].y = len(p.code)
	}
}

// text is a string that is used by the position of its characters.
type text struct {
	value string
	runes []rune // nil when all characters are ASCII
	size  int
}

func newText(limits *py.Limits, value string) (*text, error) {
	for i := 0; i < len(value); i++ {
		if value[i] >= utf8.RuneSelf {
			if err := limits.Alloc(4 * int64(len(value))); err != nil {
				return nil, err
			}
			runes := []rune(value)
			return &text{value: value, runes: runes, size: len(runes)}, nil
		}
	}
	return &text{value: value, size: len(value)}, nil
}

func (t *text) at(i int) rune {
	if t.runes == nil {
		return rune(t.value[i])
	}
	return t.runes[i]
}

func (t *text) slice(start, end int) string {
	if start >= end {
		return ""
	}
	if t.runes == nil {
		return t.value[start:end]
	}
	return string(t.runes[start:end])
}

// saved is what to do when the match can not continue: go on at another place, or
// first restore a slot.
type saved struct {
	kind uint8
	pc   int
	pos  int // or the old value of slot pc
	min  int // of a repeat of a character, which can end at min to pos
}

const (
	savedPlace uint8 = iota
	savedSlot
	savedGreedy // try a shorter repeat
	savedLazy   // try a longer repeat
	savedBody   // do the body of the loop at pc
)

const savedSize = 32 // bytes of saved

type matcher struct {
	limits *py.Limits
	prog   *program
	text   *text
	end    int
	slots  []int
	stack  []saved
	steps  int

	start     int
	full      bool // the match has to end at the end of the text
	notEmpty  bool // the match can not be empty
	allocated int  // of the stack
}

func newMatcher(limits *py.Limits, prog *program, t *text, end int) *matcher {
	return &matcher{limits: limits, prog: prog, text: t, end: end, slots: make([]int, prog.slots)}
}

// search looks for a match that starts at start, or after it unless anchored is set.
func (m *matcher) search(start int, anchored bool) (bool, error) {
	notEmpty := m.notEmpty
	defer func() { m.notEmpty = notEmpty }()
	for ; start <= m.end; start++ {
		if m.prog.first != nil && !anchored {
			for start < m.end && !m.prog.first.match(m.text.at(start)) {
				if err := m.step(); err != nil {
					return false, err
				}
				start++
			}
			if start == m.end {
				return false, nil
			}
		}
		for i := range m.slots {
			m.slots[i] = -1
		}
		m.start = start
		m.stack = m.stack[:0]
		end, ok, err := m.run(0, start, 0)
		if err != nil {
			return false, err
		}
		if ok {
			m.slots[0], m.slots[1] = start, end
			return true, nil
		}
		if anchored {
			return false, nil
		}
		m.notEmpty = false // only for a match at the first position
	}
	return false, nil
}

// step checks once in a while whether the script has to stop.
func (m *matcher) step() error {
	m.steps++
	if m.steps&1023 != 0 {
		return nil
	}
	return m.limits.Tick()
}

func (m *matcher) push(s saved) error {
	if len(m.stack) == cap(m.stack) {
		if grown := max(2*len(m.stack), 64); grown > m.allocated {
			if err := m.limits.Alloc(int64(grown-m.allocated) * savedSize); err != nil {
				return err
			}
			if m.limits == nil && grown > 1<<26 {
				return py.ExceptionNewf(py.MemoryError, "the pattern needs too much memory")
			}
			m.allocated = grown
		}
	}
	m.stack = append(m.stack, s)
	return nil
}

func (m *matcher) set(slot, value int) error {
	if m.slots[slot] == value {
		return nil
	}
	err := m.push(saved{kind: savedSlot, pc: slot, pos: m.slots[slot]})
	m.slots[slot] = value
	return err
}

func (m *matcher) isWordAt(pos int, ascii bool) bool {
	return pos >= 0 && pos < m.end && isWord(m.text.at(pos), ascii)
}

func (m *matcher) assert(in *instruction, pos int) bool {
	switch in.assert {
	case assertStart:
		return pos == 0
	case assertLineStart:
		return pos == 0 || m.text.at(pos-1) == '\n'
	case assertEnd:
		return pos == m.end || pos == m.end-1 && m.text.at(pos) == '\n'
	case assertLineEnd:
		return pos == m.end || m.text.at(pos) == '\n'
	case assertStringEnd:
		return pos == m.end
	}
	boundary := m.isWordAt(pos-1, in.ascii) != m.isWordAt(pos, in.ascii)
	if m.end == 0 {
		return false // in Python an empty text has no \b and no \B
	}
	return boundary == (in.assert == assertWord)
}

func (m *matcher) backref(in *instruction, pos int) (int, bool, error) {
	start, end := m.slots[2*in.x], m.slots[2*in.x+1]
	if start < 0 || end < start || end-start > m.end-pos {
		return 0, false, nil
	}
	fold := charSet{ascii: in.ascii}
	for ; start < end; start, pos = start+1, pos+1 {
		if err := m.step(); err != nil {
			return 0, false, err
		}
		a, b := m.text.at(start), m.text.at(pos)
		if a == b {
			continue
		}
		if !in.fold {
			return 0, false, nil
		}
		other := fold.next(a)
		for other != a && other != b {
			other = fold.next(other)
		}
		if other != b {
			return 0, false, nil
		}
	}
	return pos, true, nil
}

// run runs the code from pc until opMatch, and returns where the match ends. It does
// not use what is on the stack below base. After a match the stack still has the
// other places to try.
func (m *matcher) run(pc, pos, base int) (int, bool, error) {
	code := m.prog.code
	for {
		if err := m.step(); err != nil {
			return 0, false, err
		}
		in := &code[pc]
		ok := true
		switch in.op {
		case opChar:
			if ok = pos < m.end && in.set.match(m.text.at(pos)); ok {
				pos++
				pc++
			}

		case opRepeat:
			limit := m.end
			if in.max < m.end-pos {
				limit = pos + in.max
			}
			if ok = in.min <= m.end-pos; !ok {
				break
			}
			begin, end := pos, pos
			if in.lazy {
				limit = pos + in.min
			}
			for end < limit && in.set.match(m.text.at(end)) {
				if err := m.step(); err != nil {
					return 0, false, err
				}
				end++
			}
			if ok = end-begin >= in.min; !ok {
				break
			}
			pos = end
			var err error
			switch {
			case in.lazy && in.max > in.min:
				last := m.end
				if in.max < m.end-begin {
					last = begin + in.max
				}
				err = m.push(saved{kind: savedLazy, pc: pc, pos: end, min: last})
			case !in.lazy && !in.atomic && end > begin+in.min:
				err = m.push(saved{kind: savedGreedy, pc: pc, pos: end, min: begin + in.min})
			}
			if err != nil {
				return 0, false, err
			}
			pc++

		case opSplit:
			first, second := in.x, in.y
			if in.lazy {
				first, second = second, first
			}
			if err := m.push(saved{kind: savedPlace, pc: second, pos: pos}); err != nil {
				return 0, false, err
			}
			pc = first

		case opJump:
			pc = in.x

		case opSave:
			if err := m.set(in.x, pos); err != nil {
				return 0, false, err
			}
			pc++

		case opClose:
			if err := m.set(2*in.x+1, pos); err != nil {
				return 0, false, err
			}
			if err := m.set(2*m.prog.groups, in.x); err != nil {
				return 0, false, err
			}
			pc++

		case opAssert:
			if ok = m.assert(in, pos); ok {
				pc++
			}

		case opBackref:
			next, same, err := m.backref(in, pos)
			if err != nil {
				return 0, false, err
			}
			if ok = same; ok {
				pos = next
				pc++
			}

		case opLoopInit:
			if err := m.set(in.x, 0); err != nil {
				return 0, false, err
			}
			if err := m.set(in.x+1, -1); err != nil {
				return 0, false, err
			}
			pc++

		case opLoop:
			count := m.slots[in.x]
			var err error
			switch {
			case count < in.min:
				pc, err = m.body(pc, pos)
			case count >= in.max || m.slots[in.x+1] == pos:
				pc = in.y // nothing was used the last time, so do not go on without end
			case in.lazy:
				err = m.push(saved{kind: savedBody, pc: pc, pos: pos})
				pc = in.y
			default:
				if err = m.push(saved{kind: savedPlace, pc: in.y, pos: pos}); err == nil {
					pc, err = m.body(pc, pos)
				}
			}
			if err != nil {
				return 0, false, err
			}

		case opLook, opAtomic:
			begin := pos
			if in.op == opLook {
				begin -= in.x // the width of a lookbehind
			}
			top := len(m.stack)
			end, found := 0, false
			if begin >= 0 {
				start := m.start
				var err error
				if end, found, err = m.run(pc+1, begin, top); err != nil {
					return 0, false, err
				}
				m.start = start
			}
			if found && in.negative {
				m.unwind(top)
			} else if found {
				m.commit(top)
			}
			if ok = found != in.negative; ok {
				if in.op == opAtomic {
					pos = end
				}
				pc = in.y
			}

		case opCheck:
			if m.slots[2*in.x+1] < 0 {
				pc = in.y
			} else {
				pc++
			}

		case opMatch:
			if base > 0 || pc != len(code)-1 {
				return pos, true, nil // of a part of the pattern
			}
			if ok = !(m.full && pos != m.end || m.notEmpty && pos == m.start); ok {
				return pos, true, nil
			}
		}
		if ok {
			continue
		}

		// Go back to the last place where there was another way
		for resumed := false; !resumed; {
			if len(m.stack) <= base {
				return 0, false, nil
			}
			top := &m.stack[len(m.stack)-1]
			switch top.kind {
			case savedSlot:
				m.slots[top.pc] = top.pos
				m.stack = m.stack[:len(m.stack)-1]
			case savedPlace:
				pc, pos = top.pc, top.pos
				m.stack = m.stack[:len(m.stack)-1]
				resumed = true
			case savedGreedy:
				top.pos--
				pc, pos = top.pc+1, top.pos
				if top.pos <= top.min {
					m.stack = m.stack[:len(m.stack)-1]
				}
				resumed = true
			case savedLazy:
				if top.pos < top.min && code[top.pc].set.match(m.text.at(top.pos)) {
					top.pos++
					pc, pos = top.pc+1, top.pos
					resumed = true
				} else {
					m.stack = m.stack[:len(m.stack)-1]
				}
			case savedBody:
				loop, at := top.pc, top.pos
				m.stack = m.stack[:len(m.stack)-1]
				var err error
				if pc, err = m.body(loop, at); err != nil {
					return 0, false, err
				}
				pos = at
				resumed = true
			}
			if err := m.step(); err != nil {
				return 0, false, err
			}
		}
	}
}

// body starts the body of the loop at pc once more.
func (m *matcher) body(pc, pos int) (int, error) {
	slot := m.prog.code[pc].x
	if err := m.set(slot, m.slots[slot]+1); err != nil {
		return 0, err
	}
	return pc + 1, m.set(slot+1, pos)
}

// unwind restores the slots, and forgets the other places to try.
func (m *matcher) unwind(base int) {
	for len(m.stack) > base {
		top := m.stack[len(m.stack)-1]
		if top.kind == savedSlot {
			m.slots[top.pc] = top.pos
		}
		m.stack = m.stack[:len(m.stack)-1]
	}
}

// commit forgets the other places to try, but keeps the slots and their old values.
func (m *matcher) commit(base int) {
	kept := base
	for _, s := range m.stack[base:] {
		if s.kind == savedSlot {
			m.stack[kept] = s
			kept++
		}
	}
	m.stack = m.stack[:kept]
}
