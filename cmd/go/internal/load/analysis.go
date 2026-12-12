// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package load

import (
	"github.com/shogo82148/std/context"

	"github.com/shogo82148/std/cmd/go/internal/modload"
	"github.com/shogo82148/std/cmd/go/internal/vetfile"
)

// AnalysisToolDriver is the import path of the driver package linked
// into the synthesized analysis tool.
const AnalysisToolDriver = "internal/analysis/gotestchecker"

// A VetRef is a reference to an analyzer variable (pkg.Var) or to
// members of a suite variable (pkg.Var[*] or pkg.Var[A,B]), or (if
// !Decl.Enable) a negation of one, or of analyzers of a given Name.
//
// A reference is a declaration of a go.vet file.
type VetRef struct {
	Decl    *vetfile.Decl
	Std     bool
	DirPath string
	matched bool

	// Problems records problems with the reference encountered
	// before analysis (e.g. unresolvable package, nonexistent
	// suite member). They are reported once and cause nonzero
	// exit but do not prevent progress of other references.
	Problems []string
}

// InVetSuite reports whether the reference denotes the vet suite,
// internal/analysis/suite/vet.Suite.
func (ref *VetRef) InVetSuite() bool

// ByName reports whether the reference is a negation that names
// analyzers by Analyzer.Name rather than by reference. Such a negation
// is applied only in the dynamic stage, to every analyzer of that name;
// it is not linked into the tool.
func (ref *VetRef) ByName() bool

// IsSuite reports whether the reference is to a suite (pkg.Var[x,y] or pkg.Var[*]).
func (ref *VetRef) IsSuite() bool

// AllMembers reports whether the reference selects all members of a
// suite (pkg.Var[*]).
func (ref *VetRef) AllMembers() bool

// VisibleFrom reports whether the referent of an (enabling) reference
// is visible from package p.
func (ref *VetRef) VisibleFrom(p *Package) bool

// Position returns the position of the reference as "file:line:col",
// using the file name for display (see readVetFile).
func (ref *VetRef) Position() string

// Matched reports whether a negation textually matched (and removed)
// a positive reference for some root package. A negation that
// does not resolve is accepted if it matched.
func (ref *VetRef) Matched() bool

// AnalysisToolPackage returns a synthesized main package for an
// analysis tool and the source of its sole file. The tool contains
// the variables referenced by the specified references, positive
// (those that enable analyzers for some root package, after textual
// negation) and negative, subject to the checks below.
//
// The package of each positive reference must load. A reference
// whose package does not load is reported at each declaration that
// uses it, and dropped. (Whether the package declares the variable
// is discovered only when the tool is compiled; see
// AnalysisToolSource.)
//
// A negated variable is linked only if its package is already in the
// import closure of the packages of the positive references, since
// otherwise there is nothing for the negation to match. A negation
// that is not linked has no effect: its package is neither loaded nor
// checked, so a misspelled one goes unreported.
//
// A disable by name is not linked, and needs no checks.
//
// It records the problems of the offending references (see
// VetRef.Problems).
//
// The package's imports are loaded without regard to the rule for
// internal packages, like the generated testmain: the tool must
// import analyzers (and negated variables) from internal packages of
// the main module and its dependencies, and the driver itself is an
// internal package of the standard library.
func AnalysisToolPackage(ld *modload.Loader, ctx context.Context, opts PackageOpts, refs []*VetRef) (pmain *Package, src []byte)

// AnalysisToolSource returns the source of the main package of an
// analysis tool that links the specified variables. The source must
// be saved as analysistool.go.
//
// The entry of each variable is preceded by a //line directive giving
// the position of the specified reference to it (in practice, its
// first, so an enable if there is one), so that the compiler reports
// a problem with the reference, such as a missing variable, at its
// declaration in a go.vet file. (Other references to the variable go
// unreported until the first is fixed.)
//
// If the package of a reference fails to compile, the compiler reports
// its errors, but nothing reports the reference.
func AnalysisToolSource(vars map[vetfile.Var]*VetRef) []byte
