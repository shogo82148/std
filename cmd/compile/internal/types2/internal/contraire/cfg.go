// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package contraire

// Config は、Contraire が AST を生成する際に使用する確率の集合を定義します。
type Config struct {
	// 型式の最大の深さを制限します。分岐係数が 1 より大きい型式で、
	// （確率的に）無限再帰を防ぐために不可欠です。
	TypeExprMaxDepth int

	ConstDeclMaxCount int
	TypeDeclMaxCount  int

	// 二値の結果。それぞれ 100 以下です。
	PTypeIsAlias int

	// 以下の各グループは、合計が 100 でなければなりません。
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
