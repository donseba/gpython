// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Messages for syntax errors. The parser only knows that it did not expect a token, so after
// an error the tokens are read again to see what is missing. The messages are those of
// CPython 3.12.

package parser

import (
	"fmt"
	"strings"

	"github.com/donseba/gpython/ast"
	"github.com/donseba/gpython/py"
)

// sourceToken is a token with its place in the source.
type sourceToken struct {
	kind  int
	pos   ast.Pos
	str   string // the text of a NAME
	level int    // the number of brackets around it. An open bracket counts for itself
}

// explanation is a message for a syntax error.
type explanation struct {
	class *py.Type
	text  string
	pos   ast.Pos
}

// explainer looks for what is wrong at the token failed.
type explainer struct {
	tokens []sourceToken
	failed int
}

// explain returns what is wrong in a source for which the parser failed.
func (x *yyLex) explain(source string, mode py.CompileMode) explanation {
	// Read all tokens, also those after the error, as an error in a string or a bracket
	// explains more.
	lex, err := NewLex(strings.NewReader(source), x.filename, mode)
	if err != nil {
		return explanation{py.SyntaxError, "invalid syntax", x.pos}
	}
	lex.soft = x.soft
	e := &explainer{failed: x.count - 1}
	var yylval yySymType
	for {
		level := len(lex.brackets)
		kind := lex.Lex(&yylval)
		if kind == eof || lex.error {
			break
		}
		e.tokens = append(e.tokens, sourceToken{kind: kind, pos: yylval.pos, str: yylval.str, level: max(level, len(lex.brackets))})
	}
	lexError := explanation{lex.errorClass, lex.errorString, lex.errorPos}

	var found explanation
	switch {
	case lex.error && e.failed >= len(e.tokens) && !lex.unclosed:
		return lexError
	case x.errorString != "" && !x.lexError:
		found = explanation{x.errorClass, x.errorString, x.errorPos}
	case lex.error && e.failed >= len(e.tokens):
		if text, ok := e.find(); ok {
			found = text
		} else {
			return lexError
		}
	default:
		var ok bool
		if found, ok = e.find(); !ok {
			found = explanation{py.SyntaxError, "invalid syntax", e.at(e.failed).pos}
		}
	}
	if lex.error && found.class == py.SyntaxError {
		if !lex.unclosed {
			return lexError
		}
		last := e.at(min(e.failed, len(e.tokens)-1))
		if last.pos.Lineno > lex.errorPos.Lineno {
			return lexError
		}
	}
	return found
}

// at returns a token, or the end of the source when there is none.
func (e *explainer) at(i int) sourceToken {
	if i < 0 {
		return sourceToken{kind: NEWLINE, pos: ast.Pos{Lineno: 1}}
	}
	if i < len(e.tokens) {
		return e.tokens[i]
	}
	out := sourceToken{kind: ENDMARKER}
	if len(e.tokens) > 0 {
		out.pos = e.tokens[len(e.tokens)-1].pos
	}
	return out
}

func (e *explainer) kind(i int) int { return e.at(i).kind }

// startsExpression returns whether an expression can start with the token.
func (e *explainer) startsExpression(i int) bool {
	switch e.kind(i) {
	case NAME, NUMBER, STRING, '(', '[', '{', TRUE, FALSE, NONE, ELIPSIS, NOT, LAMBDA, AWAIT, '-', '+', '~':
		return true
	}
	return false
}

// endsExpression returns whether an expression can end with the token.
func (e *explainer) endsExpression(i int) bool {
	switch e.kind(i) {
	case NAME, NUMBER, STRING, ')', ']', '}', TRUE, FALSE, NONE, ELIPSIS:
		return true
	}
	return false
}

// statement returns the first token of the statement that has token i.
func (e *explainer) statement(i int) int {
	for i--; i >= 0; i-- {
		switch e.kind(i) {
		case NEWLINE, INDENT, DEDENT, FILE_INPUT, SINGLE_INPUT, EVAL_INPUT:
			return i + 1
		case ';':
			if e.at(i).level == 0 {
				return i + 1
			}
		}
	}
	return 0
}

// bracket returns the position of the bracket around token i, or -1.
func (e *explainer) bracket(i int) int {
	depth := 0
	for i--; i >= 0; i-- {
		switch e.kind(i) {
		case ')', ']', '}':
			depth++
		case '(', '[', '{':
			if depth == 0 {
				return i
			}
			depth--
		case NEWLINE:
			return -1
		}
	}
	return -1
}

// back goes to the start of the operand before token i. It stops at a token for which stop
// returns true, outside of the brackets in the operand.
func (e *explainer) back(i, from int, stop func(kind int) bool) int {
	depth := 0
	for i--; i >= from; i-- {
		kind := e.kind(i)
		switch kind {
		case ')', ']', '}':
			depth++
			continue
		case '(', '[', '{':
			if depth == 0 {
				return i + 1
			}
			depth--
			continue
		}
		if depth == 0 && stop(kind) {
			return i + 1
		}
	}
	return from
}

// endsTest is for tokens that are not a part of an operand of "or", "and" and "not".
func endsTest(kind int) bool {
	switch kind {
	case ',', ':', '=', ';', IF, ELSE, LAMBDA, FOR, COLONEQ, RETURN, YIELD, FROM, IMPORT, ASSERT, DEL, RAISE, WHILE, ELIF, WITH,
		AS, WITH_ITEMS, MATCH, CASE, EXCEPT, PLUSEQ, MINUSEQ, STAREQ, DIVEQ, DIVDIVEQ, PERCEQ, ANDEQ, PIPEEQ, HATEQ, LTLTEQ, GTGTEQ, STARSTAREQ, NEWLINE, MINUSGT, '@':
		return true
	}
	return false
}

// endsOperand is for tokens that are not a part of an operand of a comparison.
func endsOperand(kind int) bool {
	switch kind {
	case AND, OR, NOT, IN, IS, '<', '>', EQEQ, GTEQ, LTEQ, PLINGEQ:
		return true
	}
	return endsTest(kind)
}

var blockNames = map[int]string{
	IF: "'if' statement", ELIF: "'elif' statement", ELSE: "'else' statement", FOR: "'for' statement",
	WHILE: "'while' statement", WITH: "'with' statement", TRY: "'try' statement", EXCEPT: "'except' statement",
	FINALLY: "'finally' statement", DEF: "function definition", CLASS: "class definition",
	MATCH: "'match' statement", CASE: "'case' statement", WITH_ITEMS: "'with' statement",
}

// find looks for a message. It returns false when nothing better than "invalid syntax" is
// known.
func (e *explainer) find() (explanation, bool) {
	i := e.failed
	failed := e.at(i)
	start := e.statement(i)
	if e.kind(start) == ASYNC {
		start++
	}
	first := e.at(start)
	message := func(pos ast.Pos, format string, args ...interface{}) (explanation, bool) {
		return explanation{py.SyntaxError, fmt.Sprintf(format, args...), pos}, true
	}

	// The lines of a block
	if e.kind(i-1) == NEWLINE && e.kind(i-2) == ':' {
		header := e.at(e.statement(i - 1))
		if header.kind == ASYNC {
			header = e.at(e.statement(i-1) + 1)
		}
		if name, ok := blockNames[header.kind]; ok && failed.kind != INDENT {
			if failed.kind == ENDMARKER || failed.kind == DEDENT && e.kind(i+1) == ENDMARKER {
				failed = e.at(i - 1) // the end of the line with the :
			}
			return explanation{py.IndentationError, fmt.Sprintf("expected an indented block after %s on line %d", name, header.pos.Lineno), failed.pos}, true
		}
	}
	if failed.kind == INDENT {
		first := e.at(i + 1).pos
		return explanation{py.IndentationError, "unexpected indent", ast.Pos{Lineno: first.Lineno, ColOffset: max(first.ColOffset-1, 0)}}, true
	}

	if text, pos := e.inBrackets(i, start); text != "" {
		return message(pos, "%s", text)
	}

	// The first line of a block
	complete := e.endsExpression(i-1) && i-1 > start
	switch first.kind {
	case ELSE, TRY, FINALLY:
		if i == start+1 {
			return message(failed.pos, "expected ':'")
		}
	case DEF:
		switch {
		case i == start+2 && failed.kind != '(':
			return message(failed.pos, "expected '('")
		case failed.level == 0 && e.kind(i-1) == ')' && failed.kind != MINUSGT, failed.level == 0 && e.hasArrow(start, i) && failed.kind != ':':
			return message(failed.pos, "expected ':'")
		case e.kind(i-1) == MINUSGT:
			return message(failed.pos, "expected ':'")
		}
	case IF, ELIF, WHILE, WITH, CLASS, EXCEPT, MATCH, CASE:
		if failed.kind == NEWLINE && (complete || first.kind == EXCEPT && i == start+1) {
			return message(failed.pos, "expected ':'")
		}
	case FOR:
		if failed.kind == NEWLINE && complete {
			for j := start; j < i; j++ {
				if e.at(j).level == 0 && e.kind(j) == IN {
					return message(failed.pos, "expected ':'")
				}
			}
		}
	}
	if first.kind == EXCEPT && failed.kind == ',' && failed.level == 0 {
		return message(e.at(start+1).pos, "multiple exception types must be parenthesized")
	}

	// print "text"
	if name := e.at(i - 1); name.kind == NAME && (name.str == "print" || name.str == "exec") && e.startsExpression(i) &&
		failed.kind != '(' && failed.kind != '[' && failed.kind != '-' && failed.kind != '+' && (i-1 == start || !e.endsExpression(i-2)) {
		return message(name.pos, "Missing parentheses in call to '%s'. Did you mean %s(...)?", name.str, name.str)
	}

	if first.kind == IMPORT && failed.kind == FROM && e.endsExpression(i-1) {
		return message(first.pos, "Did you mean to use 'from ... import ...' instead?")
	}

	// if x = 3
	if failed.kind == '=' && e.startsExpression(i+1) && e.endsExpression(i-1) {
		from := e.back(i, start, endsOperand)
		if before := e.kind(from - 1); before == NOT || before == ASSERT {
			return explanation{}, false
		}
		if name := e.target(from, i); name == "name" {
			return message(e.at(from).pos, "invalid syntax. Maybe you meant '==' or ':=' instead of '='?")
		} else if name != "" {
			return message(e.at(from).pos, "cannot assign to %s here. Maybe you meant '==' instead of '='?", name)
		}
	}

	// 1 if x
	if e.endsExpression(i-1) && failed.kind != ':' && failed.kind != ELSE && !e.startsExpression(i) || failed.kind == NEWLINE {
		from := e.back(i, start, endsTest)
		if e.kind(from-1) == IF && from-1 > start && from < i && e.endsExpression(from-2) && e.endsExpression(i-1) && !e.hasFor(from-1, start) {
			return message(e.at(e.back(from-1, start, endsTest)).pos, "expected 'else' after 'if' expression")
		}
	}
	return explanation{}, false
}

// hasArrow returns whether the first line of a function has -> and a type after it.
func (e *explainer) hasArrow(from, to int) bool {
	for i := from; i < to-1; i++ {
		if e.at(i).level == 0 && e.kind(i) == MINUSGT {
			return e.endsExpression(to - 1)
		}
	}
	return false
}

// hasFor returns whether there is a for before token i, in the same brackets.
func (e *explainer) hasFor(i, start int) bool {
	level := e.at(i).level
	for i--; i > start && e.at(i).level >= level; i-- {
		if e.at(i).level == level && e.kind(i) == FOR {
			return true
		}
	}
	return false
}

// target returns what the tokens are, for a message about an assignment.
func (e *explainer) target(from, to int) string {
	if to == from+1 {
		switch t := e.at(from); t.kind {
		case NAME:
			return "name"
		case NUMBER, STRING:
			return "literal"
		case ELIPSIS:
			return "ellipsis"
		}
		return ""
	}
	depth := 0
	for i := from; i < to; i++ {
		switch e.kind(i) {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '+', '-', '*', '/', '%', '@', '&', '|', '^', '~', DIVDIV, STARSTAR, LTLT, GTGT:
			if depth == 0 {
				return "expression"
			}
		}
	}
	switch e.kind(to - 1) {
	case ')':
		if open := e.bracket(to - 1); open > from {
			return "function call"
		}
	case ']':
		if open := e.bracket(to - 1); open > from {
			return "subscript"
		}
	case NAME:
		if e.kind(to-2) == '.' {
			return "attribute"
		}
	}
	return ""
}

// inBrackets looks for errors in a call, a list, a dict etc.
func (e *explainer) inBrackets(i, start int) (string, ast.Pos) {
	failed := e.at(i)
	open := e.bracket(i)
	if open < 0 {
		return "", failed.pos
	}
	kind := e.kind(open)
	level := e.at(open).level
	parameters := kind == '(' && e.kind(open-1) == NAME && e.kind(open-2) == DEF

	// What is in the brackets before the error
	pairs, elements, loop, star, doubleStar := 0, 0, false, false, false
	lambda, colon := 0, false
	for j := open + 1; j < i; j++ {
		if e.at(j).level != level {
			continue
		}
		switch e.kind(j) {
		case LAMBDA:
			lambda++
		case ':':
			if lambda > 0 {
				lambda--
			} else {
				pairs++
				colon = true
			}
		case ',':
			elements++
			colon = false
		case FOR:
			loop = true
		case '*':
			star = star || !e.endsExpression(j-1)
		case STARSTAR:
			doubleStar = doubleStar || !e.endsExpression(j-1)
		}
	}

	switch {
	case parameters:
		switch {
		case e.kind(i-1) == '=' && (failed.kind == ',' || failed.kind == ')'):
			return "expected default value expression", e.at(i - 1).pos
		case doubleStar && (failed.kind == NAME || failed.kind == '*' || failed.kind == STARSTAR || failed.kind == ','):
			if failed.kind == ',' {
				failed = e.at(i + 1)
			}
			return "arguments cannot follow var-keyword argument", failed.pos
		case star && failed.kind == '*':
			return "* argument may appear only once", failed.pos
		}
		return "", failed.pos
	case e.kind(start) == FROM || e.kind(start) == IMPORT:
		return "", failed.pos
	case kind == '(' && e.kind(i-1) == '=' && (failed.kind == ',' || failed.kind == ')') && e.kind(i-2) == NAME:
		return "expected argument value expression", e.at(i - 2).pos
	}

	if kind == '{' && !loop && lambda == 0 && pairs > 0 {
		switch {
		case colon && e.kind(i-1) == ':' && (failed.kind == '}' || failed.kind == ','):
			return "expression expected after dictionary key and ':'", e.at(i - 1).pos
		case colon && e.kind(i-1) == ':' && failed.kind == '*':
			return "cannot use a starred expression in a dictionary value", failed.pos
		case !colon && elements > 0 && e.endsExpression(i-1):
			return "':' expected after dictionary key", e.at(i - 1).pos
		}
	}

	if e.endsExpression(i-1) && e.startsExpression(i) && failed.kind != NOT && failed.kind != '-' && failed.kind != '+' {
		from := e.back(i, open+1, endsTest)
		for e.kind(from) == '*' || e.kind(from) == STARSTAR {
			from++
		}
		name := e.at(from)
		legacy := name.kind == NAME && (name.str == "print" || name.str == "exec") && from == i-1
		if !legacy && !(name.kind == NAME && e.kind(from+1) == STRING) {
			return "invalid syntax. Perhaps you forgot a comma?", name.pos
		}
	}

	if (kind == '[' || kind == '{') && failed.kind == FOR && elements > 0 && !loop && pairs == 0 {
		return "did you forget parentheses around the comprehension target?", e.at(open + 1).pos
	}
	return "", failed.pos
}
