// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package work

import (
	"github.com/shogo82148/std/io"
)

// PrintVetConfig prints the tree of analyzers enabled for any
// root package (go test -debug-vetconfig). It must be called after
// the analysismeta action has run.
func (b *Builder) PrintVetConfig(w io.Writer)
