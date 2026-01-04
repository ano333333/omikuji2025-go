# Omikuji 2025 Go Backend

Goで作成したおみくじAPIバックエンドサーバーです。

## 必要な環境

- Nix (with flakes enabled)
- (Optional) direnv

## セットアップ

### Nix Flakesを使った開発環境

```bash
# 開発環境に入る
nix develop

# または direnv を使用している場合
direnv allow
```

### サーバーの起動

```bash
# Nix経由で実行
nix run .

# または開発環境内で直接実行
go run .

# ビルドして実行
go build
./omikuji2025-go
```

### Ollama連携の設定

サーバーはOllamaとの疎通方法を環境変数で切り替えることができます。

#### 本番モード（実際のOllamaと疎通）

```bash
# デフォルト（http://localhost:11434 に接続）
go run .

# カスタムのOllama URLを指定
OLLAMA_URL=http://custom-server:11434 go run .
```

#### モックモード（Ollama不要）

開発時にOllamaサービスを起動せずに動作確認する場合:

```bash
OLLAMA_MOCK=true go run .
```

モックモードでは固定のダミーレスポンスを返します（4秒の遅延あり）。

## API エンドポイント

### GET /api/omikuji

おみくじを引く

レスポンス例:
```json
{
  "fortune": "大吉",
  "message": "素晴らしい一年になるでしょう！"
}
```

### GET /health

ヘルスチェック

レスポンス例:
```
OK
```

## 開発

### 開発環境で利用可能なツール

- `go` - Go言語コンパイラ
- `gopls` - Go言語サーバー
- `gotools` - Go開発ツール
- `go-tools` - 静的解析ツール
- `sqlite3` - SQLiteデータベース

### データベースのセットアップ

このプロジェクトでは、環境ごとにSQLiteデータベースを使用します。

#### 環境の種類

- `db/dev/` - 開発環境用データベース
- `db/test/` - テスト環境用データベース
- `db/stg/` - ステージング環境用データベース

#### マイグレーションの実行

各環境のデータベースに対してマイグレーションを実行します：

```bash
# 開発環境
nix develop --command sqlite3 db/dev/omikuji.db < db/migrations/001_create_reservations_table.sql

# テスト環境
nix develop --command sqlite3 db/test/omikuji.db < db/migrations/001_create_reservations_table.sql

# ステージング環境
nix develop --command sqlite3 db/stg/omikuji.db < db/migrations/001_create_reservations_table.sql
```

#### データベースの確認

```bash
# スキーマの確認
nix develop --command sqlite3 db/dev/omikuji.db ".schema"

# テーブル一覧
nix develop --command sqlite3 db/dev/omikuji.db ".tables"

# データの確認
nix develop --command sqlite3 db/dev/omikuji.db "SELECT * FROM reservations;"
```

**注意**: `.db` ファイルは `.gitignore` に含まれており、バージョン管理の対象外です。各開発者は自身の環境でマイグレーションを実行してデータベースを作成してください。

### ビルド

```bash
go build
```

### テスト

```bash
go test ./...
```
