// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build ignore
// +build ignore

package main

import (
	"log"
	"os"
	"os/exec"
	"text/template"
)

const filename = "arithmetic.go"

type Ops []struct {
	Name                string
	Title               string
	Operator            string
	TwoReturnParameters bool
	Unary               bool
	Binary              bool
	Ternary             bool
	NoInplace           bool
	Reversed            string
	Conversion          string
	FailReturn          string
	Message             string // the error, before the name of the type
}

type Data struct {
	UnaryOps      Ops
	BinaryOps     Ops
	ComparisonOps Ops
}

var data = Data{
	UnaryOps: Ops{
		{Name: "neg", Title: "Neg", Operator: "-", Unary: true, Message: "bad operand type for unary -: "},
		{Name: "pos", Title: "Pos", Operator: "+", Unary: true, Message: "bad operand type for unary +: "},
		{Name: "abs", Title: "Abs", Operator: "abs", Unary: true, Message: "bad operand type for abs(): "},
		{Name: "invert", Title: "Invert", Operator: "~", Unary: true, Message: "bad operand type for unary ~: "},
		{Name: "complex", Title: "MakeComplex", Operator: "complex", Unary: true, Message: "complex() first argument must be a string or a number, not ", Conversion: "Complex"},
		{Name: "int", Title: "MakeInt", Operator: "int", Unary: true, Message: "int() argument must be a string, a bytes-like object or a real number, not ", Conversion: "Int"},
		{Name: "float", Title: "MakeFloat", Operator: "float", Unary: true, Message: "float() argument must be a string or a real number, not ", Conversion: "Float"},
	},
	BinaryOps: Ops{
		{Name: "add", Title: "Add", Operator: "+", Binary: true},
		{Name: "sub", Title: "Sub", Operator: "-", Binary: true},
		{Name: "mul", Title: "Mul", Operator: "*", Binary: true},
		{Name: "truediv", Title: "TrueDiv", Operator: "/", Binary: true},
		{Name: "floordiv", Title: "FloorDiv", Operator: "//", Binary: true},
		{Name: "mod", Title: "Mod", Operator: "%%", Binary: true},
		{Name: "divmod", Title: "DivMod", Operator: "divmod", Binary: true, TwoReturnParameters: true, NoInplace: true},
		{Name: "lshift", Title: "Lshift", Operator: "<<", Binary: true},
		{Name: "rshift", Title: "Rshift", Operator: ">>", Binary: true},
		{Name: "and", Title: "And", Operator: "&", Binary: true},
		{Name: "xor", Title: "Xor", Operator: "^", Binary: true},
		{Name: "or", Title: "Or", Operator: "|", Binary: true},
		{Name: "pow", Title: "Pow", Operator: "** or pow()", Ternary: true},
	},
	ComparisonOps: Ops{
		{Name: "gt", Title: "Gt", Operator: ">", Reversed: "lt"},
		{Name: "ge", Title: "Ge", Operator: ">=", Reversed: "le"},
		{Name: "lt", Title: "Lt", Operator: "<", Reversed: "gt"},
		{Name: "le", Title: "Le", Operator: "<=", Reversed: "ge"},
		{Name: "eq", Title: "Eq", Operator: "==", Reversed: "eq", FailReturn: "False"},
		{Name: "ne", Title: "Ne", Operator: "!=", Reversed: "ne", FailReturn: "True"},
	},
}

func main() {
	t := template.Must(template.New("main").Funcs(template.FuncMap{
		"native": func(title string) string { return "native" + title },
	}).Parse(program))
	out, err := os.Create(filename)
	if err != nil {
		log.Fatalf("Failed to open %q: %v", filename, err)
	}
	if err := t.Execute(out, data); err != nil {
		log.Fatal(err)
	}
	err = out.Close()
	if err != nil {
		log.Fatalf("Failed to close %q: %v", filename, err)
	}
	err = exec.Command("go", "fmt", filename).Run()
	if err != nil {
		log.Fatalf("Failed to gofmt %q: %v", filename, err)
	}
}

var program = `// Automatically generated - DO NOT EDIT
// Regenerate with: go generate

// Arithmetic operations

package py

{{ range .UnaryOps }}
// {{.Title}} the python Object returning an Object
//
// Will raise TypeError if {{.Title}} can't be run on this object
func {{.Title}}(a Object) (Object, error) {
{{ if .Conversion }}
	if _, ok := a.({{.Conversion}}); ok {
		return a, nil
	}
{{end}}
	if isSubclassed(a) {
		return subclassUnary(a, "__{{.Name}}__", {{.Title | native}})
	}
	return {{.Title | native}}(a)
}

// {{.Title | native}} is {{.Title}} without the special methods of a class that is based on a type of Go
func {{.Title | native}}(a Object) (Object, error) {
	if A, ok := a.(I__{{.Name}}__); ok {
		res, err := A.M__{{.Name}}__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall0(a, "__{{.Name}}__"); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

{{ if eq .Name "float" }}	switch t := a.(type) {
	case Bool:
		return MakeFloat(boolInt(t))
	case *Type:
		if t.IsInstance() && t.ObjectType.Lookup("__index__") != nil {
			n, err := Index(a)
			if err != nil {
				return nil, err
			}
			return MakeFloat(n)
		}
	}
{{ end }}	return nil, ExceptionNewf(TypeError, "{{.Message}}'%s'", a.Type().Name)
}
{{ end }}

{{ range .BinaryOps }}
// {{.Title}} {{ if .Binary }}two{{ end }}{{ if .Ternary }}three{{ end }} python objects together returning an Object
{{ if .Ternary}}//
// If c != None then it won't attempt to call __r{{.Name}}__
{{ end }}//
// Will raise TypeError if can't be {{.Name}} can't be run on these objects
func {{.Title}}(a, b {{ if .Ternary }}, c{{ end }} Object) (Object {{ if .TwoReturnParameters}}, Object{{ end }}, error) {
	if isSubclassed(a) || isSubclassed(b) {
{{ if .TwoReturnParameters }}		return {{.Title | native}}(Native(a), Native(b))
{{ else if .Ternary }}		if c != None {
			return {{.Title | native}}(Native(a), Native(b), Native(c))
		}
		return subclassBinary(a, b, "__{{.Name}}__", "__r{{.Name}}__", func(a, b Object) (Object, error) {
			return {{.Title | native}}(a, b, None)
		})
{{ else }}		return subclassBinary(a, b, "__{{.Name}}__", "__r{{.Name}}__", {{.Title | native}})
{{ end }}	}
	return {{.Title | native}}(a, b{{ if .Ternary }}, c{{ end }})
}

// {{.Title | native}} is {{.Title}} without the special methods of a class that is based on a type of Go
func {{.Title | native}}(a, b {{ if .Ternary }}, c{{ end }} Object) (Object {{ if .TwoReturnParameters}}, Object{{ end }}, error) {
	// Try using a to {{.Name}}
	if A, ok := a.(I__{{.Name}}__); ok {
		res {{ if .TwoReturnParameters}}, res2{{ end }}, err := A.M__{{.Name}}__(b {{ if .Ternary }}, c{{ end }})
		if err != nil {
			return nil {{ if .TwoReturnParameters }}, nil{{ end }}, err
		}
		if res != NotImplemented {
			return res {{ if .TwoReturnParameters }}, res2{{ end }}, nil
		}
{{ if .TwoReturnParameters }}	}
{{ else if .Ternary }}	} else if args := (Tuple{a, b, c}); true {
		if c == None {
			args = args[:2]
		}
		if res, ok, err := TypeCall(a, "__{{.Name}}__", args, nil); ok && (err != nil || res != NotImplemented) {
			return res, err
		}
	}
{{ else }}	} else if res, ok, err := TypeCall1(a, "__{{.Name}}__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
{{ end }}
	// Now using b to r{{.Name}} if different in type to a
	if {{ if .Ternary }} c == None && {{ end }} a.Type() != b.Type() {
		if B, ok := b.(I__r{{.Name}}__); ok {
			res {{ if .TwoReturnParameters}}, res2 {{ end }}, err := B.M__r{{.Name}}__(a)
			if err != nil {
				return nil {{ if .TwoReturnParameters }}, nil{{ end }}, err
			}
			if res != NotImplemented {
				return res{{ if .TwoReturnParameters}}, res2{{ end }}, nil
			}
		}{{ if not .TwoReturnParameters }} else if res, ok, err := TypeCall1(b, "__r{{.Name}}__", a); ok && (err != nil || res != NotImplemented) {
			return res, err
		}{{ end }}
	}
{{ if eq .Name "or" }}	if union, err := typeUnion(a, b); union != nil || err != nil {
		return union, err
	}
{{ end }}	return nil{{ if .TwoReturnParameters}}, nil{{ end }}, operandError("{{.Operator}}", a, b)
}

{{ if not .NoInplace }}
// Inplace {{.Name}}
func I{{.Title}}(a, b {{ if .Ternary }}, c{{ end }} Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
{{ if .Ternary }}		return {{.Title}}(a, b, c)
{{ else }}		return subclassInplace(a, b, "__i{{.Name}}__", inplace{{.Title}}, {{.Title}})
{{ end }}	}
	return inplace{{.Title}}(a, b{{ if .Ternary }}, c{{ end }})
}

func inplace{{.Title}}(a, b {{ if .Ternary }}, c{{ end }} Object) (Object, error) {
	if A, ok := a.(I__i{{.Name}}__); ok {
		res, err := A.M__i{{.Name}}__(b {{ if .Ternary }}, c{{ end }})
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__i{{.Name}}__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}
	res, err := {{.Title}}(a, b {{ if .Ternary }}, c{{ end }})
	if err != nil {
		err = inplaceError(err, "{{.Operator}}")
	}
	return res, err
}
{{end}}
{{end}}

{{ range .ComparisonOps }}
// {{.Title}} two python objects returning a boolean result
//
// Will raise TypeError if {{.Title}} can't be run on this object
func {{.Title}}(a Object, b Object) (Object, error) {
	if isSubclassed(a) || isSubclassed(b) {
		return subclassBinary(a, b, "__{{.Name}}__", "__{{.Reversed}}__", {{.Title | native}})
	}
	return {{.Title | native}}(a, b)
}

func {{.Title | native}}(a Object, b Object) (Object, error) {
	// Try using a to {{.Name}}
	if A, ok := a.(I__{{.Name}}__); ok {
		res, err := A.M__{{.Name}}__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(a, "__{{.Name}}__", b); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

	// Try using b to {{.Reversed}} with reversed parameters
	if B, ok := b.(I__{{.Reversed}}__); ok {
		res, err := B.M__{{.Reversed}}__(a)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	} else if res, ok, err := TypeCall1(b, "__{{.Reversed}}__", a); ok {
		if err != nil || res != NotImplemented {
			return res, err
		}
	}

{{ if .FailReturn}}
	// Values without a comparison are only equal to themselves
	return NewBool(isSame(a, b) != bool({{ .FailReturn }})), nil
}
{{ else }}
	return nil, ExceptionNewf(TypeError, "'{{.Operator}}' not supported between instances of '%s' and '%s'", a.Type().Name, b.Type().Name)
}
{{ end }}
{{ end }}
`
