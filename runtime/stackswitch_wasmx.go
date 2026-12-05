// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (wasm && wasm.stackswitch) || (wasm32 && wasm32.stackswitch)

// Continuation table for WebAssembly stack switching (GOWASM=stackswitch).
//
// With stack switching, a g's WebAssembly execution stack is a continuation,
// a reference of type (ref null $cont). Reference values are opaque and
// cannot be stored in linear memory, so they cannot live in a g. Instead the
// linker declares a continuation table, wasm table wasmContTable, and each
// live g whose goroutine has started owns one slot of it, recorded in
// g.wasmCont.index. A slot holds the g's suspended continuation, or null if
// it has none: the slot is new, or wasm_resume has taken the continuation
// out to resume it.
//
// When a goroutine exits, its frames are abandoned and its continuation
// stays suspended. It goes to a pool of continuations (wasmContFree), and
// the next goroutine that needs one, on any g, takes it from there and
// unwinds the dead frames to wasm_goentry, which starts the new goroutine
// on the same Wasm stack. So the number of continuations ever created stays
// close to the peak number of goroutines that have begun executing and not
// yet exited, not the number of g's, which can be far larger (a program may
// start many goroutines before any of them runs). That matters because each
// continuation holds an engine stack, which costs far more than a
// goroutine's starting Go stack, and engines can hold only so many.
// Continuations are never finished; like the g's, they live as long as the
// program.
//
// Index 0 means no slot, and slot 0 is unused. m0.g0 never has one: it has
// no continuation, and its code runs on the Wasm stack of the goroutine that
// switched to it. Other g's get a slot lazily, when wasm_scheduler_loop first
// resumes them (see wasmContStart): the slot of the most recently pooled
// continuation, which comes with it, or a new one. A dead g pools its
// continuation together with its slot and goes back to index 0. So the table
// holds only unused slot 0, slots owned by live goroutines that have
// started, slots in the pool, and null slots reserved for nested host
// callbacks (see wasmHostEnter), not one per g. Slots are never freed.
//
// WebAssembly runs a single thread, so the allocation state below needs no locking.

package runtime
