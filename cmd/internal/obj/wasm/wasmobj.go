// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package wasm

import (
	"github.com/shogo82148/std/cmd/internal/obj"
	"github.com/shogo82148/std/cmd/internal/sys"
)

var Register = map[string]int16{
	"SP":    REG_SP,
	"CTXT":  REG_CTXT,
	"g":     REG_g,
	"RET0":  REG_RET0,
	"RET1":  REG_RET1,
	"RET2":  REG_RET2,
	"RET3":  REG_RET3,
	"PAUSE": REG_PAUSE,

	"R0":  REG_R0,
	"R1":  REG_R1,
	"R2":  REG_R2,
	"R3":  REG_R3,
	"R4":  REG_R4,
	"R5":  REG_R5,
	"R6":  REG_R6,
	"R7":  REG_R7,
	"R8":  REG_R8,
	"R9":  REG_R9,
	"R10": REG_R10,
	"R11": REG_R11,
	"R12": REG_R12,
	"R13": REG_R13,
	"R14": REG_R14,
	"R15": REG_R15,

	"F0":  REG_F0,
	"F1":  REG_F1,
	"F2":  REG_F2,
	"F3":  REG_F3,
	"F4":  REG_F4,
	"F5":  REG_F5,
	"F6":  REG_F6,
	"F7":  REG_F7,
	"F8":  REG_F8,
	"F9":  REG_F9,
	"F10": REG_F10,
	"F11": REG_F11,
	"F12": REG_F12,
	"F13": REG_F13,
	"F14": REG_F14,
	"F15": REG_F15,

	"F16": REG_F16,
	"F17": REG_F17,
	"F18": REG_F18,
	"F19": REG_F19,
	"F20": REG_F20,
	"F21": REG_F21,
	"F22": REG_F22,
	"F23": REG_F23,
	"F24": REG_F24,
	"F25": REG_F25,
	"F26": REG_F26,
	"F27": REG_F27,
	"F28": REG_F28,
	"F29": REG_F29,
	"F30": REG_F30,
	"F31": REG_F31,

	"V0":  REG_V0,
	"V1":  REG_V1,
	"V2":  REG_V2,
	"V3":  REG_V3,
	"V4":  REG_V4,
	"V5":  REG_V5,
	"V6":  REG_V6,
	"V7":  REG_V7,
	"V8":  REG_V8,
	"V9":  REG_V9,
	"V10": REG_V10,
	"V11": REG_V11,
	"V12": REG_V12,
	"V13": REG_V13,
	"V14": REG_V14,
	"V15": REG_V15,

	"PC_B": REG_PC_B,
}

// GoFuncTypeIndex is the type section index of the Go function signature
// (PC_B i32) -> (i32). Must match newTypes in cmd/link/internal/wasm.
const GoFuncTypeIndex = 0

// EmptyFuncTypeIndex is the type section index of the function signature
// () -> (), used for all tags and as the underlying function type of
// ContinuationTypeIndex under GOWASM=stackswitch.
// Must match initStackSwitchingTypes in cmd/link/internal/wasm.
const EmptyFuncTypeIndex = 1

// ContinuationTypeIndex is the type section index of the continuation type
// (cont $EmptyFuncTypeIndex) under GOWASM=stackswitch.
// Must match initStackSwitchingTypes in cmd/link/internal/wasm.
const ContinuationTypeIndex = 2

// Wasm tag indices declared by the linker under GOWASM=stackswitch. Throw and
// TryTable take ExitTagIndex as a required constant operand; Suspend takes
// YieldTagIndex. Must match wasmYieldTag and wasmExitTag in
// runtime/stackswitch_wasmx.go.
const (
	// YieldTagIndex is the index of the $yield tag, which Suspend and
	// Resume use to switch goroutine continuations.
	YieldTagIndex = 0
	// ExitTagIndex is the index of the $exit tag, which Throw raises to
	// unwind to an enclosing TryTable and return to the host.
	ExitTagIndex = 1
	// NumTags is the number of Wasm tags declared under GOWASM=stackswitch.
	NumTags = 2
)

var Linkwasm = obj.LinkArch{
	Arch:       sys.ArchWasm,
	Init:       instinit,
	Preprocess: preprocess,
	Assemble:   assemble,
	UnaryDst:   unaryDst,
}

// Linkwasm32 uses the wasm backend with 32-bit pointers.
var Linkwasm32 = obj.LinkArch{
	Arch:       sys.ArchWasm32,
	Init:       instinit,
	Preprocess: preprocess,
	Assemble:   assemble,
	UnaryDst:   unaryDst,
}

const (
	/* mark flags */
	WasmImport = 1 << 0
)

const (
	// This is a special wasm module name that when used as the module name
	// in //go:wasmimport will cause the generated code to pass the stack pointer
	// directly to the imported function. In other words, any function that
	// uses the gojs module understands the internal Go WASM ABI directly.
	GojsModule = "gojs"
)
