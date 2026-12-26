// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

/*
Cgoを使用すると、Cコードを呼び出すGoパッケージを作成できます。

# Using cgo with the go command

cgoを使用するには、擬似パッケージ「C」をインポートする通常のGoコードを書きます。
その後、GoコードはC.size_tのような型、C.stdoutのような変数、またはC.putcharのような関数を参照できます。

「C」のインポートが直前にコメントで指定されている場合、そのコメントは前文と呼ばれ、
パッケージのC部分をコンパイルするときにヘッダーとして使用されます。 例えば：

	// #include <stdio.h>
	// #include <errno.h>
	import "C"

プリアンブルには、関数や変数の宣言や定義を含むCコードを含めることができます。
これらは、パッケージ「C」に定義されているかのように、Goコードから参照できます。
プリアンブルで宣言されたすべての名前は使用できますが、小文字で始まる場合でも使用できます。
例外：プリアンブルの静的変数は、Goコードから参照できません。静的関数は許可されています。

$GOROOT/src/cmd/cgo/internal/teststdioと$GOROOT/misc/cgo/gmpを参照して、例を確認してください。
cgoの使用についての紹介については、"C? Go? Cgo!" を参照してください：
https://go.dev/blog/cgo 。

CFLAGS、CPPFLAGS、CXXFLAGS、FFLAGS、およびLDFLAGSは、これらのコメント内の疑似#cgoディレクティブで定義できます。
これにより、C、C ++、またはFortranコンパイラーの動作を調整できます。
複数のディレクティブで定義された値は連結されます。
ディレクティブには、その効果を制限するビルド制約のリストを含めることができます。
（制約構文の詳細については、https://go.dev/pkg/go/build#hdr-Build_Constraints を参照してください。）
例えば：

	// #cgo CFLAGS: -DPNG_DEBUG=1
	// #cgo amd64 386 CFLAGS: -DX86=1
	// #cgo LDFLAGS: -lpng
	// #include <png.h>
	import "C"

代わりに、'#cgo pkg-config:'ディレクティブに続いてパッケージ名を指定することで、
pkg-configツールを使用してCPPFLAGSとLDFLAGSを取得できます。
例えば：

	// #cgo pkg-config: png cairo
	// #include <png.h>
	import "C"

デフォルトのpkg-configツールは、PKG_CONFIG環境変数を設定することで変更できます。

セキュリティー上の理由から、許可されるフラグは-D、-U、-I、および-lのみです。
追加のフラグを許可するには、CGO_CFLAGS_ALLOWを正規表現に設定し、新しいフラグに一致するようにします。
許可されるフラグを禁止するには、CGO_CFLAGS_DISALLOWを正規表現に設定し、禁止する必要がある引数に一致するようにします。
両方の場合、正規表現は完全な引数に一致する必要があります。-mfoo=barを許可するには、CGO_CFLAGS_ALLOW='-mfoo.*'を使用します。
単にCGO_CFLAGS_ALLOW='-mfoo'ではなく、同様の名前の変数が許可されるCPPFLAGS、CXXFLAGS、FFLAGS、およびLDFLAGSを制御します。

また、セキュリティー上の理由から、英数字文字といくつかの記号（例えば、'.'など）のみが許可されており、
予期しない方法で解釈されないいくつかの記号が許可されています。
禁止された文字を使用すると、「malformed #cgo argument」エラーが発生します。

ビルド時に、CGO_CFLAGS、CGO_CPPFLAGS、CGO_CXXFLAGS、CGO_FFLAGS、およびCGO_LDFLAGS環境変数は、
これらのディレクティブから派生したフラグに追加されます。
パッケージ固有のフラグは、環境変数ではなくディレクティブを使用して設定する必要があります。
これにより、変更されていない環境でビルドが機能するようになります。
環境変数から取得したフラグは、上記で説明したセキュリティー上の制限の対象外です。

パッケージ内のすべてのcgo CPPFLAGSおよびCFLAGSディレクティブは連結され、
そのパッケージのCファイルをコンパイルするために使用されます。
パッケージ内のすべてのCPPFLAGSおよびCXXFLAGSディレクティブは連結され、
そのパッケージのC++ファイルをコンパイルするために使用されます。
パッケージ内のすべてのCPPFLAGSおよびFFLAGSディレクティブは連結され、
そのパッケージのFortranファイルをコンパイルするために使用されます。
プログラム内の任意のパッケージのすべてのLDFLAGSディレクティブは連結され、リンク時に使用されます。
すべてのpkg-configディレクティブは連結され、同時にpkg-configに送信され、
各適切なコマンドラインフラグのセットに追加されます。

cgoディレクティブが解析されると、文字列${SRCDIR}の出現箇所は、ソースファイルを含むディレクトリーの絶対パスに置き換えられます。
これにより、事前にコンパイルされた静的ライブラリーをパッケージディレクトリーに含め、適切にリンクすることができます。
例えば、パッケージfooがディレクトリー/go/src/fooにある場合：

	// #cgo LDFLAGS: -L${SRCDIR}/libs -lfoo

次のように展開されます：

	// #cgo LDFLAGS: -L/go/src/foo/libs -lfoo

Goツールが1つ以上のGoファイルで特別なインポート「C」を使用することを検出すると、
ディレクトリー内の他の非Goファイルを検索して、Goパッケージの一部としてコンパイルします。
.c、.s、.S、または.sxファイル、および Objective-C の .m ファイルはCコンパイラーでコンパイルされます。
.cc、.cpp、または.cxxファイルはC ++コンパイラーでコンパイルされます。
.f、.F、.for、または.f90ファイルはFortranコンパイラーでコンパイルされます。
.h、.hh、.hpp、または.hxxファイルは別途コンパイルされませんが、
これらのヘッダーファイルが変更された場合、パッケージ（およびその非Goソースファイル）が再コンパイルされます。
他のディレクトリーのファイルを変更しても、パッケージが再コンパイルされるわけではないため、
パッケージのすべての非Goソースコードはサブディレクトリーではなく、パッケージディレクトリーに保存する必要があります。
デフォルトのC、C++、およびFortranコンパイラーは、それぞれCC、CXX、およびFC環境変数によって変更できます。
これらの環境変数には、コマンドラインオプションを含めることができます。

cgoツールは常に、ソースファイルのディレクトリーを含むパスでCコンパイラーを呼び出します。
つまり、-I${SRCDIR}が常に暗示されます。これは、ヘッダーファイルfoo/bar.hが、
ソースディレクトリーとシステムインクルードディレクトリー（または-Iフラグで指定された他の場所）の両方に存在する場合、
「#include <foo/bar.h>」が常に他のバージョンよりも優先してローカルバージョンを見つけることを意味します。

cgoツールは、動作が期待されるシステムでのネイティブビルドではデフォルトで有効になっています。
クロスコンパイル時だけでなく、CC環境変数が設定されておらず、デフォルトの
Cコンパイラー（通常gccまたはclang）がシステムのPATHで見つからない場合にも、デフォルトで無効になります。
goツールを実行する際にCGO_ENABLED環境変数を設定することで、デフォルトを上書きできます。
cgoの使用を有効にするには1に設定し、無効にするには0に設定します。goツールは、
cgoが有効な場合にビルド制約「cgo」を設定します。特別なインポート「C」は、
ファイルが「//go:build cgo」とも記述されているかのように、「cgo」ビルド制約を意味します。
したがって、cgoが無効な場合、「C」をインポートするファイルはgoツールによってビルドされません。
（ビルド制約の詳細については、https://go.dev/pkg/go/build#hdr-Build_Constraints を参照してください）。

クロスコンパイル時には、cgoが使用するCクロスコンパイラーを指定する必要があります。
これは、make.bashを使用してツールチェーンをビルドする際に、一般的なCC_FOR_TARGETまたは
より具体的なCC_FOR_${GOOS}_${GOARCH}（例：CC_FOR_linux_arm）環境変数を設定することで行うことができます。
または、goツールを実行する際にいつでもCC環境変数を設定することができます。

C++コードに対しては、CXX_FOR_TARGET、CXX_FOR_${GOOS}_${GOARCH}、およびCXX環境変数が同様の方法で機能します。

# Go references to C

Goファイル内で、GoのキーワードであるCの構造体フィールド名には、アンダースコアを前置することでアクセスできます。
たとえば、xが「type」という名前のフィールドを持つC構造体を指す場合、x._typeでフィールドにアクセスできます。
ビットフィールドやアラインメントされていないデータなど、Goで表現できないC構造体フィールドは、
次のフィールドまたは構造体の末尾に到達するまで、適切なパディングに置き換えられてGo構造体から省略されます。

標準のC数値型は、以下の名前で利用可能です。
C.char、C.schar（signed char）、C.uchar（unsigned char）、
C.short、C.ushort（unsigned short）、C.int、C.uint（unsigned int）、
C.long、C.ulong（unsigned long）、C.longlong（long long）、
C.ulonglong（unsigned long long）、C.float、C.double、
C.complexfloat（complex float）、およびC.complexdouble（complex double）。
C型void *は、Goのunsafe.Pointerで表されます。
C型__int128_tおよび__uint128_tは、[16]byteで表されます。

Goで通常はポインター型で表されるいくつかの特別なC型は、代わりにuintptrで表されます。
詳細については、以下の特別なケースのセクションを参照してください。

構造体、共用体、または列挙型に直接アクセスするには、C.struct_statのように、
それにstruct_、union_、またはenum_をプレフィックスとして付けます。
任意のC型Tのサイズは、C.sizeof_struct_statのように、C.sizeof_Tとして利用できます。
これらの特別なプレフィックスがあるため、「struct_」、「union_」、「enum_」、
または「sizeof_」で始まるCの識別子（たとえば struct_function という名前の関数）を
直接参照する方法はありません。
回避策として、プリアンブルで「#define c_struct_function struct_function」のように
「#define」を使用し、Goコードでは「C.c_struct_function」を参照します。

Goファイルで、特別な名前_GoString_のパラメーター型を持つC関数を宣言することができます。
この関数は、通常のGo文字列値で呼び出すことができます。
文字列の長さと、文字列の内容へのポインターは、C関数を呼び出すことでアクセスできます。

	size_t _GoStringLen(_GoString_ s);
	const char *_GoStringPtr(_GoString_ s);

これらの関数は、他のCファイルではなく、プリアンブルでのみ使用できます。
Cコードは、_GoStringPtrによって返されるポインターの内容を変更してはいけません。
文字列の内容には、末尾のNULバイトがない場合があることに注意してください。

一般的な場合、GoはCの共用体型をサポートしていないため、
Cの共用体型は同じ長さのGoバイト配列として表されます。

Goの構造体には、Cの型を埋め込むことはできません。

Goのコードは、非空のC構造体の末尾にあるサイズゼロのフィールドを参照することはできません。
（サイズゼロのフィールドでできる唯一の操作である）そのようなフィールドのアドレスを取得するには、
構造体のアドレスを取得し、構造体のサイズを加算する必要があります。

Cgoは、Cの型を同等のエクスポートされていないGoの型に変換します。
変換後の型はエクスポートされていないため、GoパッケージはCの型をエクスポートされたAPIで公開すべきではありません。
1つのGoパッケージで使用されるCの型は、別のGoパッケージで使用される同じCの型とは異なります。

任意のC関数（void関数でも）は、複数の代入コンテキストで呼び出すことができ、
戻り値（ある場合）とC errno変数をエラーとして取得できます（関数がvoidを返す場合は、結果値をスキップするために_を使用します）。
例えば：

	n, err = C.sqrt(-1)
	_, err := C.voidFunc()
	var n, err = C.sqrt(1)

Cerrno値は非ゼロの場合があり、したがってerr結果が
非nilの場合があることに注意してください。これは関数呼び出しが成功した場合でも起こりえます。通常のGoの慣例とは異なり、
エラー結果をチェックする前に、まず呼び出しが成功したかどうかをチェックする必要があります。例えば：

	n, err := C.setenv(key, value, 1)
	if n != 0 {
		// we know the call failed, so it is now valid to use err
		return err
	}

C関数ポインターの呼び出しは現在サポートされていませんが、
C関数ポインターを保持するGo変数を宣言し、それらを
GoとCの間で相互に渡すことができます。CコードはGoから
受け取った関数ポインターを呼び出すことができます。例えば：

	package main

	// typedef int (*intFunc) ();
	//
	// int
	// bridge_int_func(intFunc f)
	// {
	//		return f();
	// }
	//
	// int fortytwo()
	// {
	//	    return 42;
	// }
	import "C"
	import "fmt"

	func main() {
		f := C.intFunc(C.fortytwo)
		fmt.Println(int(C.bridge_int_func(f)))
		// Output: 42
	}

C言語では、固定サイズの配列として書かれた関数引数は、実際には配列の最初の要素へのポインターを必要とします。
Cコンパイラーはこの呼び出し規約を認識して、呼び出しを適切に調整しますが、Goはできません。
Goでは、最初の要素へのポインターを明示的に渡す必要があります：C.f(&C.x[0])。

可変長のC関数を呼び出すことはサポートされていません。C関数ラッパーを使用することで、これを回避することができます。
例えば：

	package main

	// #include <stdio.h>
	// #include <stdlib.h>
	//
	// static void myprint(char* s) {
	//   printf("%s\n", s);
	// }
	import "C"
	import "unsafe"

	func main() {
		cs := C.CString("Hello from stdio")
		C.myprint(cs)
		C.free(unsafe.Pointer(cs))
	}

いくつかの特別な関数は、データのコピーを作成することによって、
GoとCの型の間を変換します。疑似Go定義では次のようになります。

	// Go文字列からC文字列へ
	// C文字列はmallocを使用してCヒープに割り当てられます。
	// 解放する責任は呼び出し元にあります。たとえば、C.freeを呼び出すことで解放できます
	// （C.freeが必要な場合はstdlib.hを含めることを忘れないでください）。
	func C.CString(string) *C.char

	// Goの[]byteスライスからCの配列へ
	// Cの配列はmallocを使用してCヒープに割り当てられます。
	// 解放する責任は呼び出し元にあります。たとえば、C.freeを呼び出すことで解放できます
	// （C.freeが必要な場合はstdlib.hを含めることを忘れないでください）。
	func C.CBytes([]byte) unsafe.Pointer

	// C文字列からGo文字列へ
	// ポインターがnilの場合、C.GoStringは空文字列を返します。
	func C.GoString(*C.char) string

	// 明示的な長さを持つCデータからGo文字列へ
	func C.GoStringN(*C.char, C.int) string

	// 明示的な長さを持つCデータからGoの[]byteスライスへ
	func C.GoBytes(unsafe.Pointer, C.int) []byte

特別な場合として、C.mallocはCライブラリーmallocを直接呼び出すのではなく、
CライブラリーmallocをラップするGoヘルパー関数を呼び出しますが、
nilを返さないことを保証します。Cのmallocがメモリー不足を示す場合、
ヘルパー関数はプログラムをクラッシュさせます。Go自体がメモリー不足になった場合と同様です。
C.mallocは失敗しないため、errnoを返す2つの結果形式はありません。

# C references to Go

Go関数は、Cコードで使用するために次の方法でエクスポートできます。

	//export MyFunction
	func MyFunction(arg1, arg2 int, arg3 string) int64 {...}

	//export MyFunction2
	func MyFunction2(arg1, arg2 int, arg3 string) (int64, *C.char) {...}

Cコードでは、次のように使用できます。

	extern GoInt64 MyFunction(GoInt arg1, GoInt arg2, GoString arg3);
	extern struct MyFunction2_return MyFunction2(GoInt arg1, GoInt arg2, GoString arg3);

これらは、cgoの入力ファイルからコピーされたプリアンブルの後に、生成されたヘッダー
_cgo_export.h 内に置かれます。複数の戻り値を持つ関数は、構造体を返す関数にマップされます。

すべてのGoの型が有用な方法でCの型にマップできるわけではありません。
Goの構造体型はサポートされていません。Cの構造体型を使用してください。
Goの配列型はサポートされていません。Cのポインター型を使用してください。

Goのstring型の引数を取る関数は、上記で説明した _GoString_ 型のCタイプで呼び出すことができます。
_GoString_ 型は自動的にプリアンブルで定義されます。
Cコードからこの型の値を作成する方法はありません。これは、GoからCに文字列値を渡し、
再びGoに戻すためにのみ有用です。

ファイルで//exportを使用すると、プリアンブルに制限が設けられます。
2つの異なるC出力ファイルにコピーされるため、定義ではなく宣言のみを含める必要があります。
ファイルに定義と宣言の両方が含まれている場合、2つの出力ファイルは重複するシンボルを生成し、
リンカーが失敗します。これを回避するには、定義を他のファイルのプリアンブルまたはCソースファイルに配置する必要があります。

# Passing pointers

Goはガベージコレクションされる言語であり、ガベージコレクターはGoメモリーへのすべてのポインターの場所を知る必要があります。
そのため、GoとCの間でポインターを渡す際には制限があります。

このセクションでは、Goポインターという用語は、Goによって割り当てられたメモリーへのポインターを意味します
（＆演算子を使用するか、定義済みのnew関数を呼び出すことによって）。
Cポインターという用語は、Cによって割り当てられたメモリーへのポインターを意味します（C.mallocを呼び出すことによって）。
ポインターがGoポインターであるかCポインターであるかは、メモリーがどのように割り当てられたかによって動的に決定されます。
ポインターの型とは何の関係もありません。

一部のGo型の値は、その型のゼロ値以外の場合、常にGoポインターを含みます。
これは、文字列、スライス、インターフェース、チャネル、マップ、および関数型に当てはまります。
ポインター型はGoポインターまたはCポインターを保持することができます。
配列および構造体型は、その要素型に応じてGoポインターを含む場合と含まない場合があります。
以下のGoポインターに関する議論は、ポインター型だけでなく、Goポインターを含む他の型にも適用されます。

Cに渡されるすべてのGoポインターは、固定されたGoメモリーを指す必要があります。
C関数に関数引数として渡されるGoポインターは、
呼び出しの期間中暗黙的に固定されたメモリーを指します。
これらの関数引数から到達可能なGoメモリーは、Cコードがアクセスできる限り固定されている必要があります。
Goメモリーが固定されているかどうかは、そのメモリー領域の動的なプロパティーであり、
ポインターの型とは何の関係もありません。

newを呼び出すことによって、複合リテラルのアドレスを取得することによって、またはローカル変数のアドレスを取得することによって作成されたGo値は、
[runtime.Pinner] を使用してメモリーを固定することもできます。この型は、メモリーの固定状態の期間を管理するために使用でき、
C関数呼び出しの期間を超えてメモリーを固定することができます。メモリーは複数回固定でき、
固定された回数と同じ回数だけ固定を解除する必要があります。

Goのコードは、ポイント先のメモリーにGoポインターが含まれていない場合、
GoポインターをCに渡すことができます。構造体のフィールドにポインターを渡す場合、
問題のGoメモリーはフィールドによって占有されるメモリーであり、構造体全体ではありません。
配列またはスライスの要素にポインターを渡す場合、問題のGoメモリーは
配列全体またはスライスのバッキング配列全体です。

Cのコードは、Goポインターが指すメモリーが固定されている限り、Goポインターのコピーを保持できます。

Cのコードは、呼び出しが返された後、Goポインターのコピーを保持することはできません。
ただし、ポインターが指すメモリーが [runtime.Pinner] で固定され、PinnerがGoポインターがCメモリーに格納されている間にアンピンされない場合は、
Cのメモリーに格納されたGoポインターを保持できます。
これは、Cコードが文字列、スライス、チャネルなどのコピーを保持できないことを意味します。
これらは [runtime.Pinner] で固定できないためです。

_GoString_ 型も [runtime.Pinner] で固定することはできません。
Goポインターを含むため、指すメモリーは呼び出しの期間だけ固定されます。
_GoString_ 値はCコードによって保持されることはできません。

Cコードによって呼び出されるGo関数は、
ピン留めされたメモリーへのGoポインターを返すことができます
（これは、文字列、スライス、チャネルなどを返すことはできないことを意味します）。
Cコードによって呼び出されるGo関数は、Cポインターを引数として取ることができ、
それらのポインターを介して非ポインターデータ、Cポインター、またはピン留めされたGoポインターを格納することができます。
Goポインターを指すメモリーにGoポインターを格納することはできません。
（これは、文字列、スライス、チャネルなどを格納することはできないことを意味します）。
Cコードによって呼び出されるGo関数は、Goポインターを取ることができますが、
指すGoメモリー（およびそのメモリーが指すGoメモリーなど）がピン留めされていることを保証する必要があります。

これらのルールは、実行時に動的にチェックされます。チェックは、GODEBUG環境変数のcgocheck設定によって制御されます。
デフォルトの設定はGODEBUG=cgocheck=1で、比較的安価な動的チェックが実装されています。
これらのチェックは、GODEBUG=cgocheck=0を使用して完全に無効にすることができます。
ポインターの処理の完全なチェックは、実行時間のコストがかかりますが、ビルド時にGOEXPERIMENT=cgocheck2を使用して利用できます。

unsafeパッケージを使用することで、この強制を無効にすることができます。
もちろん、Cコードが好きなことをすることを防ぐものは何もありません。
ただし、これらのルールを破るプログラムは、予期しない方法で失敗する可能性があります。

[runtime/cgo.Handle] 型は、GoとCの間でGo値を安全に渡すために使用できます。

注：現在の実装にはバグがあります。GoコードはCメモリーにnilまたはCポインター（ただしGoポインターではない）を書き込むことが許可されていますが、
現在の実装では、Cメモリーの内容がGoポインターであるように見える場合には、ランタイムエラーが発生することがあります。
したがって、Goコードがその中にポインター値を格納する場合は、初期化されていないCメモリーをGoコードに渡すことを避けてください。
Cでメモリーをゼロにしてから渡してください。

# Optimizing calls of C code

GoポインターをC関数に渡すとき、コンパイラーは通常、
Goオブジェクトがヒープ上に存在することを保証します。C関数が
Goポインターのコピーを保持せず、GoポインターをGoコードに戻すことがない場合、
これは不要です。#cgo noescapeディレクティブを使用して、
指定されたC関数を介してGoポインターがエスケープしないことをコンパイラーに伝えることができます。
noescapeディレクティブが使用され、C関数がポインターを安全に処理しない場合、
プログラムはクラッシュしたり、メモリー破損が発生する可能性があります。

例えば：

	// #cgo noescape cFunctionName

Go関数がC関数を呼び出すとき、C関数が
Go関数にコールバックすることに備えて準備を行います。#cgo nocallbackディレクティブを使用して、
これらの準備が不要であることをコンパイラーに伝えることができます。
nocallbackディレクティブが使用され、C関数が実際にGo
コードにコールバックした場合、プログラムはパニックを引き起こします。

例えば：

	// #cgo nocallback cFunctionName

# Special cases

通常、Goではポインター型で表されるいくつかの特殊なC型は、代わりにuintptrで表されます。それらには以下が含まれます:

1. Darwinの*Ref型、CoreFoundationのCFTypeRef型に根ざしています。

2. JavaのJNIインターフェースからのオブジェクト型:

	jobject
	jclass
	jthrowable
	jstring
	jarray
	jbooleanArray
	jbyteArray
	jcharArray
	jshortArray
	jintArray
	jlongArray
	jfloatArray
	jdoubleArray
	jobjectArray
	jweak

3. EGL APIからのEGLDisplayとEGLConfigのタイプ。

これらのタイプは、Go側ではuintptrであるため、Goガベージコレクターが混乱する可能性があるためです。これらは、時には本当にポインターではなく、ポインタータイプにエンコードされたデータ構造です。これらのタイプのすべての操作はCで実行する必要があります。空のこのような参照を初期化するための適切な定数は0であり、nilではありません。

不完全なC構造体型、およびWindowsのHANDLEとDECLARE_HANDLE型は、代わりに
[runtime/cgo.Incomplete] を使って表現されます。
[runtime/cgo.Incomplete] へのポインターは、ガベージコレクターによってGoのヒープポインターとして扱われません。

# Cgo bindings (experimental in Go 1.28)

環境変数に GOEXPERIMENT=cgobindings が設定されている場合、Goパッケージは //cgo: ディレクティブを使って、
C のバインディングをGoの構文で直接宣言できます。
これにより、go コマンドはCコンパイラーを呼び出さずに cgo バインディングをビルドできます
（CGO_ENABLED=bindings が設定されている場合。このとき "cgobindings" ビルドタグも有効になります）。
この機能は実験的なものであり、変更される可能性があります。

サポートされているディレクティブは次のとおりです。

	//cgo:func GoName [C.]cName {"lib" | static | libc}
	//cgo:var GoName [C.]cName {"lib" | static | libc}
	//cgo:type GoName [C.]cName
	//cgo:const GoName [C.]cName
	//cgo:dynload LibT
	//cgo:func LibT.GoName cName
	//cgo:var LibT.GoName cName

//cgo:dynload ディレクティブは、[runtime/cgo.Library] を埋め込み、
実行時に [runtime/cgo.Open] でロードされる構造体型を示します。
その構造体のメソッドは //cgo:func および //cgo:var ディレクティブによってバインドされます。
C ヘッダーと //cgo: ディレクティブから Go のバインディングファイルを生成するには、
"go tool cgo -gen-binding" を使用してください。

# Using cgo directly

使用法:

	go tool cgo [cgoオプション] [-- コンパイラーオプション] goファイル...

Cgoは、指定された入力Goソースファイルを複数の出力GoおよびCソースファイルに変換します。

パッケージのC部分をコンパイルするためにCコンパイラーを呼び出す際に、コンパイラーオプションは解釈されずにそのまま渡されます。

次のオプションは、cgoを直接実行する場合に使用できます。

	-V
		cgoのバージョンを表示して終了します。
	-binding
		実験的機能（GOEXPERIMENT=cgobindings が必要）。Cコンパイラーを使わずに、
		//cgo: バインディングディレクティブ用のコードを生成します。
	-debug-define
		デバッグオプション。#defineを出力します。
	-debug-gcc
		デバッグオプション。Cコンパイラーの実行と出力をトレースします。
	-dynimport file
		fileがインポートするシンボルのリストを書き込みます。-dynout引数または標準出力に書き込みます。cgoパッケージをビルドするときにgo buildによって使用されます。
	-dynlinker
		-dynimport出力の一部として動的リンカーを書き込みます。
	-dynout file
		-dynimport出力をfileに書き込みます。
	-dynpackage package
		-dynimport出力のためのGoパッケージを設定します。
	-exportheader file
		エクスポートされた関数がある場合、生成されたエクスポート宣言を
		ファイルに書き込みます。
		Cコードは、これを#includeして宣言を確認できます。
	-gccgo
		gcコンパイラーではなく、gccgoコンパイラー向けの出力を生成します。
	-gccgoprefix prefix
		gccgoで使用する-fgo-prefixオプション。
	-gccgopkgpath path
		gccgoで使用する-fgo-pkgpathオプション。
	-gccgo_define_cgoincomplete
		古いgccgoバージョン用に、cgo.Incompleteをインポートする代わりにローカルで定義します。
		"runtime/cgo"パッケージから。
	-gen-binding
		実験的機能（GOEXPERIMENT=cgobindings が必要）。パッケージのGoファイル内の
		//cgo: ディレクティブとそのCヘッダーから、Goのバインディングファイルを生成します。
	-godefs
		Cパッケージ名を実際の値に置き換えて、入力ファイルをGo構文で出力します。
		新しいターゲットをブートストラップする際にsyscallパッケージでファイルを生成するために使用されます。
	-importpath string
		Goパッケージのインポートパス。オプション；生成されたファイルでより良いコメントのために使用されます。
	-import_runtime_cgo
		設定されている場合（デフォルトで設定されています）、生成された出力でruntime/cgoをインポートします。
	-import_syscall
		設定されている場合（デフォルトで設定されています）、生成された出力でsyscallをインポートします。
	-ldflags flags
		Cリンカーに渡すフラグ。cmd/goツールはこれを使用して、
		CGO_LDFLAGS変数内のフラグを渡します。
	-objdir directory
		すべての生成されたファイルをディレクトリーに配置します。
	-srcdir directory
		Find the Go input files, listed on the command line,
		in directory.
	-trimpath rewrites
		Apply trims and rewrites to source file paths.
*/
package main
