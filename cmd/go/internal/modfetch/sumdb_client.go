// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cmd_go_bootstrap

// Verbatim copy of golang.org/x/mod/sumdb/client.go (and cache.go) with
// note.NewVerifier replaced by newNoteVerifier so Go 1.26 can verify ML-DSA-44
// sumdb signatures without modifying src/cmd/vendor.

package modfetch
