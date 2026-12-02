// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.simdstable && (amd64 || arm64 || wasm)

// TODO(go.dev/issue/83549): reflect doesn't yet support calls that pass SIMD
// values as parameters or results on platforms that pass arguments in
// registers, and panics instead. Once it does, these tests should check that
// such calls return the right result on all platforms, rather than that they
// panic.

package reflect_test
