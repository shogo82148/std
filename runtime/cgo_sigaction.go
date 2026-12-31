// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// サニタイザーのサポートです。runtime/cgo/sigaction.go を参照してください。
// また、linux/386 で cgo を使用する際に SA_RESTORER フラグをクリアするためにも使用されます。
// issue #75253 を参照してください。

//go:build (linux && (386 || amd64 || arm64 || loong64 || ppc64 || ppc64le || riscv64)) || (freebsd && amd64)

package runtime
