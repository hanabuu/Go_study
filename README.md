# GoStudy - Go 開発環境

このディレクトリは、Go の学習と開発のためのワークスペースです。
開発はコンテナで行い、Docker と Podman の両方に対応しています。

## ファイル構成

- `Dockerfile`
  - マルチステージビルド構成です。
  - `builder`、`prod-builder`、`runtime`、`dev` の各ステージを定義しています。
- `docker-compose.yaml`
  - 開発用サービス `go-web` を定義しています。
  - インタラクティブ開発のため、`target: dev` を使用します。

## 前提条件

- Docker + Docker Compose プラグイン、または Podman
- Linux シェルで `UID` と `GID` が利用可能であること（通常はデフォルトで利用可能）

## クイックスタート（開発）

### Docker

```bash
docker compose up --build -d
docker compose exec go-web bash
```

### Podman

```bash
podman build --target dev -t go-web-dev .
podman run --rm -it \
  -p 8080:8080 \
  -v "$PWD":/workspace:Z \
  -w /workspace \
  --userns=keep-id \
  go-web-dev bash
```

コンテナ内では、ワークスペースは `/workspace` にマウントされます。
終了する場合は、コンテナのシェルで `exit` するか、ターミナルで `Ctrl+C` を押してください。

## 開発コンテナで Go Web サーバーを起動する

コンテナに入ったあと、次のように実行します。

```bash
cd /workspace/app
go mod tidy
go run .
```

コンテナは `8080` ポートを公開しているため、アプリは `:8080` で待ち受けます。
SQLite DB は `/workspace/app/data/app.db` に作成されます。

## `app/main.go` のビルド方法

### 開発コンテナ内でビルドする

```bash
cd /workspace/app
go mod tidy
go build -o bin/api ./main.go
./bin/api
```

- ビルド成果物: `/workspace/app/bin/api`
- 起動確認:

```bash
curl -s http://localhost:8080/healthz
curl -s http://localhost:8080/users
```

### Docker で本番用イメージをビルドする

ホスト側で `gostudy` ディレクトリにいる状態で実行:

```bash
docker build --target runtime -t go-web-runtime .
docker run --rm -p 8080:8080 go-web-runtime
```

### Podman で本番用イメージをビルドする

```bash
podman build --target runtime -t go-web-runtime .
podman run --rm -p 8080:8080 go-web-runtime
```

## SQLite API の仕様

- `GET /healthz`
  - ヘルスチェックを返します。
- `GET /users`
  - SQLite からユーザー一覧を取得して JSON で返します。

## WebAPI テンプレート構成（NewServeMux + Middleware）

`app/main.go` は `http.NewServeMux()` を使ってルーティングを組み立てています。
`http.DefaultServeMux` を使わないため、テスト時や将来の複数サーバー構成で扱いやすい形です。

ミドルウェアは `app/middleware.go` に分離してあります。

- `requestIDMiddleware`
  - `X-Request-ID` を付与します。
- `loggingMiddleware`
  - `request_id`、HTTP メソッド、パス、処理時間をログ出力します。
- `corsMiddleware`
  - CORS ヘッダを付与し、`OPTIONS` プリフライトを `200 OK` で処理します。

`/users` のデータ取得は `UsersStore` インターフェース経由で実装しているため、
`app/main_test.go` では DB なしでモックテストできます。

### CORS 設定

`CORS_ALLOW_ORIGIN` 環境変数で許可オリジンを設定できます。

- 未設定時のデフォルト: `*`

例:

```bash
cd /workspace/app
CORS_ALLOW_ORIGIN=https://example.com go run .
```

### テスト実施手順

`app/main_test.go` では、以下を確認しています。

- `GET /healthz` が `200 OK` を返す
- CORS ヘッダが設定される
- `X-Request-ID` が付与される
- `OPTIONS` プリフライトが `200 OK` を返す

#### 開発コンテナ内で実行

```bash
cd /workspace/app
go mod tidy
go test ./...
go test -v ./...
```

#### ホストで実行（Go 導入済みの場合）

```bash
cd /home/alsok/GoStudy/gostudy/app
go mod tidy
go test ./...
```

別ターミナルで確認:

```bash
curl -s http://localhost:8080/healthz
curl -s http://localhost:8080/users
```

DB 内容を確認（開発コンテナ内）:

```bash
sqlite3 /workspace/app/data/app.db 'select * from users;'
```

## 本番イメージを作成する（runtime ステージ）

`runtime` ステージは最小構成の distroless イメージです。

### Docker

```bash
docker build --target runtime -t go-web-runtime .
docker run --rm -p 8080:8080 go-web-runtime
```

### Podman

```bash
podman build --target runtime -t go-web-runtime .
podman run --rm -p 8080:8080 go-web-runtime
```

## ルート以外にあるエントリーパッケージを指定してビルドする

本構成では本番ビルドの基準ディレクトリは `app` です。
`app` 配下で `main` パッケージがルート以外にある場合は、`APP_ENTRY` を指定します。

```bash
docker build --target runtime --build-arg APP_ENTRY=./cmd/server -t go-web-runtime .
```

Podman の場合:

```bash
podman build --target runtime --build-arg APP_ENTRY=./cmd/server -t go-web-runtime .
```

## 開発環境を停止する

### Docker

```bash
docker compose down
```

## 補足

- 開発コンテナは `sleep infinity` で常駐するため、必要なタイミングで入って作業できます。
- SELinux 有効環境で Podman のボリュームマウントに失敗する場合は、`podman run` の `-v` を `-v "$PWD":/workspace:Z` のように `:Z` 付きで指定してください。

## トラブルシュート

- `docker compose exec go-web bash` が失敗する場合は、`docker-compose.yaml` があるディレクトリ（この README と同じ階層）で実行してください。
- `docker ps -a` で `Exited (127)`、`docker logs gostudy-go-web-1` で `go: command not found` が出る場合:
  - `bash -lc` によるログインシェル起動で `PATH` が変わり、`go` が見つからない可能性があります。
  - `Dockerfile` と `docker-compose.yaml` の起動コマンドが `bash -c` になっていることを確認してください。
  - 修正後は以下で再作成してください。

```bash
docker compose down
docker compose up --build -d
docker compose logs -n 20 go-web
```

- 例:

```bash
cd /home/alsok/GoStudy/gostudy
docker compose up --build -d
docker compose exec go-web bash
```