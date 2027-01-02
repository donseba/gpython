// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package py

import "fmt"

// Exceptions that hold other exceptions, such as those of the tasks in a TaskGroup.
var (
	BaseExceptionGroup = BaseException.NewType("BaseExceptionGroup", "A combination of multiple unrelated exceptions.", nil, nil)
	ExceptionGroup     = newExceptionGroup()
)

func newExceptionGroup() *Type {
	t := ExceptionType.NewType("ExceptionGroup", "A combination of multiple unrelated exceptions.", nil, nil)
	t.Bases = Tuple{BaseExceptionGroup, ExceptionType}
	return t
}

func init() {
	BaseExceptionGroup.New = groupNew
	ExceptionGroup.New = groupNew
	BaseExceptionGroup.Dict["message"] = &Property{Fget: func(self Object) (Object, error) {
		return self.(*Exception).groupArgs(0), nil
	}}
	BaseExceptionGroup.Dict["exceptions"] = &Property{Fget: func(self Object) (Object, error) {
		return SequenceTuple(self.(*Exception).groupArgs(1))
	}}
	BaseExceptionGroup.Dict["derive"] = MustNewMethod("derive", func(self, exceptions Object) (Object, error) {
		return Call(BaseExceptionGroup, Tuple{self.(*Exception).groupArgs(0), exceptions}, nil)
	}, 0, "derive(exceptions) -> a group with the same message")
	BaseExceptionGroup.Dict["subgroup"] = MustNewMethod("subgroup", func(self, condition Object) (Object, error) {
		match, _, err := self.(*Exception).split(condition, 0)
		return match, err
	}, 0, "subgroup(condition) -> a group with the exceptions that match, or None")
	BaseExceptionGroup.Dict["split"] = MustNewMethod("split", func(self, condition Object) (Object, error) {
		match, rest, err := self.(*Exception).split(condition, 0)
		return Tuple{match, rest}, err
	}, 0, "split(condition) -> the groups with the exceptions that match, and with the others")
}

// groupText is str() of the group.
func (e *Exception) groupText() (Object, error) {
	inner, err := SequenceTuple(e.groupArgs(1))
	if err != nil {
		return nil, err
	}
	text, err := StrAsString(e.groupArgs(0))
	plural := "s"
	if len(inner) == 1 {
		plural = ""
	}
	return String(fmt.Sprintf("%s (%d sub-exception%s)", text, len(inner), plural)), err
}

func (e *Exception) groupArgs(i int) Object {
	if args, ok := e.Args.(Tuple); ok && i < len(args) {
		return args[i]
	}
	return Tuple{}
}

func groupNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	if len(kwargs) != 0 && metatype.Flags&TPFLAGS_HEAPTYPE == 0 {
		return nil, ExceptionNewf(TypeError, "%s() takes no keyword arguments", metatype.Name)
	}
	if len(args) != 2 {
		return nil, ExceptionNewf(TypeError, "BaseExceptionGroup.__new__() takes exactly 2 arguments (%d given)", len(args))
	}
	if _, ok := Native(args[0]).(String); !ok {
		return nil, ExceptionNewf(TypeError, "BaseExceptionGroup.__new__() argument 1 must be str, not %s", args[0].Type().Name)
	}
	if !IsSequencePattern(args[1]) {
		return nil, ExceptionNewf(TypeError, "second argument (exceptions) must be a sequence")
	}
	inner, err := SequenceTuple(args[1])
	if err != nil {
		return nil, err
	}
	if len(inner) == 0 {
		return nil, ExceptionNewf(ValueError, "second argument (exceptions) must be a non-empty sequence")
	}
	simple := true
	for i, item := range inner {
		e, ok := item.(*Exception)
		if !ok {
			return nil, ExceptionNewf(ValueError, "Item %d of second argument (exceptions) is not an exception", i)
		}
		simple = simple && e.Base.IsSubtype(ExceptionType)
	}
	switch {
	case metatype == BaseExceptionGroup && simple:
		metatype = ExceptionGroup
	case !simple && metatype.IsSubtype(ExceptionType):
		return nil, ExceptionNewf(TypeError, "Cannot nest BaseExceptions in an %s", metatype.Name)
	}
	return ExceptionNew(metatype, args, nil)
}

// split returns the exceptions for which the condition holds, and the other ones. They are
// in groups like those around them, or None.
func (e *Exception) split(condition Object, depth int) (match, rest Object, err error) {
	if depth >= DefaultMaxDepth {
		return nil, nil, tooDeep()
	}
	holds := func(v *Exception) (bool, error) {
		switch c := condition.(type) {
		case Tuple:
			return ExceptionGivenMatches(v, c), nil
		case *Type:
			if !c.IsInstance() {
				if !ExceptionClassCheck(c) {
					break
				}
				return ExceptionGivenMatches(v, c), nil
			}
		}
		if !Callable(condition) || ExceptionClassCheck(condition) {
			return false, ExceptionNewf(TypeError, "expected a function, exception type or tuple of exception types")
		}
		res, err := Call(condition, Tuple{v}, nil)
		if err != nil {
			return false, err
		}
		return ObjectIsTrue(res)
	}
	whole, err := holds(e)
	if err != nil {
		return nil, nil, err
	}
	if whole {
		return e, None, nil
	}
	inner, err := SequenceTuple(e.groupArgs(1))
	if err != nil {
		return nil, nil, err
	}
	var matches, others []Object
	for _, item := range inner {
		v := item.(*Exception)
		if v.Base.IsSubtype(BaseExceptionGroup) {
			yes, no, err := v.split(condition, depth+1)
			if err != nil {
				return nil, nil, err
			}
			if yes != None {
				matches = append(matches, yes)
			}
			if no != None {
				others = append(others, no)
			}
			continue
		}
		ok, err := holds(v)
		if err != nil {
			return nil, nil, err
		}
		if ok {
			matches = append(matches, v)
		} else {
			others = append(others, v)
		}
	}
	group := func(items []Object) (Object, error) {
		if len(items) == 0 {
			return None, nil
		}
		derive, err := GetAttrString(e, "derive")
		if err != nil {
			return nil, err
		}
		res, err := Call(derive, Tuple{NewListFromItems(items)}, nil)
		if g, ok := res.(*Exception); ok && err == nil {
			g.Traceback, g.Cause, g.Context = e.Traceback, e.Cause, e.Context
		}
		return res, err
	}
	if match, err = group(matches); err != nil {
		return nil, nil, err
	}
	rest, err = group(others)
	return match, rest, err
}
