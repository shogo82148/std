// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin

package contraire

import (
	"github.com/shogo82148/std/time"
)

// RunDriver manages workers that generate and type-check programs. It returns a
// summary of the workers' outputs (or an error).
func RunDriver(workerExe, workDir string, trials, workers int, timeout time.Duration, cfg *Config, std bool) (*Output, error)
