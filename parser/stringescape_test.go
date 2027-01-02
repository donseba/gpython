// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

import (
	"bytes"
	"testing"
)

func TestDecodeEscape(t *testing.T) {
	for _, test := range []struct {
		in        string
		want      string
		errString string
		byteMode  bool
	}{
		// Stringmode tests
		{``, ``, "", false},
		{`Potato`, `Potato`, "", false},
		{`Potato\`, ``, `trailing \ in string`, false},
		{`\Potato`, `\Potato`, "", false},
		{`n\\`, `n\`, "", false},
		{`\'x`, `'x`, "", false},
		{`\"`, `"`, "", false},
		{"\\\n", ``, "", false},
		{`\b`, "\010", "", false},
		{`\f`, "\014", "", false},
		{`\t`, "\011", "", false},
		{`\n`, "\012", "", false},
		{`\r`, "\015", "", false},
		{`\v`, "\013", "", false},
		{`\a`, "\007", "", false},
		{`\1`, "\001", "", false},
		{`\12`, "\012", "", false},
		{`\123`, "\123", "", false},
		{`\777`, "\u01ff", "", false},
		{`\1\12\123\1234`, "\001\012\123\123" + "4", "", false},
		{`a\1a\12a\123a`, "a\001a\012a\123a", "", false},
		{`\x`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-1: truncated \xXX escape`, false},
		{`\x1`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-2: truncated \xXX escape`, false},
		{`\x11`, "\x11", "", false},
		{`\xzz`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-1: truncated \xXX escape`, false},
		{`{\x11}`, "{\x11}", "", false},
		{`\x01\x8a\xff`, "\x01\u008a\u00ff", "", false},
		{`\x01\x8A\xFF`, "\x01\u008a\u00ff", "", false},
		{`\u`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-1: truncated \uXXXX escape`, false},
		{`\u1`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-2: truncated \uXXXX escape`, false},
		{`\u12`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-3: truncated \uXXXX escape`, false},
		{`z\u134`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 1-5: truncated \uXXXX escape`, false},
		{`\u1234`, "\u1234", "", false},
		{`z\uzzzz`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 1-2: truncated \uXXXX escape`, false},
		{`{\u1234}`, "{\u1234}", "", false},
		{`\U00000001\U0000018a\U000012ff`, "\U00000001\U0000018a\U000012ff", "", false},
		{`\U00000001\U0000018A\U000012FF`, "\U00000001\U0000018a\U000012ff", "", false},
		{`\U0000`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-5: truncated \UXXXXXXXX escape`, false},
		{`\U00001`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-6: truncated \UXXXXXXXX escape`, false},
		{`\U000012`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-7: truncated \UXXXXXXXX escape`, false},
		{`z\U0000134`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 1-9: truncated \UXXXXXXXX escape`, false},
		{`\U00001234`, "\U00001234", "", false},
		{`z\Uzzzzzzzz`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 1-2: truncated \UXXXXXXXX escape`, false},
		{`{\U00001234}`, "{\U00001234}", "", false},
		{`\U00000001\U0000018a\U000012ff`, "\U00000001\U0000018a\U000012ff", "", false},
		{`\U00000001\U0000018A\U000012FF`, "\U00000001\U0000018a\U000012ff", "", false},
		{`\N{potato}`, "", `(unicode error) 'unicodeescape' codec can't decode bytes in position 0-9: unknown Unicode character name`, false},

		// Bytemode tests
		{``, ``, "", true},
		{`Potato`, `Potato`, "", true},
		{`Potato\`, ``, `trailing \ in string`, true},
		{`\Potato`, `\Potato`, "", true},
		{`n\\`, `n\`, "", true},
		{`\'x`, `'x`, "", true},
		{`\"`, `"`, "", true},
		{"\\\n", ``, "", true},
		{`\b`, "\010", "", true},
		{`\f`, "\014", "", true},
		{`\t`, "\011", "", true},
		{`\n`, "\012", "", true},
		{`\r`, "\015", "", true},
		{`\v`, "\013", "", true},
		{`\a`, "\007", "", true},
		{`\1`, "\001", "", true},
		{`\12`, "\012", "", true},
		{`\123`, "\123", "", true},
		{`\777`, "\xff", "", true},
		{`\1\12\123\1234`, "\001\012\123\123" + "4", "", true},
		{`a\1a\12a\123a`, "a\001a\012a\123a", "", true},
		{`\x`, "", `(value error) invalid \x escape at position 0`, true},
		{`\x1`, "", `(value error) invalid \x escape at position 0`, true},
		{`\x11`, "\x11", "", true},
		{`\xzz`, "", `(value error) invalid \x escape at position 0`, true},
		{`{\x11}`, "{\x11}", "", true},
		{`\x01\x8a\xff`, "\x01\x8a\xff", "", true},
		{`\x01\x8A\xFF`, "\x01\x8a\xff", "", true},
		{`\u`, `\u`, "", true},
		{`\u1`, `\u1`, "", true},
		{`\u12`, `\u12`, "", true},
		{`z\u134`, `z\u134`, "", true},
		{`\u1234`, `\u1234`, "", true},
		{`z\uzzzz`, `z\uzzzz`, "", true},
		{`{\u1234}`, `{\u1234}`, "", true},
		{`\U00000001\U0000018a\U000012ff`, `\U00000001\U0000018a\U000012ff`, "", true},
		{`\U00000001\U0000018A\U000012FF`, `\U00000001\U0000018A\U000012FF`, "", true},
		{`\U0000`, `\U0000`, "", true},
		{`\U00001`, `\U00001`, "", true},
		{`\U000012`, `\U000012`, "", true},
		{`z\U0000134`, `z\U0000134`, "", true},
		{`\U00001234`, `\U00001234`, "", true},
		{`z\Uzzzzzzzz`, `z\Uzzzzzzzz`, "", true},
		{`{\U00001234}`, `{\U00001234}`, "", true},
		{`\U00000001\U0000018a\U000012ff`, `\U00000001\U0000018a\U000012ff`, "", true},
		{`\U00000001\U0000018A\U000012FF`, `\U00000001\U0000018A\U000012FF`, "", true},
		{`\N{potato}`, `\N{potato}`, "", true},
	} {
		in := bytes.NewBufferString(test.in)
		out, err := DecodeEscape(in, test.byteMode)
		if err != nil {
			if test.errString == "" {
				t.Errorf("%q: not expecting error but got: %v", test.in, err)
			} else {
				if err.Error() != test.errString {
					t.Errorf("%q: want error %q but got %q", test.in, test.errString, err)
				}
			}
			continue
		}
		if test.errString != "" {
			t.Errorf("%q: expecting error but didn't get one", test.in)
			continue
		}
		got := out.String()
		if test.want != got {
			t.Errorf("%q: want %q but got %q", test.in, test.want, got)
		}
	}
}
