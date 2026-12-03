// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Indexed package export.
//
// The indexed export data format is an evolution of the previous
// binary export data format. Its chief contribution is introducing an
// index table, which allows efficient random access of individual
// declarations and inline function bodies. In turn, this allows
// avoiding unnecessary work for compilation units that import large
// packages.
//
//
// The top-level data format is structured as:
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
// uvarint (or varint) means a uint64 (or int64) written out using
// uvarint (or varint) encoding; bool means a uvarint 0 or 1.
//
// []T means a uvarint followed by that many T objects. In other
// words:
//
//     Len   uvarint
//     Elems [Len]T
//
// stringOff means a uvarint that indicates an offset within the
// Strings section. At that offset is another uvarint, followed by
// that many bytes, which form the string value.
//
// fileOff means a uvarint that indicates the offset within the Files
// section of a File record (see below).
//
// declOff means a uvarint that indicates an offset within the Data
// section where the associated declaration can be found.
//
//
// There are five kinds of declarations, distinguished by their first
// byte:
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
//     // "Automatic" declaration of each typeparam
//     type TypeParam struct {
//         Tag        byte // 'P'
//         Pos        Pos
//         Implicit   bool
//         Constraint typeOff
//     }
//
// typeOff means a uvarint that either indicates a predeclared type,
// or an offset into the Data section. If the uvarint is less than
// predeclReserved, then it indicates the index into the predeclared
// types list (see predeclared in bexport.go for order). Otherwise,
// subtracting predeclReserved yields the offset of a type descriptor.
//
// Value means a type, kind, and type-specific value. See
// (*exportWriter).value for details.
//
//
// There are several kinds of type descriptors, distinguished by an itag:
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
//     // Reference to a struct or interface literal of another
//     // package (shallow mode only; see typepath.go).
//     type ExternalType struct {
//         Tag  itag // externalType
//         Ref  LiteralRef
//     }
//
//     type LiteralRef struct {
//         PkgPath stringOff
//         Root    stringOff // name of exported package-level object
//         Steps   []uvarint // component indices; see typePath
//     }
//
//     // Reference to a type param declaration
//     type TypeParamType struct {
//         Tag     itag // typeParamType
//         Name    stringOff
//         PkgPath stringOff
//     }
//
//     // Instantiation of a generic type (like List[T2] or List[int])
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
// Since iexportVersionFullPos, position encoding is the same in deep
// and shallow mode. A Pos encodes either NoPos or a (file, offset)
// pair, where file is the unsigned index into FileIndex, and offset
// is the unsigned byte offset. To exploit locality we delta-encode
// adjacent offsets within a declaration or type descriptor, with
// initial state (0, 0). Each Pos record has one of three forms:
//
//     none
//     absolute   (file, offset uint)
//     relative   (Δoffset int)
//
// represented as follows:
//
//     type Pos struct {
//         X      varint
//         Offset uvarint // present iff X is positive odd
//     }
//
//     X == -1        => none     (NoPos, no state change)
//     X even         => relative (same file, offset += X>>1)
//     X positive odd => absolute (file = X>>1, offset = Offset)
//
// Negative odd X values are invalid.
// (Both 'none' and zero 'relative' records are rare in practice.
//
// Each element FileIndex[i] gives the offset within Files of the ith
// File record:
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
// Lines is a sparse table of the start offsets of (only) the lines
// that contain a position mentioned in the data, in increasing order.
// Each element encodes a (0-based) line index and its start offset
// relative to the previous element (initially (0, 0)): DeltaIndex is
// index - prev.index, and ResidualOffset is the residual of offset
// relative to the prediction prev.offset + DeltaIndex*avg, where
// avg = Size / max(1, LineCount) is the mean line length.
// See [writeLines].
//
// Infos is a synthesized list of //line directive information, in the
// form of arguments to [token.File.AddLineColumnInfo] (Column 0 means
// unknown), with offsets delta-encoded relative to the previous entry
// (initially 0). The entries do not generally correspond to the
// original directives, which may lie on unrecorded lines, but cause
// the decoder's token.File to compute the same adjusted position as
// the original for every mentioned position. See [writeLineInfos].
//
// See [exportWriter.posV3] and [iexporter.encodeFile] for the implementation.
//
// In earlier versions, deep mode used [exportWriter.posV1], in which
// Pos encodes a file:line:column triple, incorporating a simple delta
// encoding scheme within a data object. (Earlier shallow data,
// which has no compatibility guarantee, used an encoding that is no
// longer supported.)

package exportdata
