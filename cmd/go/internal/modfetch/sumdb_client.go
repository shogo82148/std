// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cmd_go_bootstrap

// golang.org/x/mod/sumdb/client.go（および cache.go）の逐語的なコピーです。
// ただし、Go 1.26 が src/cmd/vendor を変更せずに ML-DSA-44 の sumdb 署名を
// 検証できるように、note.NewVerifier を newNoteVerifier に置き換えています。

package modfetch
