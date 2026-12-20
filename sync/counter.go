// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sync

// Counter は、int64、uint64、float64 の値を並行して加算できるアキュムレータです。
//
// Counter は、頻繁な並行書き込みと、まれな読み取りに特化しています。
// 書き込みが読み取りより多く、近似的な（同期されていない）読み取りで
// 問題ない場合は、[sync/atomic] の値や [Mutex] で保護された値よりも
// Counter を使うことを推奨します。
//
// Counter への加算のコストは、保護されていないグローバルカウンターへの加算の
// 約 5 〜 10 倍、競合のない [sync/atomic] カウンターへの加算の約 2 倍ですが、
// 並行安全であり、Counter に加算する goroutine の数にかかわらず
// コストは変わりません。Value は、最悪の場合 GOMAXPROCS に比例する時間がかかりますが、
// Counter に加算した goroutine が少ない場合はより効率的になることがあります。
//
// Counter のゼロ値は値 0 を持ち、そのまま使用できます。
// Counter は、最初の使用後にコピーしてはいけません。
type Counter[T ~float64 | ~int64 | ~uint64] struct {
	cache stripe
}

// Add は、カウンターに delta を加算します。
//
// [the Go memory model] の用語で言えば、Add は、他の goroutine での
// Add や [Counter.Value] の呼び出しより前に同期されません (NOT synchronized before)。
// 呼び出し側は、カウンター以外のメモリへの変更を公開したり、
// そのアクセスを同期したりするために、Add をメモリバリアや同期プリミティブとして
// 当てにしてはいけません。
//
// 整数型の場合、オーバーフローは Go 言語仕様の [integer overflow] と同様に
// ラップアラウンドします。
//
// 浮動小数点型の場合、加算は任意の順序で累積されるため、
// 丸めやオーバーフローが逐次的な加算とは異なることがあります。
//
// [the Go memory model]: https://go.dev/ref/mem
// [integer overflow]: https://go.dev/ref/spec#Integer_overflow
func (c *Counter[T]) Add(delta T)

// Value は、カウンターに加算された値の合計を返します。
//
// Value と [Counter.Add] は、並行して呼び出すことができます。
//
// [the Go memory model] の用語で言えば、[Counter.Add] は Value より前に
// 同期されません (NOT synchronized before)。言い換えると、Value は
// 並行する [Counter.Add] 呼び出しの任意の部分集合を観測します。
// 非形式的には、Value はすべての [Counter.Add] 呼び出しの近似的な合計だけを返します。
//
// Value は、他の手段によって Value より前に同期されたすべての Add 呼び出しを
// 観測します。したがって、呼び出し側が Add と Value の間で独自に同期を行えば、
// 正確な合計を得られます。
// ただし、float64 の Counter では、丸めやオーバーフローにより、
// 値が逐次的な加算と異なることがあります。
//
// Value は GOMAXPROCS に比例する時間がかかります。
//
// [the Go memory model]: https://go.dev/ref/mem
func (c *Counter[T]) Value() T
