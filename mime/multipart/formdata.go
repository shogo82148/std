// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package multipart

import (
	"github.com/shogo82148/std/errors"
	"github.com/shogo82148/std/io"
	"github.com/shogo82148/std/net/textproto"
)

// ErrMessageTooLarge is returned by [Reader.ReadForm] and [Reader.ReadFormWithLimits]
// if the message form data is too large to be processed.
var ErrMessageTooLarge = errors.New("multipart: message too large")

// FormLimits sets limits on the size of parsed multipart forms.
//
// The zero value permits storing 42 MB of data in memory,
// and an unlimited amount of data in temporary files on disk.
type FormLimits struct {
	// MaxMemory controls the maximum amount of memory that may be
	// used for parsed form data from all parts (keys, values,
	// file content, headers, and overhead).
	//
	// If zero, the limit is 10MB more than the MaxFileMemory limit.
	// If negative, parsing always fails.
	MaxMemory int64

	// MaxFileMemory controls the maximum amount of memory that may be
	// used for file data. This limit is capped to the MaxMemory limit.
	//
	// This limit mostly exists for historical reasons.
	// Most users can just set MaxMemory.
	//
	// If zero, the limit is MaxMemory.
	// If MaxMemory is also zero, the limit is 32MB.
	// If negative, file data is never stored in memory.
	MaxFileMemory int64

	// MaxFileDisk controls the maximum amount of file data that will be
	// stored in temporary disk files.
	//
	// If zero, there is no limit.
	// If negative, file data is never stored on disk.
	MaxFileDisk int64

	// MaxPartCount controls the maximum number of form parts
	// (both values and files) that will be parsed.
	//
	// If zero, the limit is the multipartmaxparts GODEBUG setting (1000 by default).
	// If negative, parsing always fails.
	MaxPartCount int

	// MaxHeaderValueCount controls the maximum number of header values
	// that will be stored in [FileHeader] values.
	//
	// If zero, the limit is the multipartmaxheaders GODEBUG setting (10000 by default).
	// If negative, part headers are not retained.
	MaxHeaderValueCount int
}

// ReadForm parses an entire multipart message whose parts have
// a Content-Disposition of "form-data".
// It stores up to maxMemory bytes + 10MB (reserved for non-file parts)
// in memory. File parts which can't be stored in memory will be stored on
// disk in temporary files.
// It returns [ErrMessageTooLarge] if all non-file parts can't be stored in
// memory.
//
// Most users should use [Reader.ReadFormWithLimits] instead,
// which gives better control over memory usage and permits control of
// temporary file usage.
func (r *Reader) ReadForm(maxMemory int64) (*Form, error)

// ReadFormWithLimits parses an entire multipart message whose parts have
// a Content-Disposition of "form-data".
//
// With a zero [FormLimits], it stores up to 42 MB of form data in memory
// and an unlimited amount of file data in temporary files on disk.
// Use [Form.RemoveAll] to remove temporary files.
//
// It returns [ErrMessageTooLarge] if the form exceeds any of the provided limits.
func (r *Reader) ReadFormWithLimits(limits FormLimits) (*Form, error)

// Form is a parsed multipart form.
// Its File parts are stored either in memory or on disk,
// and are accessible via the [*FileHeader]'s Open method.
// Its Value parts are stored as strings.
// Both are keyed by field name.
type Form struct {
	Value map[string][]string
	File  map[string][]*FileHeader
}

// RemoveAll removes any temporary files associated with a [Form].
func (f *Form) RemoveAll() error

// A FileHeader describes a file part of a multipart request.
type FileHeader struct {
	Filename string
	Header   textproto.MIMEHeader
	Size     int64

	content   []byte
	tmpfile   string
	tmpoff    int64
	tmpshared bool
}

// Open opens and returns the [FileHeader]'s associated File.
func (fh *FileHeader) Open() (File, error)

// File is an interface to access the file part of a multipart message.
// Its contents may be either stored in memory or on disk.
// If stored on disk, the File's underlying concrete type will be an *os.File.
type File interface {
	io.Reader
	io.ReaderAt
	io.Seeker
	io.Closer
}
