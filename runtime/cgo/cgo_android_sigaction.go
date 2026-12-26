// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.runtimecgopurego && android && (386 || amd64 || arm64) && !(msan || asan || tsan)

package cgo
