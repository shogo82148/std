// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package contraire

// Config defines the set of probabilities that Contraire will use while
// generating an AST.
type Config struct {
	// Limits the maximum depth of type expressions. This is crucial for
	// type expressions with a >1 branching factor to prevent infinite
	// recursion (probabilistically).
	TypeExprMaxDepth int

	ConstDeclMaxCount int
	TypeDeclMaxCount  int

	// Binary outcomes, each <= 100.
	PTypeIsAlias int

	// Each group below must sum to 100.
	PConstName         int
	PConstLtrl         int
	PConstUnsafeSizeof int

	PTypeName int
	PTypeLtrl int

	PTypeMap     int
	PTypeBasic   int
	PTypeArray   int
	PTypeSlice   int
	PTypePointer int
}
