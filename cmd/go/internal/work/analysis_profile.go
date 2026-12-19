// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package work

import (
	"github.com/shogo82148/std/io"
)

// PrintAnalysisProfile は、go test の解析のプロファイルを出力します。
// 最初にアナライザー名の表（プランナーから得られる静的な情報）を出力し、
// 続いて dir 内の統計ファイル（go test -debug-vetprofile の
// 解析ツールプロセスが書き込んだもの）のサマリーを出力します。
func (b *Builder) PrintAnalysisProfile(w io.Writer, dir string) error
