// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package work

import (
	"github.com/shogo82148/std/io"
)

// PrintAnalysisProfile prints the profile of go test's analysis: the
// table of analyzer names (static information, from the planner),
// followed by a summary of the stats files in dir, written by the
// analysis tool processes of go test -debug-vetprofile.
func (b *Builder) PrintAnalysisProfile(w io.Writer, dir string) error
