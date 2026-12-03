// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin

package contraire

// RunWorker executes a shard of trials sequentially.
func RunWorker(trials int, cfgPath, outPath, lockPath string, std bool) error
