// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package mediatype parses MIME media types.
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

// Parse parses the media type (or disposition) prefix of v,
// returning the lowercased, trimmed type and the unparsed parameter remainder.
func Parse(v string) (mediatype, params string, err error)

// A Param specifies a media type parameter to extract with [ParseParams].
type Param struct {
	Name     string
	AllowExt bool

	// The remaining fields are set by ParseParams:
	IsSet bool
	Value string

	extValue string
	extIsSet bool
}

// ParseParams parses parameters from v (the params remainder returned by [Parse])
// and populates matching entries in params. Unknown parameters are validated
// syntactically and ignored.
func ParseParams(v string, params []Param) error

// NextParam parses the next parameter from params, returning the lowercased
// parameter name, its unquoted value, and the remaining unparsed string.
// When no parameters remain (including after a trailing semicolon),
// NextParam returns "", "", "", nil.
// It does not interpret RFC 2231 continuations or *-encoded parameters.
func NextParam(params string) (key, value, rest string, err error)

// DecodeExtValue decodes an RFC 2231 / RFC 5987 extended parameter value
// of the form charset'language'value. Only US-ASCII and UTF-8 charsets
// are supported.
func DecodeExtValue(v string) (string, bool)

// PercentHexUnescape unescapes %XX hex sequences in s.
func PercentHexUnescape(s string) (string, bool)
