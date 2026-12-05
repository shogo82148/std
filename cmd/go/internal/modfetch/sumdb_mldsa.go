// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cmd_go_bootstrap && !fips140v1.0

// Go 1.26 向けの ML-DSA-44 による note の署名と検証です。Go 1.26 では
// crypto/mldsa がまだ公開パッケージではなく、golang.org/x/mod/sumdb/note が
// crypto/internal/fips140/mldsa をインポートできません。
//
// 鍵のパース用ラッパー（newNoteVerifier、newNoteSigner とヘルパー）は、
// golang.org/x/mod/sumdb/note/note.go を基に、algMLDSA44 を扱うように
// 改変したものです。それ以外のアルゴリズムはベンダリングされた note パッケージに委譲します。
//
// 以下の ML-DSA-44 の署名、検証、チェックポイントの整形を行うコード
// （mldsa44Verify から始まる部分）は、golang.org/x/mod/sumdb/note/mldsa.go
// （filippo.io/torchwood v0.10.0 を基にしたもの）の逐語的なコピーです。
// 変更点は、crypto/mldsa の呼び出しを crypto/internal/fips140/mldsa に
// 置き換え、未使用のテスト用ヘルパーを省いたことだけです。

package modfetch
