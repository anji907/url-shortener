# url-shortener

URL短縮サービス。Go + PostgreSQL で開発中です。

> **ステータス**: 開発初期。DB層(マイグレーション、sqlc、DB結合テスト)まで実装済みで、HTTPサーバーとサービス層はこれから実装します。以下の「API設計」「コード構成」には予定を含みます。

## 技術スタック

- Go (標準 `net/http` を想定)
- PostgreSQL 17 (Docker Compose)
- [pgx/v5](https://github.com/jackc/pgx) / [sqlc](https://sqlc.dev/)(SQLからGoコードを生成)

## ローカル開発

```bash
# DBを起動
docker compose up -d db

# マイグレーションを適用(マイグレーション実行ツールは整備予定。当面は手動)
docker compose exec -T db psql -U app -d shortener < backend/migrations/000001_create_links.up.sql

# テスト(DBが起動している必要があります)
cd backend
go test ./...
```

テストの接続先は環境変数 `TEST_DATABASE_URL` で変更できます。未指定の場合は `postgres://app:app@localhost:5432/shortener?sslmode=disable` を使います。

sqlc のクエリ(`backend/internal/repository/queries/`)やマイグレーションを変更したら、`backend` ディレクトリで `sqlc generate` を実行してください。

## データモデル

`links` テーブル(`backend/migrations/000001_create_links.up.sql`)

| カラム | 型 | 説明 |
|---|---|---|
| `code` | `VARCHAR(16)` PK | 短縮コード |
| `long_url` | `TEXT` NOT NULL | 元のURL |
| `created_at` | `TIMESTAMPTZ` NOT NULL | 作成日時(デフォルト `now()`) |
| `expires_at` | `TIMESTAMPTZ` | 有効期限(NULLなら無期限) |

期限切れのリンクは `GetLinkByCode` の時点で取得対象から除外されます。

## API設計(予定)

| メソッド | パス | 内容 |
|---|---|---|
| `POST` | `/api/links` | 短縮リンクを作成 |
| `GET` | `/{code}` | 元URLへリダイレクト |
| `GET` | `/api/links/{code}` | リンク情報の取得(任意。後回し) |
| `GET` | `/healthz` | ヘルスチェック |

### `POST /api/links`

```json
// request
{ "long_url": "https://example.com/very/long/path", "expires_at": "2027-01-01T00:00:00Z" }

// response 201
{ "code": "aB3xY9k", "short_url": "http://localhost:8080/aB3xY9k", "long_url": "...", "expires_at": "..." }
```

- `expires_at` は省略可能です。
- `400`: URLが不正(スキーム、長さ、形式)
- `custom_code`(任意のコード指定)を採用する場合は、使用済みなら `409` を返します。採用するかは未定です。

### `GET /{code}`

- `302 Found` で元URLへリダイレクトします。`301` はブラウザにキャッシュされ、後から期限切れや無効化をしても効かなくなるため使いません。
- 存在しない、または期限切れの場合は `404` を返します。

## 設計方針

- **コード生成**: `crypto/rand` による base62 の7文字(約3.5兆通り)。主キー重複(PostgreSQLのエラーコード `23505`)が起きたら数回リトライします。
- **予約語**: `api`、`healthz` などはコードとして使えないようにします。
- **URL検証**: `http` / `https` のみ許可し、最大2048文字程度に制限します。自分自身のドメインへの短縮(ループ)も拒否します。
- **ルーティング**: Go 1.22 以降の標準 `net/http` のパターン(`"GET /{code}"`)を使い、フレームワークは導入しません。

## コード構成(予定)

```
backend/
├── cmd/server/main.go            # 起動、DB接続、graceful shutdown
├── internal/
│   ├── config/                   # 環境変数(DATABASE_URL, BASE_URL, PORT)
│   ├── handler/                  # HTTP層(JSON入出力、ステータスコード)
│   ├── service/                  # ビジネスロジック(Create / Resolve、コード生成、検証)
│   └── repository/               # 実装済み: queries/(SQL)と db/(sqlc生成コード)
└── migrations/                   # 実装済み
```

`service` 層は sqlc が生成する `db.Querier` インターフェースに依存させ、DBなしでもフェイクを差し込んでユニットテストできるようにします。

## テスト方針

- `service`: フェイクの Querier によるユニットテスト(リトライ、バリデーション、期限切れ)
- `handler`: `httptest` でステータスコードとJSONを検証
- `repository/db`: 実際のPostgresに対する結合テスト(実装済み)

## ロードマップ

1. マイグレーション実行の整備(`golang-migrate` + Makefile)
2. `service` 層(コード生成、検証、Create / Resolve)とテスト
3. `handler` と `main.go`(`POST /api/links`、`GET /{code}`)
4. 動作確認と結合テスト
5. 拡張: クリック数の集計、レート制限、キャッシュ、フロントエンド、デプロイ
