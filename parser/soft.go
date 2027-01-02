// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

import (
	"regexp"
	"strings"

	"github.com/donseba/gpython/ast"
	"github.com/donseba/gpython/py"
)

// The words match and case are only keywords at the start of a statement that looks like
// one, and elsewhere they are names. The parser sees one token at a time, which is not
// enough to know the difference, so these places are searched before it starts. The same
// goes for with (a as b, c as d): where the brackets can also be a part of an expression.
var hasSoftKeyword = regexp.MustCompile(`(?m)^[ \t]*match\b|\bwith\b[ \t\\]*\(`)

// findSoftKeywords looks for the places in a source with a MATCH, CASE or WITH_ITEMS token.
func (x *yyLex) findSoftKeywords(source string, mode py.CompileMode) {
	if !hasSoftKeyword.MatchString(source) {
		return
	}
	lex, err := NewLex(strings.NewReader(source), x.filename, mode)
	if err != nil {
		return
	}
	type token struct {
		kind int
		pos  ast.Pos
		str  string
	}
	x.soft = map[ast.Pos]int{}
	var line []token    // the tokens of a statement
	blocks := []bool{}  // for every INDENT whether it is the block of a match
	afterMatch := false // whether the last line was the first one of a match
	endOfLine := func() {
		afterMatch = false
		if len(line) == 0 {
			return
		}
		first := line[0]
		switch {
		case first.kind != NAME:
		case first.str == "case" && len(blocks) > 0 && blocks[len(blocks)-1]:
			x.soft[first.pos] = CASE
		case first.str == "match" && len(line) > 1:
			second, last := line[1].kind, line[len(line)-1].kind
			switch second {
			case NAME, NUMBER, STRING, TRUE, FALSE, NONE, LAMBDA, '{', '~', AWAIT, ELIPSIS:
				x.soft[first.pos] = MATCH
				afterMatch = true
			case '(', '[', '-', '+', '*', NOT:
				if last == ':' {
					x.soft[first.pos] = MATCH
					afterMatch = true
				}
			}
		}
		for i, t := range line {
			if t.kind != WITH || i > 1 || i+1 >= len(line) || line[i+1].kind != '(' {
				continue
			}
			depth, as := 0, false
			for j := i + 1; j < len(line); j++ {
				switch line[j].kind {
				case '(', '[', '{':
					depth++
				case ')', ']', '}':
					depth--
				case AS:
					as = as || depth == 1
				}
				if depth == 0 {
					if as && j+1 < len(line) && line[j+1].kind == ':' {
						x.soft[t.pos] = WITH_ITEMS
					}
					break
				}
			}
		}
		line = line[:0]
	}
	var yylval yySymType
	for {
		kind := lex.Lex(&yylval)
		if lex.error || kind == eof {
			endOfLine()
			return
		}
		switch kind {
		case FILE_INPUT, SINGLE_INPUT, EVAL_INPUT, ENDMARKER:
		case INDENT:
			blocks = append(blocks, afterMatch)
			afterMatch = false
		case DEDENT:
			if len(blocks) > 0 {
				blocks = blocks[:len(blocks)-1]
			}
		case NEWLINE:
			endOfLine()
		default:
			line = append(line, token{kind, yylval.pos, yylval.str})
		}
	}
}

func isSequence(items []ast.Pattern, comma bool) bool {
	if len(items) != 1 || comma {
		return true
	}
	_, star := items[0].(*ast.MatchStar)
	return star
}

// capture returns the pattern of a name.
func capture(pos ast.Pos, name string) ast.Pattern {
	if name == "_" {
		name = ""
	}
	return &ast.MatchAs{PatternBase: ast.PatternBase{Pos: pos}, Name: ast.Identifier(name)}
}

// number returns the value of a number in a pattern such as -1 or 1+2j.
func number(pos ast.Pos, value py.Object, negative bool) ast.Expr {
	var out ast.Expr = &ast.Num{ExprBase: ast.ExprBase{Pos: pos}, N: value}
	if negative {
		out = &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: pos}, Op: ast.USub, Operand: out}
	}
	return out
}

// complexNumber returns the value of a number with a real and an imaginary part.
func complexNumber(yylex yyLexer, left ast.Expr, op ast.OperatorNumber, right ast.Expr) ast.Expr {
	real := left
	if minus, ok := left.(*ast.UnaryOp); ok {
		real = minus.Operand
	}
	if _, ok := real.(*ast.Num).N.(py.Complex); ok {
		yylex.(*yyLex).errorAt(posOf(left), "real number required in complex literal")
	} else if _, ok := right.(*ast.Num).N.(py.Complex); !ok {
		yylex.(*yyLex).errorAt(posOf(right), "imaginary number required in complex literal")
	}
	return &ast.BinOp{ExprBase: ast.ExprBase{Pos: posOf(left)}, Left: left, Op: op, Right: right}
}
