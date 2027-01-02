// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ast

import "github.com/donseba/gpython/py"

// Match is a match statement.
type Match struct {
	StmtBase
	Subject Expr
	Cases   []*MatchCase
}

// MatchCase is one case of a match statement.
type MatchCase struct {
	Pos
	Pattern Pattern
	Guard   Expr
	Body    []Stmt
}

// Pattern is what comes after case.
type Pattern interface {
	Ast
	patternNode()
}

// PatternBase is a part of every pattern.
type PatternBase struct{ Pos }

func (o *PatternBase) patternNode() {}

// MatchValue is a pattern such as 3 or Color.RED.
type MatchValue struct {
	PatternBase
	Value Expr
}

// MatchSingleton is the pattern None, True or False.
type MatchSingleton struct {
	PatternBase
	Value py.Object
}

// MatchSequence is a pattern such as [a, b, *rest].
type MatchSequence struct {
	PatternBase
	Patterns []Pattern
}

// MatchMapping is a pattern such as {"x": a, **rest}.
type MatchMapping struct {
	PatternBase
	Keys     []Expr
	Patterns []Pattern
	Rest     Identifier
}

// MatchClass is a pattern such as Point(x, y=0).
type MatchClass struct {
	PatternBase
	Cls         Expr
	Patterns    []Pattern
	KwdAttrs    []Identifier
	KwdPatterns []Pattern
}

// MatchStar is the *rest of a sequence. The name is empty for *_.
type MatchStar struct {
	PatternBase
	Name Identifier
}

// MatchAs is the pattern of a name, or pattern as name. Without a pattern and a name it
// is _, which matches anything.
type MatchAs struct {
	PatternBase
	Pattern Pattern
	Name    Identifier
}

// MatchOr is a pattern such as 1 | 2.
type MatchOr struct {
	PatternBase
	Patterns []Pattern
}

// Await is an await expression.
type Await struct {
	ExprBase
	Value Expr
}

var (
	MatchType     = StmtBaseType.NewType("Match", "Match Node", nil, nil)
	MatchCaseType = ASTType.NewType("match_case", "match_case Node", nil, nil)
	AwaitType     = ExprBaseType.NewType("Await", "Await Node", nil, nil)

	PatternType        = ASTType.NewType("pattern", "pattern Node", nil, nil)
	MatchValueType     = PatternType.NewType("MatchValue", "MatchValue Node", nil, nil)
	MatchSingletonType = PatternType.NewType("MatchSingleton", "MatchSingleton Node", nil, nil)
	MatchSequenceType  = PatternType.NewType("MatchSequence", "MatchSequence Node", nil, nil)
	MatchMappingType   = PatternType.NewType("MatchMapping", "MatchMapping Node", nil, nil)
	MatchClassType     = PatternType.NewType("MatchClass", "MatchClass Node", nil, nil)
	MatchStarType      = PatternType.NewType("MatchStar", "MatchStar Node", nil, nil)
	MatchAsType        = PatternType.NewType("MatchAs", "MatchAs Node", nil, nil)
	MatchOrType        = PatternType.NewType("MatchOr", "MatchOr Node", nil, nil)
)

func (o *Match) Type() *py.Type          { return MatchType }
func (o *MatchCase) Type() *py.Type      { return MatchCaseType }
func (o *Await) Type() *py.Type          { return AwaitType }
func (o *PatternBase) Type() *py.Type    { return PatternType }
func (o *MatchValue) Type() *py.Type     { return MatchValueType }
func (o *MatchSingleton) Type() *py.Type { return MatchSingletonType }
func (o *MatchSequence) Type() *py.Type  { return MatchSequenceType }
func (o *MatchMapping) Type() *py.Type   { return MatchMappingType }
func (o *MatchClass) Type() *py.Type     { return MatchClassType }
func (o *MatchStar) Type() *py.Type      { return MatchStarType }
func (o *MatchAs) Type() *py.Type        { return MatchAsType }
func (o *MatchOr) Type() *py.Type        { return MatchOrType }
