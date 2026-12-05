// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package vetfilesexperiment defines an internal "housekeeping"
// analyzer for the go command that ensures the implementation
// of GOEXPERIMENT=vetfiles (go.dev/issue/82464) lives in its
// own files and that every reference from another file to a
// function or method declared in those files is guarded by an
// "if cfg.Experiment.VetFiles { ... }" check.
// This helps prevents inadvertent changes to the production
// behavior of "go test" during the experiment.
//
// Only functions and methods are checked, not types, variables, or
// fields: an existing struct may need a field of a type declared by
// the experiment, and no if statement can enclose a declaration.
// (The check is imperfect: a method of the experiment may also be
// called by dynamic dispatch through an interface.)
package vetfilesexperiment

import (
	"github.com/shogo82148/std/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "vetfilesexperiment",
	Doc:  "check that references to the functions of an experiment are guarded by the experiment",
	Run:  run,
}
