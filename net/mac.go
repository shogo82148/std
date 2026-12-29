// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

// HardwareAddrは物理的なハードウェアアドレスを表します。
type HardwareAddr []byte

func (a HardwareAddr) String() string

// ParseMACは、次のいずれかの形式で定義されたIEEE 802 MAC-48、EUI-48、EUI-64、または20オクテットのIP over InfiniBandリンク層アドレスとしてsを解析します：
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

// MarshalText は [encoding.TextMarshaler] インターフェースを実装します。
// 'GODEBUG=netmarshal=1'（Go 1.30 からデフォルト）の場合、出力は
// [HardwareAddr.String] と同じになります。
// 'GODEBUG=netmarshal=0'（Go 1.28 のデフォルト）の場合、出力は
// 基になるバイト列の base64 エンコーディングになります。
// len(a) がゼロの場合、空のスライスを返します。
// 無効な HardwareAddr の値は、エラーなしで常に base64 文字列としてエンコードされます。
func (a HardwareAddr) MarshalText() ([]byte, error)

// UnmarshalText は [encoding.TextUnmarshaler] インターフェースを実装します。
// サポートされる形式については [ParseMAC] を参照してください。ただし、空のスライスは
// nil を返します。また、後方互換性のため、UnmarshalText は
// コロン、ダッシュ、ドットの区切り文字を含まない文字列を、
// 基になる HardwareAddr のバイト列の base64 エンコーディングとして扱います。
// 詳細は [HardwareAddr.MarshalText] を参照してください。
func (a *HardwareAddr) UnmarshalText(text []byte) error
