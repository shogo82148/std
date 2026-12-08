// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gotestchecker

import (
	"github.com/shogo82148/std/internal/testlog"
)

var _ testlog.Interface = (*hermeticLogger)(nil)
