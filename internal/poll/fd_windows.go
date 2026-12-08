// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package poll

import (
	"github.com/shogo82148/std/runtime"
	"github.com/shogo82148/std/sync"
	"github.com/shogo82148/std/syscall"
)

// InitWSA initiates the use of the Winsock DLL by the current process.
// It is called from the net package at init time to avoid
// loading ws2_32.dll when net is not used.
var InitWSA = sync.OnceFunc(func() {
	var d syscall.WSAData
	e := syscall.WSAStartup(uint32(0x202), &d)
	if e != nil {
		initErr = e
	}
})

// FD is a file descriptor. The net and os packages embed this type in
// a larger type representing a network connection or OS file.
type FD struct {
	// Lock sysfd and serialize access to Read and Write methods.
	fdmu fdMutex

	// System file descriptor. Immutable until Close.
	Sysfd syscall.Handle

	// I/O poller.
	pd pollDesc

	// Coordination of I/O cancellation.
	ioCancel ioCancelState

	// lazyInit is set by Init before the FD is made available to callers.
	// initOnce serializes first use; initMu protects initialization against
	// Close and DisassociateIOCP. Close cancels I/O before waiting for initMu,
	// and DisassociateIOCP only tries to lock it.
	lazyInit bool
	initOnce sync.Once
	initMu   sync.Mutex
	skipIOCP bool

	// The file offset for the next read or write.
	// Overlapped IO operations don't use the real file pointer,
	// so we need to keep track of the offset ourselves.
	// Read and Write only use this for kindFile.
	// Protected by both the read and write locks.
	offset int64

	// For console I/O.
	lastbits       []byte
	readuint16     []uint16
	readbyte       []byte
	readbyteOffset int

	// Semaphore signaled when file is closed.
	csema uint32

	// Whether to wait for an IOCP completion packet for operations that
	// complete synchronously. Only used while associated is true.
	waitOnSuccess bool

	// Whether this is a streaming descriptor, as opposed to a
	// packet-based descriptor like a UDP socket.
	IsStream bool

	// Whether a zero byte read indicates EOF. This is false for a
	// message based socket connection.
	ZeroReadIsEOF bool

	// KeepFileCompletionModes prevents Init from changing the file object's
	// completion notification modes.
	KeepFileCompletionModes bool

	// Whether the handle is owned by os.File.
	isFile bool

	// Whether this is a socket that had no local port when net.FileConn
	// or net.FilePacketConn wrapped it. Unused on Windows.
	Unbound bool

	// The kind of this file.
	kind fileKind

	// Whether FILE_FLAG_OVERLAPPED was not set when opening the file.
	isBlocking bool

	// Whether the handle is currently associated with the IOCP.
	associated bool

	// readPinner and writePinner are automatically unpinned
	// before execIO returns.
	readPinner  runtime.Pinner
	writePinner runtime.Pinner
}

// Init initializes the FD. The Sysfd field should already be set.
// This can be called multiple times on a single FD.
// The net argument is a network name from the net package (e.g., "tcp"),
// or "file", "console", or "pipe".
// The overlapped argument reports whether the handle was opened for overlapped I/O.
// Such handles use the runtime poller when possible, or explicit events otherwise.
// If overlapped is nil, mode detection and poller initialization are deferred
// until first use.
func (fd *FD) Init(net string, overlapped *bool) error

// DisassociateIOCP disassociates the file handle from the IOCP.
// The disassociate operation will not succeed if there is any
// in-progress I/O operation on the file handle.
func (fd *FD) DisassociateIOCP() error

// Close closes the FD. The underlying file descriptor is closed by
// the destroy method when there are no remaining references.
func (fd *FD) Close() error

// Read implements io.Reader.
func (fd *FD) Read(buf []byte) (int, error)

var ReadConsole = syscall.ReadConsole

// Pread emulates the Unix pread system call.
func (fd *FD) Pread(buf []byte, off int64) (int, error)

// ReadFrom wraps the recvfrom network call.
func (fd *FD) ReadFrom(buf []byte) (int, syscall.Sockaddr, error)

// ReadFromInet4 wraps the recvfrom network call for IPv4.
func (fd *FD) ReadFromInet4(buf []byte, sa4 *syscall.SockaddrInet4) (int, error)

// ReadFromInet6 wraps the recvfrom network call for IPv6.
func (fd *FD) ReadFromInet6(buf []byte, sa6 *syscall.SockaddrInet6) (int, error)

// Write implements io.Writer.
func (fd *FD) Write(buf []byte) (int, error)

// Pwrite emulates the Unix pwrite system call.
func (fd *FD) Pwrite(buf []byte, off int64) (int, error)

// Writev emulates the Unix writev system call.
func (fd *FD) Writev(buf *[][]byte) (int64, error)

// WriteTo wraps the sendto network call.
func (fd *FD) WriteTo(buf []byte, sa syscall.Sockaddr) (int, error)

// WriteToInet4 is WriteTo, specialized for syscall.SockaddrInet4.
func (fd *FD) WriteToInet4(buf []byte, sa4 *syscall.SockaddrInet4) (int, error)

// WriteToInet6 is WriteTo, specialized for syscall.SockaddrInet6.
func (fd *FD) WriteToInet6(buf []byte, sa6 *syscall.SockaddrInet6) (int, error)

// Call ConnectEx. This doesn't need any locking, since it is only
// called when the descriptor is first created. This is here rather
// than in the net package so that it can use fd.wop.
func (fd *FD) ConnectEx(ra syscall.Sockaddr) error

// Accept handles accepting a socket. The sysSocket parameter is used
// to allocate the net socket.
func (fd *FD) Accept(sysSocket func() (syscall.Handle, error)) (syscall.Handle, []syscall.RawSockaddrAny, uint32, string, error)

// Seek wraps syscall.Seek.
func (fd *FD) Seek(offset int64, whence int) (int64, error)

// Fchmod updates syscall.ByHandleFileInformation.Fileattributes when needed.
func (fd *FD) Fchmod(mode uint32) error

// Fchdir wraps syscall.Fchdir.
func (fd *FD) Fchdir() error

// GetFileType wraps syscall.GetFileType.
func (fd *FD) GetFileType() (uint32, error)

// GetFileInformationByHandle wraps GetFileInformationByHandle.
func (fd *FD) GetFileInformationByHandle(data *syscall.ByHandleFileInformation) error

// RawRead invokes the user-defined function f for a read operation.
func (fd *FD) RawRead(f func(uintptr) bool) error

// RawWrite invokes the user-defined function f for a write operation.
func (fd *FD) RawWrite(f func(uintptr) bool) error

// ReadMsg wraps the WSARecvMsg network call.
func (fd *FD) ReadMsg(p []byte, oob []byte, flags int) (int, int, int, syscall.Sockaddr, error)

// ReadMsgInet4 is ReadMsg, but specialized to return a syscall.SockaddrInet4.
func (fd *FD) ReadMsgInet4(p []byte, oob []byte, flags int, sa4 *syscall.SockaddrInet4) (int, int, int, error)

// ReadMsgInet6 is ReadMsg, but specialized to return a syscall.SockaddrInet6.
func (fd *FD) ReadMsgInet6(p []byte, oob []byte, flags int, sa6 *syscall.SockaddrInet6) (int, int, int, error)

// WriteMsg wraps the WSASendMsg network call.
func (fd *FD) WriteMsg(p []byte, oob []byte, sa syscall.Sockaddr) (int, int, error)

// WriteMsgInet4 is WriteMsg specialized for syscall.SockaddrInet4.
func (fd *FD) WriteMsgInet4(p []byte, oob []byte, sa *syscall.SockaddrInet4) (int, int, error)

// WriteMsgInet6 is WriteMsg specialized for syscall.SockaddrInet6.
func (fd *FD) WriteMsgInet6(p []byte, oob []byte, sa *syscall.SockaddrInet6) (int, int, error)

func DupCloseOnExec(fd int) (int, string, error)
