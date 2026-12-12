// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// HTTP Request reading and parsing.

package http

import (
	"github.com/shogo82148/std/bufio"
	"github.com/shogo82148/std/context"
	"github.com/shogo82148/std/crypto/tls"
	"github.com/shogo82148/std/errors"
	"github.com/shogo82148/std/io"
	"github.com/shogo82148/std/mime/multipart"
	"github.com/shogo82148/std/net/url"
)

// ErrMissingFile is returned by FormFile when the provided file field name
// is either not present in the request or not a file field.
var ErrMissingFile = errors.New("http: no such file")

// ProtocolError represents an HTTP protocol error.
//
// Deprecated: Not all errors in the http package related to protocol errors
// are of type ProtocolError.
type ProtocolError struct {
	ErrorString string
}

func (pe *ProtocolError) Error() string

// Is lets http.ErrNotSupported match errors.ErrUnsupported.
func (pe *ProtocolError) Is(err error) bool

var (
	// ErrNotSupported indicates that a feature is not supported.
	//
	// It is returned by ResponseController methods to indicate that
	// the handler does not support the method, and by the Push method
	// of Pusher implementations to indicate that HTTP/2 Push support
	// is not available.
	ErrNotSupported = &ProtocolError{"feature not supported"}

	// Deprecated: ErrUnexpectedTrailer is no longer returned by
	// anything in the net/http package. Callers should not
	// compare errors against this variable.
	ErrUnexpectedTrailer = &ProtocolError{"trailer header without chunked transfer encoding"}

	// ErrMissingBoundary is returned by Request.MultipartReader when the
	// request's Content-Type does not include a "boundary" parameter.
	ErrMissingBoundary = &ProtocolError{"no multipart boundary param in Content-Type"}

	// ErrNotMultipart is returned by Request.MultipartReader when the
	// request's Content-Type is not multipart/form-data.
	ErrNotMultipart = &ProtocolError{"request Content-Type isn't multipart/form-data"}

	// Deprecated: ErrHeaderTooLong is no longer returned by
	// anything in the net/http package. Callers should not
	// compare errors against this variable.
	ErrHeaderTooLong = &ProtocolError{"header too long"}

	// Deprecated: ErrShortBody is no longer returned by
	// anything in the net/http package. Callers should not
	// compare errors against this variable.
	ErrShortBody = &ProtocolError{"entity body too short"}

	// Deprecated: ErrMissingContentLength is no longer returned by
	// anything in the net/http package. Callers should not
	// compare errors against this variable.
	ErrMissingContentLength = &ProtocolError{"missing ContentLength in HEAD response"}
)

// A Request represents an HTTP request received by a server
// or to be sent by a client.
//
// The field semantics differ slightly between client and server
// usage. In addition to the notes on the type's fields, see the
// documentation for [Request.Write] and [RoundTripper].
//
// Request provides methods which retrieve information from
// URL query parameters and form data in the request body.
// The first call to such a method stores the parsed query parameters
// and/or form data in fields on the Request. Subsequent calls
// access the stored data and do not reparse.
//
// URL query parameters:
//
//   - [Request.ParseQuery] parses [Request.URL]'s RawQuery field.
//   - [Request.ParseQueryWithLimits] parses with explicit limits.
//   - [Request.QueryValue] returns a query value (parsing if needed).
//   - [Request.Query] holds the parsed query.
//
// application/x-www-form-urlencoded forms:
//
//   - [Request.ParsePostForm] parses [Request.Body].
//   - [Request.ParsePostFormWithLimits] parses with explicit limits.
//   - [Request.PostFormValue] returns a form value (parsing if needed).
//   - [Request.PostForm] holds the parsed form.
//
// multipart/form-data forms:
//
//   - [Request.ParseMultipartForm] parses [Request.Body]
//     (can also parse urlencoded forms, see the method documentation).
//   - [Request.ParseMultipartFormWithLimits] parses with explicit limits.
//   - [Request.PostFormValue] returns a form value (parsing if needed).
//   - [Request.FormFile] returns a file in the form (parsing if needed).
//   - [Request.MultipartForm] holds the parsed form.
//
// The [Request.ParseForm] and [Request.FormValue] methods and the [Request.Form] field
// operate on or hold both URL query parameters and form data. Users who want to operate on
// a specific type of data should use one of the more focused methods listed above.
//
// The [Request.FormValue] and [Request.PostFormValue] methods will parse both
// application/x-www-form-urlencoded and multipart/form-data forms, depending on
// the value of the Content-Type header.
// For server requests, the [Server.DisableImplicitMultipartForm] configuration
// field can disable implicit multipart form parsing, causing these methods to
// only parse application/x-www-form-urlencoded forms (but still return data
// from multipart forms explicitly parsed with [Request.ParseMultipartForm]).
//
// Parse functions (both explicit such as ParseQuery and implicit such as QueryValue)
// limit the size of parsed data. The default limit for all parsers is equivalent to
// calling the ...WithLimits function with the zero value of its parameter.
// ([Request.ParseMultipartForm] takes a single limit as a parameter and differs slightly;
// see the method documentation for details.)
//
//	// Parse with default limit (both are equivalent):
//	req.ParseQuery()
//	req.ParseQueryWithLimits({})
//
//	// Parse with an explicit limit:
//	req.ParseQueryWithLimits({
//		MaxValueCount: 100,
//	})
//
// For server requests, new default limits may be set using [Server]
// configuration fields:
//
//   - [Server.QueryLimits]
//   - [Server.PostFormLimits]
//   - [Server.MultipartFormLimits]
type Request struct {
	// Method specifies the HTTP method (GET, POST, PUT, etc.).
	// For client requests, an empty string means GET.
	Method string

	// URL specifies either the URI being requested (for server
	// requests) or the URL to access (for client requests).
	//
	// For server requests, the URL is parsed from the URI
	// supplied on the Request-Line as stored in RequestURI.  For
	// most requests, fields other than Path and RawQuery will be
	// empty. (See RFC 7230, Section 5.3)
	//
	// For client requests, the URL's Host specifies the server to
	// connect to, while the Request's Host field optionally
	// specifies the Host header value to send in the HTTP
	// request.
	URL *url.URL

	// The protocol version for incoming server requests.
	//
	// For client requests, these fields are ignored. The HTTP
	// client code always uses either HTTP/1.1 or HTTP/2.
	// See the docs on Transport for details.
	Proto      string
	ProtoMajor int
	ProtoMinor int

	// Header contains the request header fields either received
	// by the server or to be sent by the client.
	//
	// If a server received a request with header lines,
	//
	//	Host: example.com
	//	accept-encoding: gzip, deflate
	//	Accept-Language: en-us
	//	fOO: Bar
	//	foo: two
	//
	// then
	//
	//	Header = map[string][]string{
	//		"Accept-Encoding": {"gzip, deflate"},
	//		"Accept-Language": {"en-us"},
	//		"Foo": {"Bar", "two"},
	//	}
	//
	// For incoming requests, the Host header is promoted to the
	// Request.Host field and removed from the Header map.
	//
	// HTTP defines that header names are case-insensitive. The
	// request parser implements this by using CanonicalHeaderKey,
	// making the first character and any characters following a
	// hyphen uppercase and the rest lowercase.
	//
	// For client requests, certain headers such as Content-Length
	// and Connection are automatically written when needed and
	// values in Header may be ignored. See the documentation
	// for the Request.Write method.
	Header Header

	// Body is the request's body.
	//
	// For client requests, a nil body means the request has no
	// body, such as a GET request. The HTTP Client's Transport
	// is responsible for calling the Close method.
	//
	// For server requests, the Request Body is always non-nil
	// but will return EOF immediately when no body is present.
	// The Server will close the request body. The ServeHTTP
	// Handler does not need to.
	//
	// Body must allow Read to be called concurrently with Close.
	// In particular, calling Close should unblock a Read waiting
	// for input.
	Body io.ReadCloser

	// GetBody defines an optional func to return a new copy of
	// Body. It is used for client requests when a redirect requires
	// reading the body more than once. Use of GetBody still
	// requires setting Body.
	//
	// For server requests, it is unused.
	GetBody func() (io.ReadCloser, error)

	// ContentLength records the length of the associated content.
	// The value -1 indicates that the length is unknown.
	// Values >= 0 indicate that the given number of bytes may
	// be read from Body.
	//
	// For client requests, a value of 0 with a non-nil Body is
	// also treated as unknown.
	ContentLength int64

	// TransferEncoding lists the transfer encodings from outermost to
	// innermost. An empty list denotes the "identity" encoding.
	// TransferEncoding can usually be ignored; chunked encoding is
	// automatically added and removed as necessary when sending and
	// receiving requests.
	TransferEncoding []string

	// Close indicates whether to close the connection after
	// replying to this request (for servers) or after sending this
	// request and reading its response (for clients).
	//
	// For server requests, the HTTP server handles this automatically
	// and this field is not needed by Handlers.
	//
	// For client requests, setting this field prevents re-use of
	// TCP connections between requests to the same hosts, as if
	// Transport.DisableKeepAlives were set.
	Close bool

	// For server requests, Host specifies the host on which the
	// URL is sought. For HTTP/1 (per RFC 7230, section 5.4), this
	// is either the value of the "Host" header or the host name
	// given in the URL itself. For HTTP/2, it is the value of the
	// ":authority" pseudo-header field.
	// It may be of the form "host:port". For international domain
	// names, Host may be in Punycode or Unicode form. Use
	// golang.org/x/net/idna to convert it to either format if
	// needed.
	// To prevent DNS rebinding attacks, server Handlers should
	// validate that the Host header has a value for which the
	// Handler considers itself authoritative. The included
	// ServeMux supports patterns registered to particular host
	// names and thus protects its registered Handlers.
	//
	// For client requests, Host optionally overrides the Host
	// header to send. If empty, the Request.Write method uses
	// the value of URL.Host. Host may contain an international
	// domain name.
	Host string

	// Form contains the parsed form data, including both the URL
	// field's query parameters and the PATCH, POST, or PUT form data.
	// This field is only available after ParseForm is called.
	// The HTTP client ignores Form and uses Body instead.
	//
	// Prefer using the Query or PostForm fields instead,
	// which include URL query parameters and post form data
	// respectively.
	Form url.Values

	// Query contains parsed query values from the URL field.
	//
	// This field is only available after ParseQuery,
	// ParseQueryWithLimits, or ParseForm is called.
	//
	// The HTTP client ignores Query and uses URL instead.
	Query url.Values

	// PostForm contains the parsed form data from PATCH, POST
	// or PUT body parameters.
	//
	// This field is only available after ParsePostForm,
	// ParsePostFormWithLimits, or ParseForm is called.
	//
	// The HTTP client ignores PostForm and uses Body instead.
	PostForm url.Values

	// MultipartForm is the parsed multipart form, including file uploads.
	//
	// This field is only available after ParseMultipartForm
	// or ParseMultipartFormWithLimits is called.
	//
	// The HTTP client ignores MultipartForm and uses Body instead.
	MultipartForm *multipart.Form

	// Trailer specifies additional headers that are sent after the request
	// body.
	//
	// For server requests, the Trailer map initially contains only the
	// trailer keys, with nil values. (The client declares which trailers it
	// will later send.)  While the handler is reading from Body, it must
	// not reference Trailer. After reading from Body returns EOF, Trailer
	// can be read again and will contain non-nil values, if they were sent
	// by the client.
	//
	// For client requests, Trailer must be initialized to a map containing
	// the trailer keys to later send. The values may be nil or their final
	// values. The ContentLength must be 0 or -1, to send a chunked request.
	// After the HTTP request is sent the map values can be updated while
	// the request body is read. Once the body returns EOF, the caller must
	// not mutate Trailer.
	//
	// Writing a request whose Trailer contains a key with invalid bytes
	// (such as CR or LF), or such a value present when Write begins,
	// returns an error.
	//
	// Few HTTP clients, servers, or proxies support HTTP trailers.
	Trailer Header

	// RemoteAddr allows HTTP servers and other software to record
	// the network address that sent the request, usually for
	// logging. This field is not filled in by ReadRequest and
	// has no defined format. The HTTP server in this package
	// sets RemoteAddr to an "IP:port" address before invoking a
	// handler.
	// This field is ignored by the HTTP client.
	RemoteAddr string

	// RequestURI is the unmodified request-target of the
	// Request-Line (RFC 7230, Section 3.1.1) as sent by the client
	// to a server. Usually the URL field should be used instead.
	// It is an error to set this field in an HTTP client request.
	RequestURI string

	// TLS allows HTTP servers and other software to record
	// information about the TLS connection on which the request
	// was received. This field is not filled in by ReadRequest.
	// The HTTP server in this package sets the field for
	// TLS-enabled connections before invoking a handler;
	// otherwise it leaves the field nil.
	// This field is ignored by the HTTP client.
	TLS *tls.ConnectionState

	// Cancel is an optional channel whose closure indicates that the client
	// request should be regarded as canceled. Not all implementations of
	// RoundTripper may support Cancel.
	//
	// For server requests, this field is not applicable.
	//
	// Deprecated: Set the Request's context with NewRequestWithContext
	// instead. If a Request's Cancel field and context are both
	// set, it is undefined whether Cancel is respected.
	Cancel <-chan struct{}

	// Response is the redirect response which caused this request
	// to be created. This field is only populated during client
	// redirects.
	Response *Response

	// Pattern is the [ServeMux] pattern that matched the request.
	// It is empty if the request was not matched against a pattern.
	Pattern string

	// ctx is either the client or server context. It should only
	// be modified via copying the whole Request using Clone or WithContext.
	// It is unexported to prevent people from using Context wrong
	// and mutating the contexts held by callers of the same request.
	ctx context.Context

	// The following fields are for requests matched by ServeMux.
	pat         *pattern
	matches     []string
	otherValues map[string]string

	// server is the server that received the request, for server requests.
	// This is an interface to avoid client-only programs linking in the HTTP server.
	server interface {
		queryLimits() url.QueryLimits
		postFormLimits() PostFormLimits
		multipartFormLimits() multipart.FormLimits
		disableImplicitMultipartForm() bool
	}

	formParsed bool
}

// Context returns the request's context. To change the context, use
// [Request.Clone] or [Request.WithContext].
//
// The returned context is always non-nil; it defaults to the
// background context.
//
// For outgoing client requests, the context controls cancellation.
//
// For incoming server requests, the context is canceled when the
// client's connection closes, the request is canceled (with HTTP/2),
// or when the ServeHTTP method returns.
func (r *Request) Context() context.Context

// WithContext returns a shallow copy of r with its context changed
// to ctx. The provided ctx must be non-nil.
//
// For outgoing client request, the context controls the entire
// lifetime of a request and its response: obtaining a connection,
// sending the request, and reading the response headers and body.
//
// To create a new request with a context, use [NewRequestWithContext].
// To make a deep copy of a request with a new context, use [Request.Clone].
func (r *Request) WithContext(ctx context.Context) *Request

// Clone returns a deep copy of r with its context changed to ctx.
// The provided ctx must be non-nil.
//
// Clone only makes a shallow copy of the Body field.
//
// For an outgoing client request, the context controls the entire
// lifetime of a request and its response: obtaining a connection,
// sending the request, and reading the response headers and body.
func (r *Request) Clone(ctx context.Context) *Request

// ProtoAtLeast reports whether the HTTP protocol used
// in the request is at least major.minor.
func (r *Request) ProtoAtLeast(major, minor int) bool

// UserAgent returns the client's User-Agent, if sent in the request.
func (r *Request) UserAgent() string

// Cookies parses and returns the HTTP cookies sent with the request.
func (r *Request) Cookies() []*Cookie

// CookiesNamed parses and returns the named HTTP cookies sent with the request
// or an empty slice if none matched.
func (r *Request) CookiesNamed(name string) []*Cookie

// ErrNoCookie is returned by Request's Cookie method when a cookie is not found.
var ErrNoCookie = errors.New("http: named cookie not present")

// Cookie returns the named cookie provided in the request or
// [ErrNoCookie] if not found.
// If multiple cookies match the given name, only one cookie will
// be returned.
func (r *Request) Cookie(name string) (*Cookie, error)

// AddCookie adds a cookie to the request. Per RFC 6265 section 5.4,
// AddCookie does not attach more than one [Cookie] header field. That
// means all cookies, if any, are written into the same line,
// separated by semicolon.
// AddCookie only sanitizes c's name and value, and does not sanitize
// a Cookie header already present in the request.
func (r *Request) AddCookie(c *Cookie)

// Referer returns the referring URL, if sent in the request.
//
// Referer is misspelled as in the request itself, a mistake from the
// earliest days of HTTP.  This value can also be fetched from the
// [Header] map as Header["Referer"]; the benefit of making it available
// as a method is that the compiler can diagnose programs that use the
// alternate (correct English) spelling req.Referrer() but cannot
// diagnose programs that use Header["Referrer"].
func (r *Request) Referer() string

// MultipartReader returns a MIME multipart reader if this is a
// multipart/form-data or a multipart/mixed POST request, else returns nil and an error.
// Use this function instead of [Request.ParseMultipartForm] to
// process the request body as a stream.
func (r *Request) MultipartReader() (*multipart.Reader, error)

// Write writes an HTTP/1.1 request, which is the header and body, in wire format.
// This method consults the following fields of the request:
//
//	Host
//	URL
//	Method (defaults to "GET")
//	Header
//	ContentLength
//	TransferEncoding
//	Body
//
// If Body is present, Content-Length is <= 0 and [Request.TransferEncoding]
// hasn't been set to "identity", Write adds "Transfer-Encoding:
// chunked" to the header. Body is closed after it is sent.
//
// Header values for Host, Content-Length, Transfer-Encoding,
// and Trailer are not used; these are derived from other Request fields.
// If the Header does not contain a User-Agent value, Write uses
// "Go-http-client/1.1".
func (r *Request) Write(w io.Writer) error

// WriteProxy is like [Request.Write] but writes the request in the form
// expected by an HTTP proxy. In particular, [Request.WriteProxy] writes the
// initial Request-URI line of the request with an absolute URI, per
// section 5.3 of RFC 7230, including the scheme and host.
// In either case, WriteProxy also writes a Host header, using
// either r.Host or r.URL.Host.
func (r *Request) WriteProxy(w io.Writer) error

// ParseHTTPVersion parses an HTTP version string according to RFC 7230, section 2.6.
// "HTTP/1.0" returns (1, 0, true). Note that strings without
// a minor version, such as "HTTP/2", are not valid.
func ParseHTTPVersion(vers string) (major, minor int, ok bool)

// NewRequest wraps [NewRequestWithContext] using [context.Background].
func NewRequest(method, url string, body io.Reader) (*Request, error)

// NewRequestWithContext returns a new [Request] given a method, URL, and
// optional body.
//
// If the provided body is also an [io.Closer], the returned
// [Request.Body] is set to body and will be closed (possibly
// asynchronously) by the Client methods Do, Post, and PostForm,
// and [Transport.RoundTrip].
//
// NewRequestWithContext returns a Request suitable for use with
// [Client.Do] or [Transport.RoundTrip]. To create a request for use with
// testing a Server Handler, either use the [net/http/httptest.NewRequest] function,
// use [ReadRequest], or manually update the Request fields.
// For an outgoing client request, the context
// controls the entire lifetime of a request and its response:
// obtaining a connection, sending the request, and reading the
// response headers and body. See the [Request] type's documentation for
// the difference between inbound and outbound request fields.
//
// If body is of type [*bytes.Buffer], [*bytes.Reader], or
// [*strings.Reader], the returned request's ContentLength is set to its
// exact value (instead of -1), GetBody is populated (so 307 and 308
// redirects can replay the body), and Body is set to [NoBody] if the
// ContentLength is 0.
func NewRequestWithContext(ctx context.Context, method, url string, body io.Reader) (*Request, error)

// BasicAuth returns the username and password provided in the request's
// Authorization header, if the request uses HTTP Basic Authentication.
// See RFC 2617, Section 2.
func (r *Request) BasicAuth() (username, password string, ok bool)

// SetBasicAuth sets the request's Authorization header to use HTTP
// Basic Authentication with the provided username and password.
//
// With HTTP Basic Authentication the provided username and password
// are not encrypted. It should generally only be used in an HTTPS
// request.
//
// The username may not contain a colon. Some protocols may impose
// additional requirements on pre-escaping the username and
// password. For instance, when used with OAuth2, both arguments must
// be URL encoded first with [url.QueryEscape].
func (r *Request) SetBasicAuth(username, password string)

// ReadRequest reads and parses an incoming request from b.
//
// ReadRequest is a low-level function and should only be used for
// specialized applications; most code should use the [Server] to read
// requests and handle them via the [Handler] interface. ReadRequest
// only supports HTTP/1.x requests. For HTTP/2, use golang.org/x/net/http2.
func ReadRequest(b *bufio.Reader) (*Request, error)

// MaxBytesReader is similar to [io.LimitReader] but is intended for
// limiting the size of incoming request bodies. In contrast to
// io.LimitReader, MaxBytesReader's result is a ReadCloser, returns a
// non-nil error of type [*MaxBytesError] for a Read beyond the limit,
// and closes the underlying reader when its Close method is called.
//
// MaxBytesReader prevents clients from accidentally or maliciously
// sending a large request and wasting server resources. If possible,
// it tells the [ResponseWriter] to close the connection after the limit
// has been reached.
func MaxBytesReader(w ResponseWriter, r io.ReadCloser, n int64) io.ReadCloser

// MaxBytesError is returned by [MaxBytesReader] when its read limit is exceeded.
type MaxBytesError struct {
	Limit int64
}

func (e *MaxBytesError) Error() string

// PostFormLimits sets limits on the size of parsed application/x-www-form-urlencoded forms.
type PostFormLimits struct {
	// MaxMemory controls the maximum size of the form body.
	//
	// If zero, the limit is 10MB, or unlimited if the request Body's size has
	// been limited by [MaxBytesReader].
	// If negative, parsing always fails.
	MaxMemory int64

	// MaxValueCount controls the maximum number of form values
	// that may be parsed.
	//
	// If zero, the limit is the urlmaxqueryparams GODEBUG setting (10000 by default).
	// If negative, parsing always fails.
	MaxValueCount int
}

// ParseForm populates r.Query, r.Form, and r.PostForm.
//
// For all requests, ParseForm parses the raw query from the URL and updates
// r.Query and r.Form.
//
// For POST, PUT, and PATCH requests when the Content-Type is
// application/x-www-form-urlencoded, it also reads the request body, parses it
// as a form and puts the results into both r.PostForm and r.Form. Request body
// parameters take precedence over URL query string values in r.Form.
//
// After one call to ParseForm, subsequent calls have no effect.
//
// See [Request.ParseQuery] and [Request.ParsePostForm] for more details.
func (r *Request) ParseForm() error

// ParseQuery populates r.Query.
//
// Like [url.ParseQuery], it sets r.Query to a non-nil map containing all the valid
// query parameters found.
// The error returned describes the first decoding error encountered, if any.
//
// After one call to ParseQuery, subsequent calls have no effect.
//
// For server requests, the [Server.QueryLimits] field sets limits
// on the size of parsed queries.
// [Request.ParseQueryWithLimits] may be used to specify explicit limits.
func (r *Request) ParseQuery() error

// ParseQueryWithLimits is like [Request.ParseQuery],
// but permits specifying the query limits.
//
// Zero values in the limits parameter select default limits.
// For server requests, the default limits are specified by
// the [Server.QueryLimits] field.
func (r *Request) ParseQueryWithLimits(limits url.QueryLimits) error

// QueryValue returns the first URL query parameter value associated with the given key.
// QueryValue calls [Request.ParseQuery] if necessary and ignores any error returned.
// If the key is not present, it returns the empty string.
func (r *Request) QueryValue(key string) string

// ParsePostForm populates r.PostForm.
//
// Unlike [Request.ParseForm], it does not populate r.Form.
//
// For POST, PUT, and PATCH requests when the Content-Type is
// application/x-www-form-urlencoded, it reads the request body, parses it
// as a form and puts the results into r.PostForm.
// Otherwise, the body is not read and ParsePostForm returns an error.
//
// After one call to ParsePostForm, subsequent calls have no effect.
//
// If the request Body's size has not already been limited by [MaxBytesReader],
// ParsePostForm will parse up to 10 MB of form data.
// For server requests, the [Server.PostFormLimits] field can override this limit.
// [Request.ParsePostFormWithLimits] may be used to specify explicit limits.
func (r *Request) ParsePostForm() error

// ParsePostFormWithLimits is like [Request.ParsePostForm],
// but permits specifying the form size limits.
//
// Zero values in the limits parameter select default limits.
// For server requests, the default limits are specified by
// the [Server.PostFormLimits] field.
func (r *Request) ParsePostFormWithLimits(limits PostFormLimits) error

// ParseMultipartForm parses a request body as multipart/form-data.
// It populates r.MultipartForm, r.PostForm, r.Form, and r.Query.
//
// It calls [Request.ParseForm], and will therefore also parse query parameters
// and application/x-www-form-urlencoded forms.
//
// After one call to ParseMultipartForm, subsequent calls have no effect.
//
// When maxFileMemory is non-zero, ParseMultipartForm is equivalent to:
//
//	ParseMultipartFormWithLimits({MaxFileMemory: maxFileMemory})
//
// (When maxFileMemory is 0, indicating no file data should be stored in memory,
// it is equivalent to passing a MaxFileMemory limit of -1.)
//
// With the default limits, this stores up to maxFileMemory + 10 MB of data in memory,
// of which at most maxFileMemory bytes may be file data. File data which does
// not fit in memory is stored in temporary files on disk.
//
// For server requests, the [Server.MultipartFormLimits] field sets additional
// limits on the size of parsed forms.
//
// [Request.ParseMultipartFormWithLimits] may be used to specify all limits.
func (r *Request) ParseMultipartForm(maxFileMemory int64) error

// ParseMultipartFormWithLimits is like [Request.ParseMultipartForm],
// but provides more control over the size of parsed forms.
//
// Zero values in the limits parameter select default limits.
// For server requests, the default limits are specified by
// the [Server.MultipartFormLimits] field.
func (r *Request) ParseMultipartFormWithLimits(limits multipart.FormLimits) error

// FormValue returns the first value for the named component of the query.
// The precedence order:
//  1. application/x-www-form-urlencoded form body (POST, PUT, PATCH only)
//  2. query parameters (always)
//  3. multipart/form-data form body (when DisableImplicitMultipartForm is not set)
//
// FormValue calls [Request.ParseMultipartForm] and [Request.ParseForm]
// if necessary and ignores any errors returned by these functions.
// If key is not present, FormValue returns the empty string.
// To access multiple values of the same key, call ParseForm and
// then inspect [Request.Form] directly.
//
// When [Server.DisableImplicitMultipartForm] is true,
// FormValue does not parse multipart forms.
func (r *Request) FormValue(key string) string

// PostFormValue returns the first value for the named component of the POST,
// PUT, or PATCH request body. URL query parameters are ignored.
// PostFormValue calls [Request.ParseMultipartForm] or [Request.ParseForm]
// if necessary and ignores any errors returned by these functions.
// If key is not present, PostFormValue returns the empty string.
//
// When [Server.DisableImplicitMultipartForm] is true,
// PostFormValue does not parse multipart forms.
func (r *Request) PostFormValue(key string) string

// FormFile returns the first file for the provided form key.
// FormFile calls [Request.ParseMultipartForm] if necessary.
func (r *Request) FormFile(key string) (multipart.File, *multipart.FileHeader, error)

// PathValue returns the value for the named path wildcard in the [ServeMux] pattern
// that matched the request.
// It returns the empty string if the request was not matched against a pattern
// or there is no such wildcard in the pattern.
//
// The value is unescaped. For example, if the pattern "/b/{bucket}" matches
// the path "/b/a%2fb", PathValue("bucket") returns "a/b".
func (r *Request) PathValue(name string) string

// SetPathValue sets name to value, so that subsequent calls to r.PathValue(name)
// return value.
// It does not unescape value.
func (r *Request) SetPathValue(name, value string)
