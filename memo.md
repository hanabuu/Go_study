# メモ

## http.NewServeMux() と http.HandleFunc の違い

- http.HandleFunc / http.DefaultServeMux:
  - http.HandleFunc("/path", h) はグローバルな http.DefaultServeMux にハンドラを登録します。
  - http.ListenAndServe(":8080", nil) のように nil を渡すと DefaultServeMux が使われます（gostudy サンプルの動き）。
  - グローバル状態なので、別パッケージやライブラリが同じパターンを登録すると衝突する可能性があります。

- http.NewServeMux()（カスタム ServeMux）:
  - mux := http.NewServeMux() で独自の *http.ServeMux を作り、mux.HandleFunc(...) で登録します（analys730sdwebAPIforGo のやり方）。
  - この mux をミドルウェアでラップして Server.Handler に渡せるため（例: handler := corsMiddleware(loggingMiddleware(mux))）、ミドルウェアのスコープを明確にできます。
  - テストしやすく、複数サーバーや異なるルーティングを同一プロセスで扱うときに便利で、安全（グローバル汚染を避ける）です。

- その他の違い（実務的利点）:
  - 可視性と制御: カスタム mux はどのハンドラが登録されているかコード上で追いやすい。
  - ライブラリ設計: 公開ライブラリはグローバルな登録を避けるべきで、カスタム mux を受け取る形が望ましい。
  - マッチングルールは両者とも同じ（長いパターンが優先される等）。

要約すると、gostudy のサンプルは手早く小さなサーバを作るときの簡便法（DefaultServeMux を使う）。analys730sdwebAPIforGo はミドルウェアや状態を明確に適用したい設計で、http.NewServeMux() を使って独立したルーティングを構築しています。
