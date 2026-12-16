// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package fob defines a compact and deterministic binary encoding of
// values of "plain old data" types: booleans, numbers, and strings,
// and slices, pointers, maps, arrays and structs recursively composed
// from them. It is used to encode analysis facts.
//
// It uses ideas from golang.org/x/tools/gopls/internal/util/frob, but
// the encodings are unrelated. Its design goals include:
//
//   - Restricted: as with gob, types that recursively contain
//     functions, channels, and unsafe.Pointers are not supported,
//     and should not be used in fact types.
//     Types with custom GobEncode or Marshal{Binary,Text}
//     methods are also not supported; the caller is expected to fall
//     back upon gob in these cases.
//     Despite these restrictions, fob supports around 95% of
//     analysis.Fact types.
//
//   - Unstable: since the analysis framework already ensures that
//     producers and consumers of facts use the same source version,
//     the protocol needn't be stable, which makes implementation and
//     maintenance simpler.
//
//   - Deterministic: within an incremental build system,
//     reproducibility permits build pruning. Maps are emitted in
//     sorted (encoded) key order. Interfaces, which gob emits using
//     nondeterministic type IDs, are not supported.
//
//   - Compact and fast: the encoding is around 25% smaller than gob
//     for typical facts.
//
// Also:
//
//   - Unexported struct fields are ignored. Structs with only
//     unexported fields are not supported.
//
//   - Maps whose keys are (or contain) floats, or pointers, are not
//     supported, as their encodings might not uniquely identify their
//     values (see [checkMapKey]).
//
//   - Values are serialized as trees, not graphs, so shared subgraphs
//     are encoded repeatedly. Encoding a cyclic value results in a
//     panic.
//
//   - The encoding describes no types, so the encoder and decoder
//     must agree on types.
//
//   - The decoder's input is assumed to have been produced by an
//     encoder at the same source version. We assume the enclosing
//     system (e.g. go test) ensures data integrity of the channel
//     between encoder and decoder.
//
//   - The decoder is not designed to be hardened against
//     adversarial inputs, and is outside the scope of
//     https://go.dev/security/policy.
//
//   - All zero-length slices and maps (whether nil or not) are
//     decoded to nil.
package fob

import (
	"github.com/shogo82148/std/reflect"
)

// A Codec encodes and decodes values of a specific type.
type Codec struct {
	t       reflect.Type
	kind    reflect.Kind
	elem    *Codec
	key     *Codec
	fields  []field
	zeroLen int
}

// New returns a Codec for values of type t,
// or an error if t is not supported.
func New(t reflect.Type) (*Codec, error)

// Encode returns the encoding of value.
// It is equivalent to giving [Codec.Append] an empty slice.
func (c *Codec) Encode(value any) []byte

// Append appends to out the encoding of value,
// whose type must be that of the Codec.
//
// It panics if the value is too deeply nested or cyclic.
func (c *Codec) Append(out []byte, value any) []byte

// Decode decodes data, which must be a valid encoding of the codec's
// type (T), and stores it in the variable of type T pointed to by the
// *T value in ptr.
func (c *Codec) Decode(data []byte, ptr any)
