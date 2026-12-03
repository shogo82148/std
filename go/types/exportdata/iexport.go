// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// indexed 形式のパッケージエクスポート。
//
// indexed エクスポートデータ形式は、以前のバイナリーエクスポートデータ形式を
// 発展させたものです。主な貢献は索引テーブルの導入で、個々の宣言や
// インライン関数本体への効率的なランダムアクセスを可能にします。
// その結果、大きなパッケージをインポートするコンパイル単位で
// 不要な作業を避けられます。
//
//
// トップレベルのデータ形式は次のように構成されます:
//
//     Header struct {
//         Tag        byte    // 'i' = "indexed" format
//         Version    uvarint
//         Shallow    bool    // since iexportVersionShallowFlag
//         StringSize uvarint
//         FileSize   uvarint // since iexportVersionFullPos
//         DataSize   uvarint
//     }
//
//     Strings [StringSize]byte
//     Files   [FileSize]byte // since iexportVersionFullPos; see File below
//     Data    [DataSize]byte
//
//     MainIndex []struct{
//         PkgPath   stringOff
//         PkgName   stringOff
//         PkgHeight uvarint
//
//         Decls []struct{
//             Name   stringOff
//             Offset declOff
//         }
//     }
//
//     FileIndex []fileOff // since iexportVersionFullPos
//
// uvarint (または varint) は、uvarint (または varint) エンコーディングで書き出された
// uint64 (または int64) を意味します。bool は uvarint の 0 または 1 を意味します。
//
// []T は、uvarint とそれに続くその個数の T オブジェクトを意味します。
// 言い換えると:
//
//     Len   uvarint
//     Elems [Len]T
//
// stringOff は、Strings セクション内のオフセットを示す uvarint を意味します。
// そのオフセットには別の uvarint があり、それに続くその個数のバイトが
// 文字列の値を形成します。
//
// fileOff は、Files セクション内の File レコード（後述）のオフセットを示す
// uvarint を意味します。
//
// declOff は、関連する宣言が見つかる Data セクション内のオフセットを示す
// uvarint を意味します。
//
//
// 宣言には 5 種類あり、最初のバイトで区別されます:
//
//     type Var struct {
//         Tag  byte // 'V'
//         Pos  Pos
//         Type typeOff
//     }
//
//     type Func struct {
//         Tag       byte // 'F' or 'G'
//         Pos       Pos
//         TypeParams []typeOff  // only present if Tag == 'G'
//         Signature Signature
//     }
//
//     type Const struct {
//         Tag   byte // 'C'
//         Pos   Pos
//         Value Value
//     }
//
//     type Type struct {
//         Tag        byte // 'T' or 'U'
//         Pos        Pos
//         TypeParams []typeOff  // only present if Tag == 'U'
//         Underlying typeOff
//
//         Methods []struct{  // omitted if Underlying is an interface type
//             Pos       Pos
//             Name      stringOff
//             Recv      Param
//             Signature Signature
//         }
//     }
//
//     type Alias struct {
//         Tag  byte // 'A' or 'B'
//         Pos  Pos
//         TypeParams []typeOff  // only present if Tag == 'B'
//         Type typeOff
//     }
//
//     // 各型パラメーターの「自動的な」宣言
//     type TypeParam struct {
//         Tag        byte // 'P'
//         Pos        Pos
//         Implicit   bool
//         Constraint typeOff
//     }
//
// typeOff は、事前宣言された型、または Data セクションへのオフセットを示す
// uvarint を意味します。uvarint が predeclReserved より小さい場合は、
// 事前宣言された型のリストへのインデックスを示します（順序は bexport.go の
// predeclared を参照してください）。そうでない場合は、predeclReserved を引くと
// 型ディスクリプターのオフセットが得られます。
//
// Value は、型、種別、および型固有の値を意味します。詳細は
// (*exportWriter).value を参照してください。
//
//
// 型ディスクリプターには複数の種類があり、itag で区別されます:
//
//     type DefinedType struct {
//         Tag     itag // definedType
//         Name    stringOff
//         PkgPath stringOff
//     }
//
//     type PointerType struct {
//         Tag  itag // pointerType
//         Elem typeOff
//     }
//
//     type SliceType struct {
//         Tag  itag // sliceType
//         Elem typeOff
//     }
//
//     type ArrayType struct {
//         Tag  itag // arrayType
//         Len  uint64
//         Elem typeOff
//     }
//
//     type ChanType struct {
//         Tag  itag   // chanType
//         Dir  uint64 // 1 RecvOnly; 2 SendOnly; 3 SendRecv
//         Elem typeOff
//     }
//
//     type MapType struct {
//         Tag  itag // mapType
//         Key  typeOff
//         Elem typeOff
//     }
//
//     type FuncType struct {
//         Tag       itag // signatureType
//         PkgPath   stringOff
//         Signature Signature
//     }
//
//     type StructType struct {
//         Tag     itag // structType
//         PkgPath stringOff
//         Fields []struct {
//             Pos      Pos
//             Name     stringOff
//             Type     typeOff
//             Embedded bool
//             Note     stringOff
//         }
//     }
//
//     type InterfaceType struct {
//         Tag     itag // interfaceType
//         PkgPath stringOff
//         Embeddeds []struct {
//             Pos  Pos
//             Type typeOff
//         }
//         Methods []struct {
//             Pos       Pos
//             Name      stringOff
//             Signature Signature
//         }
//     }
//
//     // 別のパッケージの構造体リテラルまたはインターフェースリテラルへの参照
//     // （shallow モードのみ。typepath.go を参照）。
//     type ExternalType struct {
//         Tag  itag // externalType
//         Ref  LiteralRef
//     }
//
//     type LiteralRef struct {
//         PkgPath stringOff
//         Root    stringOff // エクスポートされたパッケージレベルのオブジェクトの名前
//         Steps   []uvarint // コンポーネントのインデックス。typePath を参照
//     }
//
//     // 型パラメーター宣言への参照
//     type TypeParamType struct {
//         Tag     itag // typeParamType
//         Name    stringOff
//         PkgPath stringOff
//     }
//
//     // ジェネリック型のインスタンス化（List[T2] や List[int] など）
//     type InstanceType struct {
//         Tag     itag // instanceType
//         Pos     pos
//         TypeArgs []typeOff
//         BaseType typeOff
//     }
//
//     type UnionType struct {
//         Tag     itag // interfaceType
//         Terms   []struct {
//             tilde bool
//             Type  typeOff
//         }
//     }
//
//
//
//     type Signature struct {
//         Params   []Param
//         Results  []Param
//         Variadic bool  // omitted if Results is empty
//     }
//
//     type Param struct {
//         Pos  Pos
//         Name stringOff
//         Type typOff
//     }
//
// iexportVersionFullPos 以降、位置のエンコーディングは deep モードと
// shallow モードで同じです。Pos は NoPos または (file, offset) の組をエンコードします。
// file は FileIndex への符号なしインデックス、offset は符号なしのバイトオフセットです。
// 局所性を利用するため、宣言または型ディスクリプター内の隣接するオフセットは、
// 初期状態を (0, 0) として差分エンコードされます。各 Pos レコードは
// 次の 3 つの形式のいずれかです:
//
//     none
//     absolute   (file, offset uint)
//     relative   (Δoffset int)
//
// 次のように表現されます:
//
//     type Pos struct {
//         X      varint
//         Offset uvarint // X が正の奇数の場合にのみ存在
//     }
//
//     X == -1        => none     (NoPos、状態の変更なし)
//     X が偶数        => relative (同じファイル、offset += X>>1)
//     X が正の奇数    => absolute (file = X>>1, offset = Offset)
//
// 負の奇数の X の値は無効です。
// ('none' レコードも、ゼロの 'relative' レコードも、実際にはまれです。
//
// FileIndex[i] の各要素は、i 番目の File レコードの Files 内でのオフセットを
// 示します:
//
//     type File struct {
//         Name      stringOff
//         Size      uvarint
//         LineCount uvarint
//         Lines     []struct {
//             DeltaIndex     uvarint
//             ResidualOffset varint
//         }
//         Infos     []struct {
//             DeltaOffset uvarint
//             Filename    stringOff
//             Line        uvarint
//             Column      uvarint
//         }
//     }
//
// Lines は、データで言及されている位置を含む行（のみ）の開始オフセットを
// 昇順に並べたスパースなテーブルです。各要素は、（0 始まりの）行インデックスと、
// 直前の要素（初期値は (0, 0)）に対する相対的な開始オフセットをエンコードします。
// DeltaIndex は index - prev.index で、ResidualOffset は、予測値
// prev.offset + DeltaIndex*avg に対する offset の残差です。
// ここで avg = Size / max(1, LineCount) は平均の行の長さです。
// [writeLines] を参照してください。
//
// Infos は、//line ディレクティブの情報を合成したリストで、
// [token.File.AddLineColumnInfo] への引数の形式をとります（Column 0 は不明を意味します）。
// オフセットは直前のエントリ（初期値は 0）に対する差分でエンコードされます。
// エントリは一般に元のディレクティブ（記録されていない行にある場合があります）には
// 対応しませんが、デコーダーの token.File が、言及されているすべての位置について
// 元と同じ調整済みの位置を計算できるようにします。[writeLineInfos] を参照してください。
//
// 実装については、[exportWriter.posV3] と [iexporter.encodeFile] を参照してください。
//
// 以前のバージョンでは、deep モードは [exportWriter.posV1] を使用していました。
// そこでは Pos が file:line:column の 3 つ組をエンコードし、データオブジェクト内で
// 単純な差分エンコーディング方式を採用していました。（それ以前の shallow データには
// 互換性の保証がなく、現在はサポートされていないエンコーディングを使用していました。）

package exportdata
