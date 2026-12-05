// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cmd_go_bootstrap && fips140v1.0

// sumdb_mldsa.go に対応する GOFIPS140=v1.0.0 用のスタブです。
// この環境では crypto/internal/fips140/mldsa が利用できません。
//
// golang.org/x/mod/sumdb/note/mldsa_stub.go
// （ML-DSA-44 の鍵を拒否する、ベンダリングされた
// note.NewVerifier/note.NewSigner に直接委譲します）と、
// Go 1.27 の crypto/mldsa/mldsa_fips140v1.0.go
// （fetch_test.go がコンパイルできるように、鍵の型と generateMLDSA44Key を
// errMLDSAUnavailable を返すスタブにしたもの）を基に改変したものです。

package modfetch
