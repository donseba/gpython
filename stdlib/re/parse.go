// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package re

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The flags, with the values they have in Python.
const (
	flagIgnoreCase = 2
	flagLocale     = 4
	flagMultiLine  = 8
	flagDotAll     = 16
	flagUnicode    = 32
	flagVerbose    = 64
	flagASCII      = 256
)

const (
	maxNesting = 200     // groups inside each other in a pattern
	maxRepeat  = 1 << 27 // for a repeat without a maximum. Ten times this is an int on every platform
)

// patternError is a pattern that is not valid. pos is -1 when there is no position.
type patternError struct {
	message string
	pos     int
}

func (e *patternError) Error() string { return e.message }

type nodeKind uint8

const (
	nodeEmpty nodeKind = iota
	nodeChar           // one character that set matches
	nodeCat
	nodeAlt
	nodeRepeat
	nodeGroup // with a number, or 0 for (?:...)
	nodeBackref
	nodeAssert // ^ $ \b and so on
	nodeLook
	nodeAtomic
	nodeCondition
)

type node struct {
	kind     nodeKind
	set      *charSet
	items    []*node
	min, max int
	lazy     bool
	atomic   bool // a possessive repeat
	group    int
	behind   bool
	negative bool
	assert   assertKind
	fold     bool // for a backref
	ascii    bool
	hasElse  bool
}

type assertKind uint8

const (
	assertStart assertKind = iota // \A, and ^ without MULTILINE
	assertLineStart
	assertEnd // $ without MULTILINE
	assertLineEnd
	assertStringEnd // \Z
	assertWord
	assertNotWord
)

// charSet matches one character.
type charSet struct {
	single   rune // when there are no ranges, classes or subsets
	isSingle bool
	any      bool // all characters
	negative bool
	ranges   []rune // pairs of the first and the last one
	classes  []func(r rune) bool
	fold     bool
	ascii    bool
}

func (s *charSet) match(r rune) bool {
	if s.any {
		return true
	}
	if s.has(r) {
		return !s.negative
	}
	if s.fold {
		for other := s.next(r); other != r; other = s.next(other) {
			if s.has(other) {
				return !s.negative
			}
		}
	}
	return s.negative
}

// next returns the next rune that is equal without its case. The last one is followed by r itself.
func (s *charSet) next(r rune) rune {
	if s.ascii {
		if 'a' <= r|0x20 && r|0x20 <= 'z' && r < utf8.RuneSelf {
			return r ^ 0x20
		}
		return r
	}
	return unicode.SimpleFold(r)
}

func (s *charSet) has(r rune) bool {
	if s.isSingle {
		return s.single == r
	}
	for i := 0; i < len(s.ranges); i += 2 {
		if s.ranges[i] <= r && r <= s.ranges[i+1] {
			return true
		}
	}
	for _, class := range s.classes {
		if class(r) {
			return true
		}
	}
	return false
}

func isWord(r rune, ascii bool) bool {
	if r < utf8.RuneSelf {
		return r == '_' || '0' <= r && r <= '9' || 'a' <= r|0x20 && r|0x20 <= 'z'
	}
	return !ascii && (unicode.IsLetter(r) || unicode.IsNumber(r))
}

func isSpace(r rune, ascii bool) bool {
	if r < utf8.RuneSelf {
		return r == ' ' || '\t' <= r && r <= '\r' || !ascii && 0x1c <= r && r <= 0x1f
	}
	return !ascii && unicode.IsSpace(r)
}

func isDigit(r rune, ascii bool) bool {
	if r < utf8.RuneSelf {
		return '0' <= r && r <= '9'
	}
	return !ascii && unicode.IsDigit(r)
}

// class returns the characters of \d, \w and \s, or of the uppercase ones for the others.
func class(c rune, ascii bool) func(r rune) bool {
	var is func(r rune, ascii bool) bool
	switch unicode.ToLower(c) {
	case 'd':
		is = isDigit
	case 's':
		is = isSpace
	case 'w':
		is = isWord
	default:
		return nil
	}
	negative := unicode.IsUpper(c)
	return func(r rune) bool { return is(r, ascii) != negative }
}

type parser struct {
	text  []rune
	pos   int
	flags int
	depth int

	groups  int            // the number of groups, with the whole match as group 0
	names   map[string]int // number of a named group
	order   []string       // the names, in the order of the pattern
	closed  map[int]bool
	widths  map[int][2]int // the shortest and longest text of a group
	checked []conditionRef
	begun   bool // there is something before the position, so no flags for the whole pattern
}

type conditionRef struct{ group, pos int }

func fail(pos int, format string, a ...interface{}) error {
	return &patternError{fmt.Sprintf(format, a...), pos}
}

func (p *parser) more() bool { return p.pos < len(p.text) }

func (p *parser) peek() rune {
	if p.more() {
		return p.text[p.pos]
	}
	return -1
}

func (p *parser) accept(text string) bool {
	runes := []rune(text)
	if len(p.text)-p.pos < len(runes) || string(p.text[p.pos:p.pos+len(runes)]) != text {
		return false
	}
	p.pos += len(runes)
	return true
}

func parse(pattern string, flags int) (*parser, *node, error) {
	p := &parser{
		text: []rune(pattern), flags: flags, groups: 1,
		names: map[string]int{}, closed: map[int]bool{}, widths: map[int][2]int{},
	}
	root, err := p.alternatives()
	if err != nil {
		return nil, nil, err
	}
	if p.more() {
		return nil, nil, fail(p.pos, "unbalanced parenthesis")
	}
	for _, ref := range p.checked {
		if ref.group >= p.groups {
			return nil, nil, fail(ref.pos, "invalid group reference %d", ref.group)
		}
	}
	if p.flags&flagASCII == 0 {
		p.flags |= flagUnicode
	}
	return p, root, nil
}

func (p *parser) alternatives() (*node, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxNesting {
		return nil, fail(p.pos, "too many groups inside each other")
	}

	first, err := p.sequence()
	if err != nil {
		return nil, err
	}
	if p.peek() != '|' {
		return first, nil
	}
	alt := &node{kind: nodeAlt, items: []*node{first}}
	for p.peek() == '|' {
		p.pos++
		p.begun = true
		item, err := p.sequence()
		if err != nil {
			return nil, err
		}
		alt.items = append(alt.items, item)
	}
	return alt, nil
}

// skip skips spaces and comments when VERBOSE is set.
func (p *parser) skip() {
	for p.flags&flagVerbose != 0 && p.more() {
		switch c := p.peek(); {
		case strings.ContainsRune(" \t\n\r\v\f", c):
			p.pos++
		case c == '#':
			for p.more() && p.peek() != '\n' {
				p.pos++
			}
		default:
			return
		}
	}
}

func (p *parser) sequence() (*node, error) {
	cat := &node{kind: nodeCat}
	for {
		p.skip()
		if c := p.peek(); !p.more() || c == '|' || c == ')' {
			return cat, nil
		}
		start := p.pos
		item, err := p.atom(start)
		if err != nil {
			return nil, err
		}
		if item == nil {
			// A comment, or flags for the whole pattern
			if last := len(cat.items) - 1; last >= 0 {
				if cat.items[last], err = p.repeat(cat.items[last]); err != nil {
					return nil, err
				}
			}
			continue
		}
		if item, err = p.repeat(item); err != nil {
			return nil, err
		}
		cat.items = append(cat.items, item)
		p.begun = true
	}
}

func (p *parser) number() (int, bool) {
	start, n := p.pos, 0
	for p.more() && '0' <= p.peek() && p.peek() <= '9' {
		if n < maxRepeat {
			n = n*10 + int(p.peek()-'0')
		}
		p.pos++
	}
	return n, p.pos > start
}

// bounds reads *, +, ? or {m,n}. It returns false when there is none.
func (p *parser) bounds() (min, max int, ok bool, err error) {
	start := p.pos
	switch p.peek() {
	case '*':
		p.pos++
		return 0, maxRepeat, true, nil
	case '+':
		p.pos++
		return 1, maxRepeat, true, nil
	case '?':
		p.pos++
		return 0, 1, true, nil
	case '{':
		p.pos++
		var hasMin, hasMax bool
		min, hasMin = p.number()
		if p.peek() == ',' {
			p.pos++
			if max, hasMax = p.number(); !hasMax {
				max = maxRepeat
			}
			hasMax = true
		} else {
			max = min
		}
		if p.peek() != '}' || !hasMin && !hasMax {
			p.pos = start // it is a text
			return 0, 0, false, nil
		}
		p.pos++
		if min >= maxRepeat {
			return 0, 0, false, fail(-1, "the repetition number is too large")
		}
		if max < min {
			return 0, 0, false, fail(start+1, "min repeat greater than max repeat")
		}
		return min, max, true, nil
	}
	return 0, 0, false, nil
}

func (p *parser) repeat(item *node) (*node, error) {
	p.skip()
	start := p.pos
	min, max, ok, err := p.bounds()
	if err != nil || !ok {
		return item, err
	}
	if item.kind == nodeAssert {
		return nil, fail(start, "nothing to repeat")
	}
	out := &node{kind: nodeRepeat, items: []*node{item}, min: min, max: max}
	if p.peek() == '?' {
		p.pos++
		out.lazy = true
	} else if p.peek() == '+' {
		p.pos++
		out.atomic = true
	}
	p.skip()
	start = p.pos
	if _, _, again, err := p.bounds(); err != nil {
		return nil, err
	} else if again {
		return nil, fail(start, "multiple repeat")
	}
	return out, nil
}

func (p *parser) char(set *charSet) *node {
	set.fold = p.flags&flagIgnoreCase != 0
	set.ascii = p.flags&flagASCII != 0
	if set.fold && set.isSingle && set.next(set.single) == set.single {
		set.fold = false
	}
	return &node{kind: nodeChar, set: set}
}

func (p *parser) literal(r rune) *node {
	return p.char(&charSet{single: r, isSingle: true})
}

func (p *parser) atom(start int) (*node, error) {
	c := p.text[p.pos]
	p.pos++
	switch c {
	case '.':
		if p.flags&flagDotAll != 0 {
			return p.char(&charSet{any: true}), nil
		}
		return p.char(&charSet{single: '\n', isSingle: true, negative: true}), nil
	case '^':
		if p.flags&flagMultiLine != 0 {
			return &node{kind: nodeAssert, assert: assertLineStart}, nil
		}
		return &node{kind: nodeAssert, assert: assertStart}, nil
	case '$':
		if p.flags&flagMultiLine != 0 {
			return &node{kind: nodeAssert, assert: assertLineEnd}, nil
		}
		return &node{kind: nodeAssert, assert: assertEnd}, nil
	case '*', '+', '?':
		return nil, fail(start, "nothing to repeat")
	case '{':
		p.pos--
		if _, _, ok, err := p.bounds(); err != nil {
			return nil, err
		} else if ok {
			return nil, fail(start, "nothing to repeat")
		}
		p.pos++
		return p.literal(c), nil
	case '[':
		return p.set(start)
	case '(':
		return p.group(start)
	case '\\':
		return p.escape(start)
	}
	return p.literal(c), nil
}

// hex reads the digits of \x, \u and \U.
func (p *parser) hex(start, size int) (rune, error) {
	begin := p.pos
	for p.more() && p.pos < begin+size && strings.ContainsRune("0123456789abcdefABCDEF", p.peek()) {
		p.pos++
	}
	if p.pos < begin+size {
		return 0, fail(start, "incomplete escape %s", string(p.text[start:p.pos]))
	}
	n, _ := strconv.ParseUint(string(p.text[begin:p.pos]), 16, 32)
	if n > unicode.MaxRune {
		return 0, fail(start, "bad escape %s", string(p.text[start:p.pos]))
	}
	return rune(n), nil
}

// letterEscape returns the character of an escape such as \n. It is used in and outside a set.
func (p *parser) letterEscape(start int, c rune) (rune, bool, error) {
	switch c {
	case 'a':
		return '\a', true, nil
	case 'f':
		return '\f', true, nil
	case 'n':
		return '\n', true, nil
	case 'r':
		return '\r', true, nil
	case 't':
		return '\t', true, nil
	case 'v':
		return '\v', true, nil
	case 'x', 'u', 'U':
		r, err := p.hex(start, map[rune]int{'x': 2, 'u': 4, 'U': 8}[c])
		return r, true, err
	}
	if c < utf8.RuneSelf && unicode.IsLetter(c) {
		return 0, false, fail(start, "bad escape \\%c", c)
	}
	return c, true, nil
}

func isOctal(c rune) bool { return '0' <= c && c <= '7' }

// octal reads at most max octal digits.
func (p *parser) octal(max int) rune {
	var r rune
	for ; max > 0 && isOctal(p.peek()); max-- {
		r = r*8 + p.peek() - '0'
		p.pos++
	}
	return r
}

func (p *parser) escape(start int) (*node, error) {
	if !p.more() {
		return nil, fail(start, "bad escape (end of pattern)")
	}
	c := p.text[p.pos]
	p.pos++
	ascii := p.flags&flagASCII != 0
	switch c {
	case 'A':
		return &node{kind: nodeAssert, assert: assertStart}, nil
	case 'Z':
		return &node{kind: nodeAssert, assert: assertStringEnd}, nil
	case 'b':
		return &node{kind: nodeAssert, assert: assertWord, ascii: ascii}, nil
	case 'B':
		return &node{kind: nodeAssert, assert: assertNotWord, ascii: ascii}, nil
	}
	if is := class(c, ascii); is != nil {
		return p.char(&charSet{classes: []func(r rune) bool{is}}), nil
	}
	if c == '0' {
		return p.literal(p.octal(2)), nil
	}
	if '1' <= c && c <= '9' {
		if next := p.peek(); '0' <= next && next <= '9' {
			if isOctal(c) && isOctal(next) && p.pos+1 < len(p.text) && isOctal(p.text[p.pos+1]) {
				p.pos--
				r := p.octal(3)
				if r > 0377 {
					return nil, fail(start, "octal escape value %s outside of range 0-0o377", string(p.text[start:p.pos]))
				}
				return p.literal(r), nil
			}
			p.pos++
		}
		number, _ := strconv.Atoi(string(p.text[start+1 : p.pos]))
		if number < p.groups && !p.closed[number] {
			return nil, fail(start, "cannot refer to an open group")
		}
		return p.backref(number, start+1)
	}
	r, _, err := p.letterEscape(start, c)
	if err != nil {
		return nil, err
	}
	return p.literal(r), nil
}

func (p *parser) backref(group, pos int) (*node, error) {
	if group >= p.groups {
		return nil, fail(pos, "invalid group reference %d", group)
	}
	if !p.closed[group] {
		return nil, fail(pos, "cannot refer to an open group")
	}
	return &node{kind: nodeBackref, group: group, fold: p.flags&flagIgnoreCase != 0, ascii: p.flags&flagASCII != 0}, nil
}

func (p *parser) set(start int) (*node, error) {
	set := &charSet{}
	if p.peek() == '^' {
		p.pos++
		set.negative = true
	}
	first := p.pos

	// item reads a character, or the characters of a class
	item := func() (rune, func(r rune) bool, error) {
		at := p.pos
		c := p.text[p.pos]
		p.pos++
		if c != '\\' {
			return c, nil, nil
		}
		if !p.more() {
			return 0, nil, fail(at, "bad escape (end of pattern)")
		}
		c = p.text[p.pos]
		p.pos++
		if is := class(c, p.flags&flagASCII != 0); is != nil {
			return 0, is, nil
		}
		if c == 'b' {
			return '\b', nil, nil
		}
		if isOctal(c) {
			p.pos--
			r := p.octal(3)
			if r > 0377 {
				return 0, nil, fail(at, "octal escape value %s outside of range 0-0o377", string(p.text[at:p.pos]))
			}
			return r, nil, nil
		}
		if '0' <= c && c <= '9' {
			return 0, nil, fail(at, "bad escape \\%c", c)
		}
		r, _, err := p.letterEscape(at, c)
		return r, nil, err
	}

	for {
		if !p.more() {
			return nil, fail(start, "unterminated character set")
		}
		if p.peek() == ']' && p.pos > first {
			p.pos++
			break
		}
		at := p.pos
		low, is, err := item()
		if err != nil {
			return nil, err
		}
		if p.peek() == '-' {
			p.pos++
			if !p.more() {
				return nil, fail(start, "unterminated character set")
			}
			if p.peek() != ']' {
				high, isHigh, err := item()
				if err != nil {
					return nil, err
				}
				if is != nil || isHigh != nil || high < low {
					return nil, fail(at, "bad character range %s", string(p.text[at:p.pos]))
				}
				set.ranges = append(set.ranges, low, high)
				continue
			}
			p.pos-- // the - is a character
		}
		if is != nil {
			set.classes = append(set.classes, is)
		} else {
			set.ranges = append(set.ranges, low, low)
		}
	}
	if len(set.classes) == 0 && len(set.ranges) == 2 && set.ranges[0] == set.ranges[1] {
		set.single, set.isSingle = set.ranges[0], true
	}
	return p.char(set), nil
}

func isIdentifier(name string) bool {
	for i, c := range name {
		if c != '_' && !unicode.IsLetter(c) && (i == 0 || !unicode.IsDigit(c)) {
			return false
		}
	}
	return name != ""
}

// name reads the name of a group until end.
func (p *parser) name(end rune) (string, int, error) {
	at := p.pos
	for p.more() && p.peek() != end {
		p.pos++
	}
	name := string(p.text[at:p.pos])
	if !p.more() {
		if name == "" {
			return "", 0, fail(at, "missing group name")
		}
		return "", 0, fail(at, "missing %c, unterminated name", end)
	}
	p.pos++
	if name == "" {
		return "", 0, fail(at, "missing group name")
	}
	return name, at, nil
}

// close reads the ) of a group that started at start.
func (p *parser) close(start int) error {
	if p.peek() != ')' {
		return fail(start, "missing ), unterminated subpattern")
	}
	p.pos++
	return nil
}

func (p *parser) group(start int) (*node, error) {
	out := &node{kind: nodeGroup}
	flags := p.flags // these are valid until the end of the group
	name, capture := "", true
	if p.peek() == '?' {
		p.pos++
		capture = false
		if !p.more() {
			return nil, fail(p.pos, "unexpected end of pattern")
		}
		c := p.text[p.pos]
		p.pos++
		switch c {
		case ':':
		case '>':
			out.kind = nodeAtomic
		case '#':
			for p.more() && p.peek() != ')' {
				p.pos++
			}
			if !p.more() {
				return nil, fail(start, "missing ), unterminated comment")
			}
			p.pos++
			return nil, nil
		case 'P':
			switch {
			case p.accept("<"):
				var at int
				var err error
				if name, at, err = p.name('>'); err != nil {
					return nil, err
				}
				if !isIdentifier(name) {
					return nil, fail(at, "bad character in group name '%s'", name)
				}
				if old, ok := p.names[name]; ok {
					return nil, fail(at, "redefinition of group name '%s' as group %d; was group %d", name, p.groups, old)
				}
				capture = true
			case p.accept("="):
				name, at, err := p.name(')')
				if err != nil {
					return nil, err
				}
				if !isIdentifier(name) {
					return nil, fail(at, "bad character in group name '%s'", name)
				}
				number, ok := p.names[name]
				if !ok {
					return nil, fail(at, "unknown group name '%s'", name)
				}
				return p.backref(number, at)
			case !p.more():
				return nil, fail(p.pos, "unexpected end of pattern")
			default:
				p.pos++
				return nil, fail(start+1, "unknown extension ?P%c", p.text[p.pos-1])
			}
		case '=', '!':
			out.kind, out.negative = nodeLook, c == '!'
		case '<':
			if !p.more() {
				return nil, fail(p.pos, "unexpected end of pattern")
			}
			c := p.text[p.pos]
			p.pos++
			if c != '=' && c != '!' {
				return nil, fail(start+1, "unknown extension ?<%c", c)
			}
			out.kind, out.negative, out.behind = nodeLook, c == '!', true
		case '(':
			return p.condition(start)
		default:
			p.pos--
			done, err := p.inlineFlags(start)
			if err != nil || done {
				return nil, err
			}
		}
	}
	if capture {
		out.group = p.groups
		p.groups++
		if name != "" {
			p.names[name] = out.group
			p.order = append(p.order, name)
		}
	}

	p.begun = true
	body, err := p.alternatives()
	if err != nil {
		return nil, err
	}
	if err := p.close(start); err != nil {
		return nil, err
	}
	p.flags = flags
	out.items = []*node{body}
	if capture {
		p.closed[out.group] = true
		min, max := p.width(body)
		p.widths[out.group] = [2]int{min, max}
	}
	if out.behind {
		min, max := p.width(body)
		if min != max {
			return nil, fail(-1, "look-behind requires fixed-width pattern")
		}
		out.min = min
	}
	return out, nil
}

// condition reads (?(group)yes|no).
func (p *parser) condition(start int) (*node, error) {
	name, at, err := p.name(')')
	if err != nil {
		return nil, err
	}
	number := 0
	if isIdentifier(name) {
		var ok bool
		if number, ok = p.names[name]; !ok {
			return nil, fail(at, "unknown group name '%s'", name)
		}
	} else {
		n, err := strconv.ParseUint(name, 10, 31)
		if err != nil {
			return nil, fail(at, "bad character in group name '%s'", name)
		}
		if number = int(n); number == 0 {
			return nil, fail(at, "bad group number")
		}
		p.checked = append(p.checked, conditionRef{number, at})
	}
	out := &node{kind: nodeCondition, group: number}
	p.begun = true
	yes, err := p.sequence()
	if err != nil {
		return nil, err
	}
	no := &node{kind: nodeEmpty}
	if p.peek() == '|' {
		p.pos++
		if no, err = p.sequence(); err != nil {
			return nil, err
		}
		if p.peek() == '|' {
			return nil, fail(p.pos, "conditional backref with more than two branches")
		}
	}
	out.items = []*node{yes, no}
	return out, p.close(start)
}

// inlineFlags reads the flags of (?i) and (?i-m:...). done is true when it was the first kind.
func (p *parser) inlineFlags(start int) (done bool, err error) {
	letters := map[rune]int{'i': flagIgnoreCase, 'L': flagLocale, 'm': flagMultiLine, 's': flagDotAll, 'x': flagVerbose, 'a': flagASCII, 'u': flagUnicode}
	add, remove, removing, count := 0, 0, false, 0
	missing := func() string {
		switch {
		case !removing:
			return "missing -, : or )"
		case count == 0:
			return "missing flag"
		}
		return "missing :"
	}
	for {
		if !p.more() {
			return false, fail(p.pos, "%s", missing())
		}
		at := p.pos
		c := p.text[p.pos]
		p.pos++
		switch {
		case c == ')' && !removing && count > 0:
			if p.begun {
				return false, fail(start, "global flags not at the start of the expression")
			}
			p.flags |= add
			return true, nil
		case c == ':' && count > 0:
			p.flags = (p.flags | add) &^ remove
			if add&flagASCII != 0 {
				p.flags &^= flagUnicode
			}
			if add&flagUnicode != 0 {
				p.flags &^= flagASCII
			}
			return false, nil
		case c == '-' && !removing:
			removing, count = true, 0
			continue
		}
		flag, ok := letters[c]
		if !ok {
			if at == start+2 {
				return false, fail(start+1, "unknown extension ?%c", c)
			}
			if unicode.IsLetter(c) {
				return false, fail(at, "unknown flag")
			}
			return false, fail(at, "%s", missing())
		}
		if flag == flagLocale {
			return false, fail(p.pos, "bad inline flags: cannot use 'L' flag with a str pattern")
		}
		if removing {
			if flag&(flagASCII|flagUnicode) != 0 {
				return false, fail(p.pos, "bad inline flags: cannot turn off flags 'a', 'u' and 'L'")
			}
			remove |= flag
		} else {
			add |= flag
		}
		count++
	}
}

// width returns the lengths of the shortest and longest text that a node can match.
func (p *parser) width(n *node) (min, max int) {
	add := func(a, b int) int {
		if a+b > maxRepeat {
			return maxRepeat
		}
		return a + b
	}
	switch n.kind {
	case nodeChar:
		return 1, 1
	case nodeCat:
		for _, item := range n.items {
			low, high := p.width(item)
			min, max = add(min, low), add(max, high)
		}
	case nodeAlt, nodeCondition:
		for i, item := range n.items {
			low, high := p.width(item)
			if i == 0 || low < min {
				min = low
			}
			if high > max {
				max = high
			}
		}
	case nodeRepeat:
		low, high := p.width(n.items[0])
		times := func(a, b int) int {
			if a != 0 && b > maxRepeat/a {
				return maxRepeat
			}
			return a * b
		}
		return times(low, n.min), times(high, n.max)
	case nodeGroup, nodeAtomic:
		return p.width(n.items[0])
	case nodeBackref:
		width := p.widths[n.group]
		return width[0], width[1]
	}
	return min, max
}
