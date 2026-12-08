// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package reflect

import (
	"github.com/shogo82148/std/internal/abi"
	"github.com/shogo82148/std/iter"
	"github.com/shogo82148/std/unsafe"
)

// ValueはGo言語の値に対する反射インターフェースです。
//
// すべてのメソッドがすべての種類の値に適用されるわけではありません。制限事項がある場合は、各メソッドのドキュメントに記載されています。
// kind-specificメソッドを呼び出す前に、値の種類を特定するためにKindメソッドを使用してください。型に適切でないメソッドを呼び出すと、ランタイムパニックが発生します。
//
// ゼロ値は何も表していません。
// その [Value.IsValid] メソッドはfalseを返し、Kindメソッドは [Invalid] を返し、Stringメソッドは"<invalid Value>"を返し、他のすべてのメソッドはパニックを引き起こします。
// ほとんどの関数やメソッドは無効な値を返さないでしょう。
// もし返す場合は、そのドキュメントに条件が明示されています。
//
// Valueは、基礎となるGoの値が同等の直接操作で並行に使用できる場合、複数のゴルーチンで同時に使用することができます。
//
// 2つのValueを比較するには、Interfaceメソッドの結果を比較してください。
// ==を使用して2つのValueを比較すると、それらが表す基礎となる値を比較しません。
type Value struct {

	// typ_はValueによって表される値の型を保持します。
	// vのエスケープを避けるために、typメソッドを使用してアクセスしてください。
	typ_ *abi.Type

	// ポインター値のデータまたは、flagIndirが設定されている場合はデータへのポインター。
	// flagIndirが設定されているか、typ.pointers()が true の場合に有効です。
	ptr unsafe.Pointer

	// flagは値に関するメタデータを保持しています。
	//
	// 最下位の5ビットは値の種類（typ.Kind()と同じ）を示します。
	//
	// 次のビットはフラグビットです：
	//	- flagStickyRO：エクスポートされていない、埋め込まれていないフィールドから取得されたため、読み取り専用
	//	- flagEmbedRO：エクスポートされていない埋め込みフィールドから取得されたため、読み取り専用
	//	- flagIndir：valはデータへのポインターを保持しています
	//	- flagAddr：v.CanAddrがtrue（flagIndirとptrが非nilであることを意味します）
	//	- flagMethod：vはメソッドの値です。
	// !typ.IsDirectIface()の場合、codeはflagIndirが設定されていると想定することができます。
	// flag.kind() != Funcの場合、codeはflagMethodが未設定であると想定することができます。
	flag
}

// ValueErrorは、Valueメソッドがサポートされていない [Value] に対してValueメソッドが呼び出された場合に発生します。このような場合は、各メソッドの説明に記載されています。
type ValueError struct {
	Method string
	Kind   Kind
}

func (e *ValueError) Error() string

// Addrはvのアドレスを表すポインター値を返します。
// vがアドレス可能でない場合にはパニックを引き起こします。
// アドレス可能な値かどうかは [Value.CanAddr] で確認できます。
// Addrは通常、構造体のフィールドやスライスの要素に対して
// ポインターレシーバーを必要とするメソッドを呼び出すために
// ポインターを取得するために使用されます。
func (v Value) Addr() Value

// Boolはvの基礎となる値を返します。
// vの種類が [Bool] でない場合、パニックを引き起こします。
func (v Value) Bool() bool

// Bytesはvの基礎となる値を返します。
// vの基礎となる値がバイトのスライスまたはアドレスのつけられたバイトの配列でない場合、パニックを引き起こします。
func (v Value) Bytes() []byte

// CanAddr は、値のアドレスを [Value.Addr] で取得できるかどうかを報告します。
// このような値はアドレス可能 (addressable) と呼ばれます。値がアドレス可能であるとは、
// スライスの要素、アドレス可能な配列の要素、アドレス可能な構造体のフィールド、
// またはポインターの参照結果である場合を指します。
// インターフェースの基礎となる値はアドレス可能ではなく、
// マップのキーや値もアドレス可能ではありません。
//
// CanAddr が false を返す場合、次のメソッドを呼び出すとパニックを引き起こします。
//   - [Value.Addr]、[Value.UnsafeAddr]、[Value.Grow]
//   - [Value.Set] および関連するメソッド（[Value.CanSet] を参照）
//   - v が配列の場合の [Value.Bytes]、[Value.Slice]、[Value.Slice3]
func (v Value) CanAddr() bool

// CanSet は v の値を変更できるかどうかを報告します。
// [Value] はアドレス可能であり、エクスポートされていない構造体フィールドの使用では
// 取得されていない場合にのみ変更できます。
// CanSet が false を返す場合、[Value.Set] や任意の型固有のセッター（例: [Value.SetBool]、[Value.SetInt]）を呼び出すとパニックを引き起こします。
// [Value.Grow] を呼び出した場合もパニックを引き起こします。
func (v Value) CanSet() bool

// Callは、入力引数inを使って関数vを呼び出します。
// たとえば len(in) == 3 の場合、v.Call(in) は Go の呼び出し v(in[0], in[1], in[2]) を表します。
// vのKindが [Func] でない場合、Callはパニックを引き起こします。
// 戻り値として、出力結果をValueのスライスで返します。
// Goと同様に、各入力引数は対応する関数入力パラメーターの型に
// 代入可能でなければなりません。
// vが可変長引数関数の場合、Callは可変長引数用のスライス引数を
// 対応する値をコピーして自動的に作成します。
// エクスポートされていない構造体フィールドへのアクセスから取得されたValueの場合はパニックを引き起こします。
func (v Value) Call(in []Value) []Value

// CallSliceは、入力引数inを使って可変長引数関数vを呼び出し、
// in[len(in)-1] のスライスを v の最後の可変長引数に割り当てます。
// たとえば len(in) == 3 の場合、v.CallSlice(in) は Go の呼び出し v(in[0], in[1], in[2]...) を表します。
// vのKindが [Func] でない場合、またはvが可変長引数関数でない場合、CallSliceはパニックを引き起こします。
// 戻り値として、出力結果をValueのスライスで返します。
// Goと同様に、各入力引数は対応する関数入力パラメーターの型に
// 代入可能でなければなりません。
// エクスポートされていない構造体フィールドへのアクセスから取得されたValueの場合はパニックを引き起こします。
func (v Value) CallSlice(in []Value) []Value

// Cap は v の容量を返します。
// v の Kind が [Array] 、 [Chan] 、 [Slice] 、または [Array] のポインターでない場合、パニックを引き起こします。
func (v Value) Cap() int

// Closeはチャネルvを閉じます。
// vの種類が [Chan] でない場合はパニックを引き起こします。
func (v Value) Close()

// CanComplexは [Value.Complex] をパニックを引き起こさずに使用できるかどうかを報告します。
func (v Value) CanComplex() bool

// Complexはvの基礎となる値、つまりcomplex128を返します。
// vのKindが [Complex64] または [Complex128] でない場合、パニックを引き起こします。
func (v Value) Complex() complex128

// Elemは、インターフェースvに格納されている値またはvのポインターが指す値を返します。
// vがnilでないポインターの場合、返されるValueはアドレス可能です。
// vがインターフェースの場合、返されるValueはアドレス可能ではありません。
// vのKindが [Interface] または [Pointer] でない場合、パニックを引き起こします。
// vがnilの場合、ゼロのValueを返します。
func (v Value) Elem() Value

// Fieldはvのi番目のフィールドを返します。
// アドレス可能な構造体のフィールド値はアドレス可能です。
// vのKindが [Struct] でない場合や、iが範囲外の場合にはパニックを引き起こします。
func (v Value) Field(i int) Value

// FieldByIndexは、インデックスに対応するネストされたフィールドを返します。
// アドレス可能な構造体のフィールド値はアドレス可能です。
// 評価にはnilポインターを通過する必要があるか、または構造体でないフィールドの場合、パニックを引き起こします。
func (v Value) FieldByIndex(index []int) Value

// FieldByIndexErrは、インデックスに対応するネストしたフィールドを返します。
// アドレス可能な構造体のフィールド値はアドレス可能です。
// 評価によってnilポインターを進める必要がある場合はエラーを返し、
// structではないフィールドを進める必要がある場合はパニックを引き起こします。
func (v Value) FieldByIndexErr(index []int) (Value, error)

// FieldByNameは指定された名前の構造体フィールドを返します。
// フィールドが見つからない場合はゼロ値を返します。
// vのKindが [Struct] でない場合はパニックを引き起こします。
func (v Value) FieldByName(name string) Value

// FieldByNameFuncは、マッチ関数を満たす名前を持つ構造体フィールドを返します。
// vのKindが [Struct] でない場合、パニックを引き起こします。
// フィールドが見つからなかった場合、ゼロの値を返します。
func (v Value) FieldByNameFunc(match func(string) bool) Value

// CanFloat は、 [Value.Float] をパニックを引き起こさずに使用できるかどうかを報告します。
func (v Value) CanFloat() bool

// Floatはvの基礎値をfloat64として返します。
// もしvの種類が [Float32] または [Float64] でない場合、パニックを引き起こします。
func (v Value) Float() float64

// Indexはvのi番目の要素を返します。
// スライスの要素、またはアドレス可能な配列の要素はアドレス可能です。
// vのKindが [Array] 、 [Slice] 、または [String] でない場合、またはiが範囲外の場合はパニックを引き起こします。
func (v Value) Index(i int) Value

// CanIntはIntをパニックを引き起こすことなく使用できるかどうかを報告します。
func (v Value) CanInt() bool

// Intはvの基礎となる値をint64として返します。
// vのKindが [Int] 、 [Int8] 、 [Int16] 、 [Int32] 、または [Int64] でない場合、パニックを引き起こします。
func (v Value) Int() int64

// CanInterfaceは、パニックなしで [Value.Interface] を使用できるかどうかを報告します。
func (v Value) CanInterface() bool

// Interfaceは、vの現在の値をinterface{}として返します。
// これは以下と同等です：
//
//	var i interface{} = (vの基礎となる値)
//
// もしValueがエクスポートされていない構造体フィールドにアクセスして取得された場合はパニックを引き起こします。
func (v Value) Interface() (i any)

// TypeAssertは意味的に以下と同等です：
//
//	v2, ok := v.Interface().(T)
//
// この関数は、上記の型アサーションと同様に、次のような結果を返す場合があることに注意してください。
//
//   - v.Type() == reflect.TypeFor[T]() のときに ok == false
//     例えば、Tとvが両方ともインターフェース型で、v.IsNil() == true の場合です。
//     この場合、v.Interface()はnilのインターフェース値を返し、
//     アサーション .(T) は ok == false で失敗します。
//
//   - v.Type() != reflect.TypeFor[T]() のときに ok == true
//     例えば、Tがインターフェース型で、vがTを実装する具象型の値を保持している場合です。
func TypeAssert[T any](v Value) (T, bool)

// InterfaceDataは未指定のuintptr値のペアを返します。
// vのKindがInterfaceでない場合はパニックを引き起こします。
//
// Goの以前のバージョンでは、この関数はインターフェースの値をuintptrのペアで返していました。
// Go 1.4以降、インターフェースの値の実装はInterfaceDataの定義された使用を除外しています。
//
// Deprecated: インターフェースの値のメモリー表現はInterfaceDataと互換性がありません。
func (v Value) InterfaceData() [2]uintptr

// IsNilは引数vがnilであるかどうかを報告します。引数は
// chan、func、interface、map、pointer、またはsliceの値である必要があります。そうでない場合、IsNilはパニックを引き起こします。注意点として、Go言語での通常のnilとの比較とは常に等しくありません。例えば、vが初期化されていないインターフェース変数iを使用して [ValueOf] を呼び出した場合、i==nilはtrueとなりますが、v.IsNilはvがゼロ値であるためパニックを引き起こします。
func (v Value) IsNil() bool

// IsValidは、vが値を表すかどうかを報告します。
// vがゼロ値の場合はfalseを返します。
// [Value.IsValid] がfalseを返す場合、Stringを除いた他のメソッドはすべてパニックを引き起こします。
// ほとんどの関数やメソッドは無効な値を返しません。
// 無効な値を返す場合、そのドキュメントは明示的に条件を説明します。
func (v Value) IsValid() bool

// IsZeroは、vが自身の型のゼロ値であるかどうかを報告します。
// 引数が無効な場合、パニックを引き起こします。
func (v Value) IsZero() bool

// SetZeroはvをvの型のゼロ値に設定します。
// [Value.CanSet] がfalseを返す場合はパニックを引き起こします。
func (v Value) SetZero()

// KindはvのKindを返します。
// もしvがゼロ値である場合（ [Value.IsValid] がfalseを返す場合）、KindはInvalidを返します。
func (v Value) Kind() Kind

// Lenはvの長さを返します。
// vの種類が [Array] 、 [Chan] 、 [Map] 、 [Slice] 、 [String] 、または [Array] のポインターでない場合、パニックを引き起こします。
func (v Value) Len() int

// Methodはvのi番目のメソッドに対応する関数値を返します。
// 返された関数に対するCallの引数にはレシーバーを含めないでください。返された関数は常にvをレシーバーとして使用します。
// iが範囲外の場合やvがnilインターフェース値の場合、Methodはパニックを引き起こします。
//
// このメソッドを呼び出すと、リンカーはすべてのパッケージのエクスポートされたメソッドを保持します。
// これにより実行ファイルのサイズが大きくなる場合がありますが、実行速度には影響しません。
func (v Value) Method(i int) Value

// NumMethodは値のメソッドセット内のメソッド数を返します。
//
// インターフェース型では、エクスポートされたメソッドと非エクスポートされたメソッドの数を返します。
// インターフェース以外の型では、エクスポートされたメソッドの数を返します。
func (v Value) NumMethod() int

// MethodByNameは、指定された名前のメソッドに対応する関数値を返します。
// 返された関数に対するCallの引数にはレシーバーを含めないでください。返された関数は常にvをレシーバーとして使用します。
// メソッドが見つからなかった場合はゼロ値を返します。
//
// このメソッドを呼び出すと、リンカーはすべてのパッケージのこの名前のメソッドを保持します。
// リンカーが名前を判別できない場合、すべてのエクスポートされたメソッドを保持します。
// これにより実行ファイルのサイズが大きくなる場合がありますが、実行速度には影響しません。
func (v Value) MethodByName(name string) Value

// NumFieldは構造体vのフィールドの数を返します。
// vのKindが [Struct] でない場合は、パニックを引き起こします。
func (v Value) NumField() int

// OverflowComplex は complex128 型の x が v の型で表現できないかどうかを報告します。
// もし v の Kind が [Complex64] または [Complex128] でない場合は、パニックを引き起こします。
func (v Value) OverflowComplex(x complex128) bool

// OverflowFloatは、float64のxがvの型で表現できない場合にtrueを返します。
// vの種類が [Float32] または [Float64] でない場合、パニックを引き起こします。
func (v Value) OverflowFloat(x float64) bool

// OverflowInt は、int64型のxがvの型で表現できない場合にtrueを返します。
// vのKindが [Int] 、 [Int8] 、 [Int16] 、 [Int32] 、または [Int64] でない場合はパニックを引き起こします。
func (v Value) OverflowInt(x int64) bool

// OverflowUintはuint64 xがvの型で表現できないかどうかを報告します。
// vのKindが [Uint] 、 [Uintptr] 、 [Uint8] 、 [Uint16] 、 [Uint32] 、または [Uint64] でない場合は、パニックを引き起こします。
func (v Value) OverflowUint(x uint64) bool

// Pointerはvの値をuintptrとして返します。
// vの種類が [Chan] 、 [Func] 、 [Map] 、 [Pointer] 、 [Slice] 、[String]、または [UnsafePointer] でない場合はパニックを引き起こします。
//
// vのKindが [Func] の場合、返されるポインターは基礎となる
// コードポインターですが、単一の関数を一意に識別するのに
// 必ずしも十分とは限りません。特に、コードポインターが等しい
// 関数であっても、呼び出したときの動作が同一とは限りません。
// 唯一の保証は、結果がゼロになるのは
// vがnilのfunc Valueである場合に限る、ということです。
//
// vの種類が [Slice] の場合、返されるポインターはスライスの最初の要素へのポインターです。
// スライスがnilの場合、返される値は0です。
// スライスが空で非nilの場合、返される値は0でない値です。
//
// vのKindが [String] である場合、返されるポインターは文字列の基礎となるバイトの最初の要素を指します。
//
// 同等の結果を得るには、uintptr(Value.UnsafePointer())を使用することが推奨されます。
func (v Value) Pointer() uintptr

// Recv はチャネル v から値を受信して返します。
// v の Kind が [Chan] でない場合、パニックを引き起こします。
// 受信は値が準備されるまでブロックされます。
// boolean 値 ok は、値 x がチャネル上の送信に対応する場合は true、チャネルが閉じられているために受信したゼロ値の場合は false です。
func (v Value) Recv() (x Value, ok bool)

// Sendはチャネルvにxを送信します。
// vの種類が [Chan] でないか、xの型がvの要素の型と異なる場合、パニックを引き起こします。
// Go言語のように、xの値はチャネルの要素の型に代入可能でなければなりません。
func (v Value) Send(x Value)

// Setはxに値vを割り当てます。
// [Value.CanSet] がfalseを返す場合、パニックを引き起こします。
// Go言語と同様に、xの値はvの型に割り当て可能であり、
// エクスポートされていないフィールドから派生していない必要があります。
func (v Value) Set(x Value)

// SetBoolはvの基礎となる値を設定します。
// vのKindが [Bool] でない場合、または [Value.CanSet] がfalseを返す場合はパニックを引き起こします。
func (v Value) SetBool(x bool)

// SetBytesはvの基礎となる値を設定します。
// vの基礎となる値がバイトのスライスでない場合、または [Value.CanSet] がfalseの場合はパニックを引き起こします。
func (v Value) SetBytes(x []byte)

// SetComplexはvの基礎となる値をxに設定します。
// vのKindが [Complex64] または [Complex128] でない場合、または [Value.CanSet] がfalseの場合はパニックを引き起こします。
func (v Value) SetComplex(x complex128)

// SetFloatはvの基礎となる値をxに設定します。
// vのKindが [Float32] または [Float64] でない場合、または [Value.CanSet] がfalseの場合はパニックを引き起こします。
func (v Value) SetFloat(x float64)

// SetIntはvの基礎となる値をxに設定します。
// vのKindが [Int]、[Int8]、[Int16]、[Int32]、または [Int64] でない場合、または [Value.CanSet] がfalseの場合はパニックを引き起こします。
func (v Value) SetInt(x int64)

// SetLenはvの長さをnに設定します。
// vのKindが [Slice] でない場合、nが負またはスライスの容量を超える場合、または [Value.CanSet] がfalseの場合はパニックを引き起こします。
func (v Value) SetLen(n int)

// SetCapはvの容量をnに設定します。
// vのKindが [Slice] でない場合、nが長さより小さいか容量を超える場合、または [Value.CanSet] がfalseの場合はパニックを引き起こします。
func (v Value) SetCap(n int)

// SetUintはvの基礎となる値をxに設定します。
// vのKindが [Uint]、[Uintptr]、[Uint8]、[Uint16]、[Uint32]、または [Uint64] でない場合、または [Value.CanSet] がfalseの場合はパニックを引き起こします。
func (v Value) SetUint(x uint64)

// SetPointerは [unsafe.Pointer] 型の値vをxに設定します。
// vのKindが [UnsafePointer] でない場合、または [Value.CanSet] がfalseの場合はパニックを引き起こします。
func (v Value) SetPointer(x unsafe.Pointer)

// SetStringはvの基礎となる値をxに設定します。
// vのKindが [String] でない場合、またはCanSet()がfalseの場合はパニックを引き起こします。
func (v Value) SetString(x string)

// Sliceはv[i:j]を返します。
// vのKindが [Array] 、 [Slice] 、または [String] でない場合、またはvがアドレス指定できない配列、またはインデックスが範囲外の場合はパニックを引き起こします。
func (v Value) Slice(i, j int) Value

// Slice3はスライス操作の3つのインデックス形式です：v[i:j:k]を返します。
// もしvの種類が [Array] または [Slice] でない場合、またはvがアドレス不可能な配列である場合、
// もしくはインデックスが範囲外の場合、パニックを引き起こします。
func (v Value) Slice3(i, j, k int) Value

// Stringは、文字列vの基礎となる値を文字列として返します。
// Stringは、GoのStringメソッドの規約による特別なケースです。
// 他のゲッターと異なり、vのKindが [String] でない場合でもパニックを引き起こしません。
// 代わりに、"<T Value>"という形式の文字列を返します。ここで、Tはvの型です。
// fmtパッケージは、Valueを特別扱いします。暗黙的にStringメソッドを呼び出さず、代わりに保持している具体的な値を表示します。
func (v Value) String() string

// TryRecvはチャネルvから値を受信しようとしますが、ブロックしません。
// vのKindが [Chan] でない場合、パニックを引き起こします。
// 受信が値を配信する場合、xは転送された値であり、okはtrueです。
// ブロックすることなく受信を完了できない場合、xはゼロ値であり、okはfalseです。
// チャネルが閉じられている場合、xはチャネルの要素型のゼロ値であり、okはfalseです。
func (v Value) TryRecv() (x Value, ok bool)

// TrySend はチャネル v に x を送信しようと試みますが、ブロックしません。
// v の種類が [Chan] でない場合は、パニックを引き起こします。
// 値が送信されたかどうかを報告します。
// Go のように、x の値はチャネルの要素型に割り当て可能である必要があります。
func (v Value) TrySend(x Value) bool

// Typeはvの型を返します。
func (v Value) Type() Type

// CanUintは、パニックを引き起こさずに [Value.Uint] を使用できるかどうかを報告します。
func (v Value) CanUint() bool

// Uintはvの基礎値をuint64として返します。
// vのKindが [Uint] 、 [Uintptr] 、 [Uint8] 、 [Uint16] 、 [Uint32] 、または [Uint64] でない場合にはパニックを引き起こします。
func (v Value) Uint() uint64

// UnsafeAddrはvのデータへのポインターを、uintptrとして返します。
// vがアドレス可能でない場合、パニックを引き起こします。
//
// 同等の結果を得るためには、uintptr(Value.Addr().UnsafePointer())を使用することが推奨されます。
func (v Value) UnsafeAddr() uintptr

// UnsafePointerはvの値を [unsafe.Pointer] として返します。
// vのKindが [Chan] 、 [Func] 、 [Map] 、 [Pointer] 、 [Slice] 、[String]、または [UnsafePointer] でない場合はパニックを引き起こします。
//
// vのKindが [Func] の場合、返されるポインターは基礎となるコードポインターですが、必ずしも単一の関数を一意に識別するためのものではありません。
// 唯一の保証は、vがnil func Valueである場合にのみ結果がゼロであることです。
//
// vのKindが [Slice] の場合、返されるポインターはスライスの最初の要素へのポインターです。スライスがnilの場合、返される値もnilです。
// スライスが空であるが非nilの場合、返される値は非nilです。
//
// vのKindが [String] である場合、返されるポインターは文字列の基礎となるバイトの最初の要素を指します。
func (v Value) UnsafePointer() unsafe.Pointer

// Fieldsはvの各 [StructField] をその [Value] と共に反復処理するイテレーターを返します。
//
// シーケンスは [0, NumField()) の範囲内の各インデックスiに対して
// [Value.Field] を連続して呼び出すことと同等です。
//
// vのKindがStructでない場合はパニックを引き起こします。
func (v Value) Fields() iter.Seq2[StructField, Value]

// Methodsはvの各 [Method] を対応するメソッド [Value] と共に反復処理するイテレーターを返します。
// これはvがレシーバーとしてバインドされた関数です。そのため、
// レシーバーは [Value.Call] の引数に含めるべきではありません。
//
// シーケンスは [0, NumMethod()) の範囲内の各インデックスiに対して
// [Value.Method] を連続して呼び出すことと同等です。
//
// vがnilインターフェース値の場合、Methodsはパニックを引き起こします。
//
// このメソッドを呼び出すと、リンカーはすべてのパッケージのエクスポートされたメソッドを保持します。
// これにより実行ファイルのバイナリーサイズが大きくなる可能性がありますが、実行時間には影響しません。
func (v Value) Methods() iter.Seq2[Method, Value]

// StringHeaderは文字列のランタイム表現です。
// 安全かつ可搬性が保証されておらず、将来のリリースで表現が変わる可能性があります。
// さらに、Dataフィールドだけではデータがガベージコレクションされないことは保証できないため、プログラムは基礎データへの正しい型付きポインターを別途保持する必要があります。
//
// Deprecated: 代わりにunsafe.Stringまたはunsafe.StringDataを使用してください。
type StringHeader struct {
	Data uintptr
	Len  int
}

// SliceHeaderはスライスのランタイム表現です。
// これは安全でも可搬性がありませんし、将来のバージョンで変更されるかもしれません。
// さらに、Dataフィールドだけではデータがガベージコレクトされないことを保証できないため、
// プログラムは基礎データへの正しい型のポインターを別に保持する必要があります。
//
// 廃止予定: 代わりにunsafe.Sliceまたはunsafe.SliceDataを使用してください。
type SliceHeader struct {
	Data uintptr
	Len  int
	Cap  int
}

// Growは、必要に応じてスライスの容量を増やし、さらにn個の要素のための
// 領域を保証します。Grow(n)の後、少なくともn個の要素を追加の割り当てなしに
// スライスに追加できます。
//
// vのKindが [Slice] でない場合、nが負であるかメモリーを割り当てるには大きすぎる場合、
// または [Value.CanSet] がfalseを返す場合はパニックを引き起こします。
func (v Value) Grow(n int)

// Clearメソッドは、マップの内容をクリアするか、スライスの内容をゼロにします。
//
// もしvのKindが [Map] または [Slice] でない場合、パニックを引き起こします。
func (v Value) Clear()

// Appendは値xをスライスsに追加し、結果のスライスを返します。
// Goのように、各xの値はスライスの要素の型に割り当て可能でなければなりません。
func Append(s Value, x ...Value) Value

// AppendSliceは、スライスtをスライスsに追加し、結果のスライスを返します。
// スライスsとtは同じ要素の型でなければなりません。
func AppendSlice(s, t Value) Value

// Copyはsrcの内容をdstにコピーします。dstが埋まるかsrcが尽きるまでコピーします。
// コピーした要素数を返します。
// dstとsrcはそれぞれ [Slice] または [Array] のKindでなければならず、
// dstとsrcは同じ要素型でなければなりません。
// dstが [Array] の場合、[Value.CanSet] がfalseを返すとパニックを引き起こします。
//
// 特別な場合として、dstの要素の種類がUint8である場合、srcの種類はStringであることができます。
func Copy(dst, src Value) int

// SelectDirはセレクト文の通信方向を表します。
type SelectDir int

const (
	_ SelectDir = iota
	SelectSend
	SelectRecv
	SelectDefault
)

// SelectCaseは、select操作内の1つのcaseを表します。
// caseの種類は、Dir（通信の方向）に依存します。
//
// もしDirがSelectDefaultである場合、caseはデフォルトのcaseを表します。
// ChanとSendはゼロ値でなければなりません。
//
// もしDirがSelectSendである場合、caseは送信操作を表します。
// 通常、Chanの基礎となる値はチャネルであり、Sendの基礎となる値はチャネルの要素型に代入可能でなければなりません。
// 特別な場合として、もしChanがゼロ値である場合、そのcaseは無視され、フィールドのSendも無視され、ゼロ値またはゼロ値でないどちらでもかまいません。
//
// もしDirが [SelectRecv] である場合、caseは受信操作を表します。
// 通常、Chanの基礎となる値はチャネルであり、Sendはゼロ値でなければなりません。
// もしChanがゼロ値である場合、そのcaseは無視されますが、Sendはゼロ値でなければなりません。
// 受信操作が選択されると、受信された値はSelectによって返されます。
type SelectCase struct {
	Dir  SelectDir
	Chan Value
	Send Value
}

// Selectは、ケースのリストによって説明されるselect操作を実行します。
// Goのselect文と同様に、少なくとも1つのケースが進行できるまでブロックされ、一様な擬似乱数選択を行い、
// その後、選択されたケースを実行します。選択されたケースのインデックスを返し、
// もしケースが受信操作である場合は、受信した値と、その値がチャネルに送信された値と対応するかどうかを示す
// 真偽値を返します（チャネルがクローズされたためにゼロ値が受信された場合とは異なります）。
// Selectは最大65536のケースをサポートしています。
func Select(cases []SelectCase) (chosen int, recv Value, recvOK bool)

// MakeSliceは指定したスライスの型、長さ、容量の新しいゼロ初期化されたスライス値を作成します。
func MakeSlice(typ Type, len, cap int) Value

// SliceAtは、基礎となるデータがpで始まり、長さと容量がnと等しいスライスを表す [Value] を返します。
//
// これは [unsafe.Slice] のようなものです。
func SliceAt(typ Type, p unsafe.Pointer, n int) Value

// MakeChanは指定された型とバッファーサイズで新しいチャネルを作成します。
func MakeChan(typ Type, buffer int) Value

// MakeMapは指定された型の新しいマップを作成します。
func MakeMap(typ Type) Value

// MakeMapWithSizeは、指定された型とおおよそのn個の要素のための初期空間を持つ新しいマップを作成します。
func MakeMapWithSize(typ Type, n int) Value

// Indirectは、vが指す値を返します。
// vがnilポインターの場合、Indirectはゼロ値を返します。
// vがポインターでない場合、Indirectはvを返します。
func Indirect(v Value) Value

// ValueOfはインターフェースiに格納された具体的な値で初期化された新しいValueを返します。ValueOf(nil)はゼロのValueを返します。
func ValueOf(i any) Value

// Zeroは指定された型のゼロ値を表すValueを返します。
// 結果はValue構造体のゼロ値とは異なり、値が存在しないことを表します。
// 例えば、Zero(TypeOf(42))はKindが [Int] で値が0のValueを返します。
// 返された値はアドレスを取ることも変更することもできません。
func Zero(typ Type) Value

// Newは指定された型の新しいゼロ値へのポインターを表すValueを返します。
// つまり、返されたValueのTypeは [PointerTo](typ)です。
func New(typ Type) Value

// NewAtは、pを指し示すポインターを使用して、指定された型の値へのポインターを表すValueを返します。
func NewAt(typ Type, p unsafe.Pointer) Value

// Convert は値 v を型 t に変換した値を返します。
// もし通常の Go の変換ルールによって値 v を型 t に変換することができない場合、または、v を型 t に変換する際にパニックを引き起こす場合、Convert はパニックを引き起こします。
func (v Value) Convert(t Type) Value

// CanConvertは、値vが型tに変換可能かどうかを報告します。
// v.CanConvert(t)がtrueを返す場合、v.Convert(t)はパニックを引き起こしません。
func (v Value) CanConvert(t Type) bool

// Comparableは値vが比較可能かどうかを報告します。
// もしvの型がインターフェースである場合、これは動的な型をチェックします。
// もしこれがtrueを報告する場合、v.Interface() == x はどんなxに対してもパニックを引き起こしませんし、
// v.Equal(u) もどんなValue uに対してもパニックを引き起こしません。
func (v Value) Comparable() bool

// Equalは、vがuと等しい場合にtrueを返します。
// 2つの無効な値に対して、Equalはtrueを返します。
// インターフェース値の場合、Equalはインターフェース内の値を比較します。
// それ以外の場合、値の型が異なる場合はfalseを返します。
// また、配列や構造体の場合、Equalは順番に各要素を比較し、
// 等しくない要素が見つかった場合にfalseを返します。
// すべての比較中、同じ型の値が比較され、その型が比較できない場合、Equalはパニックを引き起こします。
func (v Value) Equal(u Value) bool
