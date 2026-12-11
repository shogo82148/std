// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// validate パッケージは、型チェック済みのパッケージを検証します。
package validate

import (
	"github.com/shogo82148/std/cmd/compile/internal/types2"
)

// Violation は、型チェッカーの不変条件違反を 1 件表します。
type Violation struct {
	ID  string
	Err error
}

// CheckInvariants は、型チェック済みのパッケージと、記録された型情報の
// 構造的な整合性と一貫性を検証します。
//  1. Type() が nil である Object が存在しない。
//  2. すべての *Func オブジェクトが、動的に *Signature 型を持つ。
//  3. 複合型の構成要素（Pointer.Elem、Slice.Elem、Array.Elem、
//     Map.Key、Map.Elem、Chan.Elem、Struct.Field、Tuple.At、Interface.Method、
//     Interface.EmbeddedType、TypeParam.Constraint、Union.Term）が nil でない
//     （空の Signature.Params と Results は、正規形として nil の *Tuple）。
//  4. アクセサーメソッド（Underlying、Rhs、Constraint、Unalias）がパニックしない。
//  5. パッケージがエラーを報告していない限り、型を持つオブジェクト
//     （*Var、*Const、*TypeName、*Func）や組み込みでない式の型に
//     Typ[Invalid] が設定されない。
//     （*PkgName、*Builtin、*Label のような型を持たないオブジェクトと組み込みの式は、
//     仕様上 Typ[Invalid] を持ちます。）
func CheckInvariants(pkg *types2.Package, info *types2.Info, hasErrors bool) []Violation
