# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The json module. The reading and writing is done in Go, by _encode and _decode.


class JSONDecodeError(ValueError):
    """The text is not valid JSON. msg says why, and pos, lineno and colno say where."""

    def __init__(self, msg, doc, pos):
        lineno = doc.count("\n", 0, pos) + 1
        colno = pos - doc.rfind("\n", 0, pos)
        super().__init__("%s: line %d column %d (char %d)" % (msg, lineno, colno, pos))
        self.msg = msg
        self.doc = doc
        self.pos = pos
        self.lineno = lineno
        self.colno = colno


class JSONEncoder:
    """JSONEncoder makes JSON. Its default() is called for a value that JSON does not have."""

    item_separator = ", "
    key_separator = ": "

    def __init__(self, *, skipkeys=False, ensure_ascii=True, check_circular=True, allow_nan=True,
                 sort_keys=False, indent=None, separators=None, default=None):
        self.skipkeys = skipkeys
        self.ensure_ascii = ensure_ascii
        self.check_circular = check_circular
        self.allow_nan = allow_nan
        self.sort_keys = sort_keys
        self.indent = indent
        if separators is not None:
            self.item_separator, self.key_separator = separators
        elif indent is not None:
            self.item_separator = ","
        if default is not None:
            self.default = default

    def default(self, o):
        raise TypeError("Object of type %s is not JSON serializable" % o.__class__.__name__)

    def encode(self, o):
        indent = self.indent
        if indent is not None and not isinstance(indent, str):
            indent = " " * indent
        return _encode(o, self.default, bool(self.skipkeys), bool(self.ensure_ascii), bool(self.allow_nan),
                       bool(self.sort_keys), indent, self.item_separator, self.key_separator)

    def iterencode(self, o, _one_shot=False):
        yield self.encode(o)


class JSONDecoder:
    """JSONDecoder reads JSON."""

    def __init__(self, *, object_hook=None, parse_float=None, parse_int=None, parse_constant=None,
                 strict=True, object_pairs_hook=None):
        self.object_hook = object_hook
        self.parse_float = parse_float
        self.parse_int = parse_int
        self.parse_constant = parse_constant
        self.strict = strict
        self.object_pairs_hook = object_pairs_hook

    def _read(self, s, start, whole):
        error, value, end = _decode(s, start, whole, self.object_hook, self.object_pairs_hook,
                                    self.parse_float, self.parse_int, self.parse_constant, bool(self.strict))
        if error is not None:
            raise JSONDecodeError(error, s, end)
        return value, end

    def decode(self, s):
        return self._read(s, 0, True)[0]

    def raw_decode(self, s, idx=0):
        return self._read(s, idx, False)


def dumps(obj, *, cls=None, **kw):
    """dumps(obj) -> obj as JSON. The other arguments are those of JSONEncoder"""
    return (cls or JSONEncoder)(**kw).encode(obj)


def dump(obj, fp, **kw):
    """dump(obj, fp) -> write obj as JSON to the file fp"""
    fp.write(dumps(obj, **kw))


def loads(s, *, cls=None, **kw):
    """loads(s) -> the value of a text with JSON. The other arguments are those of JSONDecoder"""
    if isinstance(s, bytes):
        s = s.decode("utf-8")
    elif not isinstance(s, str):
        raise TypeError("the JSON object must be str, bytes or bytearray, not " + s.__class__.__name__)
    elif s.startswith("\ufeff"):
        raise JSONDecodeError("Unexpected UTF-8 BOM (decode using utf-8-sig)", s, 0)
    return (cls or JSONDecoder)(**kw).decode(s)


def load(fp, **kw):
    """load(fp) -> the value of a file with JSON"""
    return loads(fp.read(), **kw)
