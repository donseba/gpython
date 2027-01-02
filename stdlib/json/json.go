// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package json provides the implementation of the python's 'json' module.
package json

import (
	_ "embed"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/donseba/gpython/py"
)

//go:embed json.py
var source string

// maxDepth is how deep lists and dicts can be inside each other.
const maxDepth = py.DefaultMaxDepth

func init() {
	py.RegisterModule(&py.ModuleImpl{
		Info: py.ModuleInfo{
			Name:     "json",
			Doc:      "Reading and writing of JSON.",
			FileDesc: "<json>",
		},
		Methods: []*py.Method{
			py.MustNewMethod("_encode", encode, 0, ""),
			py.MustNewMethod("_decode", decode, 0, ""),
		},
		CodeSrc: source,
	})
}

func limitsOf(self py.Object) *py.Limits {
	if module, ok := self.(*py.Module); ok && module != nil {
		return py.ContextLimits(module.Context)
	}
	return nil
}

func call(limits *py.Limits, fn py.Object, arg py.Object) (py.Object, error) {
	if err := limits.Call(fn, py.Tuple{arg}, nil); err != nil {
		return nil, err
	}
	return py.Call(fn, py.Tuple{arg}, nil)
}

func tooDeep(doing string) error {
	return py.ExceptionNewf(py.RecursionError, "maximum recursion depth exceeded while %s a JSON object", doing)
}

type encoder struct {
	limits  *py.Limits
	out     strings.Builder
	counted int // bytes of out that are counted by limits
	items   int

	fallback                          py.Object
	skipKeys, ascii, allowNaN, sorted bool
	indented                          bool
	indent, itemSep, keySep           string
	parents                           []uintptr // the values that are being written
	level                             int       // of lists and dicts, for the indent
}

func encode(self py.Object, args py.Tuple) (py.Object, error) {
	if len(args) != 9 {
		return nil, py.ExceptionNewf(py.TypeError, "_encode() takes 9 arguments")
	}
	e := &encoder{
		limits:   limitsOf(self),
		fallback: args[1],
		skipKeys: args[2] == py.True,
		ascii:    args[3] == py.True,
		allowNaN: args[4] == py.True,
		sorted:   args[5] == py.True,
	}
	if args[6] != py.None {
		indent, ok := args[6].(py.String)
		if !ok {
			return nil, py.ExceptionNewf(py.TypeError, "indent must be a str or an int")
		}
		e.indented, e.indent = true, string(indent)
	}
	itemSep, ok1 := args[7].(py.String)
	keySep, ok2 := args[8].(py.String)
	if !ok1 || !ok2 {
		return nil, py.ExceptionNewf(py.TypeError, "separators must be a str")
	}
	e.itemSep, e.keySep = string(itemSep), string(keySep)
	if err := e.value(args[0]); err != nil {
		return nil, err
	}
	return py.String(e.out.String()), e.count(0)
}

// count counts the memory of the text, together with more bytes that are about to be added.
func (e *encoder) count(more int) error {
	if n := e.out.Len() + more - e.counted; more > 1024 || n > 4096 {
		e.counted += n
		return e.limits.Alloc(int64(n))
	}
	return nil
}

func (e *encoder) value(v py.Object) error {
	if err := e.limits.NextItem(&e.items); err != nil {
		return err
	}
	if err := e.count(0); err != nil {
		return err
	}
	v = py.Native(v)
	switch x := v.(type) {
	case py.NoneType:
		e.out.WriteString("null")
		return nil
	case py.String:
		return e.text(string(x))
	case py.Bool, py.Int, *py.BigInt, py.Float:
		text, err := e.number(v)
		e.out.WriteString(text)
		return err
	case *py.List:
		return e.list(reflect.ValueOf(x).Pointer(), x.Items)
	case py.Mapping:
		return e.dict(x)
	}
	if items, ok := py.TupleItems(v); ok {
		return e.list(0, items)
	}

	// It can be a value that contains itself, by the value that default returns
	pointer := uintptr(0)
	if value := reflect.ValueOf(v); value.Kind() == reflect.Pointer {
		pointer = value.Pointer()
	}
	if err := e.enter(pointer); err != nil {
		return err
	}
	defer e.leave()
	value, err := call(e.limits, e.fallback, v)
	if err != nil {
		return err
	}
	return e.value(value)
}

// number returns the text of a number, which is also used for a key.
func (e *encoder) number(v py.Object) (string, error) {
	switch x := v.(type) {
	case py.Bool:
		if x {
			return "true", nil
		}
		return "false", nil
	case py.Float:
		f := float64(x)
		name := ""
		switch {
		case math.IsNaN(f):
			name = "NaN"
		case math.IsInf(f, 1):
			name = "Infinity"
		case math.IsInf(f, -1):
			name = "-Infinity"
		}
		if name != "" {
			if !e.allowNaN {
				text, err := py.ReprAsString(v)
				if err != nil {
					return "", err
				}
				return "", py.ExceptionNewf(py.ValueError, "Out of range float values are not JSON compliant: %s", text)
			}
			return name, nil
		}
	}
	return py.ReprAsString(v)
}

const hexDigits = "0123456789abcdef"

func (e *encoder) text(s string) error {
	if err := e.count(len(s)); err != nil {
		return err
	}
	e.out.WriteByte('"')
	start := 0
	for i := 0; i < len(s); {
		c, size := rune(s[i]), 1
		if c >= utf8.RuneSelf {
			if !e.ascii {
				i++
				continue
			}
			c, size = utf8.DecodeRuneInString(s[i:])
		} else if c >= ' ' && c != '"' && c != '\\' && (c != 0x7f || !e.ascii) {
			i++
			continue
		}
		e.out.WriteString(s[start:i])
		switch c {
		case '"', '\\':
			e.out.WriteByte('\\')
			e.out.WriteByte(byte(c))
		case '\n':
			e.out.WriteString(`\n`)
		case '\r':
			e.out.WriteString(`\r`)
		case '\t':
			e.out.WriteString(`\t`)
		case '\b':
			e.out.WriteString(`\b`)
		case '\f':
			e.out.WriteString(`\f`)
		default:
			if c > 0xffff {
				high, low := utf16.EncodeRune(c)
				e.escape(high)
				c = low
			}
			e.escape(c)
		}
		i += size
		start = i
		if err := e.count(0); err != nil {
			return err
		}
	}
	e.out.WriteString(s[start:])
	e.out.WriteByte('"')
	return nil
}

func (e *encoder) escape(c rune) {
	e.out.WriteString(`\u`)
	for shift := 12; shift >= 0; shift -= 4 {
		e.out.WriteByte(hexDigits[c>>shift&15])
	}
}

func (e *encoder) enter(pointer uintptr) error {
	if pointer != 0 {
		for _, parent := range e.parents {
			if parent == pointer {
				return py.ExceptionNewf(py.ValueError, "Circular reference detected")
			}
		}
	}
	if len(e.parents) >= maxDepth {
		return tooDeep("encoding")
	}
	e.parents = append(e.parents, pointer)
	return nil
}

func (e *encoder) leave() { e.parents = e.parents[:len(e.parents)-1] }

// newLine starts a line when the text is indented.
func (e *encoder) newLine(depth int) error {
	if !e.indented {
		return nil
	}
	if err := e.count(depth * len(e.indent)); err != nil {
		return err
	}
	e.out.WriteByte('\n')
	for ; depth > 0; depth-- {
		e.out.WriteString(e.indent)
	}
	return nil
}

func (e *encoder) list(pointer uintptr, items []py.Object) error {
	if len(items) == 0 {
		e.out.WriteString("[]")
		return nil
	}
	if err := e.enter(pointer); err != nil {
		return err
	}
	defer e.leave()
	e.level++
	defer func() { e.level-- }()

	e.out.WriteByte('[')
	for i, item := range items {
		if i > 0 {
			e.out.WriteString(e.itemSep)
		}
		if err := e.newLine(e.level); err != nil {
			return err
		}
		if err := e.value(item); err != nil {
			return err
		}
	}
	if err := e.newLine(e.level - 1); err != nil {
		return err
	}
	e.out.WriteByte(']')
	return nil
}

func (e *encoder) dict(d py.Mapping) error {
	if d.Len() == 0 {
		e.out.WriteString("{}")
		return nil
	}
	if err := e.enter(reflect.ValueOf(d).Pointer()); err != nil {
		return err
	}
	defer e.leave()
	e.level++
	defer func() { e.level-- }()

	keys := d.Keys()
	if e.sorted {
		list := py.NewListFromItems(keys)
		if err := py.SortInPlace(list, py.StringDict{}, "sort"); err != nil {
			return err
		}
		keys = list.Items
	}

	e.out.WriteByte('{')
	first := true
	for _, key := range keys {
		var name string
		switch x := py.Native(key).(type) {
		case py.String:
			name = string(x)
		case py.NoneType:
			name = "null"
		case py.Bool, py.Int, *py.BigInt, py.Float:
			var err error
			if name, err = e.number(x); err != nil {
				return err
			}
		default:
			if e.skipKeys {
				continue
			}
			return py.ExceptionNewf(py.TypeError, "keys must be str, int, float, bool or None, not %s", key.Type().Name)
		}
		value, ok, err := d.Get(key)
		if err != nil {
			return err
		}
		if !ok {
			return py.ExceptionNewf(py.RuntimeError, "dictionary changed size during iteration")
		}
		if !first {
			e.out.WriteString(e.itemSep)
		}
		first = false
		if err := e.newLine(e.level); err != nil {
			return err
		}
		if err := e.text(name); err != nil {
			return err
		}
		e.out.WriteString(e.keySep)
		if err := e.value(value); err != nil {
			return err
		}
	}
	if err := e.newLine(e.level - 1); err != nil {
		return err
	}
	e.out.WriteByte('}')
	return nil
}

type decoder struct {
	limits *py.Limits
	text   string
	pos    int // in bytes
	depth  int
	items  int
	strict bool

	objectHook, pairsHook, parseFloat, parseInt, parseConstant py.Object // or nil
}

// syntaxError is text that is not JSON, at a position in bytes.
type syntaxError struct {
	message string
	pos     int
}

func (e *syntaxError) Error() string { return fmt.Sprintf("%s: char %d", e.message, e.pos) }

// decode returns the tuple (error, value, position), so that the error is made in Python.
func decode(self py.Object, args py.Tuple) (py.Object, error) {
	if len(args) != 9 {
		return nil, py.ExceptionNewf(py.TypeError, "_decode() takes 9 arguments")
	}
	text, ok := py.Native(args[0]).(py.String)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "first argument must be a string, not %s", args[0].Type().Name)
	}
	start, err := py.IndexInt(args[1])
	if err != nil {
		return nil, err
	}
	d := &decoder{limits: limitsOf(self), text: string(text), strict: args[8] == py.True}
	for i, hook := range []*py.Object{&d.objectHook, &d.pairsHook, &d.parseFloat, &d.parseInt, &d.parseConstant} {
		if args[3+i] != py.None {
			*hook = args[3+i]
		}
	}
	if start < 0 {
		return nil, py.ExceptionNewf(py.ValueError, "idx cannot be negative")
	}
	for ; start > 0 && d.pos < len(d.text); start-- {
		_, size := utf8.DecodeRuneInString(d.text[d.pos:])
		d.pos += size
	}

	whole := args[2] == py.True
	if whole {
		d.space()
	}
	value, err := d.value()
	if err == nil && whole {
		if d.space(); d.pos < len(d.text) {
			err = &syntaxError{"Extra data", d.pos}
		}
	}
	position := func(pos int) py.Object {
		return py.Int(utf8.RuneCountInString(d.text[:min(pos, len(d.text))]))
	}
	if syntax, ok := err.(*syntaxError); ok {
		return py.Tuple{py.String(syntax.message), py.None, position(syntax.pos)}, nil
	}
	if err != nil {
		return nil, err
	}
	return py.Tuple{py.None, value, position(d.pos)}, nil
}

func (d *decoder) space() {
	for d.pos < len(d.text) && strings.IndexByte(" \t\n\r", d.text[d.pos]) >= 0 {
		d.pos++
	}
}

// peek returns the next byte, or 0 at the end.
func (d *decoder) peek() byte {
	if d.pos < len(d.text) {
		return d.text[d.pos]
	}
	return 0
}

func (d *decoder) value() (py.Object, error) {
	if err := d.limits.NextItem(&d.items); err != nil {
		return nil, err
	}
	switch c := d.peek(); c {
	case '"':
		text, err := d.str()
		return py.String(text), err
	case '{', '[':
		if d.depth >= maxDepth {
			return nil, tooDeep("decoding")
		}
		d.depth++
		defer func() { d.depth-- }()
		if c == '[' {
			return d.array()
		}
		return d.object()
	}
	for _, constant := range []struct {
		text  string
		value py.Object
	}{
		{"null", py.None}, {"true", py.True}, {"false", py.False},
		{"NaN", py.Float(math.NaN())}, {"Infinity", py.Float(math.Inf(1))}, {"-Infinity", py.Float(math.Inf(-1))},
	} {
		if strings.HasPrefix(d.text[d.pos:], constant.text) {
			d.pos += len(constant.text)
			if _, ok := constant.value.(py.Float); ok && d.parseConstant != nil {
				return call(d.limits, d.parseConstant, py.String(constant.text))
			}
			return constant.value, nil
		}
	}
	return d.number()
}

func (d *decoder) digits(pos int) int {
	for pos < len(d.text) && '0' <= d.text[pos] && d.text[pos] <= '9' {
		pos++
	}
	return pos
}

func (d *decoder) number() (py.Object, error) {
	start := d.pos
	pos := start
	if d.peek() == '-' {
		pos++
	}
	end := d.digits(pos)
	if end == pos {
		return nil, &syntaxError{"Expecting value", start}
	}
	if d.text[pos] == '0' {
		end = pos + 1
	}
	isFloat := false
	if end < len(d.text) && d.text[end] == '.' {
		if fraction := d.digits(end + 1); fraction > end+1 {
			end, isFloat = fraction, true
		}
	}
	if end < len(d.text) && d.text[end]|0x20 == 'e' {
		exponent := end + 1
		if exponent < len(d.text) && (d.text[exponent] == '+' || d.text[exponent] == '-') {
			exponent++
		}
		if last := d.digits(exponent); last > exponent {
			end, isFloat = last, true
		}
	}
	d.pos = end
	text := d.text[start:end]
	switch {
	case isFloat && d.parseFloat != nil:
		return call(d.limits, d.parseFloat, py.String(text))
	case isFloat:
		return py.FloatFromString(text)
	case d.parseInt != nil:
		return call(d.limits, d.parseInt, py.String(text))
	}
	if err := d.limits.Alloc(int64(len(text))); err != nil {
		return nil, err
	}
	return py.IntFromString(text, 10)
}

// hex4 reads the 4 digits of \uXXXX at pos, or returns -1.
func (d *decoder) hex4(pos int) rune {
	if pos+4 > len(d.text) || strings.ContainsAny(d.text[pos:pos+4], "+-_") {
		return -1
	}
	n, err := strconv.ParseUint(d.text[pos:pos+4], 16, 32)
	if err != nil {
		return -1
	}
	return rune(n)
}

func (d *decoder) str() (string, error) {
	begin := d.pos
	d.pos++
	var out []byte
	start := d.pos
	for {
		if d.pos >= len(d.text) {
			return "", &syntaxError{"Unterminated string starting at", begin}
		}
		c := d.text[d.pos]
		if c == '"' {
			break
		}
		if c < ' ' && d.strict {
			return "", &syntaxError{"Invalid control character at", d.pos}
		}
		if c != '\\' {
			d.pos++
			continue
		}
		out = append(out, d.text[start:d.pos]...)
		if d.pos+1 >= len(d.text) {
			return "", &syntaxError{"Unterminated string starting at", begin}
		}
		c = d.text[d.pos+1]
		d.pos += 2
		switch c {
		case '"', '\\', '/':
			out = append(out, c)
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'u':
			r := d.hex4(d.pos)
			if r < 0 {
				return "", &syntaxError{"Invalid \\uXXXX escape", d.pos - 1}
			}
			d.pos += 4
			if utf16.IsSurrogate(r) && strings.HasPrefix(d.text[d.pos:], `\u`) {
				if pair := utf16.DecodeRune(r, d.hex4(d.pos+2)); pair != utf8.RuneError {
					r = pair
					d.pos += 6
				}
			}
			out = utf8.AppendRune(out, r) // half of a pair is written as U+FFFD
		default:
			return "", &syntaxError{"Invalid \\escape", d.pos - 2}
		}
		start = d.pos
	}
	text := d.text[start:d.pos]
	d.pos++
	if out != nil {
		text = string(append(out, text...))
	}
	return text, d.limits.Alloc(int64(len(text)))
}

func (d *decoder) array() (py.Object, error) {
	d.pos++
	items := []py.Object{}
	if d.space(); d.peek() == ']' {
		d.pos++
		return py.NewListFromItems(items), nil
	}
	for {
		item, err := d.value()
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		d.space()
		switch d.peek() {
		case ',':
			d.pos++
			d.space()
		case ']':
			d.pos++
			return py.NewListFromItems(items), nil
		default:
			return nil, &syntaxError{"Expecting ',' delimiter", d.pos}
		}
	}
}

func (d *decoder) object() (py.Object, error) {
	d.pos++
	dict := py.NewDict()
	pairs := []py.Object{}
	d.space()
	for d.peek() != '}' || dict.Len() > 0 || len(pairs) > 0 {
		if d.peek() != '"' {
			return nil, &syntaxError{"Expecting property name enclosed in double quotes", d.pos}
		}
		name, err := d.str()
		if err != nil {
			return nil, err
		}
		if d.space(); d.peek() != ':' {
			return nil, &syntaxError{"Expecting ':' delimiter", d.pos}
		}
		d.pos++
		d.space()
		value, err := d.value()
		if err != nil {
			return nil, err
		}
		if err := d.limits.Entry(); err != nil {
			return nil, err
		}
		if d.pairsHook != nil {
			pairs = append(pairs, py.Tuple{py.String(name), value})
		} else if err := dict.Set(py.String(name), value); err != nil {
			return nil, err
		}
		if d.space(); d.peek() == '}' {
			break
		}
		if d.peek() != ',' {
			return nil, &syntaxError{"Expecting ',' delimiter", d.pos}
		}
		d.pos++
		d.space()
	}
	d.pos++
	if d.pairsHook != nil {
		return call(d.limits, d.pairsHook, py.NewListFromItems(pairs))
	}
	if d.objectHook != nil {
		return call(d.limits, d.objectHook, dict)
	}
	return dict, nil
}
