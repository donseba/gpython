// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The texts of errors that are made in more places

package py

import (
	"errors"
	"io/fs"
	"runtime"
	"syscall"
)

// operandError is the error for an operator that has no meaning for a and b.
func operandError(operator string, a, b Object) error {
	switch operator {
	case "+":
		switch Native(a).(type) {
		case String:
			return ExceptionNewf(TypeError, "can only concatenate str (not \"%s\") to str", b.Type().Name)
		case *List:
			return ExceptionNewf(TypeError, "can only concatenate list (not \"%s\") to list", b.Type().Name)
		case Tuple:
			return ExceptionNewf(TypeError, "can only concatenate tuple (not \"%s\") to tuple", b.Type().Name)
		case Bytes:
			return ExceptionNewf(TypeError, "can't concat %s to bytes", b.Type().Name)
		}
	case "*":
		for _, pair := range [][2]Object{{a, b}, {b, a}} {
			switch Native(pair[0]).(type) {
			case String, *List, Tuple, Bytes:
				return ExceptionNewf(TypeError, "can't multiply sequence by non-int of type '%s'", pair[1].Type().Name)
			}
		}
	}
	return ExceptionNewf(TypeError, "unsupported operand type(s) for %s: '%s' and '%s'", operator, a.Type().Name, b.Type().Name)
}

// itemIndex returns the position of an item in a sequence with length items. It is for
// both reading and assigning, which is in the name of the sequence then.
func itemIndex(key Object, length int, name string) (int, error) {
	i, err := IndexInt(key)
	if err != nil {
		if IsException(OverflowError, err) {
			return 0, ExceptionNewf(IndexError, "cannot fit 'int' into an index-sized integer")
		}
		if classOf(key) == nil && !isIndex(key) {
			switch name {
			case "string":
				return 0, ExceptionNewf(TypeError, "string indices must be integers, not '%s'", key.Type().Name)
			case "list", "list assignment":
				return 0, ExceptionNewf(TypeError, "list indices must be integers or slices, not %s", key.Type().Name)
			}
			return 0, ExceptionNewf(TypeError, "%s indices must be integers or slices, not %s", name, key.Type().Name)
		}
		return 0, err
	}
	if i < 0 {
		i += length
	}
	if i < 0 || i >= length {
		if name == "byte" {
			return 0, ExceptionNewf(IndexError, "index out of range")
		}
		return 0, ExceptionNewf(IndexError, "%s index out of range", name)
	}
	return i, nil
}

func isIndex(v Object) bool {
	_, ok := v.(I__index__)
	return ok
}

// windowsErrors has the numbers and texts that Python gives on Windows too, where the
// system has others.
var windowsErrors = map[*Type]Tuple{
	FileNotFoundError:  {Int(2), String("No such file or directory")},
	PermissionError:    {Int(13), String("Permission denied")},
	FileExistsError:    {Int(17), String("File exists")},
	NotADirectoryError: {Int(20), String("Not a directory")},
	IsADirectoryError:  {Int(21), String("Is a directory")},
}

// NewOSError makes the exception for an error of a file, such as FileNotFoundError.
func NewOSError(err error, filename string) *Exception {
	class := OSError
	switch {
	case errors.Is(err, fs.ErrExist):
		class = FileExistsError
	case errors.Is(err, fs.ErrNotExist):
		class = FileNotFoundError
	case errors.Is(err, fs.ErrPermission):
		class = PermissionError
	case errors.Is(err, syscall.EISDIR):
		class = IsADirectoryError
	case errors.Is(err, syscall.ENOTDIR):
		class = NotADirectoryError
	}
	var number syscall.Errno
	if !errors.As(err, &number) {
		return ExceptionNewf(class, "%s", err.Error())
	}
	text := []rune(number.Error())
	if len(text) > 0 && text[0] >= 'a' && text[0] <= 'z' {
		text[0] += 'A' - 'a'
	}
	args := Tuple{Int(number), String(text)}
	if known, ok := windowsErrors[class]; ok && runtime.GOOS == "windows" {
		args = known
	}
	e := exceptionNew(class, args)
	e.Dict["filename"] = String(filename)
	return e
}
