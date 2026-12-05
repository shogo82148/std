// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cmd_go_bootstrap && !fips140v1.0

// ML-DSA-44 note signing and verification for Go 1.26, where crypto/mldsa is
// not yet a public package and golang.org/x/mod/sumdb/note cannot import
// crypto/internal/fips140/mldsa.
//
// The key-parsing wrappers (newNoteVerifier, newNoteSigner, and helpers) are
// adapted from golang.org/x/mod/sumdb/note/note.go to handle algMLDSA44 while
// delegating other algorithms to the vendored note package.
//
// The ML-DSA-44 signing, verification, and checkpoint formatting code below
// (starting at mldsa44Verify) is copied verbatim from
// golang.org/x/mod/sumdb/note/mldsa.go (adapted from filippo.io/torchwood
// v0.10.0), with only crypto/mldsa calls renamed to crypto/internal/fips140/mldsa
// and unused test helpers omitted.

package modfetch
