// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tls

import (
	"github.com/shogo82148/std/context"
	"github.com/shogo82148/std/crypto"
	"github.com/shogo82148/std/crypto/x509"
	"github.com/shogo82148/std/io"
	"github.com/shogo82148/std/net"
	"github.com/shogo82148/std/sync"
	"github.com/shogo82148/std/time"
)

const (
	VersionTLS10 = 0x0301
	VersionTLS11 = 0x0302
	VersionTLS12 = 0x0303
	VersionTLS13 = 0x0304

	// Deprecated: SSLv3は暗号的に破損しており、
	// このパッケージではサポートされていません。golang.org/issue/32716を参照してください。
	VersionSSL30 = 0x0300
)

// VersionNameは提供されたTLSバージョン番号の名前（例："TLS 1.3"）を返します。
// もしバージョンがこのパッケージで実装されていない場合は、値のフォールバック表現を返します。
func VersionName(version uint16) string

// CurveIDは、鍵交換メカニズムのTLS識別子の型です。以下を参照してください。
// https://www.iana.org/assignments/tls-parameters/tls-parameters.xml#tls-parameters-8
//
// TLS 1.2では、このレジストリは楕円曲線のみをサポートしていました。TLS 1.3では、
// 他のグループに拡張され、NamedGroupと改名されました。RFC 8446、セクション
// 4.2.7を参照してください。その後、ハイブリッド
// ポスト量子KEMなど、他のメカニズムにも拡張されました。
type CurveID uint16

const (
	CurveP256          CurveID = 23
	CurveP384          CurveID = 24
	CurveP521          CurveID = 25
	X25519             CurveID = 29
	X25519MLKEM768     CurveID = 4588
	SecP256r1MLKEM768  CurveID = 4587
	SecP384r1MLKEM1024 CurveID = 4589
	MLKEM1024          CurveID = 514
)

// ConnectionStateは接続に関する基本的なTLSの詳細を記録します。
type ConnectionState struct {
	// Versionは接続で使用されるTLSバージョンです（例：VersionTLS12）。
	Version uint16

	// HandshakeComplete はハンドシェイクが完了している場合に true です。
	HandshakeComplete bool

	// DidResume は、この接続がセッションチケットや類似のメカニズムによって前のセッションから正常に再開された場合に true です。
	DidResume bool

	// CipherSuiteは、接続のためにネゴシエートされた暗号スイートです（例： TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256、TLS_AES_128_GCM_SHA256）。
	CipherSuite uint16

	// CurveIDは接続で使用される鍵交換メカニズムです。この名前は
	// 従来の理由から楕円曲線を指しており、[CurveID] を参照してください。従来の
	// RSA鍵交換が使用される場合、この値はゼロです。
	CurveID CurveID

	// NegotiatedProtocolはALPNで交渉されたアプリケーションプロトコルです。
	NegotiatedProtocol string

	// NegotiatedProtocolIsMutualは相互のNPN（Next Protocol Negotiation）交渉を示すために使われます。
	//
	// Deprecated: この値は常にtrueです。
	NegotiatedProtocolIsMutual bool

	// ServerNameはクライアントが送信するServer Name Indication拡張機能の値です。これはサーバーとクライアントの両方で利用できます。
	ServerName string

	// PeerCertificates は、ピアから送信された証明書が解析されたものであり、送信順に格納されています。
	// 最初の要素は、接続の検証対象となるリーフ証明書です。残りは検証されていない証明書であり、
	// チェーンを構築する際の中間証明書として使用できます。
	//
	// クライアント側では空にすることはできません。サーバー側では、Config.ClientAuth が RequireAnyClientCert または RequireAndVerifyClientCert でない場合、空にすることができます。
	//
	// PeerCertificates およびその内容は変更してはいけません。
	PeerCertificates []*x509.Certificate

	// VerifiedChainsは、最初の要素がPeerCertificates[0]であり、最後の要素がConfig.RootCAs（クライアント側）またはConfig.ClientCAs（サーバー側）からの要素の1つ以上のチェーンのリストです。
	//
	// クライアント側では、Config.InsecureSkipVerifyがfalseの場合に設定されます。サーバー側では、Config.ClientAuthがVerifyClientCertIfGiven（かつピアが証明書を提供した場合）またはRequireAndVerifyClientCertである場合に設定されます。
	//
	// VerifiedChainsおよびその内容は変更しないでください。
	VerifiedChains [][]*x509.Certificate

	// SignedCertificateTimestampsは、もしあれば、ピアからのTLSハンドシェイクによって提供されるリーフ証明書のSCTのリストです。
	SignedCertificateTimestamps [][]byte

	// OCSPResponseは、ピアから提供される、必要に応じてリーフ証明書のステープル化されたオンライン証明書ステータスプロトコル（OCSP）レスポンスです。
	OCSPResponse []byte

	// TLSUniqueには、"tls-unique"チャネルバインディングの値が格納されています（RFC 5929、セクション3を参照）。
	// この値は、TLS 1.3接続や拡張されたマスターシークレット（RFC 7627）をサポートしていない再開接続ではnilになります。
	TLSUnique []byte

	// ECHAcceptedは、Encrypted Client Helloがクライアントによって提供され、
	// サーバーによって受け入れられたかどうかを示します。現在、ECHは
	// クライアント側でのみサポートされています。
	ECHAccepted bool

	// HelloRetryRequestは、サーバーの場合はHelloRetryRequestを送信したかどうか、
	// クライアントの場合はHelloRetryRequestを受信したかどうかを示します。
	HelloRetryRequest bool

	// LocalCertificateは、ハンドシェイク中にピアに提示された証明書チェーンです（存在する場合）。
	// このフィールドは、再開されていない接続（DidResumeがfalse）に対してのみ設定されます。
	LocalCertificate [][]byte

	// ekm is a closure exposed via ExportKeyingMaterial.
	ekm func(label string, context []byte, length int) ([]byte, error)

	// testingOnlyPeerSignatureAlgorithm is the signature algorithm used by the
	// peer to sign the handshake. It is not set for resumed connections.
	testingOnlyPeerSignatureAlgorithm SignatureScheme
}

// ExportKeyingMaterialは、RFC 5705で定義されるエクスポート鍵素材を
// 新しいスライスにlengthバイト分入れて返します。contextがnilの場合、
// それはシードの一部として使用されません。接続が
// Config.Renegotiationによって再ネゴシエーションを許可する設定になっている場合、
// または接続がTLS 1.3とExtended Master Secretのいずれもサポートしない場合、この関数はエラーを返します。
func (cs *ConnectionState) ExportKeyingMaterial(label string, context []byte, length int) ([]byte, error)

// ClientAuthTypeは、TLSクライアント認証に関するサーバーのポリシーを宣言します。
type ClientAuthType int

const (

	// NoClientCertはハンドシェイク中にクライアント証明書を要求しないことを示し、
	// 送信された証明書があっても検証されないことを意味します。
	NoClientCert ClientAuthType = iota

	// RequestClientCertは、ハンドシェイク中にクライアント証明書の要求を示しますが、クライアントが証明書を送信することは必要ありません。
	RequestClientCert

	// RequireAnyClientCertは、ハンドシェイク中にクライアント証明書を要求し、
	// クライアントから少なくとも1つの証明書の送信が必要であることを示しますが、
	// その証明書が有効である必要はありません。
	RequireAnyClientCert

	// VerifyClientCertIfGivenは、ハンドシェイク中にクライアント証明書の要求をすることを示しますが、クライアントが証明書を送信する必要はありません。ただし、クライアントが証明書を送信する場合は、その証明書が有効であることが必要です。
	VerifyClientCertIfGiven

	// RequireAndVerifyClientCertは、ハンドシェイク中にクライアント証明書の要求が行われることを示し、クライアントが少なくとも1つの有効な証明書を送信する必要があることを示します。
	RequireAndVerifyClientCert
)

// ClientSessionCacheは、クライアントが特定のサーバーとTLSセッションを再開するために使用できるClientSessionStateオブジェクトのキャッシュです。ClientSessionCacheの実装は、異なるゴルーチンから同時に呼び出されることを想定しています。TLS 1.2までは、SessionIDベースの再開ではなく、チケットベースの再開のみがサポートされています。TLS 1.3では、これらがPSKモードにマージされ、このインターフェースを介してサポートされています。
type ClientSessionCache interface {
	Get(sessionKey string) (session *ClientSessionState, ok bool)

	Put(sessionKey string, cs *ClientSessionState)
}

// SignatureSchemeは、TLSでサポートされる署名アルゴリズムを識別します。RFC 8446、セクション4.2.3を参照してください。
type SignatureScheme uint16

const (
	// RSASSA-PKCS1-v1_5 アルゴリズム。
	PKCS1WithSHA256 SignatureScheme = 0x0401
	PKCS1WithSHA384 SignatureScheme = 0x0501
	PKCS1WithSHA512 SignatureScheme = 0x0601

	// 公開キーOID rsaEncryption を使用した RSASSA-PSS アルゴリズム。
	PSSWithSHA256 SignatureScheme = 0x0804
	PSSWithSHA384 SignatureScheme = 0x0805
	PSSWithSHA512 SignatureScheme = 0x0806

	// ECDSAアルゴリズム。TLS 1.3では特定の曲線に制約される。
	ECDSAWithP256AndSHA256 SignatureScheme = 0x0403
	ECDSAWithP384AndSHA384 SignatureScheme = 0x0503
	ECDSAWithP521AndSHA512 SignatureScheme = 0x0603

	// EdDSAアルゴリズム。
	Ed25519 SignatureScheme = 0x0807

	// ML-DSAアルゴリズム。
	MLDSA44 SignatureScheme = 0x0904
	MLDSA65 SignatureScheme = 0x0905
	MLDSA87 SignatureScheme = 0x0906

	// TLS 1.2用の旧来の署名およびハッシュアルゴリズム。
	PKCS1WithSHA1 SignatureScheme = 0x0201
	ECDSAWithSHA1 SignatureScheme = 0x0203
)

// ClientHelloInfoには、GetCertificateおよびGetConfigForClientのコールバックにおいて、
// アプリケーションロジックをガイドするためのClientHelloメッセージからの情報が含まれています。
type ClientHelloInfo struct {

	// CipherSuitesはクライアントがサポートするCipherSuitesをリストアップしています（例：TLS_AES_128_GCM_SHA256、TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256）。
	CipherSuites []uint16

	// ServerNameは、クライアントがリクエストしたサーバーの名前を示します。
	// 仮想ホスティングをサポートするために、クライアントがSNIを使用している場合にのみ、ServerNameが設定されます（RFC 4366、セクション3.1を参照）。
	ServerName string

	// SupportedCurvesはクライアントがサポートする鍵交換メカニズムをリストします。
	// TLS 1.3では「サポートされるグループ」に名前が変更されました。RFC 8446、
	// セクション4.2.7および[CurveID]を参照してください。
	//
	// SupportedCurvesは、TLS 1.2以下において、サポートされる楕円曲線拡張が
	// 使用されていない場合はnilになることがあります（RFC 4492、セクション5.1.1を参照）。
	SupportedCurves []CurveID

	// SupportedPointsはクライアントがサポートするポイントフォーマットをリストアップしています。
	// SupportedPointsは、サポートされているポイントフォーマット拡張が利用されている場合にのみ設定されます（RFC 4492、セクション5.1.2を参照）。
	SupportedPoints []uint8

	// SignatureSchemesは、クライアントが検証可能な署名とハッシュ方式のリストです。SignatureSchemesは、Signature Algorithms拡張が使用されている場合にのみ設定されます（RFC 5246、セクション7.4.1.4.1を参照）。
	SignatureSchemes []SignatureScheme

	// SupportedProtosはクライアントがサポートしているアプリケーションプロトコルのリストです。
	// SupportedProtosは、アプリケーション層プロトコルネゴシエーション拡張が使用されている場合にのみ設定されます（RFC 7301、セクション3.1を参照）。
	//
	// サーバーは、GetConfigForClientの戻り値でConfig.NextProtosを設定することでプロトコルを選択できます。
	SupportedProtos []string

	// SupportedVersions はクライアントでサポートされているTLSのバージョンをリストにします。
	// TLSバージョン1.3未満では、これはクライアントがアドバタイズする最大のバージョンから予測されるため、最大の値以外の値は使用されると拒否される可能性があります。
	SupportedVersions []uint16

	// Extensionsは、クライアントがClientHelloで提示した拡張機能のIDをリストします。
	Extensions []uint16

	// Connは接続の基礎となるnet.Connです。この接続から読み取ったり、
	// この接続に書き込んだりしないでください。そうするとTLS
	// 接続が失敗します。
	Conn net.Conn

	// HelloRetryRequestは、ClientHelloがHelloRetryRequestメッセージに応答して
	// 送信されたかどうかを示します。
	HelloRetryRequest bool

	// config is embedded by the GetCertificate or GetConfigForClient caller,
	// for use with SupportsCertificate.
	config *Config

	// isQUIC indicates whether the connection is a QUIC connection.
	isQUIC bool

	// ctx is the context of the handshake that is in progress.
	ctx context.Context
}

// Contextは進行中のハンドシェイクのコンテキストを返します。
// このコンテキストは、HandshakeContextに渡されたコンテキストの子孫であり、
// ハンドシェイクが終了するとキャンセルされます。
func (c *ClientHelloInfo) Context() context.Context

// CertificateRequestInfo は、クライアントから証明書とコントロールの証明を要求するために使用される、
// サーバーの CertificateRequest メッセージからの情報を含んでいます。
type CertificateRequestInfo struct {

	// AcceptableCAsは、ゼロまたは複数のDERエンコードされたX.501の区別名を含んでいます。これらは、サーバーが返される証明書の署名元として望むルートまたは中間CAの名前です。空のスライスは、サーバーが好みを持たないことを示します。
	AcceptableCAs [][]byte

	// SignatureSchemesは、サーバーが検証を行いたい署名スキームをリストアップします。
	SignatureSchemes []SignatureScheme

	// Versionは、この接続のために交渉されたTLSのバージョンです。
	Version uint16

	// noFIPS140Restrictions は、SupportsCertificate で使用するために
	// Config.noFIPS140Restrictions を反映したものです。
	noFIPS140Restrictions bool

	// ctxは進行中のハンドシェイクのコンテキストです。
	ctx context.Context
}

// Contextは進行中のハンドシェイクのコンテキストを返します。
// このコンテキストは、HandshakeContextに渡されたコンテキストの子であり、
// ハンドシェイクが終了するとキャンセルされます。
func (c *CertificateRequestInfo) Context() context.Context

// RenegotiationSupportは、TLS renegotiationのサポートレベルを列挙しています。TLS renegotiationとは、最初の接続の後に接続で追加のhandshakeを行うことです。これにより、ステートマシンが複雑化し、多くの微妙なセキュリティー上の問題の原因となっています。再交渉の開始はサポートされていませんが、再交渉リクエストの受け入れには対応している場合があります。
// 有効にされていても、サーバーはハンドシェイク間で自身の識別情報を変更することはできません（つまり、リーフ証明書は同じである必要があります）。また、同時にハンドシェイクとアプリケーションデータのフローを行うことは許可されていないため、再交渉は、再交渉と同期するプロトコル（例：HTTPS）とのみ使用できます。
// 再交渉はTLS 1.3で定義されていません。
type RenegotiationSupport int

const (
	// RenegotiateNeverは再交渉を無効にします。
	RenegotiateNever RenegotiationSupport = iota

	// RenegotiateOnceAsClientは、リモートサーバーに対して
	// 接続ごとに再交渉を一度だけ要求することを可能にします。
	RenegotiateOnceAsClient

	// RenegotiateFreelyAsClientは、リモートサーバーが繰り返し再交渉を要求できるようにします。
	RenegotiateFreelyAsClient
)

// Config構造体はTLSクライアントやサーバーを設定するために使用されます。
// ConfigがTLS関数に渡された後は変更しないでください。
// Configは再利用することができますが、tlsパッケージ自体は変更しません。
type Config struct {
	// Randは接続のエントロピー源を提供します。
	// Randがnilの場合、TLSはパッケージcrypto/randの暗号論的乱数リーダーを
	// 使用します。このReaderは複数のゴルーチンから安全に使用できる必要があります。
	//
	// Deprecated: 本番環境ではnilのままにしておくべきです。
	// すべてのTLS構成でRandが使われることは保証されません。
	// テストコードでは代わりに [testing/cryptotest.SetGlobalRandom] を使用できます。
	Rand io.Reader

	// Timeはエポックからの経過秒数として現在時刻を返します。
	// Timeがnilの場合、TLSはtime.Nowを使用します。
	Time func() time.Time

	// Certificatesは、接続の相手側に提供する1つ以上の証明書チェーンを含んでいます。相手側の要件と互換性のある最初の証明書が自動的に選択されます。
	//
	// サーバーの設定では、Certificates、GetCertificate、またはGetConfigForClientのいずれかを設定する必要があります。クライアント認証を行うクライアントは、CertificatesまたはGetClientCertificateのいずれかを設定することができます。
	//
	// 注意：複数のCertificatesがあり、オプションのLeafフィールドが設定されていない場合、証明書の選択には著しいハンドシェイクごとのパフォーマンスのコストがかかります。
	Certificates []Certificate

	// NameToCertificate は、証明書名を Certificates の要素にマッピングします。
	// 証明書名は'*.example.com'のような形式であるため、必ずしもドメイン名である必要はありません。
	//
	// Deprecated: NameToCertificate では、特定の名前に対して単一の証明書の関連付けしか許可されません。
	// このフィールドを nil のままにしておくと、ライブラリーが Certificates から最初の互換性のあるチェーンを選択します。
	NameToCertificate map[string]*Certificate

	// GetCertificateは与えられたClientHelloInfoに基づいて証明書を返します。
	// クライアントがSNI情報を提供する場合またはCertificatesが空の場合のみ呼び出されます。
	//
	// GetCertificateがnilであるかnilを返す場合、証明書はNameToCertificateから取得されます。
	// NameToCertificateがnilの場合、Certificatesの最良の要素が使用されます。
	//
	// 一度証明書が返されたら、変更しないでください。
	GetCertificate func(*ClientHelloInfo) (*Certificate, error)

	// GetClientCertificateは、クライアントが証明書を要求する場合に呼び出されます。
	// 設定されている場合、Certificatesの内容は無視されます。
	//
	// GetClientCertificateがエラーを返すと、ハンドシェイクは中止され、そのエラーが返されます。
	// それ以外の場合、GetClientCertificateはnilではないCertificateを返さなければなりません。
	// Certificate.Certificateが空である場合、サーバーには証明書は送信されません。
	// サーバーがこれを受け入れられない場合、ハンドシェイクを中止することがあります。
	//
	// GetClientCertificateは、再協議が発生するか、TLS 1.3が使用されている場合に、同じ接続に対して複数回呼び出される可能性があります。
	//
	// 一度Certificateが返されたら、変更しないでください。
	GetClientCertificate func(*CertificateRequestInfo) (*Certificate, error)

	// GetConfigForClientは、クライアントからClientHelloが受信された後に呼び出されます。この接続を処理するために使用されるConfigを変更するために、非nilのConfigを返すことができます。返されたConfigがnilの場合、元のConfigが使用されます。このコールバックによって返されたConfigは、後で変更できません。
	//
	// GetConfigForClientがnilの場合、Server()に渡されたConfigがすべての接続に使用されます。
	//
	// 返されたConfig上でSessionTicketKeyが明示的に設定されている場合、または
	// 返されたConfig上でSetSessionTicketKeysが呼び出された場合、これらのキーが
	// 使用されます。そうでない場合、元のConfigキーが使用されます（自動的に
	// 管理されている場合、ローテーションされる可能性があります）。警告：これは、
	// 親（または兄弟）Configで元々確立された接続のセッション再開を許可し、
	// 返されたConfigの[Config.VerifyPeerCertificate]値をバイパスする
	// 可能性があります。
	GetConfigForClient func(*ClientHelloInfo) (*Config, error)

	// UPKIRevocation は、ローカルの UPKI 失効キャッシュに対してサーバー証明書をチェックするかどうかを制御します。
	//
	// ゼロ値の場合、利用可能であればプラットフォームのデフォルトのキャッシュが自動的に使用されます。
	// 失効したと報告された証明書は拒否しますが、キャッシュのデータに含まれていない証明書や、
	// SCT が埋め込まれていない証明書は許可します。
	// GODEBUG 設定 tlsupki=0 を指定すると、プラットフォームのデフォルトのキャッシュに依存する構成に対する
	// チェックが無効になります。これは、Go 1.27 以前を対象とするプログラムのデフォルトです。
	//
	// UPKIRevocation は、サーバー証明書のクライアント側の検証にのみ適用されます。
	UPKIRevocation UPKIRevocationConfig

	// VerifyPeerCertificateは、nilでない場合、TLSクライアントまたはサーバーによる
	// 通常の証明書検証の後に呼び出されます。この関数は、ピアから提供された生のASN.1証明書と、
	// 通常の処理で見つかった検証済みチェーンを受け取ります。rawCerts の最初の要素は、
	// 接続の検証対象となるリーフ証明書で、残りは検証されていない証明書であり、
	// チェーンを構築する際の中間証明書として使用できます。non-nilエラーを返す場合、
	// ハンドシェイクは中止され、そのエラーが結果となります。
	//
	// 通常の検証が失敗した場合、このコールバックが考慮される前にハンドシェイクは中止されます。
	// 通常の検証が無効になっている場合（クライアント側でInsecureSkipVerifyが設定されている場合、
	// またはサーバー側でClientAuthがRequestClientCertまたはRequireAnyClientCertの場合）、
	// このコールバックは考慮されますが、verifiedChains引数は常にnilになります。
	// ClientAuthがNoClientCertの場合、このコールバックはサーバーで呼び出されません。
	// rawCertsは、ClientAuthがRequestClientCertまたはVerifyClientCertIfGivenの場合、
	// サーバー上で空になる可能性があります。
	//
	// このコールバックは再開された接続では呼び出されません。警告：これには
	// [Config.Clone] または [Config.GetConfigForClient] によって返されたConfigおよびその
	// 親Configで再開された接続も含まれます。それが意図されていない場合は、代わりに
	// [Config.VerifyConnection] を使用するか、[Config.SessionTicketsDisabled] を設定してください。
	//
	// verifiedChainsとその内容は変更しないでください。
	VerifyPeerCertificate func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error

	// VerifyConnectionは、通常の証明書の検証とVerifyPeerCertificateの後に、TLSクライアントまたはサーバーによって呼び出されます（nilではない場合）。非nilのエラーが返された場合、ハンドシェイクは中止されます。
	// 通常の検証が失敗した場合、このコールバックは考慮される前にハンドシェイクが中止されます。このコールバックは、InsecureSkipVerifyまたはClientAuthの設定に関係なく、再開を含むすべての接続で実行されます。
	VerifyConnection func(ConnectionState) error

	// RootCAsは、クライアントがサーバー証明書を検証する際に使用するルート証明書機関のセットを定義します。
	// RootCAsがnilの場合、TLSはホストのルートCAセットを使用します。
	RootCAs *x509.CertPool

	// NextProtosはサポートされているアプリケーションレベルのプロトコルのリストで、
	// 優先順位順に表示されます。両方のピアがALPNをサポートする場合、
	// 選択されるプロトコルはこのリストから選ばれ、相互にサポートされるプロトコルがない場合は接続が失敗します。
	// NextProtosが空であるか、ピアがALPNをサポートしていない場合、接続は成功し、
	// ConnectionState.NegotiatedProtocolは空になります。
	NextProtos []string

	// ServerNameは返された証明書のホスト名の検証に使用されます（InsecureSkipVerifyが指定されていない場合）。また、IPアドレスでない限り、クライアントのハンドシェイクに仮想ホスティングをサポートするために含まれます。
	ServerName string

	// ClientAuthは、TLSクライアント認証のサーバーポリシーを決定します。デフォルトはNoClientCertです。
	ClientAuth ClientAuthType

	// ClientCAsは、ClientAuthのポリシーに従って
	// クライアント証明書の検証が必要な場合、
	// サーバーが使用するルート証明機関のセットを定義します。
	ClientCAs *x509.CertPool

	// InsecureSkipVerifyは、クライアントがサーバーの証明書チェーンとホスト名を検証するかどうかを制御します。
	// InsecureSkipVerifyがtrueの場合、crypto/tlsパッケージは、サーバーが提示する証明書とその証明書内の任意のホスト名を受け入れます。
	// このモードでは、カスタムな検証が使用されていない限り、TLSはマンインザミドル攻撃に対して脆弱です。
	// これはテスト目的でのみ使用するか、VerifyConnectionまたはVerifyPeerCertificateと組み合わせて使用する必要があります。
	InsecureSkipVerify bool

	// CipherSuitesは有効なTLS 1.0-1.2の暗号化スイートのリストです。リストの順序は無視されます。注意事項として、TLS 1.3の暗号スイートは設定できません。
	//
	// CipherSuitesがnilの場合、安全なデフォルトリストが使用されます。
	// デフォルトの暗号スイートは将来変更される可能性があります。
	CipherSuites []uint16

	// PreferServerCipherSuitesは古いフィールドであり、効果がありません。
	//
	// かつて、このフィールドは、サーバーがクライアントの選好またはサーバーの選好に従うかどうかを制御していました。現在、サーバーは、推測されたクライアントのハードウェア、サーバーのハードウェア、およびセキュリティーを考慮した論理に基づいて、最も相互にサポートされた暗号スイートを選択します。
	//
	// Deprecated: PreferServerCipherSuitesは無視されます。
	PreferServerCipherSuites bool

	// SessionTicketsDisabledがtrueに設定されると、セッションチケットおよびPSK（再開）のサポートが無効になります。クライアントでは、ClientSessionCacheがnilの場合もセッションチケットのサポートが無効になります。
	SessionTicketsDisabled bool

	// SessionTicketKeyは、セッション再開を提供するためにTLSサーバーによって使用されます。
	// RFC 5077およびRFC 8446のPSKモードを参照してください。ゼロの場合、最初のサーバーハンドシェイクの前にランダムデータで埋められます。
	//
	// 廃止: このフィールドがゼロのままになっている場合、セッションチケットキーは自動的に毎日回転され、7日後に削除されます。
	// 回転スケジュールのカスタマイズや同じホストに対して接続を終了するサーバーの同期を行う場合は、SetSessionTicketKeysを使用してください。
	SessionTicketKey [32]byte

	// ClientSessionCacheはTLSセッション再開のためのClientSessionStateエントリーのキャッシュです。
	// クライアント側でのみ使用されます。
	ClientSessionCache ClientSessionCache

	// UnwrapSessionは、[WrapSession]によって生成されたチケット/アイデンティティーを、使用可能なセッションに変換するためにサーバー上で呼び出されます。
	//
	// UnwrapSessionは通常、チケット内のセッション状態を復号化するか（たとえば、[Config.EncryptTicket]を使用して）、以前に保存された状態を回復するためにチケットを使用します。セッション状態を逆シリアル化するには、[ParseSessionState]を使用する必要があります。
	//
	// UnwrapSessionがエラーを返した場合、接続は終了されます。（nil、nil）を返す場合、セッションは無視されます。crypto/tlsは、それでも返されたセッションを再開しないこともあります。
	UnwrapSession func(identity []byte, cs ConnectionState) (*SessionState, error)

	// WrapSessionはサーバーで呼び出され、セッションのチケット/アイデンティティーを生成します。
	//
	// WrapSessionはセッションの状態を[SessionState.Bytes]でシリアライズする必要があります。
	// 次に、シリアライズされた状態を暗号化する（たとえば[Config.DecryptTicket]で）または状態を保存して
	// ハンドルを返すことができます。
	//
	// WrapSessionがエラーを返すと、接続は終了します。
	//
	// 警告：戻り値は平文でワイヤー上やクライアントに公開されます。
	// アプリケーションはそれを暗号化し、認証する（およびキーをローテーションする）
	// または高エントロピーの識別子を返すことが責任です。
	// 正しく行わないと、現在の接続や以前の接続、将来の接続が妥協される可能性があります。
	//
	WrapSession func(ConnectionState, *SessionState) ([]byte, error)

	// MinVersionには受け入れ可能な最小のTLSバージョンが含まれています。
	//
	// デフォルトでは、現在TLS 1.2が最小バージョンとして使用されます。
	// TLS 1.0は、このパッケージがサポートする最小バージョンです。
	MinVersion uint16

	// MaxVersionには許容される最大のTLSバージョンが含まれています。
	//
	// デフォルトでは、このパッケージでサポートされている最大バージョンが使用されます。
	// 現在のバージョンはTLS 1.3です。
	MaxVersion uint16

	// CurvePreferencesは、サポートされる鍵交換メカニズムのセットを含みます。
	// この名前は従来の理由から楕円曲線を指しており、 [CurveID] を参照してください。
	// リストの順序は無視され、鍵交換メカニズムは内部の優先順序を使用して
	// このリストから選択されます。空の場合、デフォルトが使用されます。
	//
	// Go 1.24から、デフォルトには [X25519MLKEM768] ハイブリッド
	// ポスト量子鍵交換が含まれます。これを無効にするには、CurvePreferencesを明示的に
	// 設定するか、GODEBUG=tlsmlkem=0環境変数を使用してください。
	//
	// Go 1.26から、デフォルトには [SecP256r1MLKEM768] と
	// [SecP384r1MLKEM1024] ハイブリッドポスト量子鍵交換も含まれます。
	// これらを無効にするには、CurvePreferencesを明示的に設定するか、
	// GODEBUG=tlsmlkem=0またはGODEBUG=tlssecpmlkem=0環境変数のいずれかを使用してください。
	//
	// 従来の曲線のデフォルトの順序は、[CurveP384]、[CurveP521]、
	// [X25519]、[CurveP256] です。
	// 最初の TLS 1.3 ClientHello では、デフォルトの CurvePreferences を使用するクライアントは、
	// [X25519MLKEM768] と並べて [CurveP384] の鍵共有を送信します。
	// ポスト量子鍵交換が無効になっている場合は、[CurveP384] の鍵共有のみを送信します。
	// 以前の順序と鍵共有に戻すには、GODEBUG=tlsdemote256ecc=0 を設定してください。
	CurvePreferences []CurveID

	// DynamicRecordSizingDisabledはTLSレコードの適応的なサイズ調整を無効にします。
	// trueの場合、常に最大のTLSレコードサイズが使用されます。falseの場合、
	// TLSレコードのサイズはレイテンシを改善するために調整されることがあります。
	DynamicRecordSizingDisabled bool

	// Renegotiationは、再交渉がサポートされるタイプを制御します。
	// デフォルトの「なし」は、ほとんどのアプリケーションにとって正しいです。
	Renegotiation RenegotiationSupport

	// KeyLogWriterは、TLSマスターシークレットをNSSキーログ形式で書き込む
	// 出力先をオプションで指定します。Wiresharkなどの外部プログラムが
	// TLS接続を復号化できるようにするために使用できます。
	// https://datatracker.ietf.org/doc/draft-ietf-tls-keylogfile/ を参照してください。
	// KeyLogWriterの使用はセキュリティーを損なうため、デバッグ目的のみに
	// 使用すべきです。
	KeyLogWriter io.Writer

	// EncryptedClientHelloConfigListはシリアライズされたECHConfigListです。
	// 提供された場合、クライアントは提供されたECHConfigsの1つを使用して
	// Encrypted Client Hello (ECH) を使ってサーバーに接続を試みます。
	//
	// サーバーはこのフィールドを使用しません。サーバーのECHを設定するには、
	// EncryptedClientHelloKeysフィールドを参照してください。
	//
	// リストに有効なECH設定が含まれていない場合、ハンドシェイクは失敗し、
	// エラーを返します。
	//
	// EncryptedClientHelloConfigListが設定されている場合、MinVersionが設定されていれば
	// VersionTLS13である必要があります。
	//
	// EncryptedClientHelloConfigListが設定されている場合、ハンドシェイクは
	// ECHが正常にネゴシエートされた場合のみ成功します。サーバーがECHを拒否した場合、
	// ECHRejectionErrorエラーが返され、これにはサーバーが使用を提案する新しい
	// ECHConfigListが含まれる可能性があります。
	//
	// 最終的なEncrypted Client Hello RFCで説明されているエンコーディングが
	// 変更された場合、このフィールドの解析方法は将来のGoバージョンで変更される可能性があります。
	EncryptedClientHelloConfigList []byte

	// EncryptedClientHelloRejectionVerify は、nilでない場合、リモートサーバーによって
	// ECHが拒否されたときに、外側のClientHelloのECHプロバイダー証明書を検証するために
	// 呼び出されます。non-nilのエラーを返す場合、ハンドシェイクは中断され、
	// そのエラーが結果となります。
	//
	// サーバー側では、このフィールドは使用されません。
	//
	// VerifyPeerCertificateとVerifyConnectionとは異なり、通常の証明書検証は
	// EncryptedClientHelloRejectionVerifyを呼び出す前には実行されません。
	//
	// EncryptedClientHelloRejectionVerifyがnilでECHが拒否された場合、
	// RootCAsのルートがECHプロバイダーの公開証明書の検証に使用されます。
	// ECHが拒否された場合、設定されていてもVerifyPeerCertificateと
	// VerifyConnectionは呼び出されず、InsecureSkipVerifyは無視されます。
	EncryptedClientHelloRejectionVerify func(ConnectionState) error

	// GetEncryptedClientHelloKeysは、nilでない場合、クライアントがECHを試行したときに
	// サーバーによって呼び出されます。
	//
	// GetEncryptedClientHelloKeysがnilでない場合、[EncryptedClientHelloKeys] は
	// 無視されます。
	//
	// GetEncryptedClientHelloKeysがエラーを返した場合、ハンドシェイクは
	// 中止され、そのエラーが返されます。そうでない場合、
	// GetEncryptedClientHelloKeysは、受け入れ可能なECHキーを表す
	// [EncryptedClientHelloKey] のnilでないスライスを返さなければなりません。
	//
	// 詳細については、[EncryptedClientHelloKeys] を参照してください。
	GetEncryptedClientHelloKeys func(*ClientHelloInfo) ([]EncryptedClientHelloKey, error)

	// EncryptedClientHelloKeysは、クライアントがECHを試行したときに
	// 使用するECHキーです。
	//
	// EncryptedClientHelloKeysが設定されている場合、MinVersionが設定されていれば
	// VersionTLS13である必要があります。
	//
	// クライアントがECHを試行したがサーバーによって拒否された場合、サーバーは
	// SendAsRetryフィールドが設定されているEncryptedClientHelloKeysのセットに基づいて
	// 再試行用の設定リストを送信します。
	//
	// GetEncryptedClientHelloKeysがnilでない場合、EncryptedClientHelloKeysは
	// 無視されます。
	//
	// クライアント側では、このフィールドは無視されます。クライアント用にECHを設定するには、
	// EncryptedClientHelloConfigListフィールドを参照してください。
	EncryptedClientHelloKeys []EncryptedClientHelloKey

	// mutex protects sessionTicketKeys and autoSessionTicketKeys.
	mutex sync.RWMutex

	// sessionTicketKeysには、ゼロ個以上のチケットキーが含まれています。
	// 設定されている場合、それはSessionTicketKeyまたはSetSessionTicketKeysでキーが設定されたことを意味します。
	// 最初のキーは新しいチケットに使用され、後続のキーは古いチケットの復号に使用できます。
	// スライスの内容はミューテックスで保護されず、変更不可です。
	sessionTicketKeys []ticketKey

	// autoSessionTicketKeysはsessionTicketKeysと似ていますが、自動回転ロジックによって所有されています。Config.ticketKeysを参照してください。
	autoSessionTicketKeys []ticketKey
	// noFIPS140Restrictions disables the FIPS 140-3 TLS algorithm and certificate
	// restrictions applied when GODEBUG=fips140=on is set. It does not override
	// restrictions forced by importing crypto/tls/fipsonly.
	noFIPS140Restrictions bool
}

// EncryptedClientHelloKeyは、クライアントが知っている特定のECH設定に
// 関連付けられた秘密鍵を保持します。
type EncryptedClientHelloKey struct {
	// ConfigはPrivateKeyに関連付けられたマーシャルされたECHConfigである必要があります。
	// これは、クライアントに提供される設定とバイト単位で完全に一致する必要があります。
	// この設定は、KEMとして以下のいずれかを使用する必要があります：
	//
	//   - DHKEM(P-256, HKDF-SHA256) (0x0010)
	//   - DHKEM(P-384, HKDF-SHA384) (0x0011)
	//   - DHKEM(P-521, HKDF-SHA512) (0x0012)
	//   - DHKEM(X25519, HKDF-SHA256) (0x0020)
	//   - ML-KEM-768 (0x0041)
	//   - ML-KEM-1024 (0x0042)
	//   - MLKEM768-P256 (0x0050)
	//   - MLKEM1024-P384 (0x0051)
	//   - MLKEM768-X25519 (0x647a)
	//
	// そしてKDFとして以下のいずれかを使用する必要があります：
	//
	//   - HKDF-SHA256 (0x0001)
	//   - HKDF-SHA384 (0x0002)
	//   - HKDF-SHA512 (0x0003)
	//
	// そしてAEADとして以下のいずれかを使用する必要があります：
	//
	//   - AES-128-GCM (0x0001)
	//   - AES-256-GCM (0x0002)
	//   - ChaCha20Poly1305 (0x0003)
	//
	Config []byte
	// PrivateKeyは、Configで使用されるKEMについて、HPKEのDeserializePrivateKey
	// （RFC 9180を参照）で期待される形式のマーシャルされた秘密鍵である必要があります。
	PrivateKey []byte
	// SendAsRetryは、クライアントからECHが要求されたがサーバーによって拒否された場合に、
	// Configが再試行設定のリストの一部として送信されるかどうかを示します。
	SendAsRetry bool
}

// Cloneはcの浅いコピーを返します。cがnilの場合はnilを返します。
// TLSクライアントまたはサーバーで並行利用中の [Config] であっても、安全にCloneできます。
//
// 返されたConfigは元のConfigとセッションチケットキーを共有する可能性があり、
// その場合2つのConfig間で接続が再開されることがあります。警告：
// [Config.VerifyPeerCertificate] は再開された接続では呼び出されません。
// 元の親Config上で確立された接続も含みます。
// それが意図されていない場合は、代わりに [Config.VerifyConnection] を使用するか、
// [Config.SessionTicketsDisabled] を設定してください。
func (c *Config) Clone() *Config

// SetSessionTicketKeysはサーバーのセッションチケットのキーを更新します。
//
// 新しいチケットを作成する際に最初のキーが使用され、すべてのキーはチケットの解読に使用できます。
// セッションチケットのキーをローテーションするために、この関数を実行しても問題ありません（サーバーが実行中である場合）。
// 関数はキーが空の場合、パニックを引き起こします。
//
// この関数を呼び出すと、自動的なセッションチケットキーのローテーションが無効になります。
//
// 同じホストに接続を終了する複数のサーバーがある場合、すべてのサーバーは同じセッションチケットのキーを持つ必要があります。
// セッションチケットのキーが漏洩した場合、以前に記録されたおよび将来のTLS接続でこれらのキーが使用される可能性があります。
// これにより、接続が危険にさらされる可能性があります。
func (c *Config) SetSessionTicketKeys(keys [][32]byte)

// SupportsCertificateは、提供された証明書が
// ClientHelloを送信したクライアントによってサポートされている場合にはnilを返します。そうでない場合は、互換性のない理由を説明するエラーを返します。
//
// この [ClientHelloInfo] がGetConfigForClientまたはGetCertificateコールバックに渡された場合、このメソッドは関連する [Config] を考慮に入れます。ただし、GetConfigForClientが異なる [Config] を返す場合、このメソッドでは変更を考慮することができません。
//
// c.Leafが設定されていない場合、この関数はx509.ParseCertificateを呼び出しますが、それはかなりのパフォーマンスコストを伴うことになります。
func (chi *ClientHelloInfo) SupportsCertificate(c *Certificate) error

// SupportsCertificateは、提供された証明書がCertificateRequestを送信したサーバーによってサポートされている場合はnilを返します。それ以外の場合、非互換性の理由を説明するエラーが返されます。
func (cri *CertificateRequestInfo) SupportsCertificate(c *Certificate) error

// BuildNameToCertificateはc.Certificatesを解析し、各リーフ証明書のCommonNameとSubjectAlternateNameフィールドからc.NameToCertificateを構築します。
// Deprecated: NameToCertificateは特定の名前に対して単一の証明書の関連付けしか許可しません。そのフィールドをnilのままにしておき、ライブラリーに最初に互換性のあるチェーンを選択させます。
func (c *Config) BuildNameToCertificate()

// ボタン構造体は、最初にリーフ（最下位）のボタンから始まり、その上位にある1つ以上のボタンのチェーンです。
type Certificate struct {
	Certificate [][]byte
	// PrivateKeyは、Leaf内の公開鍵に対応する秘密鍵を保持します。
	// これは、RSA、ECDSA、Ed25519（TLS 1.2+）、または
	// ML-DSA（TLS 1.3）の公開鍵で [crypto.Signer] を実装している必要があります。
	//
	// TLS 1.2までのサーバーの場合、RSA PublicKeyを使用してcrypto.Decrypterも実装できます。
	//
	// [crypto.MessageSigner] を実装している場合、TLS 1.2以降ではSignの代わりに
	// SignMessageが使用されます。
	PrivateKey crypto.PrivateKey

	// SupportedSignatureAlgorithmsは、PrivateKeyが使用できる署名アルゴリズムを制限するオプションのリストです。
	SupportedSignatureAlgorithms []SignatureScheme

	// OCSPStapleには、リクエストするクライアントに提供されるオプションのOCSP応答が含まれています。
	OCSPStaple []byte

	// SignedCertificateTimestampsには、要求するクライアントに提供されるオプションの署名付き証明書タイムスタンプのリストが含まれています。
	SignedCertificateTimestamps [][]byte

	// Leafは、解析されたリーフ証明書の形式であり、x509.ParseCertificateを使用して初期化することができます。
	// デフォルトではnilである場合、リーフ証明書は必要に応じて解析されます。
	Leaf *x509.Certificate
}

// NewLRUClientSessionCacheは、与えられた容量を使用してLRU戦略を採用した [ClientSessionCache] を返します。容量が1未満の場合、代わりにデフォルトの容量が使用されます。
func NewLRUClientSessionCache(capacity int) ClientSessionCache

// CertificateVerificationError は、ハンドシェイク中に証明書の検証が失敗した場合に返されます。
type CertificateVerificationError struct {
	// UnverifiedCertificatesおよびその内容は変更しないでください。
	UnverifiedCertificates []*x509.Certificate
	Err                    error
}

func (e *CertificateVerificationError) Error() string

func (e *CertificateVerificationError) Unwrap() error
