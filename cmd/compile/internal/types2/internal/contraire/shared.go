// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package contraire

// Output is the JSON encoding of messages emitted from both workers and the driver.
type Output struct {
	TrialsDone  int
	Next        *ScoredProg
	ParseErrors int
	TypeErrors  int
	Successes   int
	Panic       *ScoredProg
	Crash       *ScoredProg
	Hang        *ScoredProg
	Invariants  map[string]*ScoredProg
}

type ScoredProg struct {
	Source string
	Score  int
}
