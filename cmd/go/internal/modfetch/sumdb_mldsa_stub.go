// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cmd_go_bootstrap && fips140v1.0

// GOFIPS140=v1.0.0 stub counterpart to sumdb_mldsa.go, where
// crypto/internal/fips140/mldsa is unavailable.
//
// Adapted from golang.org/x/mod/sumdb/note/mldsa_stub.go (delegating directly
// to vendored note.NewVerifier/note.NewSigner, which reject ML-DSA-44 keys)
// and Go 1.27's crypto/mldsa/mldsa_fips140v1.0.go (stubbing key types and
// generateMLDSA44Key with errMLDSAUnavailable so fetch_test.go compiles).

package modfetch
