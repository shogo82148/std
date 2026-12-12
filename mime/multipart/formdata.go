// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package multipart

import (
	"github.com/shogo82148/std/errors"
	"github.com/shogo82148/std/io"
	"github.com/shogo82148/std/net/textproto"
)

// ErrMessageTooLarge は、メッセージのフォームデータが処理するには大きすぎる場合に、
// [Reader.ReadForm] と [Reader.ReadFormWithLimits] によって返されます。
var ErrMessageTooLarge = errors.New("multipart: message too large")

// FormLimits は、解析されるマルチパートフォームのサイズに制限を設定します。
//
// ゼロ値では、メモリー内に 42 MB のデータを保持でき、
// ディスク上の一時ファイルには無制限の量のデータを保持できます。
type FormLimits struct {
	// MaxMemory は、すべてのパートから解析されたフォームデータ
	// （キー、値、ファイルの内容、ヘッダー、およびオーバーヘッド）に
	// 使用できるメモリーの最大量を制御します。
	//
	// ゼロの場合、制限は MaxFileMemory の制限より 10MB 大きい値になります。
	// 負の場合、解析は常に失敗します。
	MaxMemory int64

	// MaxFileMemory は、ファイルデータに使用できるメモリーの最大量を制御します。
	// この制限は MaxMemory の制限を上限とします。
	//
	// この制限は主に歴史的な理由で存在します。
	// ほとんどのユーザーは MaxMemory を設定するだけで十分です。
	//
	// ゼロの場合、制限は MaxMemory になります。
	// MaxMemory もゼロの場合、制限は 32MB になります。
	// 負の場合、ファイルデータはメモリー内に保持されません。
	MaxFileMemory int64

	// MaxFileDisk は、一時ディスクファイルに保存されるファイルデータの最大量を制御します。
	//
	// ゼロの場合、制限はありません。
	// 負の場合、ファイルデータはディスクに保存されません。
	MaxFileDisk int64

	// MaxPartCount は、解析されるフォームパート（値とファイルの両方）の最大数を制御します。
	//
	// ゼロの場合、制限は GODEBUG の multipartmaxparts 設定（デフォルトは 1000）になります。
	// 負の場合、解析は常に失敗します。
	MaxPartCount int

	// MaxHeaderValueCount は、[FileHeader] の値として保持されるヘッダー値の最大数を制御します。
	//
	// ゼロの場合、制限は GODEBUG の multipartmaxheaders 設定（デフォルトは 10000）になります。
	// 負の場合、パートのヘッダーは保持されません。
	MaxHeaderValueCount int
}

// ReadFormは、パートのContent-Dispositionが"form-data"であるマルチパートメッセージ全体を解析します。
// メモリーには最大でmaxMemoryバイト + 10MB（非ファイルパート用に予約）を格納します。
// メモリーに格納できないファイルパートは、一時ファイルとしてディスクに格納されます。
// すべての非ファイルパートをメモリーに格納できない場合、[ErrMessageTooLarge] を返します。
//
// ほとんどのユーザーは、代わりに [Reader.ReadFormWithLimits] を使用すべきです。
// こちらはメモリー使用量をより細かく制御でき、一時ファイルの使用量も制御できます。
func (r *Reader) ReadForm(maxMemory int64) (*Form, error)

// ReadFormWithLimits は、パートの Content-Disposition が "form-data" である
// マルチパートメッセージ全体を解析します。
//
// [FormLimits] がゼロ値の場合、最大 42 MB のフォームデータをメモリー内に保持し、
// ディスク上の一時ファイルには無制限の量のファイルデータを保持します。
// 一時ファイルを削除するには [Form.RemoveAll] を使用してください。
//
// フォームが指定された制限のいずれかを超えた場合、[ErrMessageTooLarge] を返します。
func (r *Reader) ReadFormWithLimits(limits FormLimits) (*Form, error)

// Formは解析されたマルチパートフォームです。
// ファイルパートはメモリーまたはディスクに保存され、
// [*FileHeader] のOpenメソッドを通じてアクセス可能です。
// Valueパートは文字列として保存されます。
// 両方ともフィールド名でキー化されます。
type Form struct {
	Value map[string][]string
	File  map[string][]*FileHeader
}

// RemoveAllは、[Form] に関連付けられた一時ファイルをすべて削除します。
func (f *Form) RemoveAll() error

// FileHeaderは、マルチパートリクエストのファイル部分を記述します。
type FileHeader struct {
	Filename string
	Header   textproto.MIMEHeader
	Size     int64

	content   []byte
	tmpfile   string
	tmpoff    int64
	tmpshared bool
}

// Openは、[FileHeader] に関連付けられたFileを開き、それを返します。
func (fh *FileHeader) Open() (File, error)

// Fileは、マルチパートメッセージのファイル部分にアクセスするためのインターフェースです。
// その内容はメモリーに保存されるか、またはディスクに保存されます。
// ディスクに保存されている場合、Fileの基礎となる具体的な型は*os.Fileになります。
type File interface {
	io.Reader
	io.ReaderAt
	io.Seeker
	io.Closer
}
