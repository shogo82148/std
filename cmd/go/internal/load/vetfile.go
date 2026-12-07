// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package load

// AnalyzersFor returns the references that apply to root package p,
// after textual negation.
//
// A root package is a test variant "P [P.test]", an external test
// package "P_test", or a package without tests.
//
// References with errors are discarded; problems are reported as a
// side effect as they are discovered (see [readVetFile]).
//
// The result contains a mix of positive (enable) and negative
// (disable) references. Positive references are ordered by decreasing
// specificity. Order is immaterial for negations since a negation
// prevails over every positive reference, however specific.
//
// Negations of whole variables have already been applied textually,
// removing the positive references they match. All negations must be
// applied again, after positive references by Analyzer index have
// been resolved and the analyzers names and aliasing are known.
//
// The "." and "./..." declarations of p's directory and its ancestors
// (up to the root of its module) apply if p belongs to a module (main
// or not) or the standard library. The "importers" declarations of
// p's transitive imports apply if p belongs to a module or the
// standard library; otherwise only those of the standard library
// apply.
//
// If vetFlag is non-nil, it is the reference of an explicit -vet flag
// (see [VetSuiteRef]), which overrides the standard library's
// configuration of the vet checks (see [vetFlagOverrides]), and
// applies to every root package, least specifically.
//
// All calls must precede [AnalysisToolPackage], which consults the
// negations they matched (see [VetRef.Matched]).
//
// Not safe for concurrent use.
func AnalyzersFor(p *Package, vetFlag *VetRef) []*VetRef
