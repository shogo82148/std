// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package fcgi implements the FastCGI protocol.
//
// See https://fast-cgi.github.io/ for an unofficial mirror of the
// original documentation.
//
// Currently only the responder role is supported.
//
// # Security Considerations
//
// This package is not hardened against adversarial inputs
// and is out of scope for the [Go Security Policy].
// It should not be exposed to untrusted requests or
// used to execute untrusted CGI programs.
package fcgi
