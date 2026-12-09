// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// mediatype パッケージは、MIME メディアタイプを解析します。
package mediatype

import (
	"github.com/shogo82148/std/errors"
)

var (
	ErrInvalidMediaParameter              = errors.New("mime: invalid media parameter")
	ErrNoMediaType                        = errors.New("mime: no media type")
	ErrNoSlashAfterFirstToken             = errors.New("mime: expected slash after first token")
	ErrNoTokenAfterSlash                  = errors.New("mime: expected token after slash")
	ErrUnexpectedContentAfterMediaSubtype = errors.New("mime: unexpected content after media subtype")
)

// Parse は、v のメディアタイプ（またはディスポジション）の接頭辞を解析し、
// 小文字化して空白を取り除いたタイプと、解析されていないパラメーターの残りを返します。
func Parse(v string) (mediatype, params string, err error)

// Param は、[ParseParams] で抽出するメディアタイプのパラメーターを指定します。
type Param struct {
	Name     string
	AllowExt bool

	// 残りのフィールドは ParseParams によって設定されます。
	IsSet bool
	Value string

	extValue string
	extIsSet bool
}

// ParseParams は、v（[Parse] が返すパラメーターの残り）からパラメーターを解析し、
// params 内の対応するエントリーに値を設定します。未知のパラメーターは
// 構文のみ検証され、無視されます。
func ParseParams(v string, params []Param) error

// NextParam は、params から次のパラメーターを解析し、小文字化したパラメーター名、
// 引用符を外した値、および解析されていない残りの文字列を返します。
// パラメーターが残っていない場合（末尾のセミコロンの後を含む）、
// NextParam は "", "", "", nil を返します。
// RFC 2231 の継続や *-エンコードされたパラメーターは解釈しません。
func NextParam(params string) (key, value, rest string, err error)

// DecodeExtValue は、charset'language'value 形式の
// RFC 2231 / RFC 5987 拡張パラメーター値をデコードします。
// サポートされている文字セットは US-ASCII と UTF-8 のみです。
func DecodeExtValue(v string) (string, bool)

// PercentHexUnescape は、s 内の %XX 形式の16進数シーケンスをアンエスケープします。
func PercentHexUnescape(s string) (string, bool)
