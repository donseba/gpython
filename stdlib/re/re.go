// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package re provides the implementation of the python's 're' module.
//
// It has its own matcher, because the regexp package of Go has no lookaheads and
// backreferences. The matcher checks the limits of the context, so that a pattern
// that needs a lot of time can be stopped.
package re

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/donseba/gpython/py"
)

var (
	errorType   = py.ExceptionType.NewType("error", "The pattern or the replacement is not valid.", nil, nil)
	patternType = py.NewType("Pattern", "A compiled regular expression.")
	matchType   = py.NewType("Match", "The result of a match.")
	finderType  = py.NewType("callable_iterator", "The matches of finditer().")
)

const (
	objectSize = 64  // bytes of a small object
	nodeSize   = 256 // bytes of a character of a pattern when it is compiled
)

// Pattern is a compiled regular expression.
type Pattern struct {
	*compiled
	limits *py.Limits
	last   *text // the text that was used last, which is often used again
}

// compiled does not change, so it is shared by all contexts.
type compiled struct {
	pattern string
	flags   int
	prog    *program
	names   map[string]int
	order   []string
}

// Match is the result of a match.
type Match struct {
	pattern     *Pattern
	text        *text
	slots       []int
	pos, endPos int
}

// finder is the iterator of finditer.
type finder struct {
	p           *Pattern
	m           *matcher
	next        int
	pos, endPos int
	done        bool
}

func (p *Pattern) Type() *py.Type { return patternType }
func (m *Match) Type() *py.Type   { return matchType }
func (f *finder) Type() *py.Type  { return finderType }

// The patterns that were used last, by their text and flags.
var cache = struct {
	sync.Mutex
	patterns map[cacheKey]*compiled
}{patterns: map[cacheKey]*compiled{}}

type cacheKey struct {
	pattern string
	flags   int
}

const (
	cacheSize    = 256
	cachePattern = 1024 // the longest pattern in the cache
)

func newError(err error, pattern string) error {
	e, ok := err.(*patternError)
	if !ok {
		return err
	}
	message := e.message
	dict := py.StringDict{"msg": py.String(e.message), "pattern": py.String(pattern), "pos": py.None, "lineno": py.None, "colno": py.None}
	if e.pos < 0 {
		dict["pattern"] = py.None
	} else {
		before := []rune(pattern)[:e.pos]
		line, column := 1, e.pos+1
		for i, c := range before {
			if c == '\n' {
				line, column = line+1, e.pos-i
			}
		}
		dict["pos"], dict["lineno"], dict["colno"] = py.Int(e.pos), py.Int(line), py.Int(column)
		message = fmt.Sprintf("%s at position %d", message, e.pos)
		if strings.Contains(pattern, "\n") {
			message = fmt.Sprintf("%s (line %d, column %d)", message, line, column)
		}
	}
	out := py.ExceptionNewf(errorType, "%s", message)
	for name, value := range dict {
		out.Dict[name] = value
	}
	return out
}

func compilePattern(limits *py.Limits, pattern py.Object, flags int) (*Pattern, error) {
	switch x := pattern.(type) {
	case *Pattern:
		if flags != 0 {
			return nil, py.ExceptionNewf(py.ValueError, "cannot process flags argument with a compiled pattern")
		}
		return x, nil
	case py.String:
		c, err := getCompiled(limits, string(x), flags)
		if err != nil {
			return nil, err
		}
		return &Pattern{compiled: c, limits: limits}, nil
	case py.Bytes:
		return nil, py.ExceptionNewf(py.TypeError, "a bytes pattern is not supported")
	}
	return nil, py.ExceptionNewf(py.TypeError, "first argument must be string or compiled pattern")
}

func getCompiled(limits *py.Limits, pattern string, flags int) (*compiled, error) {
	key := cacheKey{pattern, flags}
	cache.Lock()
	found := cache.patterns[key]
	cache.Unlock()
	if found != nil {
		return found, nil
	}

	if flags&flagLocale != 0 {
		return nil, py.ExceptionNewf(py.ValueError, "cannot use LOCALE flag with a str pattern")
	}
	if err := limits.Alloc(int64(len(pattern)+1) * nodeSize); err != nil {
		return nil, err
	}
	p, root, err := parse(pattern, flags)
	if err != nil {
		return nil, newError(err, pattern)
	}
	if p.flags&flagASCII != 0 && p.flags&flagUnicode != 0 {
		return nil, py.ExceptionNewf(py.ValueError, "ASCII and UNICODE flags are incompatible")
	}
	found = &compiled{pattern: pattern, flags: p.flags, prog: compile(p, root), names: p.names, order: p.order}

	if len(pattern) <= cachePattern {
		cache.Lock()
		if len(cache.patterns) >= cacheSize {
			clear(cache.patterns)
		}
		cache.patterns[key] = found
		cache.Unlock()
	}
	return found, nil
}

// text returns a string argument.
func (p *Pattern) text(v py.Object) (*text, error) {
	s, ok := v.(py.String)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "expected string or bytes-like object, got '%s'", v.Type().Name)
	}
	if p.last != nil && p.last.value == string(s) {
		return p.last, nil
	}
	t, err := newText(p.limits, string(s))
	if err != nil {
		return nil, err
	}
	p.last = t
	return t, nil
}

// limit returns the part of the text that is used.
func limit(t *text, pos, endPos py.Object) (int, int, error) {
	start, end := 0, t.size
	for _, bound := range []struct {
		value py.Object
		to    *int
	}{{pos, &start}, {endPos, &end}} {
		if bound.value == nil {
			continue
		}
		n, err := py.IndexInt(bound.value)
		if err != nil {
			return 0, 0, err
		}
		*bound.to = min(max(n, 0), t.size)
	}
	return start, end, nil
}

type matchKind int

const (
	kindSearch matchKind = iota
	kindMatch
	kindFull
)

func (p *Pattern) find(kind matchKind, value, pos, endPos py.Object) (py.Object, error) {
	t, err := p.text(value)
	if err != nil {
		return nil, err
	}
	start, end, err := limit(t, pos, endPos)
	if err != nil {
		return nil, err
	}
	m := newMatcher(p.limits, p.prog, t, end)
	m.full = kind == kindFull
	ok, err := m.search(start, kind != kindSearch)
	if err != nil || !ok {
		return py.None, err
	}
	return p.match(m, start, end)
}

func (p *Pattern) match(m *matcher, pos, endPos int) (py.Object, error) {
	if err := p.limits.Alloc(int64(8*len(m.slots) + 2*objectSize)); err != nil {
		return nil, err
	}
	return &Match{pattern: p, text: m.text, slots: slices.Clone(m.slots[:2*p.prog.groups+1]), pos: pos, endPos: endPos}, nil
}

// each calls fn for all matches after each other, until it returns false.
func (p *Pattern) each(t *text, start, end int, fn func(m *matcher) (bool, error)) error {
	m := newMatcher(p.limits, p.prog, t, end)
	for {
		ok, err := m.search(start, false)
		if err != nil || !ok {
			return err
		}
		if more, err := fn(m); err != nil || !more {
			return err
		}
		// After an empty match the next one can start at the same place, but not be empty
		start = m.slots[1]
		m.notEmpty = m.slots[0] == m.slots[1]
	}
}

// group returns the text of a group, or other when it has none.
func (p *Pattern) group(t *text, slots []int, group int, other py.Object) (py.Object, error) {
	start, end := slots[2*group], slots[2*group+1]
	if start < 0 || end < 0 {
		return other, nil
	}
	return p.slice(t, start, end)
}

func (p *Pattern) slice(t *text, start, end int) (py.Object, error) {
	if err := p.limits.Alloc(int64(max(end-start, 0) + objectSize)); err != nil {
		return nil, err
	}
	return py.String(t.slice(start, end)), nil
}

func (p *Pattern) findAll(value, pos, endPos py.Object) (py.Object, error) {
	t, err := p.text(value)
	if err != nil {
		return nil, err
	}
	start, end, err := limit(t, pos, endPos)
	if err != nil {
		return nil, err
	}
	out := py.NewList()
	err = p.each(t, start, end, func(m *matcher) (bool, error) {
		var item py.Object
		var err error
		switch p.prog.groups {
		case 1, 2:
			item, err = p.group(t, m.slots, p.prog.groups-1, py.String(""))
		default:
			items := make(py.Tuple, p.prog.groups-1)
			for i := range items {
				if items[i], err = p.group(t, m.slots, i+1, py.String("")); err != nil {
					break
				}
			}
			item = items
		}
		out.Append(item)
		return true, err
	})
	return out, err
}

func (p *Pattern) findIter(value, pos, endPos py.Object) (py.Object, error) {
	t, err := p.text(value)
	if err != nil {
		return nil, err
	}
	start, end, err := limit(t, pos, endPos)
	if err != nil {
		return nil, err
	}
	return &finder{p: p, m: newMatcher(p.limits, p.prog, t, end), next: start, pos: start, endPos: end}, nil
}

func (f *finder) M__iter__() (py.Object, error) { return f, nil }

func (f *finder) M__next__() (py.Object, error) {
	if !f.done {
		ok, err := f.m.search(f.next, false)
		if err != nil {
			return nil, err
		}
		if ok {
			f.next = f.m.slots[1]
			f.m.notEmpty = f.m.slots[0] == f.m.slots[1]
			return f.p.match(f.m, f.pos, f.endPos)
		}
		f.done = true
	}
	return nil, py.StopIteration
}

func (p *Pattern) split(value py.Object, maxSplit int) (py.Object, error) {
	t, err := p.text(value)
	if err != nil {
		return nil, err
	}
	out := py.NewList()
	last, count := 0, 0
	if maxSplit >= 0 {
		err = p.each(t, 0, t.size, func(m *matcher) (bool, error) {
			item, err := p.slice(t, last, m.slots[0])
			if err != nil {
				return false, err
			}
			out.Append(item)
			for i := 1; i < p.prog.groups; i++ {
				if item, err = p.group(t, m.slots, i, py.None); err != nil {
					return false, err
				}
				out.Append(item)
			}
			last = m.slots[1]
			count++
			return maxSplit == 0 || count < maxSplit, nil
		})
		if err != nil {
			return nil, err
		}
	}
	item, err := p.slice(t, last, t.size)
	out.Append(item)
	return out, err
}

// part is a part of a replacement: a text, or a group when that is not negative.
type part struct {
	text  string
	group int
}

// template reads a replacement, in which \1 and \g<name> are groups.
func (p *Pattern) template(source string) ([]part, error) {
	if !strings.Contains(source, `\`) {
		return []part{{source, -1}}, nil
	}
	if err := p.limits.Alloc(int64(len(source)) * 32); err != nil {
		return nil, err
	}
	var out []part
	var literal strings.Builder
	in := &parser{text: []rune(source)}
	group := func(number, pos int) error {
		if number >= p.prog.groups {
			return newError(fail(pos, "invalid group reference %d", number), source)
		}
		if literal.Len() > 0 {
			out = append(out, part{literal.String(), -1})
			literal.Reset()
		}
		out = append(out, part{"", number})
		return nil
	}
	for in.more() {
		start := in.pos
		c := in.text[in.pos]
		in.pos++
		if c != '\\' {
			literal.WriteRune(c)
			continue
		}
		if !in.more() {
			return nil, newError(fail(start, "bad escape (end of pattern)"), source)
		}
		c = in.text[in.pos]
		in.pos++
		switch {
		case c == 'g':
			if !in.accept("<") {
				return nil, newError(fail(in.pos, "missing <"), source)
			}
			name, at, err := in.name('>')
			if err != nil {
				return nil, newError(err, source)
			}
			number, isNumber := 0, true
			for _, c := range name {
				if c < '0' || c > '9' {
					isNumber = false
				} else if number < 1<<24 {
					number = number*10 + int(c-'0')
				}
			}
			if !isNumber {
				if !isIdentifier(name) {
					return nil, newError(fail(at, "bad character in group name '%s'", name), source)
				}
				var ok bool
				if number, ok = p.names[name]; !ok {
					return nil, py.ExceptionNewf(py.IndexError, "unknown group name '%s'", name)
				}
			}
			if err := group(number, at); err != nil {
				return nil, err
			}
		case c == '0':
			literal.WriteRune(in.octal(2) & 0xff)
		case '1' <= c && c <= '9':
			number := int(c - '0')
			if next := in.peek(); '0' <= next && next <= '9' {
				if isOctal(c) && isOctal(next) && in.pos+1 < len(in.text) && isOctal(in.text[in.pos+1]) {
					in.pos--
					r := in.octal(3)
					if r > 0377 {
						return nil, newError(fail(start, "octal escape value %s outside of range 0-0o377", string(in.text[start:in.pos])), source)
					}
					literal.WriteRune(r)
					continue
				}
				number = number*10 + int(next-'0')
				in.pos++
			}
			if err := group(number, start+1); err != nil {
				return nil, err
			}
		case c < utf8.RuneSelf && unicode.IsLetter(c):
			if strings.ContainsRune("xuU", c) {
				return nil, newError(fail(start, "bad escape \\%c", c), source)
			}
			r, _, err := in.letterEscape(start, c)
			if c == 'b' {
				r, err = '\b', nil
			}
			if err != nil {
				return nil, newError(err, source)
			}
			literal.WriteRune(r)
		default:
			literal.WriteRune('\\')
			if c != '\\' {
				literal.WriteRune(c)
			}
		}
	}
	if literal.Len() > 0 {
		out = append(out, part{literal.String(), -1})
	}
	return out, nil
}

// fill writes a replacement. A group that has no text is empty.
func (p *Pattern) fill(out *strings.Builder, parts []part, t *text, slots []int) error {
	for _, part := range parts {
		value := part.text
		if part.group >= 0 {
			value = t.slice(slots[2*part.group], slots[2*part.group+1])
		}
		if err := p.write(out, value); err != nil {
			return err
		}
	}
	return nil
}

func (p *Pattern) write(out *strings.Builder, value string) error {
	out.WriteString(value)
	return p.limits.Alloc(2 * int64(len(value)))
}

func (p *Pattern) sub(replacement, value py.Object, count int) (py.Object, int, error) {
	t, err := p.text(value)
	if err != nil {
		return nil, 0, err
	}
	var parts []part
	source, isString := replacement.(py.String)
	if isString {
		if parts, err = p.template(string(source)); err != nil {
			return nil, 0, err
		}
	} else if !py.Callable(replacement) {
		return nil, 0, py.ExceptionNewf(py.TypeError, "decoding to str: need a bytes-like object, %s found", replacement.Type().Name)
	}
	var out strings.Builder
	last, n := 0, 0
	if count >= 0 {
		err = p.each(t, 0, t.size, func(m *matcher) (bool, error) {
			if err := p.write(&out, t.slice(last, m.slots[0])); err != nil {
				return false, err
			}
			last = m.slots[1]
			n++
			more := count == 0 || n < count
			if isString {
				return more, p.fill(&out, parts, t, m.slots)
			}
			match, err := p.match(m, 0, t.size)
			if err != nil {
				return false, err
			}
			if err := p.limits.Call(replacement, py.Tuple{match}, nil); err != nil {
				return false, err
			}
			res, err := py.Call(replacement, py.Tuple{match}, nil)
			if err != nil {
				return false, err
			}
			text, ok := res.(py.String)
			if !ok {
				if res == py.None {
					return more, nil
				}
				return false, py.ExceptionNewf(py.TypeError, "sequence item 0: expected str instance, %s found", res.Type().Name)
			}
			return more, p.write(&out, string(text))
		})
		if err != nil {
			return nil, 0, err
		}
	}
	if n == 0 {
		return value, 0, nil
	}
	if err := p.write(&out, t.slice(last, t.size)); err != nil {
		return nil, 0, err
	}
	return py.String(out.String()), n, nil
}

func (p *Pattern) M__repr__() (py.Object, error) {
	text, err := py.ReprAsString(py.String(p.pattern))
	if err != nil {
		return nil, err
	}
	var flags []string
	for _, flag := range []struct {
		value int
		name  string
	}{
		{flagIgnoreCase, "re.IGNORECASE"}, {flagMultiLine, "re.MULTILINE"}, {flagDotAll, "re.DOTALL"},
		{flagVerbose, "re.VERBOSE"}, {flagASCII, "re.ASCII"},
	} {
		if p.flags&flag.value != 0 {
			flags = append(flags, flag.name)
		}
	}
	text = "re.compile(" + shorten(text, 200)
	if flags != nil {
		text += ", " + strings.Join(flags, "|")
	}
	return py.String(text + ")"), nil
}

func (p *Pattern) M__eq__(other py.Object) (py.Object, error) {
	if o, ok := other.(*Pattern); ok {
		return py.NewBool(p.pattern == o.pattern && p.flags == o.flags), nil
	}
	return py.NotImplemented, nil
}

func (p *Pattern) M__ne__(other py.Object) (py.Object, error) {
	if o, ok := other.(*Pattern); ok {
		return py.NewBool(p.pattern != o.pattern || p.flags != o.flags), nil
	}
	return py.NotImplemented, nil
}

func (p *Pattern) M__hash__() (py.Object, error) {
	hash, err := py.Hash(py.String(p.pattern))
	return py.Int(hash), err
}

func shorten(s string, size int) string {
	for i := range s {
		if size == 0 {
			return s[:i]
		}
		size--
	}
	return s
}

func (m *Match) M__repr__() (py.Object, error) {
	text, err := py.ReprAsString(py.String(m.text.slice(m.slots[0], m.slots[1])))
	return py.String(fmt.Sprintf("<re.Match object; span=(%d, %d), match=%s>", m.slots[0], m.slots[1], shorten(text, 50))), err
}

func (m *Match) M__bool__() (py.Object, error) { return py.True, nil }

// number returns the number of a group of an argument, which can be a name.
func (m *Match) number(group py.Object) (int, error) {
	n := -1
	if name, ok := group.(py.String); ok {
		if found, ok := m.pattern.names[string(name)]; ok {
			n = found
		}
	} else if i, err := py.IndexInt(group); err == nil {
		n = i
	}
	if n < 0 || n >= m.pattern.prog.groups {
		return 0, py.ExceptionNewf(py.IndexError, "no such group")
	}
	return n, nil
}

func (m *Match) M__getitem__(key py.Object) (py.Object, error) {
	n, err := m.number(key)
	if err != nil {
		return nil, err
	}
	return m.pattern.group(m.text, m.slots, n, py.None)
}

func (m *Match) span(group int) py.Tuple {
	start, end := m.slots[2*group], m.slots[2*group+1]
	if end < 0 {
		start = -1
	}
	return py.Tuple{py.Int(start), py.Int(end)}
}

const special = "()[]{}?*+-|^$\\.&~# \t\n\r\v\f"

func escape(self, arg py.Object) (py.Object, error) {
	s, ok := arg.(py.String)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "expected string or bytes-like object, got '%s'", arg.Type().Name)
	}
	if err := limitsOf(self).Alloc(2 * int64(len(s))); err != nil {
		return nil, err
	}
	var out strings.Builder
	for _, c := range string(s) {
		if strings.ContainsRune(special, c) {
			out.WriteByte('\\')
		}
		out.WriteRune(c)
	}
	return py.String(out.String()), nil
}

func limitsOf(self py.Object) *py.Limits {
	if module, ok := self.(*py.Module); ok && module != nil {
		return py.ContextLimits(module.Context)
	}
	return nil
}

// toInt returns an optional argument.
func toInt(v py.Object) (int, error) {
	if v == nil {
		return 0, nil
	}
	return py.IndexInt(v)
}

type method = func(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error)

// finders returns the function of a pattern, and the one of the module.
func finders(name string, find func(p *Pattern, value, pos, endPos py.Object) (py.Object, error)) (ofPattern, ofModule method) {
	ofPattern = func(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
		var value, pos, endPos py.Object
		if err := py.ParseTupleAndKeywords(args, kwargs, "O|OO:"+name, []string{"string", "pos", "endpos"}, &value, &pos, &endPos); err != nil {
			return nil, err
		}
		return find(self.(*Pattern), value, pos, endPos)
	}
	ofModule = func(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
		var pattern, value, flags py.Object
		if err := py.ParseTupleAndKeywords(args, kwargs, "OO|O:"+name, []string{"pattern", "string", "flags"}, &pattern, &value, &flags); err != nil {
			return nil, err
		}
		p, err := patternOf(self, pattern, flags)
		if err != nil {
			return nil, err
		}
		return find(p, value, nil, nil)
	}
	return ofPattern, ofModule
}

func patternOf(self, pattern, flags py.Object) (*Pattern, error) {
	f, err := toInt(flags)
	if err != nil {
		return nil, err
	}
	return compilePattern(limitsOf(self), pattern, f)
}

func compileFunction(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var pattern, flags py.Object
	if err := py.ParseTupleAndKeywords(args, kwargs, "O|O:compile", []string{"pattern", "flags"}, &pattern, &flags); err != nil {
		return nil, err
	}
	p, err := patternOf(self, pattern, flags)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func splitPattern(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var value, count py.Object
	if err := py.ParseTupleAndKeywords(args, kwargs, "O|O:split", []string{"string", "maxsplit"}, &value, &count); err != nil {
		return nil, err
	}
	n, err := toInt(count)
	if err != nil {
		return nil, err
	}
	return self.(*Pattern).split(value, n)
}

func splitFunction(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var pattern, value, count, flags py.Object
	if err := py.ParseTupleAndKeywords(args, kwargs, "OO|OO:split", []string{"pattern", "string", "maxsplit", "flags"}, &pattern, &value, &count, &flags); err != nil {
		return nil, err
	}
	n, err := toInt(count)
	if err != nil {
		return nil, err
	}
	p, err := patternOf(self, pattern, flags)
	if err != nil {
		return nil, err
	}
	return p.split(value, n)
}

func subPattern(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, int, error) {
	var replacement, value, count py.Object
	if err := py.ParseTupleAndKeywords(args, kwargs, "OO|O:sub", []string{"repl", "string", "count"}, &replacement, &value, &count); err != nil {
		return nil, 0, err
	}
	n, err := toInt(count)
	if err != nil {
		return nil, 0, err
	}
	return self.(*Pattern).sub(replacement, value, n)
}

func subFunction(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, int, error) {
	var pattern, replacement, value, count, flags py.Object
	if err := py.ParseTupleAndKeywords(args, kwargs, "OOO|OO:sub", []string{"pattern", "repl", "string", "count", "flags"}, &pattern, &replacement, &value, &count, &flags); err != nil {
		return nil, 0, err
	}
	n, err := toInt(count)
	if err != nil {
		return nil, 0, err
	}
	p, err := patternOf(self, pattern, flags)
	if err != nil {
		return nil, 0, err
	}
	return p.sub(replacement, value, n)
}

type subMethod func(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, int, error)

// onlyText makes sub of a function, and withCount makes subn.
func onlyText(fn subMethod) method {
	return func(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
		res, _, err := fn(self, args, kwargs)
		return res, err
	}
}

func withCount(fn subMethod) method {
	return func(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
		res, n, err := fn(self, args, kwargs)
		return py.Tuple{res, py.Int(n)}, err
	}
}

func property(t *py.Type, name string, get func(self py.Object) (py.Object, error)) {
	t.Dict[name] = &py.Property{Fget: get}
}

func init() {
	var methods []*py.Method
	add := func(name, doc string, ofPattern, ofModule method) {
		if ofPattern != nil {
			patternType.Dict[name] = py.MustNewMethod(name, ofPattern, 0, doc)
		}
		methods = append(methods, py.MustNewMethod(name, ofModule, 0, doc))
	}
	for _, f := range []struct {
		name, doc string
		find      func(p *Pattern, value, pos, endPos py.Object) (py.Object, error)
	}{
		{"search", "Look for the first match in the string.", func(p *Pattern, value, pos, endPos py.Object) (py.Object, error) {
			return p.find(kindSearch, value, pos, endPos)
		}},
		{"match", "Match the start of the string.", func(p *Pattern, value, pos, endPos py.Object) (py.Object, error) {
			return p.find(kindMatch, value, pos, endPos)
		}},
		{"fullmatch", "Match the whole string.", func(p *Pattern, value, pos, endPos py.Object) (py.Object, error) {
			return p.find(kindFull, value, pos, endPos)
		}},
		{"findall", "Return a list of the texts of all matches.", (*Pattern).findAll},
		{"finditer", "Return an iterator of all matches.", (*Pattern).findIter},
	} {
		ofPattern, ofModule := finders(f.name, f.find)
		add(f.name, f.doc, ofPattern, ofModule)
	}
	add("compile", "Make a Pattern of a regular expression.", nil, compileFunction)
	add("split", "Split the string at the matches.", splitPattern, splitFunction)
	add("sub", "Replace the matches in the string.", onlyText(subPattern), onlyText(subFunction))
	add("subn", "Replace the matches in the string, and return how many there were too.", withCount(subPattern), withCount(subFunction))
	methods = append(methods,
		py.MustNewMethod("escape", escape, 0, "Put a \\ before the characters that have a meaning in a pattern."),
		py.MustNewMethod("purge", func(self py.Object) (py.Object, error) { return py.None, nil }, 0, "Forget the compiled patterns."),
	)

	property(patternType, "pattern", func(self py.Object) (py.Object, error) { return py.String(self.(*Pattern).pattern), nil })
	property(patternType, "flags", func(self py.Object) (py.Object, error) { return py.Int(self.(*Pattern).flags), nil })
	property(patternType, "groups", func(self py.Object) (py.Object, error) { return py.Int(self.(*Pattern).prog.groups - 1), nil })
	property(patternType, "groupindex", func(self py.Object) (py.Object, error) {
		p, out := self.(*Pattern), py.NewDict()
		for _, name := range p.order {
			if err := out.Set(py.String(name), py.Int(p.names[name])); err != nil {
				return nil, err
			}
		}
		return out, nil
	})

	property(matchType, "pos", func(self py.Object) (py.Object, error) { return py.Int(self.(*Match).pos), nil })
	property(matchType, "endpos", func(self py.Object) (py.Object, error) { return py.Int(self.(*Match).endPos), nil })
	property(matchType, "re", func(self py.Object) (py.Object, error) { return self.(*Match).pattern, nil })
	property(matchType, "string", func(self py.Object) (py.Object, error) { return py.String(self.(*Match).text.value), nil })
	property(matchType, "lastindex", func(self py.Object) (py.Object, error) {
		if last := self.(*Match).last(); last > 0 {
			return py.Int(last), nil
		}
		return py.None, nil
	})
	property(matchType, "lastgroup", func(self py.Object) (py.Object, error) {
		m := self.(*Match)
		if last := m.last(); last > 0 {
			for name, number := range m.pattern.names {
				if number == last {
					return py.String(name), nil
				}
			}
		}
		return py.None, nil
	})
	property(matchType, "regs", func(self py.Object) (py.Object, error) {
		m := self.(*Match)
		out := make(py.Tuple, m.pattern.prog.groups)
		for i := range out {
			out[i] = m.span(i)
		}
		return out, nil
	})

	matchType.Dict["group"] = py.MustNewMethod("group", func(self py.Object, args py.Tuple) (py.Object, error) {
		m := self.(*Match)
		if len(args) == 0 {
			return m.M__getitem__(py.Int(0))
		}
		out := make(py.Tuple, len(args))
		for i, arg := range args {
			var err error
			if out[i], err = m.M__getitem__(arg); err != nil {
				return nil, err
			}
		}
		if len(out) == 1 {
			return out[0], nil
		}
		return out, nil
	}, 0, "Return the text of one or more groups.")
	matchType.Dict["groups"] = py.MustNewMethod("groups", func(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
		var other py.Object = py.None
		if err := py.ParseTupleAndKeywords(args, kwargs, "|O:groups", []string{"default"}, &other); err != nil {
			return nil, err
		}
		m := self.(*Match)
		out := make(py.Tuple, m.pattern.prog.groups-1)
		for i := range out {
			var err error
			if out[i], err = m.pattern.group(m.text, m.slots, i+1, other); err != nil {
				return nil, err
			}
		}
		return out, nil
	}, 0, "Return the texts of all groups.")
	matchType.Dict["groupdict"] = py.MustNewMethod("groupdict", func(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
		var other py.Object = py.None
		if err := py.ParseTupleAndKeywords(args, kwargs, "|O:groupdict", []string{"default"}, &other); err != nil {
			return nil, err
		}
		m, out := self.(*Match), py.NewDict()
		for _, name := range m.pattern.order {
			value, err := m.pattern.group(m.text, m.slots, m.pattern.names[name], other)
			if err != nil {
				return nil, err
			}
			if err := out.Set(py.String(name), value); err != nil {
				return nil, err
			}
		}
		return out, nil
	}, 0, "Return the texts of the groups that have a name.")
	for i, name := range []string{"start", "end", "span"} {
		matchType.Dict[name] = py.MustNewMethod(name, func(self py.Object, args py.Tuple) (py.Object, error) {
			var group py.Object = py.Int(0)
			if err := py.UnpackTuple(args, nil, name, 0, 1, &group); err != nil {
				return nil, err
			}
			m := self.(*Match)
			n, err := m.number(group)
			if err != nil {
				return nil, err
			}
			span := m.span(n)
			if i == 2 {
				return span, nil
			}
			return span[i], nil
		}, 0, "Return where the text of a group is.")
	}
	matchType.Dict["expand"] = py.MustNewMethod("expand", func(self, arg py.Object) (py.Object, error) {
		m := self.(*Match)
		source, ok := arg.(py.String)
		if !ok {
			return nil, py.ExceptionNewf(py.TypeError, "expected str instance, %s found", arg.Type().Name)
		}
		parts, err := m.pattern.template(string(source))
		if err != nil {
			return nil, err
		}
		var out strings.Builder
		if err := m.pattern.fill(&out, parts, m.text, m.slots); err != nil {
			return nil, err
		}
		return py.String(out.String()), nil
	}, 0, "Return the replacement for this match.")

	globals := py.StringDict{"error": errorType, "Pattern": patternType, "Match": matchType, "NOFLAG": py.Int(0)}
	for _, flag := range []struct {
		short, long string
		value       int
	}{
		{"A", "ASCII", flagASCII}, {"I", "IGNORECASE", flagIgnoreCase}, {"L", "LOCALE", flagLocale}, {"M", "MULTILINE", flagMultiLine},
		{"S", "DOTALL", flagDotAll}, {"U", "UNICODE", flagUnicode}, {"X", "VERBOSE", flagVerbose},
	} {
		globals[flag.short], globals[flag.long] = py.Int(flag.value), py.Int(flag.value)
	}
	for _, t := range []*py.Type{errorType, patternType, matchType} {
		t.Dict["__module__"] = py.String("re")
	}
	py.RegisterModule(&py.ModuleImpl{
		Info: py.ModuleInfo{
			Name: "re",
			Doc:  "Regular expressions.",
		},
		Methods: methods,
		Globals: globals,
	})
}

// last returns the group that was closed last.
func (m *Match) last() int { return m.slots[2*m.pattern.prog.groups] }
