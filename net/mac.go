// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

// A HardwareAddr represents a physical hardware address.
type HardwareAddr []byte

func (a HardwareAddr) String() string

// ParseMAC parses s as an IEEE 802 MAC-48, EUI-48, EUI-64, or a 20-octet
// IP over InfiniBand link-layer address using one of the following formats:
//
//	00:00:5e:00:53:01
//	02:00:5e:10:00:00:00:01
//	00:00:00:00:fe:80:00:00:00:00:00:00:02:00:5e:10:00:00:00:01
//	00-00-5e-00-53-01
//	02-00-5e-10-00-00-00-01
//	00-00-00-00-fe-80-00-00-00-00-00-00-02-00-5e-10-00-00-00-01
//	0000.5e00.5301
//	0200.5e10.0000.0001
//	0000.0000.fe80.0000.0000.0000.0200.5e10.0000.0001
//	00005e005301
func ParseMAC(s string) (hw HardwareAddr, err error)

// MarshalText implements the [encoding.TextMarshaler] interface.
// With 'GODEBUG=netmarshal=1', default starting in Go 1.30, the output
// is the same as [HardwareAddr.String].
// With 'GODEBUG=netmarshal=0', default in Go 1.28, the output
// is the base64 encoding of underlying bytes.
// When len(a) is zero, it returns an empty slice.
// Invalid HardwareAddr values are always encoded as base64 strings
// with no error.
func (a HardwareAddr) MarshalText() ([]byte, error)

// UnmarshalText implements the [encoding.TextUnmarshaler] interface.
// See [ParseMAC] for supported formats, except that an empty slice
// returns nil, and, for backwards compatibility, UnmarshalText treats
// a string with no colon, dash, or dot delimiters to be the base64
// encoding of the underlying HardwareAddr bytes,
// See [HardwareAddr.MarshalText] for details.
func (a *HardwareAddr) UnmarshalText(text []byte) error
