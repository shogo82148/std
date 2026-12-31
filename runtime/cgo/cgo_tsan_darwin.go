// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go の race_darwin_*.syso は 2 引数の __tsan_acquire(ThreadState*, void*) を
// エクスポートしており、C TSAN の 1 引数の __tsan_acquire(void*) と衝突するため、
// -race は除外します。
//
//go:build goexperiment.runtimecgopurego && darwin && !race && !msan

package cgo
