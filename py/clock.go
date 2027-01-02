// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package py

import "time"

var started = time.Now()

// Monotonic returns a number of seconds that never goes back. Only the difference between
// two of them means something.
func Monotonic() float64 { return time.Since(started).Seconds() }
