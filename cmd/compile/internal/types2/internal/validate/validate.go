// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package validate validates type-checked packages.
package validate

import (
	"github.com/shogo82148/std/cmd/compile/internal/types2"
)

// Violation describes a single type-checker invariant violation.
type Violation struct {
	ID  string
	Err error
}

// CheckInvariants verifies structural well-formedness and consistency of
// a type-checked package and its recorded type information:
//  1. No Object has a nil Type().
//  2. Every *Func object dynamically has a *Signature type.
//  3. No compound type component (Pointer.Elem, Slice.Elem, Array.Elem,
//     Map.Key, Map.Elem, Chan.Elem, Struct.Field, Tuple.At, Interface.Method,
//     Interface.EmbeddedType, TypeParam.Constraint, Union.Term) is nil
//     (empty Signature.Params and Results are canonically nil *Tuples).
//  4. Accessor methods (Underlying, Rhs, Constraint, Unalias) never panic.
//  5. Typ[Invalid] is never published for typed objects (*Var, *Const, *TypeName,
//     *Func) or non-builtin expression types unless the package reported an error.
//     (Non-typed objects like *PkgName, *Builtin, and *Label, and built-in
//     expressions, have Typ[Invalid] by specification).
func CheckInvariants(pkg *types2.Package, info *types2.Info, hasErrors bool) []Violation
