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

// ErrMissingFileは、FormFileが提供されたファイルフィールド名がリクエストに存在しないか、ファイルフィールドではない場合に返されます。
var ErrMissingFile = errors.New("http: no such file")

// ProtocolErrorは、HTTPプロトコルエラーを表します。
//
// Deprecated: httpパッケージのすべてのプロトコルエラーに関連するエラーがProtocolError型ではありません。
type ProtocolError struct {
	ErrorString string
}

func (pe *ProtocolError) Error() string

// Isは、http.ErrNotSupportedがerrors.ErrUnsupportedに一致するようにします。
func (pe *ProtocolError) Is(err error) bool

var (
	// ErrNotSupportedは、機能がサポートされていないことを示します。
	//
	// ResponseControllerメソッドによって、ハンドラーがメソッドをサポートしていないことを示すために返され、
	// Pusher実装のPushメソッドによって、HTTP/2 Pushサポートが利用できないことを示すために返されます。
	ErrNotSupported = &ProtocolError{"feature not supported"}

	// Deprecated: ErrUnexpectedTrailerは、net/httpパッケージの何も返さなくなりました。
	// 呼び出し元は、この変数とエラーを比較すべきではありません。
	ErrUnexpectedTrailer = &ProtocolError{"trailer header without chunked transfer encoding"}

	// ErrMissingBoundaryは、リクエストのContent-Typeに「boundary」パラメーターが含まれていない場合に、Request.MultipartReaderによって返されます。
	ErrMissingBoundary = &ProtocolError{"no multipart boundary param in Content-Type"}

	/// ErrNotMultipartは、リクエストのContent-Typeがmultipart/form-dataでない場合、Request.MultipartReaderによって返されます。
	ErrNotMultipart = &ProtocolError{"request Content-Type isn't multipart/form-data"}

	// Deprecated: ErrHeaderTooLongは、net/httpパッケージの何も返さなくなりました。
	// 呼び出し元は、この変数とエラーを比較すべきではありません。
	ErrHeaderTooLong = &ProtocolError{"header too long"}

	// Deprecated: ErrShortBodyは、net/httpパッケージの何も返さなくなりました。
	// 呼び出し元は、この変数とエラーを比較すべきではありません。
	ErrShortBody = &ProtocolError{"entity body too short"}

	// Deprecated: ErrMissingContentLengthは、net/httpパッケージの何も返さなくなりました。
	// 呼び出し元は、この変数とエラーを比較すべきではありません。
	ErrMissingContentLength = &ProtocolError{"missing ContentLength in HEAD response"}
)

// Requestは、サーバーによって受信されたHTTPリクエストまたはクライアントによって送信されるHTTPリクエストを表します。
//
// フィールドの意味は、クライアントとサーバーの使用方法でわずかに異なります。
// 以下のフィールドに関する注意事項に加えて、[Request.Write] および [RoundTripper] のドキュメントを参照してください。
//
// Request は、URL クエリーパラメーターやリクエストボディー内のフォームデータから
// 情報を取得するメソッドを提供します。
// そのようなメソッドを最初に呼び出すと、解析されたクエリーパラメーターやフォームデータが
// Request のフィールドに保存されます。以降の呼び出しは保存されたデータにアクセスし、
// 再解析は行いません。
//
// URL クエリーパラメーター:
//
//   - [Request.ParseQuery] は、[Request.URL] の RawQuery フィールドを解析します。
//   - [Request.ParseQueryWithLimits] は、明示的な制限を指定して解析します。
//   - [Request.QueryValue] は、クエリーの値を返します（必要に応じて解析します）。
//   - [Request.Query] は、解析されたクエリーを保持します。
//
// application/x-www-form-urlencoded 形式のフォーム:
//
//   - [Request.ParsePostForm] は、[Request.Body] を解析します。
//   - [Request.ParsePostFormWithLimits] は、明示的な制限を指定して解析します。
//   - [Request.PostFormValue] は、フォームの値を返します（必要に応じて解析します）。
//   - [Request.PostForm] は、解析されたフォームを保持します。
//
// multipart/form-data 形式のフォーム:
//
//   - [Request.ParseMultipartForm] は、[Request.Body] を解析します
//     （urlencoded 形式のフォームも解析できます。詳細はメソッドのドキュメントを参照してください）。
//   - [Request.ParseMultipartFormWithLimits] は、明示的な制限を指定して解析します。
//   - [Request.PostFormValue] は、フォームの値を返します（必要に応じて解析します）。
//   - [Request.FormFile] は、フォーム内のファイルを返します（必要に応じて解析します）。
//   - [Request.MultipartForm] は、解析されたフォームを保持します。
//
// [Request.ParseForm] および [Request.FormValue] メソッドと [Request.Form] フィールドは、
// URL クエリーパラメーターとフォームデータの両方を対象とし、または保持します。
// 特定の種類のデータだけを扱いたいユーザーは、上記の、より用途が絞られたメソッドのいずれかを使用してください。
//
// [Request.FormValue] および [Request.PostFormValue] メソッドは、
// Content-Type ヘッダーの値に応じて、application/x-www-form-urlencoded 形式と
// multipart/form-data 形式の両方のフォームを解析します。
// サーバーリクエストでは、[Server.DisableImplicitMultipartForm] 設定フィールドで
// 暗黙的なマルチパートフォームの解析を無効にでき、その場合これらのメソッドは
// application/x-www-form-urlencoded 形式のフォームだけを解析します
// （ただし、[Request.ParseMultipartForm] で明示的に解析されたマルチパートフォームのデータは引き続き返します）。
//
// 解析関数（ParseQuery のような明示的なものと QueryValue のような暗黙的なものの両方）は、
// 解析されるデータのサイズを制限します。すべてのパーサーのデフォルトの制限は、
// ...WithLimits 関数をそのパラメーターのゼロ値で呼び出した場合と同等です。
// （[Request.ParseMultipartForm] は制限を 1 つだけパラメーターとして受け取り、やや異なります。
// 詳細はメソッドのドキュメントを参照してください。）
//
//	// デフォルトの制限で解析する（どちらも同等）:
//	req.ParseQuery()
//	req.ParseQueryWithLimits({})
//
//	// 明示的な制限を指定して解析する:
//	req.ParseQueryWithLimits({
//		MaxValueCount: 100,
//	})
//
// サーバーリクエストでは、[Server] の設定フィールドを使用して、新しいデフォルトの制限を設定できます。
//
//   - [Server.QueryLimits]
//   - [Server.PostFormLimits]
//   - [Server.MultipartFormLimits]
type Request struct {
	// Methodは、HTTPメソッド（GET、POST、PUTなど）を指定します。
	// クライアントリクエストの場合、空の文字列はGETを意味します。
	Method string

	// URLは、サーバーリクエストの場合に要求されるURI（URI）を指定するか、
	// クライアントリクエストの場合にアクセスするURLを指定します。
	//
	// サーバーリクエストの場合、URLはRequestURIに格納されたRequest-Lineで指定されたURIから解析されます。
	// ほとんどのリクエストでは、PathとRawQuery以外のフィールドは空になります。 （RFC 7230、セクション5.3を参照）
	//
	// クライアントリクエストの場合、URLのHostは接続するサーバーを指定し、
	// RequestのHostフィールドはHTTPリクエストで送信するHostヘッダー値をオプションで指定します。
	URL *url.URL

	// サーバーリクエストのプロトコルバージョン。
	//
	// クライアントリクエストの場合、これらのフィールドは無視されます。
	// HTTPクライアントコードは常にHTTP/1.1またはHTTP/2を使用します。
	// 詳細については、Transportのドキュメントを参照してください。
	Proto      string
	ProtoMajor int
	ProtoMinor int

	// Headerは、サーバーによって受信されたリクエストヘッダーフィールドまたはクライアントによって送信されるリクエストヘッダーフィールドを含みます。
	//
	// サーバーがヘッダーラインを含むリクエストを受信した場合、
	//
	//	Host: example.com
	//	accept-encoding: gzip, deflate
	//	Accept-Language: en-us
	//	fOO: Bar
	//	foo: two
	//
	// その場合、
	//
	//	Header = map[string][]string{
	//		"Accept-Encoding": {"gzip, deflate"},
	//		"Accept-Language": {"en-us"},
	//		"Foo": {"Bar", "two"},
	//	}
	//
	// 入力リクエストの場合、HostヘッダーはRequest.Hostフィールドに昇格し、Headerマップから削除されます。
	//
	// HTTPは、ヘッダー名が大文字小文字を区別しないことを定義しています。リクエストパーサーは、CanonicalHeaderKeyを使用してこれを実装し、ハイフンの後に続く最初の文字と任意の文字を大文字にし、残りを小文字にします。
	//
	// クライアントリクエストの場合、Content-LengthやConnectionなどの特定のヘッダーは必要に応じて自動的に書き込まれ、Headerの値は無視される場合があります。Request.Writeメソッドのドキュメントを参照してください。
	Header Header

	// Bodyは、リクエストの本文です。
	//
	// クライアントリクエストの場合、nilのBodyは、GETリクエストなど、リクエストに本文がないことを意味します。
	// HTTPクライアントのTransportは、Closeメソッドを呼び出す責任があります。
	//
	// サーバーリクエストの場合、Request Bodyは常にnilではありませんが、本文が存在しない場合はすぐにEOFが返されます。
	// サーバーはリクエストボディーを閉じます。ServeHTTPハンドラーは閉じる必要はありません。
	//
	// Bodyは、ReadがCloseと同時に呼び出されることを許可する必要があります。
	// 特に、Closeを呼び出すと、入力を待機しているReadがブロックされている場合は、それを解除する必要があります。
	Body io.ReadCloser

	// GetBodyは、Bodyの新しいコピーを返すオプションの関数を定義します。
	// リダイレクトにより、Bodyを複数回読み取る必要がある場合にクライアントリクエストで使用されます。
	// GetBodyの使用には、Bodyを設定する必要があります。
	//
	// サーバーリクエストの場合、使用されません。
	GetBody func() (io.ReadCloser, error)

	// ContentLengthは、関連するコンテンツの長さを記録します。
	// 値-1は、長さが不明であることを示します。
	// 値が0以上の場合、Bodyから指定されたバイト数を読み取ることができます。
	//
	// クライアントリクエストの場合、Bodyがnilでない場合、値0は不明として扱われます。
	ContentLength int64

	// TransferEncodingは、最も外側から最も内側までの転送エンコーディングをリストします。
	// 空のリストは「identity」エンコーディングを示します。
	// TransferEncodingは通常無視できます。チャンクエンコーディングは、
	// リクエストの送信と受信時に必要に応じて自動的に追加および削除されます。
	TransferEncoding []string

	// Closeは、このリクエストに応答した後（サーバーの場合）またはこのリクエストを送信してその応答を読み取った後（クライアントの場合）に接続を閉じるかどうかを示します。
	//
	// サーバーリクエストの場合、HTTPサーバーがこれを自動的に処理し、このフィールドはHandlersによって必要ではありません。
	//
	// クライアントリクエストの場合、このフィールドを設定すると、 Transport.DisableKeepAlives が設定された場合と同様に、同じホストへのリクエスト間でTCP接続の再利用が防止されます。
	Close bool

	// サーバーリクエストの場合、HostはURLが要求されるホストを指定します。
	// HTTP/1（RFC 7230 Section 5.4 による）の場合、これは「Host」ヘッダーの値またはURL自体で指定されたホスト名のいずれかです。
	// HTTP/2の場合、これは「:authority」疑似ヘッダーフィールドの値です。
	// 形式は「host:port」にすることができます。
	// 国際ドメイン名の場合、HostはPunycodeまたはUnicode形式である場合があります。
	// 必要に応じて、golang.org/x/net/idna を使用してどちらの形式にも変換できます。
	// DNSリバインディング攻撃を防ぐために、サーバーハンドラーは、Hostヘッダーがハンドラー自身が権限を持つ値であることを検証する必要があります。
	// 含まれるServeMuxは、特定のホスト名に登録されたパターンをサポートし、その登録されたハンドラーを保護します。
	//
	// クライアントリクエストの場合、HostはオプションでHostヘッダーを上書きして送信します。
	// 空の場合、Request.Write メソッドは URL.Host の値を使用します。
	// Hostには国際ドメイン名が含まれる場合があります。
	Host string

	// Form は、URL フィールドのクエリーパラメーターと PATCH、POST、または PUT のフォームデータの
	// 両方を含む、解析されたフォームデータを保持します。
	// このフィールドは ParseForm が呼び出された後にのみ使用可能です。
	// HTTP クライアントは Form を無視し、代わりに Body を使用します。
	//
	// 代わりに Query または PostForm フィールドの使用を推奨します。
	// それぞれ URL クエリーパラメーターと POST フォームデータを保持します。
	Form url.Values

	// Query は、URL フィールドから解析されたクエリーの値を保持します。
	//
	// このフィールドは ParseQuery、ParseQueryWithLimits、または ParseForm が
	// 呼び出された後にのみ使用可能です。
	//
	// HTTP クライアントは Query を無視し、代わりに URL を使用します。
	Query url.Values

	// PostForm は、PATCH、POST、または PUT のボディーパラメーターから
	// 解析されたフォームデータを保持します。
	//
	// このフィールドは ParsePostForm、ParsePostFormWithLimits、または ParseForm が
	// 呼び出された後にのみ使用可能です。
	//
	// HTTP クライアントは PostForm を無視し、代わりに Body を使用します。
	PostForm url.Values

	// MultipartForm は、ファイルのアップロードを含む、解析されたマルチパートフォームです。
	//
	// このフィールドは ParseMultipartForm または ParseMultipartFormWithLimits が
	// 呼び出された後にのみ使用可能です。
	//
	// HTTP クライアントは MultipartForm を無視し、代わりに Body を使用します。
	MultipartForm *multipart.Form

	// Trailerは、リクエスト本文の後に送信される追加のヘッダーを指定します。
	//
	// サーバーリクエストの場合、Trailerマップには最初にトレーラーキーのみが含まれ、nil値が含まれます。
	// （クライアントは、後で送信するトレーラーを宣言します。）
	// ハンドラーがBodyから読み取っている間、Trailerに参照しないでください。
	// Bodyからの読み取りがEOFを返した後、Trailerを再度読み取ると、クライアントが送信した場合は非nil値が含まれます。
	//
	// クライアントリクエストの場合、Trailerは、後で送信するトレーラーキーを含むマップで初期化する必要があります。
	// 値はnilまたは最終値である場合があります。ContentLengthは0または-1である必要があります。
	// HTTPリクエストが送信された後、マップの値は、リクエストボディーが読み取られている間に更新できます。
	// ボディーがEOFを返した後、呼び出し元はTrailerを変更してはいけません。
	//
	// Trailerに不正なバイト（CRやLFなど）を含むキーがあるリクエスト、
	// またはWrite開始時点でそのような値が存在するリクエストを書き込むと、
	// エラーが返されます。
	//
	// HTTPトレーラーをサポートするHTTPクライアント、サーバー、プロキシーは多くありません。
	Trailer Header

	// RemoteAddrは、HTTPサーバーやその他のソフトウェアが、通常はログ記録のためにリクエストを送信したネットワークアドレスを記録できるようにします。
	// このフィールドはReadRequestによって入力されず、定義された形式はありません。
	// このパッケージのHTTPサーバーは、ハンドラーを呼び出す前にRemoteAddrを「IP:port」アドレスに設定します。
	// このフィールドはHTTPクライアントによって無視されます。
	RemoteAddr string

	// RequestURIは、クライアントがサーバーに送信したRequest-Line（RFC 7230 Section 3.1.1）の変更されていないリクエストターゲットです。
	// 通常、URLフィールドを代わりに使用する必要があります。
	// HTTPクライアントリクエストでこのフィールドを設定することはエラーです。
	RequestURI string

	// TLSは、HTTPサーバーやその他のソフトウェアが、リクエストを受信したTLS接続に関する情報を記録できるようにします。
	// このフィールドはReadRequestによって入力されず、定義された形式はありません。
	// このパッケージのHTTPサーバーは、ハンドラーを呼び出す前にTLS有効な接続のためにこのフィールドを設定します。
	// それ以外の場合は、このフィールドをnilのままにします。
	// このフィールドはHTTPクライアントによって無視されます。
	TLS *tls.ConnectionState

	// Cancelは、クライアントリクエストがキャンセルされたと見なす必要があることを示すチャネルのオプションです。
	// RoundTripperのすべての実装がCancelをサポートしているわけではありません。
	//
	// サーバーリクエストの場合、このフィールドは適用されません。
	//
	// Deprecated: NewRequestWithContextでRequestのコンテキストを設定してください。
	// RequestのCancelフィールドとコンテキストの両方が設定されている場合、Cancelが尊重されるかどうかは未定義です。
	Cancel <-chan struct{}

	// Responseは、このリクエストが作成されたクライアントリダイレクト中にのみ設定されるリダイレクトレスポンスです。
	Response *Response

	// Patternは、リクエストに一致した [ServeMux] のパターンです。
	// リクエストがパターンと照合されなかった場合は空です。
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

// Contextは、リクエストのコンテキストを返します。コンテキストを変更するには、[Request.Clone] または [Request.WithContext] を使用してください。
//
// 返されるコンテキストは常にnilではありません。デフォルトでは、バックグラウンドコンテキストになります。
//
// 出力クライアントリクエストの場合、コンテキストはキャンセルを制御します。
//
// 入力サーバーリクエストの場合、クライアントの接続が閉じられたとき、リクエストがキャンセルされたとき（HTTP/2で）、またはServeHTTPメソッドが返されたときに、コンテキストがキャンセルされます。
func (r *Request) Context() context.Context

// WithContextは、そのコンテキストをctxに変更したrの浅いコピーを返します。提供されたctxはnilであってはなりません。
//
// 出力クライアントリクエストの場合、コンテキストはリクエストとそのレスポンスのライフタイム全体を制御します：接続の取得、リクエストの送信、レスポンスヘッダーとボディーの読み取り。
//
// コンテキストを持つ新しいリクエストを作成するには、[NewRequestWithContext] を使用します。
// 新しいコンテキストを持つリクエストのディープコピーを作成するには、[Request.Clone] を使用します。
func (r *Request) WithContext(ctx context.Context) *Request

// Cloneは、そのコンテキストをctxに変更したrのディープコピーを返します。提供されたctxはnilであってはなりません。
//
// 出力クライアントリクエストの場合、コンテキストはリクエストとそのレスポンスのライフタイム全体を制御します：接続の取得、リクエストの送信、レスポンスヘッダーとボディーの読み取り。
//
// CloneはBodyフィールドの浅いコピーのみを作成します。
//
// 新しいコンテキストを持つリクエストを作成するには、NewRequestWithContextを使用します。
// コンテキストを変更せずに新しいリクエストを作成するには、Request.WithContextを使用します。
func (r *Request) Clone(ctx context.Context) *Request

// ProtoAtLeastは、リクエストで使用されるHTTPプロトコルがmajor.minor以上であるかどうかを報告します。
func (r *Request) ProtoAtLeast(major, minor int) bool

// UserAgentは、リクエストで送信された場合にクライアントのUser-Agentを返します。
func (r *Request) UserAgent() string

// Cookiesは、リクエストで送信されたHTTPクッキーを解析して返します。
func (r *Request) Cookies() []*Cookie

// CookiesNamedは、リクエストとともに送信された名前付きHTTPクッキーを解析し、
// マッチするものがなければ空のスライスを返します。
func (r *Request) CookiesNamed(name string) []*Cookie

// ErrNoCookieは、Cookieメソッドがクッキーを見つけられなかった場合にRequestによって返されます。
var ErrNoCookie = errors.New("http: named cookie not present")

// Cookieは、リクエストで提供された名前付きクッキーを返します。クッキーが見つからない場合は [ErrNoCookie] を返します。
// 複数のクッキーが指定された名前に一致する場合、1つのクッキーのみが返されます。
func (r *Request) Cookie(name string) (*Cookie, error)

// AddCookieは、リクエストにクッキーを追加します。RFC 6265 Section 5.4 に従い、
// AddCookieは1つ以上の [Cookie] ヘッダーフィールドを添付しません。つまり、すべてのクッキーが、
// セミコロンで区切られた同じ行に書き込まれます。
// AddCookieは、cの名前と値をサニタイズするだけで、すでにリクエストに存在するCookieヘッダーをサニタイズしません。
func (r *Request) AddCookie(c *Cookie)

// Refererは、リクエストで送信された場合に参照元のURLを返します。
//
// Refererは、HTTPの初期の日々からの誤りで、リクエスト自体で誤ってスペルがされています。
// この値はHeader["Referer"]として [Header] マップから取得することもできますが、
// メソッドとして利用可能にすることの利点は、代替の（正しい英語の）スペルreq.Referrer()を使用するプログラムをコンパイラーが診断できるが、
// Header["Referrer"]を使用するプログラムを診断できないことです。
func (r *Request) Referer() string

// MultipartReaderは、これがmultipart/form-dataまたはmultipart/mixed POSTリクエストである場合、MIMEマルチパートリーダーを返します。
// それ以外の場合はnilとエラーを返します。
// リクエストボディーをストリームとして処理するために、[Request.ParseMultipartForm] の代わりにこの関数を使用してください。
func (r *Request) MultipartReader() (*multipart.Reader, error)

// Writeは、ワイヤフォーマットでHTTP/1.1リクエスト（ヘッダーとボディー）を書き込みます。
// このメソッドは、リクエストの以下のフィールドを参照します。
//
//	Host
//	URL
//	Method（デフォルトは "GET"）
//	Header
//	ContentLength
//	TransferEncoding
//	Body
//
// Bodyが存在し、Content-Lengthが0以下で、[Request.TransferEncoding] が
// "identity"に設定されていない場合、Writeはヘッダーに
// "Transfer-Encoding: chunked"を追加します。Bodyは送信後に閉じられます。
//
// Host、Content-Length、Transfer-Encoding、
// およびTrailerのヘッダー値は使用されません。これらはRequestのほかのフィールドから導出されます。
// HeaderにUser-Agentの値が含まれていない場合、Writeは
// "Go-http-client/1.1"を使用します。
func (r *Request) Write(w io.Writer) error

// WriteProxyは、[Request.Write] と似ていますが、HTTPプロキシーが期待する形式でリクエストを書き込みます。
// 特に、[Request.WriteProxy] は、RFC 7230のセクション5.3に従って、スキームとホストを含む絶対URIでリクエストの最初のRequest-URI行を書き込みます。
// WriteProxyは、r.Host または r.URL.Host を使用して、Hostヘッダーも書き込みます。
func (r *Request) WriteProxy(w io.Writer) error

// ParseHTTPVersionは、RFC 7230 Section 2.6 に従ってHTTPバージョン文字列を解析します。
// "HTTP/1.0"は(1, 0, true)を返します。注意："HTTP/2"のようにマイナーバージョンがない文字列は無効です。
func ParseHTTPVersion(vers string) (major, minor int, ok bool)

// NewRequestは、[context.Background] を使用して [NewRequestWithContext] をラップします。
func NewRequest(method, url string, body io.Reader) (*Request, error)

// NewRequestWithContextは、メソッド、URL、およびオプションのボディーが与えられた場合に新しい [Request] を返します。
//
// 提供されたbodyが [io.Closer] でも、返された [Request.Body] はbodyに設定され、ClientのDo、Post、PostForm、および [Transport.RoundTrip] によって（非同期に）閉じられます。
//
// NewRequestWithContextは、[Client.Do] や [Transport.RoundTrip] で使用できるRequestを返します。
// サーバーハンドラーのテスト用リクエストを作成するには、[net/http/httptest.NewRequest] 関数を使うか、
// [ReadRequest] を使うか、Requestフィールドを手動で更新してください。
// クライアントから送信するリクエストの場合、contextはリクエストとレスポンスの
// 取得、リクエストの送信、レスポンスヘッダーとボディーの読み取りなど、リクエスト全体のライフサイクルを制御します。
// 入力リクエストと出力リクエストのフィールドの違いについては、[Request] 型のドキュメントを参照してください。
//
// bodyが [*bytes.Buffer]、 [*bytes.Reader]、または [*strings.Reader] の場合、返されたリクエストのContentLengthはその正確な値に設定されます（-1の代わりに）、
// GetBodyが作成されます（307および308のリダイレクトがボディーを再生できるように）、およびContentLengthが0の場合はBodyが [NoBody] に設定されます。
func NewRequestWithContext(ctx context.Context, method, url string, body io.Reader) (*Request, error)

// BasicAuthは、リクエストがHTTP Basic認証を使用する場合、リクエストのAuthorizationヘッダーで提供されるユーザー名とパスワードを返します。
// RFC 2617 Section 2 を参照してください。
func (r *Request) BasicAuth() (username, password string, ok bool)

// SetBasicAuthは、提供されたユーザー名とパスワードを使用して、HTTP Basic認証を使用するようにリクエストのAuthorizationヘッダーを設定します。
//
// HTTP Basic認証では、提供されたユーザー名とパスワードは暗号化されません。 HTTPSリクエストでのみ使用することが一般的です。
//
// ユーザー名にはコロンを含めることはできません。一部のプロトコルでは、ユーザー名とパスワードを事前にエスケープする追加の要件がある場合があります。たとえば、OAuth2と一緒に使用する場合、両方の引数を最初に [url.QueryEscape] でURLエンコードする必要があります。
func (r *Request) SetBasicAuth(username, password string)

// ReadRequestは、bから受信したリクエストを読み取り、解析します。
//
// ReadRequestは、低レベルの関数であり、特殊なアプリケーションにのみ使用する必要があります。
// ほとんどのコードは、[Server] を使用してリクエストを読み取り、[Handler] インターフェイスを介して処理する必要があります。
// ReadRequestは、HTTP/1.xリクエストのみをサポートしています。 HTTP/2の場合は、golang.org/x/net/http2 を使用してください。
func ReadRequest(b *bufio.Reader) (*Request, error)

// MaxBytesReaderは、[io.LimitReader] に似ていますが、着信リクエストボディーのサイズを制限するために使用されます。
// io.LimitReaderとは異なり、MaxBytesReaderの結果はReadCloserであり、制限を超えたReadに対して [*MaxBytesError] 型の非nilエラーを返し、Closeメソッドが呼び出されたときに基礎となるリーダーを閉じます。
//
// MaxBytesReaderは、クライアントが誤ってまたは悪意を持って大きなリクエストを送信してサーバーのリソースを浪費することを防止します。可能であれば、[ResponseWriter] に制限に達した後に接続を閉じるように指示します。
func MaxBytesReader(w ResponseWriter, r io.ReadCloser, n int64) io.ReadCloser

// MaxBytesErrorは、[MaxBytesReader] の読み取り制限を超えた場合に [MaxBytesReader] によって返されます。
type MaxBytesError struct {
	Limit int64
}

func (e *MaxBytesError) Error() string

// PostFormLimits は、解析される application/x-www-form-urlencoded 形式のフォームのサイズに制限を設定します。
type PostFormLimits struct {
	// MaxMemory は、フォームボディーの最大サイズを制御します。
	//
	// ゼロの場合、制限は 10MB です。ただし、リクエストの Body のサイズが
	// [MaxBytesReader] によって制限されている場合は無制限です。
	// 負の場合、解析は常に失敗します。
	MaxMemory int64

	// MaxValueCount は、解析されるフォーム値の最大数を制御します。
	//
	// ゼロの場合、制限は GODEBUG の urlmaxqueryparams 設定（デフォルトは 10000）になります。
	// 負の場合、解析は常に失敗します。
	MaxValueCount int
}

// ParseForm は r.Query、r.Form、r.PostForm を埋めます。
//
// すべてのリクエストに対して、ParseForm は URL から生のクエリーを解析し、
// r.Query と r.Form を更新します。
//
// Content-Type が application/x-www-form-urlencoded である POST、PUT、および PATCH リクエストの場合、
// それはまた、リクエストボディーを読み取り、フォームとして解析し、その結果を r.PostForm と r.Form の両方に入れます。
// リクエストボディーのパラメーターは、r.Form の URL クエリー文字列値より優先されます。
//
// ParseForm を 1 回呼び出した後、以降の呼び出しは効果がありません。
//
// 詳細は [Request.ParseQuery] および [Request.ParsePostForm] を参照してください。
func (r *Request) ParseForm() error

// ParseQuery は r.Query を埋めます。
//
// [url.ParseQuery] と同様に、r.Query を、見つかったすべての有効なクエリーパラメーターを含む
// nil でないマップに設定します。
// 返されるエラーは、見つかった最初のデコードエラーがあれば、それを記述します。
//
// ParseQuery を 1 回呼び出した後、以降の呼び出しは効果がありません。
//
// サーバーリクエストでは、[Server.QueryLimits] フィールドが解析されるクエリーのサイズに制限を設定します。
// [Request.ParseQueryWithLimits] を使用して、明示的な制限を指定できます。
func (r *Request) ParseQuery() error

// ParseQueryWithLimits は [Request.ParseQuery] と同様ですが、
// クエリーの制限を指定できます。
//
// limits パラメーターのゼロ値は、デフォルトの制限を選択します。
// サーバーリクエストでは、デフォルトの制限は [Server.QueryLimits] フィールドで指定されます。
func (r *Request) ParseQueryWithLimits(limits url.QueryLimits) error

// QueryValue は、指定されたキーに関連付けられた最初の URL クエリーパラメーターの値を返します。
// QueryValue は必要に応じて [Request.ParseQuery] を呼び出し、返されるエラーは無視します。
// キーが存在しない場合は、空文字列を返します。
func (r *Request) QueryValue(key string) string

// ParsePostForm は r.PostForm を埋めます。
//
// [Request.ParseForm] とは異なり、r.Form は埋めません。
//
// Content-Type が application/x-www-form-urlencoded である POST、PUT、および PATCH リクエストの場合、
// リクエストボディーを読み取り、フォームとして解析し、その結果を r.PostForm に入れます。
// それ以外の場合、ボディーは読み取られず、ParsePostForm はエラーを返します。
//
// ParsePostForm を 1 回呼び出した後、以降の呼び出しは効果がありません。
//
// リクエストの Body のサイズがすでに [MaxBytesReader] によって制限されていない場合、
// ParsePostForm は最大 10 MB のフォームデータを解析します。
// サーバーリクエストでは、[Server.PostFormLimits] フィールドでこの制限を上書きできます。
// [Request.ParsePostFormWithLimits] を使用して、明示的な制限を指定できます。
func (r *Request) ParsePostForm() error

// ParsePostFormWithLimits は [Request.ParsePostForm] と同様ですが、
// フォームサイズの制限を指定できます。
//
// limits パラメーターのゼロ値は、デフォルトの制限を選択します。
// サーバーリクエストでは、デフォルトの制限は [Server.PostFormLimits] フィールドで指定されます。
func (r *Request) ParsePostFormWithLimits(limits PostFormLimits) error

// ParseMultipartForm は、リクエストボディーを multipart/form-data として解析します。
// r.MultipartForm、r.PostForm、r.Form、および r.Query を埋めます。
//
// [Request.ParseForm] を呼び出すため、クエリーパラメーターと
// application/x-www-form-urlencoded 形式のフォームも解析します。
//
// ParseMultipartForm を 1 回呼び出した後、以降の呼び出しは効果がありません。
//
// maxFileMemory が 0 以外の場合、ParseMultipartForm は次と同等です:
//
//	ParseMultipartFormWithLimits({MaxFileMemory: maxFileMemory})
//
// （maxFileMemory が 0 の場合は、ファイルデータをメモリーに保持しないことを意味し、
// MaxFileMemory の制限として -1 を渡した場合と同等です。）
//
// デフォルトの制限では、最大 maxFileMemory + 10 MB のデータをメモリーに保持し、
// そのうちファイルデータは最大 maxFileMemory バイトです。
// メモリーに収まらないファイルデータは、ディスク上の一時ファイルに保存されます。
//
// サーバーリクエストでは、[Server.MultipartFormLimits] フィールドが、
// 解析されるフォームのサイズに追加の制限を設定します。
//
// [Request.ParseMultipartFormWithLimits] を使用して、すべての制限を指定できます。
func (r *Request) ParseMultipartForm(maxFileMemory int64) error

// ParseMultipartFormWithLimits は [Request.ParseMultipartForm] と同様ですが、
// 解析されるフォームのサイズをより細かく制御できます。
//
// limits パラメーターのゼロ値は、デフォルトの制限を選択します。
// サーバーリクエストでは、デフォルトの制限は [Server.MultipartFormLimits] フィールドで指定されます。
func (r *Request) ParseMultipartFormWithLimits(limits multipart.FormLimits) error

// FormValueは、クエリーの名前付きコンポーネントの最初の値を返します。
// 優先順位は以下の通りです：
//  1. application/x-www-form-urlencoded形式のフォームボディー（POST、PUT、PATCHのみ）
//  2. クエリーパラメーター（常に）
//  3. multipart/form-data形式のフォームボディー（DisableImplicitMultipartForm が設定されていない場合）
//
// FormValueは必要に応じて [Request.ParseMultipartForm] と [Request.ParseForm] を呼び出し、
// これらの関数が返すエラーは無視します。
// キーが存在しない場合、FormValueは空文字列を返します。
// 同じキーの複数の値にアクセスするには、ParseFormを呼び出し、
// その後で [Request.Form] を直接調べます。
//
// [Server.DisableImplicitMultipartForm] が true の場合、
// FormValue はマルチパートフォームを解析しません。
func (r *Request) FormValue(key string) string

// PostFormValueは、POST、PUT、またはPATCHリクエストボディーの名前付きコンポーネントの最初の値を返します。
// URLクエリーパラメーターは無視されます。
// 必要に応じて、PostFormValueは [Request.ParseMultipartForm] および [Request.ParseForm] を呼び出し、
// これらの関数によって返されるエラーを無視します。
// キーが存在しない場合、PostFormValueは空の文字列を返します。
//
// [Server.DisableImplicitMultipartForm] が true の場合、
// PostFormValue はマルチパートフォームを解析しません。
func (r *Request) PostFormValue(key string) string

// FormFileは、指定されたフォームキーの最初のファイルを返します。
// 必要に応じて、FormFileは [Request.ParseMultipartForm] を呼び出します。
func (r *Request) FormFile(key string) (multipart.File, *multipart.FileHeader, error)

// PathValueは、リクエストに一致した [ServeMux] パターン内の、
// 指定された名前のパスワイルドカードの値を返します。
// リクエストがパターンに一致していない場合、またはそのパターン内に
// そのようなワイルドカードが存在しない場合は、空文字列を返します。
//
// 値はアンエスケープされた状態です。例えば、パターン "/b/{bucket}" が
// パス "/b/a%2fb" に一致した場合、PathValue("bucket") は "a/b" を返します。
func (r *Request) PathValue(name string) string

// SetPathValueはnameにvalueを設定し、後続の r.PathValue(name) 呼び出しが
// valueを返すようにします。
// valueのアンエスケープは行いません。
func (r *Request) SetPathValue(name, value string)
