// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

/*
templateパッケージ（html/template）は、コードインジェクションに対して安全なHTML出力を生成するための
データ駆動型テンプレートを実装します。それは [text/template] と同じインターフェースを提供し、出力がHTMLの場合は
[text/template] の代わりに使用すべきです。

ここでのドキュメントは、パッケージのセキュリティー機能に焦点を当てています。
テンプレート自体のプログラミングについての情報は、[text/template] のドキュメントを参照してください。

# Introduction

このパッケージは[text/template]をラップして、そのテンプレートAPIを共有して
HTMLテンプレートを安全に解析し実行できます。

	tmpl, err := template.New("name").Parse(...)
	// エラーチェックは省略
	err = tmpl.Execute(out, data)

成功した場合、tmplは今後、インジェクションに対して安全になります。それ以外の場合、errはErrorCodeのドキュメントで定義されたエラーです。

HTMLテンプレートは、データ値をHTMLドキュメントに安全に埋め込むためにエンコードするべきプレーンテキストとして扱います。エスケープは文脈に依存するため、JavaScript、CSS、URIの文脈内にアクションが現れることがあります。

コメントは、[HTML]、[CSS]、および [JS] 型によってそれぞれのコンテキストで
渡されたものを除いて、出力から削除されます。

このパッケージで使用されるセキュリティーモデルは、テンプレート作成者は
信頼できるが、Executeのデータパラメーターは信頼できないと仮定しています。詳細は
以下で説明されています。

例

	import "text/template"
	...
	t, err := template.New("foo").Parse(`{{define "T"}}Hello, {{.}}!{{end}}`)
	err = t.ExecuteTemplate(out, "T", "<script>alert('you have been pwned')</script>")

は以下を生成します

	Hello, <script>alert('you have been pwned')</script>!

しかし、html/templateの文脈自動エスケープでは

	import "html/template"
	...
	t, err := template.New("foo").Parse(`{{define "T"}}Hello, {{.}}!{{end}}`)
	err = t.ExecuteTemplate(out, "T", "<script>alert('you have been pwned')</script>")

は安全な、エスケープされたHTML出力を生成します

	Hello, &lt;script&gt;alert(&#39;you have been pwned&#39;)&lt;/script&gt;!

# Contexts

このパッケージはHTML、CSS、JavaScript、およびURIを理解します。それは各単純なアクションパイプラインに
サニタイジング関数を追加するので、以下の抜粋が与えられた場合

	<a href="/search?q={{.}}">{{.}}</a>

解析時に、必要に応じてエスケープ関数を追加するため、各{{.}}が上書きされます。
この場合、それは次のようになります。

	<a href="/search?q={{. | urlescaper | attrescaper}}">{{. | htmlescaper}}</a>

ここで、urlescaper、attrescaper、およびhtmlescaperは、内部エスケープ関数のエイリアスです。

これらの内部エスケープ関数については、アクションパイプラインがnilインターフェース値を評価すると、
それは空の文字列であるかのように扱われます。

# Namespaced and data- attributes

名前空間を持つ属性は、名前空間がないかのように扱われます。
以下の抜粋が与えられた場合

	<a my:href="{{.}}"></a>

解析時に、属性はまるでそれがただの"href"であるかのように扱われます。
したがって、解析時にテンプレートは次のようになります：

	<a my:href="{{. | urlescaper | attrescaper}}"></a>

同様に、"data-"プレフィックスを持つ属性は、まるでそれらが"data-"プレフィックスを持っていないかのように扱われます。したがって、以下が与えられた場合

	<a data-href="{{.}}"></a>

解析時に、これは次のようになります。

	<a data-href="{{. | urlescaper | attrescaper}}"></a>

属性が名前空間と"data-"プレフィックスの両方を持っている場合、コンテキストを決定するときには名前空間のみが削除されます。例えば

	<a my:data-href="{{.}}"></a>

これは、"my:data-href"がただの"data-href"であるかのように、そして"href"であるかのように（"data-"プレフィックスも無視される場合）扱われます。したがって、解析時には次のようになります。

	<a my:data-href="{{. | attrescaper}}"></a>

特別なケースとして、"xmlns"名前空間を持つ属性は常にURLを含んでいるとして扱われます。以下の抜粋が与えられた場合

	<a xmlns:title="{{.}}"></a>
	<a xmlns:href="{{.}}"></a>
	<a xmlns:onclick="{{.}}"></a>

解析時に、それらは次のようになります。

	<a xmlns:title="{{. | urlescaper | attrescaper}}"></a>
	<a xmlns:href="{{. | urlescaper | attrescaper}}"></a>
	<a xmlns:onclick="{{. | urlescaper | attrescaper}}"></a>

# Errors

詳細はErrorCodeのドキュメントを参照してください。

# A fuller picture

このパッケージのコメントの残りの部分は、最初の読み込み時にスキップしても構いません。これには、
エスケープの文脈とエラーメッセージを理解するために必要な詳細が含まれています。ほとんどのユーザーは
これらの詳細を理解する必要はありません。

# Contexts

{{.}}が`O'Reilly: How are <i>you</i>?`と仮定すると、以下の表は
左側の文脈で{{.}}がどのように表示されるかを示しています。

	Context                          {{.}} After
	{{.}}                            O'Reilly: How are &lt;i&gt;you&lt;/i&gt;?
	<a title='{{.}}'>                O&#39;Reilly: How are you?
	<a href="/{{.}}">                O&#39;Reilly: How are %3ci%3eyou%3c/i%3e?
	<a href="?q={{.}}">              O&#39;Reilly%3a%20How%20are%3ci%3e...%3f
	<a onx='f("{{.}}")'>             O\x27Reilly: How are \x3ci\x3eyou...?
	<a onx='f({{.}})'>               "O\x27Reilly: How are \x3ci\x3eyou...?"

安全でないコンテキストで使用された場合、その値はフィルタリングされる可能性があります：

	Context                          {{.}} After
	<a href="{{.}}">                 #ZgotmplZ

なぜなら "O'Reilly:" は "http:" のような許可されたプロトコルではないからです。

もし {{.}} が無害な単語、`left`であるなら、それはより広範に現れることができます。

	Context                              {{.}} After
	{{.}}                                left
	<a title='{{.}}'>                    left
	<a href='{{.}}'>                     left
	<a href='/{{.}}'>                    left
	<a href='?dir={{.}}'>                left
	<a style="border-{{.}}: 4px">        left
	<a style="align: {{.}}">             left
	<a style="background: '{{.}}'>       left
	<a style="background: url('{{.}}')>  left
	<style>p.{{.}} {color:red}</style>   left

非文字列の値はJavaScriptの文脈で使用できます。
もし {{.}} が

	struct{A,B string}{ "foo", "bar" }

エスケープされたテンプレート内で

	<script>var pair = {{.}};</script>

その後、テンプレートの出力は次のようになります。

	<script>var pair = {"A": "foo", "B": "bar"};</script>

JavaScriptの文脈で埋め込むために非文字列コンテンツがどのようにマーシャルされるかを理解するために、jsonパッケージを参照してください。

# Typed Strings

デフォルトでは、このパッケージはすべてのパイプラインがプレーンテキストの文字列を生成すると仮定します。
それは、そのプレーンテキスト文字列を適切な文脈で正しく安全に埋め込むために必要なエスケープパイプラインステージを追加します。

データ値がプレーンテキストでない場合、そのタイプでマークすることで、それが過度にエスケープされないようにすることができます。

Types HTML, JS, URL, and others from content.go can carry safe content that is
exempted from escaping.

テンプレート

	Hello, {{.}}!

は以下のように呼び出すことができます

	tmpl.Execute(out, template.HTML(`<b>World</b>`))

これにより

	Hello, <b>World</b>!

が生成されます。

これは、{{.}}が通常の文字列であった場合に生成される

	Hello, &lt;b&gt;World&lt;b&gt;!

とは異なります。

# JavaScript

このパッケージは、JavaScript コンテキスト内のテンプレートアクションを、
アクションが現れる位置に応じてエスケープします。
例えば、次のテンプレートで

	<script>
	let x = {{.}};
	let y = "{{.}}, world.";
	let z = `{{.}}, world.`;
	</script>

{{.}} が "hello" である場合、テンプレートの出力は次のようになります。

	<script>
	let x = "hello";
	let y = "hello, world.";
	let z = `hello, world.`;
	</script>

ダブルクォートが追加されるのは 1 つ目の置換だけで、2 つ目と 3 つ目には追加されません。

JavaScript 内のテンプレートアクションは、<script> 要素
（type 属性がないか、下に示す type のいずれか）
または HTML の on* ハンドラーの中に記述できます。
それ以外の場所に記述されたアクションは検出されない場合があります。

	<script>let x = {{.}};</script>                               // script
	<script type="module">let x = {{.}};</script>                 // script
	<script type="text/javascript">let x = {{.}};</script>        // script
	<script type="application/javascript">let x = {{.}};</script> // script
	<script type="application/json">{{.}}</script>                // JSON
	<script type="application/ld+json">{{.}}</script>             // JSON
	<button onclick="f({{.}})">                                   // event handler

このパッケージは、JavaScript 構文のサブセットを解釈します。
JavaScript 内のテンプレートアクションは、次のすべてが成り立つ場合に安全です。

  - アクションが現れるスクリプトが、宣言、代入、リテラル、呼び出しだけで構成されている。

  - アクションが単独の値であるか、引用符で囲まれた文字列
    またはテンプレートリテラル（${...} を含まないもの）の内側にある。

  - 展開された値がデータとして使われており、オブジェクトのプロパティーキーとしては使われておらず、
    文字列をコード、HTML、URL として解釈する API にも渡されていない。
    このパッケージは、JavaScript 内の HTML や URL をサニタイズしません。

JavaScript 内でのアクションの安全な使用例を次に示します。

	let a = {{.}};                 // entire initializer
	window.b = {{.}};              // entire right-hand side
	const c = [{{.X}}, {{.Y}}];    // entire array element
	const d = {key: {{.}}};        // entire property value
	f({{.}});                      // entire call argument
	let e = "Hello, {{.}}.";       // double-quoted string
	let g = 'Hello, {{.}}.';       // single-quoted string
	let h = `Hello, {{.}}.`;       // template literal, no ${...}

上で説明したケース以外では、エスケープはベストエフォートであり、
安全性は保証できません。

JavaScript 内でのアクションの安全でない使用例を、網羅的ではありませんが次に示します。

	let a = x + {{.}};             // UNSAFE: operator
	let b = /{{.}}/;               // UNSAFE: regular expression
	let c = `${x}{{.}}`;           // UNSAFE: template literal with ${...}
	let d = { {{.}}: 1 };          // UNSAFE: property key
	let e = obj[{{.}}];            // UNSAFE: property lookup
	if ({{.}}) { ... }             // UNSAFE: control flow
	el.innerHTML = {{.}};          // UNSAFE: value interpreted as HTML

テンプレートのデータを複雑な JavaScript プログラムに渡すには、
専用の <script> 要素で変数を初期化し、
複雑なプログラムのロジックは別の要素
または外部ファイルに記述してください。

# Meta Elements

<meta http-equiv="refresh"> 要素の content 属性内のテンプレートアクションは、
HTML の宣言的リフレッシュ構文に従ってフィルタリングされます。
これにより、動的なリフレッシュ先には安全な URL スキーム（または [URL] 値）が使用されます。
動的な content 属性を持つ <meta> 要素では、
http-equiv="refresh"（または動的もしくは分割された http-equiv 属性）を content より前に記述する必要があります。
動的な content 属性の後ろに記述すると、エスケープが [ErrAmbigContext] で失敗します。
その他の <meta> 要素の content 属性
（name="description" や http-equiv="Content-Security-Policy" など）は、
通常の HTML 属性としてエスケープされます。

# Security Model

https://web.archive.org/web/20160501113828/http://js-quasis-libraries-and-repl.googlecode.com/svn/trunk/safetemplate.html#problem_definition は、このパッケージが使用する「安全」を定義しています。

このパッケージは、テンプレートの作者が信頼できると仮定し、Executeのデータパラメーターは信頼できないと仮定し、信頼できないデータに対して以下のプロパティーを保持しようとします：

Structure Preservation Property:
"... テンプレートの作者が安全なテンプレート言語でHTMLタグを書くとき、
ブラウザは出力の対応する部分を、信頼できないデータの値に関係なくタグとして解釈します。
同様に、属性の境界やJSとCSSの文字列の境界などの他の構造についても同様です。"

Code Effect Property:
"... テンプレートの出力をページに注入する結果として実行されるのは、
テンプレートの作者によって指定されたコードのみであり、
同じ結果として実行されるすべてのコードもテンプレートの作者によって指定されるべきです。"

Least Surprise Property:
"HTML、CSS、JavaScriptに精通し、コンテキストに応じた自動エスケープが行われることを知っている開発者（またはコードレビュアー）は、{{.}}を見て、どのようなサニタイゼーションが行われるかを正しく推測することができるべきです。"

上記の JavaScript のセクションで説明した安全なサブセットの外側にある JavaScript コンテキストへのテンプレートアクションの展開は、
このパッケージのセキュリティーモデルの対象外です。
安全なサブセットの外側での不正なエスケープはバグである可能性がありますが、セキュリティー上の問題とはみなされません。
*/
package template
