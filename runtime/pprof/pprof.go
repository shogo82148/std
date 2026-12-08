// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// pprofパッケージは、pprof視覚化ツールで期待される形式でランタイムプロファイリングデータを書き込みます。
//
// # Profiling a Go program
//
// Goプログラムをプロファイリングする最初のステップは、プロファイリングを有効にすることです。
// 標準のテストパッケージでビルドされたベンチマークのプロファイリングをサポートするためには、go testに組み込まれています。
// たとえば、次のコマンドは現在のディレクトリーでベンチマークを実行し、CPUプロファイルとメモリープロファイルをcpu.profとmem.profに書き込みます：
//
//	go test -cpuprofile cpu.prof -memprofile mem.prof -bench .
//
// スタンドアロンのプログラムに同等のプロファイリングサポートを追加するには、以下のようなコードをmain関数に追加します：
//
//	var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to `file`")
//	var memprofile = flag.String("memprofile", "", "write memory profile to `file`")
//
//	func main() {
//	    flag.Parse()
//	    if *cpuprofile != "" {
//	        f, err := os.Create(*cpuprofile)
//	        if err != nil {
//	            log.Fatal("could not create CPU profile: ", err)
//	        }
//	        defer f.Close() // エラーハンドリングは例外です
//	        if err := pprof.StartCPUProfile(f); err != nil {
//	            log.Fatal("could not start CPU profile: ", err)
//	        }
//	        defer pprof.StopCPUProfile()
//	    }
//
//	    // ... プログラムの残り ...
//
//	    if *memprofile != "" {
//	        f, err := os.Create(*memprofile)
//	        if err != nil {
//	            log.Fatal("could not create memory profile: ", err)
//	        }
//	        defer f.Close() // エラーハンドリングは例のため省略
//	        runtime.GC() // 最新の統計情報を取得
//	        // Lookup("allocs")は go test -memprofile と同様のプロファイルを作成します。
//	        // または、Lookup("heap")を使うことで、
//	        // デフォルトのインデックスが inuse_space となるプロファイルを取得できます。
//	        if err := pprof.Lookup("allocs").WriteTo(f, 0); err != nil {
//	            log.Fatal("could not write memory profile: ", err)
//	        }
//	    }
//	}
//
// プロファイリングデータへの標準のHTTPインターフェースもあります。以下の行を追加すると、/debug/pprof/の下にハンドラーがインストールされ、ライブプロファイルをダウンロードすることができます：
//
//	import _ "net/http/pprof"
//
// 詳細については、net/http/pprofパッケージを参照してください。
// プロファイルはpprofツールで可視化することができます：
//
//	go tool pprof cpu.prof
//
// pprofコマンドラインからは多くのコマンドが利用できます。
// よく使用されるコマンドには、「top」（プログラムのホットスポットの要約を表示する）や、「web」（ホットスポットとその呼び出しグラフの対話型グラフを開く）があります。
// すべてのpprofコマンドに関する情報については、「help」を使用してください。
// pprofに関する詳細情報は、次を参照してください
//
// https://github.com/google/pprof/blob/main/doc/README.md.
package pprof

import (
	"github.com/shogo82148/std/io"
	"github.com/shogo82148/std/sync"
)

// Profileは、割り当てなど特定のイベントのインスタンスに至った
// 呼び出しシーケンスを示すスタックトレースのコレクションです。
// パッケージは独自のプロファイルを作成・管理できます。最も一般的な
// 用途は、ファイルやネットワーク接続など明示的にクローズが必要なリソースの
// 追跡です。
//
// Profileのメソッドは複数のゴルーチンから同時に呼び出すことができます。
//
// 各Profileは一意の名前を持ちます。いくつかのプロファイルがあらかじめ定義されています：
//
//	procmem        - プロセスのメモリー使用量の内訳
//	heap           - 生きているオブジェクトのメモリー割り当てのサンプリング
//	allocs         - 過去のすべてのメモリー割り当てのサンプリング
//
//	goroutine      - 現在のすべてのゴルーチンのスタックトレース
//	goroutineleak  - リークしたすべてのゴルーチンのスタックトレース
//
//	block          - 同期プリミティブでのブロックに至ったスタックトレース
//	mutex          - 競合したミューテックスの保持者のスタックトレース
//
//	threadcreate   - 新しいOSスレッドの作成に至ったスタックトレース
//
// これらの定義済みプロファイルは自己管理され、明示的な
// [Profile.Add] または [Profile.Remove] メソッド呼び出しでパニックを引き起こします。
//
// CPUプロファイルはProfileとして利用できません。プロファイリング中に
// ライターに出力をストリーミングするため、[StartCPUProfile] と
// [StopCPUProfile] という特別なAPIを持ちます。
//
// # Process memory profile
//
// プロセスメモリー（procmem）プロファイルは、プロセスのメモリー使用量を Go のメモリーと
// Go 以外のメモリーに分類します。Go のメモリーは、ランタイムのメモリーメトリクス
// （[runtime/metrics] を参照）から取得され、ヒープ、スタック、
// ランタイムメタデータに分けられます。
// ヒープには、サンプリングされた生きているオブジェクトと、直近に完了した
// ガベージコレクションが到達不能と判断した死んだオブジェクトが含まれます。
// どちらも、サンプリングされたオブジェクトの割り当てスタックに関連付けられ、
// ランタイムのヒープメトリクスに一致するようにスケーリングされます。
//
// このプロファイルの生きているヒープの部分は、後述するヒーププロファイルの
// inuse_space の部分と同等です。
//
// C ライブラリーによって割り当てられたメモリーなどの Go 以外のメモリーは、
// OS のメモリー統計（現在は Linux と Darwin の常駐セットサイズ、RSS）を使用して
// 推定されるため、通常、このプロファイルの合計は RSS になります。Linux では、さらに
// ファイルバックドメモリーおよび共有メモリーと、匿名メモリーに分けられます。
// ランタイムの Go メモリーメトリクスには常駐していないページが含まれることがあるため、
// Go のメモリーが OS の測定値をまれに超えることがあります。その場合、
// 推定された Go 以外の部分は省略され、警告コメントがプロファイルに追加されます。
//
// この内訳は、各サンプルのルートにある [Go Memory] や [Non-Go Memory] のような
// 仮想フレームとして表現されます。これらの名前と構造は人が読むことを意図したもので、
// リリース間で変更される可能性があります。
//
// ほとんどの用途では、ヒーププロファイルにはない詳細情報が含まれているため、
// ヒーププロファイルよりもこのプロファイルを使用してください。
//
// # Heap profile
//
// ヒーププロファイルは直近に完了したガベージコレクション時点の統計を報告します。
// プロファイルが生きているデータから離れてガベージに偏らないよう、
// より最近の割り当てを省略します。
// ガベージコレクションが一度も行われていない場合、ヒーププロファイルは
// 既知のすべての割り当てを報告します。この例外は主に、
// 通常デバッグ目的でガベージコレクションを無効にして実行しているプログラムで役立ちます。
//
// ヒーププロファイルは、アプリケーションメモリー内のすべての生きているオブジェクトの
// 割り当てサイトと、プログラム開始以降に割り当てられたすべてのオブジェクトの
// 両方を追跡します。Pprofの -inuse_space、-inuse_objects、-alloc_space、および
// -alloc_objects フラグで表示内容を選択します。デフォルトは -inuse_space
// （生きているオブジェクト、サイズでスケーリング）です。
//
// ほとんどの用途では、同じ生きているヒープのサンプルに加えて
// プロセスのその他のメモリー使用量も含む procmem プロファイルを使用してください。
//
// # Allocs profile
//
// 割り当てプロファイルはヒーププロファイルと同じですが、デフォルトの
// pprof表示を -alloc_space（プログラム開始以降に割り当てられた
// バイト数の合計（ガベージコレクションされたバイトを含む））に変更します。
//
// # Block profile
//
// ブロックプロファイルは、[sync.Mutex]、[sync.RWMutex]、[sync.WaitGroup]、
// [sync.Cond]、チャネルの送受信/selectなど、同期プリミティブでブロックされた
// 時間を追跡します。
//
// スタックトレースはブロックが発生した場所（例：[sync.Mutex.Lock]）に対応します。
//
// サンプル値は、[runtime.SetBlockProfileRate] で指定された時間ベースのサンプリングに
// 従い、そのスタックトレースでブロックされた累積時間に対応します。
//
// # Mutex profile
//
// ミューテックスプロファイルは、[sync.Mutex]、[sync.RWMutex]、
// およびランタイム内部ロックなどのミューテックスでの競合を追跡します。
//
// スタックトレースは競合を引き起こしたクリティカルセクションの終わりに対応します。
// たとえば、他のゴルーチンがロックの取得を待っている間、長時間保持されたロックは、
// そのロックが最終的にアンロックされたとき（つまり [sync.Mutex.Unlock] の時点）に
// 競合を報告します。
//
// サンプル値は、[runtime.SetMutexProfileFraction] で指定されたイベントベースの
// サンプリングに従い、他のゴルーチンがロックの取得を待ってブロックされた
// おおよその累積時間に対応します。たとえば、呼び出し元が1秒間ロックを保持し、
// 5つの他のゴルーチンがその1秒間ずっとロックの取得を待っている場合、
// アンロックの呼び出しスタックは5秒の競合を報告します。
type Profile struct {
	name  string
	mu    sync.Mutex
	m     map[any][]uintptr
	count func() int
	write func(io.Writer, int) error
}

// NewProfileは指定された名前で新しいプロファイルを作成します。
// すでにその名前のプロファイルが存在する場合、NewProfileはパニックを引き起こします。
// 各パッケージごとに別の名前空間を作成するために、'import/path.'接頭辞を使用するのが一般的です。
// pprofデータを読み取るさまざまなツールとの互換性のために、プロファイル名にはスペースを含めないでください。
func NewProfile(name string) *Profile

// Lookupは指定された名前のプロフィールを返します。存在しない場合はnilを返します。
func Lookup(name string) *Profile

// Profilesは、名前でソートされたすべてのプロフィールのスライスを返します。
func Profiles() []*Profile

// Nameはこのプロフィールの名前を返します。プロフィールを再取得するために [Lookup] に渡すことができます。
func (p *Profile) Name() string

// Countは現在のプロファイル内の実行スタックの数を返します。
func (p *Profile) Count() int

// Addは現在の実行スタックを、値と関連付けてプロファイルに追加します。
// Addは値を内部のマップに保存するため、値はマップのキーとして使用するのに適しており、対応する [Profile.Remove] 呼び出しまでガベージコレクトされません。
// Addはもしプロファイルにすでに値のスタックが含まれている場合、パニックを引き起こします。
//
// skipパラメーターは [runtime.Caller] のskipと同じ意味を持ち、スタックトレースが始まる場所を制御します。
// skip=0を渡すと、Addを呼び出した関数からトレースが始まります。例えば、以下のような実行スタックがあるとします:
//
//	Add
//	rpc.NewClientから呼び出される
//	mypkg.Runから呼び出される
//	main.mainから呼び出される
//
// skip=0を渡すと、スタックトレースはrpc.NewClient内でのAddの呼び出しで始まります。
// skip=1を渡すと、スタックトレースはmypkg.Run内でのNewClientの呼び出しで始まります。
func (p *Profile) Add(value any, skip int)

// Removeはプロファイルから関連付けられた実行スタックを削除します。
// valueがプロファイルに存在しない場合、何もしません。
func (p *Profile) Remove(value any)

// WriteToはプロファイルのスナップショットをwにpprof形式で書き込みます。
// wへの書き込みがエラーを返す場合、WriteToはそのエラーを返します。
// それ以外の場合、WriteToはnilを返します。
//
// debugパラメーターは追加の出力を有効にします。
// debug=0を渡すと、https://github.com/google/pprof/tree/master/proto#overviewで
// 説明されているgzip圧縮されたプロトコルバッファー形式で書き込まれます。
// debug=1を渡すと、関数名と行番号をアドレスに変換したレガシーテキスト形式で書き込まれます。
// これにより、プログラマがツールなしでプロファイルを読むことができます。
//
// プリセットのプロファイルは、他のdebugの値に意味を割り当てることができます。
// たとえば、"goroutine"プロファイルの場合、debug=2は、
// ゴルーチンのスタックをGoプログラムが回復不可能なパニックによって終了する際に使用する同じ形式で表示することを意味します。
func (p *Profile) WriteTo(w io.Writer, debug int) error

// WriteHeapProfileは、[Lookup]("heap").WriteTo(w, 0)の略記です。
// 後方互換性のために保持されています。
func WriteHeapProfile(w io.Writer) error

// StartCPUProfileは現在のプロセスに対してCPUプロファイリングを有効にします。
// プロファイリング中は、プロファイルがバッファリングされ、wに書き込まれます。
// StartCPUProfileは、すでにプロファイリングが有効な場合にエラーを返します。
//
// Unix系システムでは、-buildmode=c-archiveまたは-buildmode=c-sharedで
// ビルドされたGoコードでは、デフォルトではStartCPUProfileは動作しません。
// StartCPUProfileはSIGPROFシグナルを利用していますが、
// そのシグナルはGoが使用するものではなく、
// メインプログラムのSIGPROFシグナルハンドラー（あれば）に送信されます。
// 関数 [os/signal.Notify] を [syscall.SIGPROF] に対して呼び出すことで、
// それが動作するようにすることができますが、その場合、
// メインプログラムで実行されているプロファイリングが壊れる可能性があります。
func StartCPUProfile(w io.Writer) error

// StopCPUProfileは現在のCPUプロファイルを停止します（もし存在する場合）。
// StopCPUProfileはプロファイルの書き込みが完了するまでのみ戻ります。
func StopCPUProfile()
