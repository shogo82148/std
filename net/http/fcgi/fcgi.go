// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// fcgiパッケージはFastCGIプロトコルを実装します。
//
// 元のドキュメントの非公式ミラーサイトである https://fast-cgi.github.io/ を参照してください。
//
// 現在、レスポンダーの役割のみがサポートされています。
//
// # Security Considerations
//
// このパッケージは悪意のある入力に対して堅牢化されておらず、
// [Go Security Policy] の対象範囲外です。
// 信頼できないリクエストにさらしたり、
// 信頼できない CGI プログラムの実行に使用したりしてはいけません。
package fcgi
