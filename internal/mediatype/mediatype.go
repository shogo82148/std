// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// mediatypeパッケージは、MIMEメディアタイプを解析します。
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

// Parseは、vのメディアタイプ（またはdisposition）の接頭辞を解析し、
// 小文字化・トリムされたタイプと、未解析のパラメータ部分を返します。
func Parse(v string) (mediatype, params string, err error)

// Paramは、[ParseParams] で抽出するメディアタイプのパラメータを指定します。
type Param struct {
	Name     string
	AllowExt bool

	// 以下のフィールドは ParseParams によって設定されます:
	IsSet bool
	Value string

	extValue string
	extIsSet bool
}

// ParseParamsは、v（[Parse] が返すパラメータ部分）からパラメータを解析し、
// paramsの対応するエントリを設定します。未知のパラメータは
// 構文のみ検証され、無視されます。
func ParseParams(v string, params []Param) error

// NextParamは、paramsから次のパラメータを解析し、小文字化されたパラメータ名、
// 引用符を外した値、および未解析の残りの文字列を返します。
// パラメータが残っていない場合（末尾のセミコロンの後を含む）、
// NextParamは "", "", "", nil を返します。
// RFC 2231の継続や *-エンコードされたパラメータは解釈しません。
func NextParam(params string) (key, value, rest string, err error)

// DecodeExtValueは、charset'language'value 形式のRFC 2231 / RFC 5987の
// 拡張パラメータ値をデコードします。文字セットは US-ASCII と UTF-8 のみ
// サポートされます。
func DecodeExtValue(v string) (string, bool)

// PercentHexUnescapeは、s内の %XX 形式の16進数シーケンスをアンエスケープします。
func PercentHexUnescape(s string) (string, bool)
