// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package pure has the modules of the standard library that are written in Python.
package pure

import (
	"embed"

	"github.com/donseba/gpython/py"
)

//go:embed *.py
var files embed.FS

func init() {
	for _, module := range []struct {
		name, file, doc string
		methods         []*py.Method
	}{
		{name: "__future__", doc: "Features that are not always on."},
		{name: "abc", doc: "Classes with abstract methods."},
		{name: "asyncio", doc: "Run async functions at the same time.", methods: asyncioMethods},
		{name: "bisect", doc: "Find the position for a value in a sorted list."},
		{name: "collections.abc", file: "collections_abc", doc: "Abstract classes for the methods of containers.", methods: []*py.Method{
			py.MustNewMethod("_class_has_methods", classHasMethods, 0, "_class_has_methods(class, names)"),
			py.MustNewMethod("_union", union, 0, "_union(a, b)"),
		}},
		{name: "copy", doc: "Copy values, with or without the values in them.", methods: []*py.Method{
			py.MustNewMethod("_native", native, 0, "_native(value) -> the value of a class that is based on int, str, list etc."),
			py.MustNewMethod("_is_script", isScript, 0, "_is_script(class) -> whether a script made the class"),
			py.MustNewMethod("_exception", exception, 0, "_exception(e[, args]) -> a copy of an exception"),
		}},
		{name: "dataclasses", doc: "Classes that are made of their annotations.", methods: []*py.Method{
			py.MustNewMethod("_replace_class", replaceClass, 0, "_replace_class(old, new) changes the class that super() uses in the methods"),
		}},
		{name: "enum", doc: "Classes with a fixed set of values."},
		{name: "heapq", doc: "A list as a queue, which gives the smallest item first."},
		{name: "operator", doc: "The operators as functions."},
		{name: "statistics", doc: "Averages and other numbers about data.", methods: statisticsMethods},
		{name: "types", doc: "The types that do not have a name in builtins.", methods: []*py.Method{
			py.MustNewMethod("coroutine", coroutine, 0, "coroutine(function) -> the generator function, of which the values can be awaited"),
		}},
		{name: "typing", doc: "Types for annotations.", methods: []*py.Method{
			py.MustNewMethod("_globals_of", globalsOf, 0, "_globals_of(object) -> the names that the code of a function or class uses"),
		}},
	} {
		file := module.file
		if file == "" {
			file = module.name
		}
		source, err := files.ReadFile(file + ".py")
		if err != nil {
			panic(err)
		}
		py.RegisterModule(&py.ModuleImpl{
			Info: py.ModuleInfo{
				Name:     module.name,
				Doc:      module.doc,
				FileDesc: "<" + module.name + ">",
			},
			Methods: module.methods,
			CodeSrc: string(source),
		})
	}
}

// names returns the arguments of _class_has_methods.
func names(args py.Tuple) (py.Object, []string, error) {
	var value, list py.Object
	if err := py.UnpackTuple(args, nil, "_class_has_methods", 2, 2, &value, &list); err != nil {
		return nil, nil, err
	}
	items, err := py.SequenceTuple(list)
	if err != nil {
		return nil, nil, err
	}
	out := make([]string, len(items))
	for i, item := range items {
		name, ok := item.(py.String)
		if !ok {
			return nil, nil, py.ExceptionNewf(py.TypeError, "the name of a method must be str")
		}
		out[i] = string(name)
	}
	return value, out, nil
}

// classHasMethods looks for methods that a script has written. The types of Go are registered
// by the module itself.
func classHasMethods(self py.Object, args py.Tuple) (py.Object, error) {
	value, methods, err := names(args)
	if err != nil {
		return nil, err
	}
	class, ok := value.(*py.Type)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "the first argument must be a class")
	}
	for _, name := range methods {
		if fn := class.Lookup(name); fn == nil || fn == py.None {
			return py.False, nil
		}
	}
	return py.True, nil
}

func union(self py.Object, args py.Tuple) (py.Object, error) {
	return py.NewUnion(args)
}

func native(self, value py.Object) (py.Object, error) { return py.Native(value), nil }

func isScript(self, value py.Object) (py.Object, error) {
	class, ok := value.(*py.Type)
	return py.NewBool(ok && class.Flags&py.TPFLAGS_HEAPTYPE != 0), nil
}

func exception(self py.Object, args py.Tuple) (py.Object, error) {
	var value, values py.Object
	if err := py.UnpackTuple(args, nil, "_exception", 1, 2, &value, &values); err != nil {
		return nil, err
	}
	e, ok := value.(*py.Exception)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "the argument must be an exception")
	}
	if values == nil {
		values = e.Args
	}
	items, err := py.SequenceTuple(values)
	if err != nil {
		return nil, err
	}
	return &py.Exception{Base: e.Base, Args: items.Copy(), Dict: e.Dict.Copy()}, nil
}

// replaceClass changes the cell with the class in the methods of a class that is made again.
func replaceClass(self py.Object, args py.Tuple) (py.Object, error) {
	var before, after py.Object
	if err := py.UnpackTuple(args, nil, "_replace_class", 2, 2, &before, &after); err != nil {
		return nil, err
	}
	class, ok := after.(*py.Type)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "the arguments must be classes")
	}
	for _, value := range class.Dict {
		var functions []py.Object
		switch x := value.(type) {
		case *py.ClassMethod:
			functions = append(functions, x.Callable)
		case *py.StaticMethod:
			functions = append(functions, x.Callable)
		case *py.Property:
			functions = x.Functions()
		default:
			functions = append(functions, value)
		}
		for _, function := range functions {
			f, ok := function.(*py.Function)
			if !ok {
				continue
			}
			for i, name := range f.Code.Freevars {
				if cell, ok := f.Closure[i].(*py.Cell); ok && name == "__class__" && cell.Get() == before {
					cell.Set(after)
				}
			}
		}
	}
	return py.None, nil
}

// globalsOf returns the variables of the module of a function or a class.
func globalsOf(self, value py.Object) (py.Object, error) {
	if method, ok := value.(*py.BoundMethod); ok {
		value = method.Method
	}
	if f, ok := value.(*py.Function); ok {
		return f.Globals, nil
	}
	name := "__main__"
	if class, ok := value.(*py.Type); ok {
		if s, ok := class.Lookup("__module__").(py.String); ok {
			name = string(s)
		}
	}
	if module, err := self.(*py.Module).Context.GetModule(name); err == nil {
		return module.Globals, nil
	}
	return py.NewStringDict(), nil
}
