// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package vetfile defines the syntax of go.vet files, whose
// directives enable analyzers in go test (GOEXPERIMENT=vetfiles), and
// the directory structure that determines the packages to which they
// apply. See ../load/vetfile.go for the resolution of the
// declarations that apply to a package.
//
// The [File] type and [Parse] function depend on nothing else in the
// go command so that they may eventually move to the [modfile] package.
package vetfile

import (
	"github.com/shogo82148/std/iter"

	"golang.org/x/mod/modfile"
)

// Name is the base name of all go.vet files, which hold the analysis
// declarations of its directory (which need not contain a Go package).
const Name = "go.vet"

// A File is the parsed form of a go.vet file.
type File struct {
	Filename string
	Decls    []*Decl
}

// A Decl is a declaration in a go.vet file such as:
//
//	enable ./... example.com/db/check.Query
//
// Each declaration is of the form:
//
//	VERB SCOPE REF
//
// where:
//
//   - VERB is "enable" or "disable";
//   - SCOPE is ".", "./...", or "importers" (not for disable), or
//     "global" (not for disable, and only in GOROOT/src/go.vet); and
//   - REF is "pkg.Var", "pkg.Var[*]", or "pkg.Var[A,B,...]".
//
// A disable declaration may instead name analyzers by their
// Analyzer.Name, as a quoted string (e.g. `disable . "printf"`);
// since names are not unique, this disables every analyzer of that
// name. (An unquoted operand is always a reference, so a reference
// that lacks its package path is an error, not a disable by name.)
//
// Declarations may also be grouped in blocks, as in go.mod:
//
//	enable (
//		./...     example.com/check.Housekeeping
//		importers example.com/check.Query
//	)
type Decl struct {
	Enable  bool
	Scope   string
	Var     Var
	Members []string
	Name    string

	File   *File
	Pos    modfile.Position
	Syntax *modfile.Line
}

// Filename returns the name of the declaring file, or "" for a
// synthesized declaration.
func (decl *Decl) Filename() string

// Position returns the position of the declaration as "file:line:col",
// or "" for a synthesized declaration.
func (decl *Decl) Position() string

// Verb returns "enable" or "disable".
func (decl *Decl) Verb() string

// Ref returns the reference as written, e.g. "pkgpath.Var[A,B]", or
// the quoted analyzer name of a disable by name.
func (decl *Decl) Ref() string

func (decl *Decl) String() string

// A Var identifies an exported analyzer or suite variable,
// pkgpath.Name, referenced by a declaration.
type Var struct {
	PkgPath string
	Name    string
}

func (v Var) String() string

// Read reads the go.vet file in directory dir, whose import path is
// dirPath, and which belongs to the standard library if std (see
// [InStd]), and returns it parsed and validated.
//
// If the file cannot be read, the error is that of the file system;
// if there is no file, it satisfies errors.Is(err, fs.ErrNotExist).
// If the file is invalid, the error is a [modfile.ErrorList]
// (see [Parse]), and there is no File.
//
// The result is cached by dir (since the file of a directory applies
// to every package beneath it) so all callers must agree on the dirPath
// and std values for a given dir.
//
// The file's display name is shortened by [base.ShortPath].
//
// Callers must not mutate the File.
func Read(dir, dirPath string, std bool) (*File, error)

// Parse parses a go.vet file.
//
// Lexical structure follows go.mod files. Spaces are not significant:
// "pkg.Var [A, B] " equals "pkg.Var[A,B]". See [Decl] for declaration
// syntax.
//
// As with [modfile.Parse], any error is fatal: if the file is not
// valid, Parse returns no File, and an error, a [modfile.ErrorList],
// that reports every problem found.
//
// TODO(adonovan): move to golang.org/x/mod/modfile.ParseVet.
// Also, improve fidelity of start/end x line/column reporting.
func Parse(filename string, data []byte) (*File, error)

// EnclosingDirs returns the sequence of (dir, import path) pairs for
// successively enclosing directories, starting with (pkgdir, pkgPath),
// that may hold a go.vet file whose "." or "./..." declarations could
// apply to the specified package. (A "." declaration applies only in
// pkgdir itself.)
//
// The sequence ends at the root of the package's module, whose path is
// modPath; for a package in GOROOT, the root is GOROOT/src/cmd (path
// "cmd") or GOROOT/src (path ""). It ends early at a directory that
// ./... would not cross: a vendor or testdata directory, or one whose
// name begins with "." or "_". It is empty for a package in no module.
//
// For example, for package example.com/m/a/b in directory /home/u/m/a/b
// of module example.com/m, the sequence is:
//
//	/home/u/m/a/b  example.com/m/a/b
//	/home/u/m/a    example.com/m/a
//	/home/u/m      example.com/m
//
// Had a been named testdata, the sequence would end at /home/u/m/a.
func EnclosingDirs(pkgdir, pkgPath, modPath string) iter.Seq2[string, string]

// InStd reports whether the package in pkgdir, whose import path is
// pkgPath, belongs to the standard library (std or cmd): its path is
// that of a standard package and it is in GOROOT/src. (The module
// loader's test, loadPkg.inStd, is the same.) So a main module whose
// path happens to lack a dot does not belong to it; nor, when cmd is
// the main module, do the packages vendored into GOROOT/src/cmd/vendor,
// whose paths are then those of their modules.
//
// This is a property of a package, and so of its tree: the go.vet
// files of a package's directory and its ancestors (see
// [EnclosingDirs]) belong to the standard library if the package does.
func InStd(pkgdir, pkgPath string) bool

// Visible reports whether the package whose import path is
// pkgPath is visible, by the rule for internal packages, from the
// directory whose import path is from. fromStd reports whether that
// directory belongs to the standard library (see [InStd]), whose
// top-level internal packages are visible throughout the standard
// library.
//
// A reference in a go.vet file must be visible from the file's
// directory. (An "importers" declaration applies to every importer,
// even one from which its analyzer is not visible; such an importer
// can disable the analyzer by name.)
//
// (The logic is that of load.disallowInternal, which applies to
// imports, specialized to import paths.)
//
// TODO(adonovan): move load.findInternal into this package (or str)
// so that disallowInternal and Visible share it.
func Visible(from string, fromStd bool, pkgPath string) bool
