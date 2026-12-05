// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// vetfile パッケージは、go test（GOEXPERIMENT=vetfiles）でアナライザーを有効にする
// go.vet ファイルの構文と、それらが適用されるパッケージを決定する
// ディレクトリー構造を定義します。
// パッケージに適用される宣言の解決については ../load/vetfile.go を参照してください。
//
// [File] 型と [Parse] 関数は go コマンドの他の部分に依存しないため、
// 将来的には [modfile] パッケージに移動できます。
package vetfile

import (
	"github.com/shogo82148/std/iter"

	"golang.org/x/mod/modfile"
)

// Name は、すべての go.vet ファイルのベース名です。
// go.vet ファイルは、そのディレクトリー（Go パッケージを含んでいなくてもかまいません）の
// 解析宣言を保持します。
const Name = "go.vet"

// File は、解析済みの go.vet ファイルです。
type File struct {
	Filename string
	Decls    []*Decl
}

// Decl は、go.vet ファイル内の宣言です。例えば次のようなものです。
//
//	enable ./... example.com/db/check.Query
//
// 各宣言は次の形式です。
//
//	VERB SCOPE REF
//
// ここで:
//
//   - VERB は "enable" または "disable" です。
//   - SCOPE は ".", "./...", "importers"（disable では使えません）、または
//     "global"（disable では使えず、GOROOT/src/go.vet でのみ使えます）です。
//   - REF は "pkg.Var", "pkg.Var[*]", "pkg.Var[A,B,...]" のいずれかです。
//
// disable 宣言では、代わりに引用符付き文字列でアナライザーを Analyzer.Name によって
// 指定することもできます（例: `disable . "printf"`）。
// 名前は一意ではないため、その名前のアナライザーはすべて無効になります。
// （引用符なしのオペランドは常に参照として扱われるため、パッケージパスのない参照は
// 名前による disable ではなくエラーになります。）
//
// go.mod と同様に、宣言をブロックにまとめることもできます。
//
//	enable (
//		./...     example.com/check.Housekeeping
//		importers example.com/check.Query
//	)
type Decl struct {
	Enable  bool
	Scope   string
	Var     Var
	Members []string
	Name    string

	File   *File
	Pos    modfile.Position
	Syntax *modfile.Line
}

// Filename は、宣言しているファイルの名前を返します。
// 合成された宣言の場合は "" を返します。
func (decl *Decl) Filename() string

// Position は、宣言の位置を "file:line:col" の形式で返します。
// 合成された宣言の場合は "" を返します。
func (decl *Decl) Position() string

// Verb は "enable" または "disable" を返します。
func (decl *Decl) Verb() string

// Ref は、書かれたとおりの参照（例: "pkgpath.Var[A,B]"）を返します。
// 名前による disable の場合は、引用符付きのアナライザー名を返します。
func (decl *Decl) Ref() string

func (decl *Decl) String() string

// Var は、宣言から参照される、エクスポートされたアナライザーまたは
// スイートの変数 pkgpath.Name を識別します。
type Var struct {
	PkgPath string
	Name    string
}

func (v Var) String() string

// Read は、ディレクトリー dir（インポートパスは dirPath）にある go.vet ファイルを読み込み、
// 解析と検証を行った結果を返します。std は、そのファイルが標準ライブラリに属するかどうか
// （[InStd] を参照）を表します。
//
// ファイルを読み込めない場合、エラーはファイルシステムのエラーです。
// ファイルが存在しない場合、そのエラーは errors.Is(err, fs.ErrNotExist) を満たします。
// ファイルが無効な場合、エラーは [modfile.ErrorList]（[Parse] を参照）となり、
// File は返されません。
//
// ディレクトリーのファイルはその配下のすべてのパッケージに適用されるため、
// 結果は dir ごとにキャッシュされます。
// したがって、すべての呼び出し元は、与えられた dir に対して dirPath と std の値を
// 一致させなければなりません。
//
// ファイルの表示名は [base.ShortPath] によって短縮されます。
//
// 呼び出し元は File を変更してはいけません。
func Read(dir, dirPath string, std bool) (*File, error)

// Parse は go.vet ファイルを解析します。
//
// 字句構造は go.mod ファイルに従います。空白は意味を持ちません。
// "pkg.Var [A, B] " は "pkg.Var[A,B]" と等しくなります。
// 宣言の構文については [Decl] を参照してください。
//
// [modfile.Parse] と同様に、エラーはすべて致命的です。
// ファイルが有効でない場合、Parse は File を返さず、見つかったすべての問題を報告する
// エラー（[modfile.ErrorList]）を返します。
//
// TODO(adonovan): move to golang.org/x/mod/modfile.ParseVet.
// Also, improve fidelity of start/end x line/column reporting.
func Parse(filename string, data []byte) (*File, error)

// EnclosingDirs は、指定されたパッケージに適用される可能性のある "." または "./..." 宣言を
// 含む go.vet ファイルを保持しうる、順次外側に向かうディレクトリーの
// （ディレクトリー, インポートパス）の組のシーケンスを返します。
// シーケンスは (pkgdir, pkgPath) から始まります。
// （"." 宣言は pkgdir 自身にのみ適用されます。）
//
// シーケンスはパッケージのモジュールのルート（そのパスは modPath）で終わります。
// GOROOT 内のパッケージの場合、ルートは GOROOT/src/cmd（パスは "cmd"）または
// GOROOT/src（パスは ""）です。
// ./... が越えないディレクトリー、つまり vendor または testdata ディレクトリー、
// あるいは名前が "." または "_" で始まるディレクトリーで、途中で終わります。
// モジュールに属さないパッケージの場合は空です。
//
// 例えば、モジュール example.com/m のディレクトリー /home/u/m/a/b にある
// パッケージ example.com/m/a/b の場合、シーケンスは次のようになります。
//
//	/home/u/m/a/b  example.com/m/a/b
//	/home/u/m/a    example.com/m/a
//	/home/u/m      example.com/m
//
// a の名前が testdata だった場合、シーケンスは /home/u/m/a で終わります。
func EnclosingDirs(pkgdir, pkgPath, modPath string) iter.Seq2[string, string]

// InStd は、ディレクトリー pkgdir にあるインポートパス pkgPath のパッケージが
// 標準ライブラリ（std または cmd）に属するかどうかを報告します。
// 標準ライブラリに属するのは、そのパスが標準パッケージのパスであり、
// かつ GOROOT/src にある場合です。
// （モジュールローダーのテストである loadPkg.inStd も同じです。）
// したがって、パスにたまたまドットが含まれないメインモジュールは標準ライブラリに属しません。
// また、cmd がメインモジュールの場合、GOROOT/src/cmd/vendor にベンダリングされた
// パッケージも属しません（それらのパスはモジュールのパスになるためです）。
//
// これはパッケージの、したがってそのツリーの性質です。
// パッケージのディレクトリーとその祖先（[EnclosingDirs] を参照）の go.vet ファイルは、
// そのパッケージが標準ライブラリに属する場合に標準ライブラリに属します。
func InStd(pkgdir, pkgPath string) bool

// Visible は、インポートパスが pkgPath のパッケージが、インポートパスが from の
// ディレクトリーから、internal パッケージの規則によって見えるかどうかを報告します。
// fromStd は、そのディレクトリーが標準ライブラリ（[InStd] を参照）に属するかどうかを
// 報告します。標準ライブラリの最上位の internal パッケージは、標準ライブラリ全体から見えます。
//
// go.vet ファイル内の参照は、そのファイルのディレクトリーから見えなければなりません。
// （"importers" 宣言は、そのアナライザーが見えないインポート元を含め、すべてのインポート元に
// 適用されます。そのようなインポート元は、名前でそのアナライザーを無効にできます。）
//
// （このロジックは、インポートに適用される load.disallowInternal のものを、
// インポートパス向けに特殊化したものです。）
//
// TODO(adonovan): move load.findInternal into this package (or str)
// so that disallowInternal and Visible share it.
func Visible(from string, fromStd bool, pkgPath string) bool
