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

### ビルド

```bash
go build
```

### テスト

```bash
go test ./...
```
