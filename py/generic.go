// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Types with arguments and unions, as in list[int] | None, and isinstance

package py

import "strings"

var (
	GenericAliasType = NewTypeX("types.GenericAlias", "a type with arguments, such as list[int]", genericAliasNew, nil)
	UnionType        = NewType("types.UnionType", "one of more types, such as int | None")
)

// GenericAlias is a type with arguments, such as list[int]. The arguments are only
// information: it makes the same values as list.
type GenericAlias struct {
	Origin Object
	Args   Tuple
	size   int // how many types are in it
}

// Union is one of more types, such as int | None.
type Union struct {
	Args Tuple
	size int
}

// maxTypeSize is the number of types that can be in each other. Without it a short script
// makes a type that takes hours to write or compare.
const maxTypeSize = 10000

// typeSize counts the types in args, and stops after maxTypeSize.
func typeSize(args Tuple) (int, error) {
	size := 1
	var count func(items []Object)
	count = func(items []Object) {
		for _, arg := range items {
			if size > maxTypeSize {
				return
			}
			size++
			switch x := arg.(type) {
			case *GenericAlias:
				size += x.size
			case *Union:
				size += x.size
			case Tuple:
				count(x)
			case *List:
				count(x.Items)
			}
		}
	}
	count(args)
	if size > maxTypeSize {
		return 0, ExceptionNewf(MemoryError, "type is too long")
	}
	return size, nil
}

// Type of this object
func (a *GenericAlias) Type() *Type { return GenericAliasType }

// Type of this object
func (u *Union) Type() *Type { return UnionType }

// NewGenericAlias returns origin[item].
func NewGenericAlias(origin, item Object) (*GenericAlias, error) {
	args, ok := item.(Tuple)
	if !ok {
		args = Tuple{item}
	}
	size, err := typeSize(args)
	if err != nil {
		return nil, err
	}
	return &GenericAlias{Origin: origin, Args: args.Copy(), size: size}, nil
}

func genericAliasNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var origin, item Object
	if err := UnpackTuple(args, kwargs, "GenericAlias", 2, 2, &origin, &item); err != nil {
		return nil, err
	}
	return aliasObject(origin, item)
}

func aliasObject(origin, item Object) (Object, error) {
	alias, err := NewGenericAlias(origin, item)
	if err != nil {
		return nil, err
	}
	return alias, nil
}

func init() {
	get := func(t *Type, name string, value func(self Object) (Object, error)) {
		t.Dict[name] = &Property{Fget: value}
	}
	get(GenericAliasType, "__origin__", func(self Object) (Object, error) { return self.(*GenericAlias).Origin, nil })
	get(GenericAliasType, "__args__", func(self Object) (Object, error) { return self.(*GenericAlias).Args, nil })
	get(GenericAliasType, "__parameters__", func(self Object) (Object, error) {
		return typeParameters(self.(*GenericAlias).Args), nil
	})
	get(UnionType, "__args__", func(self Object) (Object, error) { return self.(*Union).Args, nil })
	get(UnionType, "__parameters__", func(self Object) (Object, error) {
		return typeParameters(self.(*Union).Args), nil
	})
	GenericAliasType.Dict["__mro_entries__"] = MustNewMethod("__mro_entries__", func(self, bases Object) (Object, error) {
		return Tuple{self.(*GenericAlias).Origin}, nil
	}, 0, "the class to use as the base class")

	for _, t := range []*Type{ListType, DictType, DefaultDictType, OrderedDictType, CounterType, TupleType, SetType, FrozenSetType, DequeType, TypeType} {
		t.Dict["__class_getitem__"] = &ClassMethod{Callable: MustNewMethod("__class_getitem__", aliasObject, 0, "class[item] -> the class with arguments"), Dict: StringDict{}}
	}
}

// typeParameters returns the type variables in args, every one once.
func typeParameters(args Tuple) Tuple {
	out := Tuple{}
	add := func(v Object) {
		for _, other := range out {
			if Is(other, v) {
				return
			}
		}
		out = append(out, v)
	}
	for _, arg := range args {
		switch x := arg.(type) {
		case *GenericAlias:
			for _, v := range typeParameters(x.Args) {
				add(v)
			}
		case *Union:
			for _, v := range typeParameters(x.Args) {
				add(v)
			}
		case Tuple:
			for _, v := range typeParameters(x) {
				add(v)
			}
		case *Type:
			if !x.IsInstance() {
				continue
			}
			if special(x, "__typing_subst__") != nil {
				add(x)
			} else if inner, err := GetAttrString(x, "__parameters__"); err == nil {
				if inner, ok := inner.(Tuple); ok {
					for _, v := range inner {
						add(v)
					}
				}
			}
		}
	}
	return out
}

// substitute replaces the type variables in args by values.
func substitute(args, parameters, values Tuple) (Tuple, error) {
	out := make(Tuple, len(args))
	for i, arg := range args {
		out[i] = arg
		for j, parameter := range parameters {
			if Is(arg, parameter) {
				out[i] = values[j]
			}
		}
		if !Is(out[i], arg) {
			continue
		}
		inner := typeParameters(Tuple{arg})
		if len(inner) == 0 {
			continue
		}
		items := make(Tuple, len(inner))
		for k, v := range inner {
			items[k] = v
			for j, parameter := range parameters {
				if Is(v, parameter) {
					items[k] = values[j]
				}
			}
		}
		if text, ok := arg.(Tuple); ok {
			replaced, err := substitute(text, parameters, values)
			if err != nil {
				return nil, err
			}
			out[i] = replaced
			continue
		}
		var key Object = items
		if len(items) == 1 {
			key = items[0]
		}
		replaced, err := GetItem(arg, key)
		if err != nil {
			return nil, err
		}
		out[i] = replaced
	}
	return out, nil
}

// replaceParameters returns the arguments of alias[item].
func replaceParameters(alias Object, args Tuple, item Object) (Tuple, error) {
	parameters := typeParameters(args)
	values, ok := item.(Tuple)
	if !ok {
		values = Tuple{item}
	}
	text, err := ReprAsString(alias)
	if err != nil {
		return nil, err
	}
	if len(parameters) == 0 {
		return nil, ExceptionNewf(TypeError, "%s is not a generic class", text)
	}
	if len(values) != len(parameters) {
		few := "few"
		if len(values) > len(parameters) {
			few = "many"
		}
		return nil, ExceptionNewf(TypeError, "Too %s arguments for %s; actual %d, expected %d", few, text, len(values), len(parameters))
	}
	return substitute(args, parameters, values)
}

// M__getitem__ gives a value to the type variables: list[T][int] is list[int].
func (a *GenericAlias) M__getitem__(item Object) (Object, error) {
	args, err := replaceParameters(a, a.Args, item)
	if err != nil {
		return nil, err
	}
	return aliasObject(a.Origin, args)
}

// M__getitem__ gives a value to the type variables.
func (u *Union) M__getitem__(item Object) (Object, error) {
	args, err := replaceParameters(u, u.Args, item)
	if err != nil {
		return nil, err
	}
	return newUnion(args)
}

// M__call__ makes a value of the type.
func (a *GenericAlias) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	return Call(a.Origin, args, kwargs)
}

// M__getattr__ finds the other attributes in the type.
func (a *GenericAlias) M__getattr__(name string) (Object, error) {
	if isSpecialName(name) && name != "__name__" && name != "__qualname__" && name != "__module__" && name != "__doc__" {
		return nil, ExceptionNewf(AttributeError, "type object '%s' has no attribute '%s'", a.Type().Name, name)
	}
	return GetAttrString(a.Origin, name)
}

// typeName returns a type as it is written in list[int].
func typeName(v Object) (string, error) {
	switch x := v.(type) {
	case *Type:
		if !x.IsInstance() {
			return x.fullName(), nil
		}
	case NoneType:
		return "None", nil
	case EllipsisType:
		return "...", nil
	case Tuple:
		// of Callable[[int], str]
		names, err := typeNames(x, ", ")
		return "[" + names + "]", err
	case *List:
		names, err := typeNames(x.Items, ", ")
		return "[" + names + "]", err
	}
	return ReprAsString(v)
}

func typeNames(args Tuple, separator string) (string, error) {
	names := make([]string, len(args))
	size := 0
	for i, arg := range args {
		name, err := typeName(arg)
		if err != nil {
			return "", err
		}
		if size += len(name) + len(separator); size > maxReprSize {
			return "", ExceptionNewf(MemoryError, "text is too long")
		}
		names[i] = name
	}
	return strings.Join(names, separator), nil
}

// M__repr__ returns the type as it is written.
func (a *GenericAlias) M__repr__() (Object, error) {
	origin, err := typeName(a.Origin)
	if err != nil {
		return nil, err
	}
	args, err := typeNames(a.Args, ", ")
	if err != nil {
		return nil, err
	}
	if len(a.Args) == 0 {
		args = "()"
	}
	return String(origin + "[" + args + "]"), nil
}

// M__repr__ returns the union as it is written.
func (u *Union) M__repr__() (Object, error) {
	text, err := typeNames(u.Args, " | ")
	return String(text), err
}

// M__eq__ compares the type and the arguments.
func (a *GenericAlias) M__eq__(other Object) (Object, error) {
	b, ok := other.(*GenericAlias)
	if !ok {
		return NotImplemented, nil
	}
	return Eq(Tuple{a.Origin, a.Args}, Tuple{b.Origin, b.Args})
}

// M__eq__ compares the types, in any order.
func (u *Union) M__eq__(other Object) (Object, error) {
	b, ok := other.(*Union)
	if !ok {
		return NotImplemented, nil
	}
	if len(u.Args) != len(b.Args) {
		return False, nil
	}
	for _, arg := range u.Args {
		if found, err := SequenceContains(b.Args, arg); err != nil || !found {
			return False, err
		}
	}
	return True, nil
}

// M__hash__ is the same for equal types.
func (a *GenericAlias) M__hash__() (Object, error) {
	n, err := Hash(Tuple{a.Origin, a.Args})
	return Int(n), err
}

// M__hash__ is the same for equal unions.
func (u *Union) M__hash__() (Object, error) {
	var out int64
	for _, arg := range u.Args {
		n, err := Hash(arg)
		if err != nil {
			return nil, err
		}
		out ^= int64(n)
	}
	return Int(out), nil
}

// newUnion makes a union of types, and only returns the type when it is one.
func newUnion(args Tuple) (Object, error) {
	var out Tuple
	for _, arg := range args {
		parts := Tuple{arg}
		if inner, ok := arg.(*Union); ok {
			parts = inner.Args
		}
		for _, part := range parts {
			if found, err := SequenceContains(out, part); err != nil {
				return nil, err
			} else if !found {
				out = append(out, part)
			}
		}
	}
	if len(out) == 1 {
		return out[0], nil
	}
	size, err := typeSize(out)
	if err != nil {
		return nil, err
	}
	return &Union{Args: out, size: size}, nil
}

// NewUnion makes a union of types, such as int | None. It returns the type when it is the
// only one.
func NewUnion(args Tuple) (Object, error) { return newUnion(args) }

// typeUnion returns a | b for types. It returns nil for other values.
func typeUnion(a, b Object) (Object, error) {
	isType := func(v Object) bool {
		switch x := v.(type) {
		case *Type:
			return !x.IsInstance()
		case *GenericAlias, *Union:
			return true
		}
		return false
	}
	if (isType(a) || a == None) && (isType(b) || b == None) && (a != None || b != None) {
		return newUnion(Tuple{a, b})
	}
	return nil, nil
}

// typeItem returns class[key]. The metaclass does not have a __getitem__.
func typeItem(class *Type, key Object) (Object, error) {
	value := class.Lookup("__class_getitem__")
	if value == nil {
		return nil, ExceptionNewf(TypeError, "type '%s' is not subscriptable", class.Name)
	}
	if class.IsSubtype(TypeType) && class != TypeType {
		return nil, ExceptionNewf(TypeError, "type '%s' is not subscriptable", class.Name)
	}
	fn, err := readAttr(value, None, class)
	if err != nil {
		return nil, err
	}
	return Call(fn, Tuple{key}, nil)
}

// IsInstance returns whether the object is an instance of a class, or of one of the
// classes in a tuple or a union.
func IsInstance(v, class Object) (bool, error) {
	return isOfClass(v, class, 0, "isinstance() arg 2 must be a type, a tuple of types, or a union", "__instancecheck__",
		"isinstance() argument 2 cannot be a parameterized generic", func(c *Type) bool {
			if c == TupleType {
				_, ok := TupleItems(v)
				return ok
			}
			return isSubclass(v.Type(), c)
		})
}

// IsSubclass returns whether class is the same as base or a subclass of it. The base can
// be a tuple or a union as well.
func IsSubclass(class *Type, base Object) (bool, error) {
	return isOfClass(class, base, 0, "issubclass() arg 2 must be a class, a tuple of classes, or a union", "__subclasscheck__",
		"issubclass() argument 2 cannot be a parameterized generic", func(c *Type) bool { return isSubclass(class, c) })
}

func isOfClass(v, class Object, depth int, wrong, hook, generic string, check func(class *Type) bool) (bool, error) {
	var classes Tuple
	switch x := class.(type) {
	case Tuple:
		classes = x
	case *Union:
		classes = x.Args
	case *GenericAlias:
		return false, ExceptionNewf(TypeError, "%s", generic)
	case NoneType:
		if depth > 0 { // in a union
			return check(None.Type()), nil
		}
		return false, ExceptionNewf(TypeError, "%s", wrong)
	case *Type:
		if fn := special(x, hook); fn != nil {
			if _, native := fn.(*Method); !native {
				res, _, err := callSpecial(fn, Tuple{x, v}, nil)
				if err != nil {
					return false, err
				}
				return ObjectIsTrue(res)
			}
		}
		if x.IsInstance() {
			return false, ExceptionNewf(TypeError, "%s", wrong)
		}
		return check(x), nil
	default:
		return false, ExceptionNewf(TypeError, "%s", wrong)
	}
	if depth > DefaultMaxDepth {
		return false, ExceptionNewf(RecursionError, "maximum recursion depth exceeded")
	}
	for _, c := range classes {
		next := 0
		if _, ok := class.(*Union); ok || depth > 0 {
			next = depth + 1
		}
		if ok, err := isOfClass(v, c, next, wrong, hook, generic, check); err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

func isSubclass(class, base *Type) bool {
	switch {
	case class.IsSubtype(base) || base == ObjectType:
		return true
	case base == IntType:
		// In Go these are other types
		return class == BoolType || class == BigIntType
	}
	return false
}

func init() {
	// For super() in a metaclass
	TypeType.Dict["__instancecheck__"] = MustNewMethod("__instancecheck__", func(self, v Object) (Object, error) {
		class, ok := self.(*Type)
		if !ok {
			return nil, ExceptionNewf(TypeError, "descriptor '__instancecheck__' requires a 'type' object")
		}
		if class == TupleType {
			_, ok := TupleItems(v)
			return NewBool(ok), nil
		}
		return NewBool(isSubclass(v.Type(), class)), nil
	}, 0, "whether an object is an instance of the class")
	TypeType.Dict["__subclasscheck__"] = MustNewMethod("__subclasscheck__", func(self, v Object) (Object, error) {
		class, ok := self.(*Type)
		other, isClass := v.(*Type)
		if !ok || !isClass || other.IsInstance() {
			return nil, ExceptionNewf(TypeError, "issubclass() arg 1 must be a class")
		}
		return NewBool(isSubclass(other, class)), nil
	}, 0, "whether a class is a subclass of the class")
}
