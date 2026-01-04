# データベーステーブル仕様書

## 概要

おみくじ予約システムで使用するSQLiteテーブルの定義を記述します。

## テーブル一覧

1. `reservations` - 予約とおみくじ生成結果を管理

---

## テーブル定義

### reservations

UUIDごとの予約情報とLLM生成結果を保存するテーブル。

#### スキーマ

```sql
CREATE TABLE IF NOT EXISTS reservations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uuid TEXT NOT NULL UNIQUE,
    user_input TEXT NOT NULL,
    status TEXT NOT NULL,
    fortune TEXT,
    message TEXT,
    advice TEXT,
    error_message TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME,
    last_get_at DATETIME
);

-- UUIDでの高速検索のためのインデックス
CREATE UNIQUE INDEX IF NOT EXISTS idx_reservations_uuid ON reservations(uuid);

-- ステータスでの検索・フィルタリング用インデックス
CREATE INDEX IF NOT EXISTS idx_reservations_status ON reservations(status);

-- 古いレコード削除クエリの最適化用インデックス
CREATE INDEX IF NOT EXISTS idx_reservations_completed_at ON reservations(completed_at);

-- ステータスとlast_get_atの複合インデックス（stale reservation cleanup用）
CREATE INDEX IF NOT EXISTS idx_reservations_status_last_get_at ON reservations(status, last_get_at);
```

#### カラム定義

| カラム名 | 型 | NULL許可 | デフォルト値 | 説明 |
|---------|-----|---------|------------|------|
| id | INTEGER | NOT NULL | AUTO INCREMENT | 主キー（内部ID） |
| uuid | TEXT | NOT NULL | - | 予約を一意に識別するUUID（v4形式） |
| user_input | TEXT | NOT NULL | - | ユーザーの質問や要望（最大64文字） |
| status | TEXT | NOT NULL | - | 予約のステータス（`waiting`, `generating`, `completed`, `error`） |
| fortune | TEXT | NULL | NULL | 運勢（大吉、吉、中吉、小吉、末吉、凶など）※生成完了時のみ |
| message | TEXT | NULL | NULL | LLMが生成したメインメッセージ ※生成完了時のみ |
| advice | TEXT | NULL | NULL | LLMが生成したアドバイス ※生成完了時のみ |
| error_message | TEXT | NULL | NULL | エラーメッセージ ※エラー発生時のみ |
| created_at | DATETIME | NOT NULL | CURRENT_TIMESTAMP | 予約作成日時（ISO 8601形式） |
| updated_at | DATETIME | NOT NULL | CURRENT_TIMESTAMP | 最終更新日時（ISO 8601形式） |
| completed_at | DATETIME | NULL | NULL | 生成完了日時（ISO 8601形式）※完了時のみ |
| last_get_at | DATETIME | NULL | NULL | 最終GET日時（ISO 8601形式）※GETリクエスト受信時に更新 |
| client_ip | TEXT | NULL | NULL | リクエスト元のIPアドレス（レート制限に使用。既存レコードはNULL） |

#### ステータス値

| ステータス | 説明 | fortune/message/advice | error_message |
|----------|------|----------------------|---------------|
| `waiting` | キュー待機中 | NULL | NULL |
| `generating` | LLM生成処理中 | NULL | NULL |
| `completed` | 生成完了 | NOT NULL | NULL |
| `error` | エラー発生 | NULL | NOT NULL |

#### インデックス

1. **idx_reservations_uuid** (UNIQUE)
   - カラム: `uuid`
   - 目的: UUID検索の高速化（GET /reservation/:uuid）
   - 種別: UNIQUE（UUIDの一意性を保証）

2. **idx_reservations_status**
   - カラム: `status`
   - 目的: ステータスによるフィルタリング（キュー処理など）

3. **idx_reservations_completed_at**
   - カラム: `completed_at`
   - 目的: 古いレコード削除クエリの最適化

4. **idx_reservations_status_last_get_at**
   - カラム: `status`, `last_get_at`
   - 目的: stale reservation cleanup クエリの最適化（WHERE status = 'waiting' AND last_get_at < ?）

5. **idx_reservations_client_ip_status**
   - カラム: `client_ip`, `status`
   - 目的: IP別pending予約数の高速カウント（レート制限チェック）

---

## データライフサイクル

### 1. 予約作成時（POST /api/reservation）

```sql
INSERT INTO reservations (uuid, status)
VALUES (?, 'waiting');
```

初期状態:
- `status`: `waiting`
- その他のオプショナルフィールド: NULL

### 2. LLM生成開始時

```sql
UPDATE reservations
SET status = 'generating',
    updated_at = CURRENT_TIMESTAMP
WHERE uuid = ?;
```

### 3. LLM生成完了時

```sql
UPDATE reservations
SET status = 'completed',
    fortune = ?,
    message = ?,
    advice = ?,
    updated_at = CURRENT_TIMESTAMP,
    completed_at = CURRENT_TIMESTAMP
WHERE uuid = ?;
```

### 4. エラー発生時

```sql
UPDATE reservations
SET status = 'error',
    error_message = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE uuid = ?;
```

### 5. レコード取得（GET /reservation/:uuid）

```sql
SELECT uuid, status, fortune, message, advice, error_message, created_at, completed_at
FROM reservations
WHERE uuid = ?;
```

---

## クリーンアップポリシー

生成完了後の結果は一定期間保持し、それ以降は削除します。

### 推奨保持期間

- 生成完了レコード: 24時間
- エラーレコード: 24時間

### クリーンアップクエリ

```sql
-- 24時間以上前に完了したレコードを削除
DELETE FROM reservations
WHERE status IN ('completed', 'error')
  AND completed_at < datetime('now', '-24 hours');
```

または、updated_atベースでクリーンアップする場合:

```sql
-- 24時間以上前に更新されたレコードを削除
DELETE FROM reservations
WHERE status IN ('completed', 'error')
  AND updated_at < datetime('now', '-24 hours');
```

---

## キュー管理

### キュー内の待機中レコード取得

```sql
SELECT uuid
FROM reservations
WHERE status = 'waiting'
ORDER BY created_at ASC
LIMIT 1;
```

### キュー内の待機位置計算

指定されたUUIDより前に作成された待機中のレコード数を数える:

```sql
SELECT COUNT(*) as queue_position
FROM reservations
WHERE status = 'waiting'
  AND created_at < (
    SELECT created_at
    FROM reservations
    WHERE uuid = ?
  );
```

---

## 制約とバリデーション

### アプリケーションレベルでの制約

1. **UUID形式**: UUID v4形式（例: `550e8400-e29b-41d4-a716-446655440000`）
2. **ステータス値**: `waiting`, `generating`, `completed`, `error` のいずれか
3. **fortune値**: 大吉、吉、中吉、小吉、末吉、凶などの日本語文字列
4. **日時形式**: ISO 8601形式（例: `2025-12-31T12:34:56Z`）

### データ整合性ルール

1. `status = 'completed'` の場合、`fortune`, `message`, `advice` は NULL でない
2. `status = 'error'` の場合、`error_message` は NULL でない
3. `status = 'waiting'` または `'generating'` の場合、`fortune`, `message`, `advice`, `error_message` は NULL
4. `completed_at` は `status = 'completed'` または `'error'` の場合のみ設定される

---

## マイグレーション

### 初期テーブル作成

```sql
-- テーブル作成
CREATE TABLE IF NOT EXISTS reservations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uuid TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    fortune TEXT,
    message TEXT,
    advice TEXT,
    error_message TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);

-- インデックス作成
CREATE UNIQUE INDEX IF NOT EXISTS idx_reservations_uuid ON reservations(uuid);
CREATE INDEX IF NOT EXISTS idx_reservations_status ON reservations(status);
CREATE INDEX IF NOT EXISTS idx_reservations_completed_at ON reservations(completed_at);
```

### 更新トリガー（自動的に updated_at を更新）

```sql
CREATE TRIGGER IF NOT EXISTS update_reservations_timestamp
AFTER UPDATE ON reservations
FOR EACH ROW
BEGIN
    UPDATE reservations
    SET updated_at = CURRENT_TIMESTAMP
    WHERE id = NEW.id;
END;
```

---

## 使用例

### 予約の全ライフサイクル

```sql
-- 1. 新規予約作成
INSERT INTO reservations (uuid, status)
VALUES ('550e8400-e29b-41d4-a716-446655440000', 'waiting');

-- 2. キューから取り出して生成開始
UPDATE reservations
SET status = 'generating', updated_at = CURRENT_TIMESTAMP
WHERE uuid = '550e8400-e29b-41d4-a716-446655440000';

-- 3. 生成完了
UPDATE reservations
SET status = 'completed',
    fortune = '大吉',
    message = '素晴らしい一年になるでしょう！2025年は新しい挑戦に最適な年です。',
    advice = '積極的に行動することで、さらなる幸運を引き寄せます。',
    completed_at = CURRENT_TIMESTAMP
WHERE uuid = '550e8400-e29b-41d4-a716-446655440000';

-- 4. 結果取得
SELECT uuid, status, fortune, message, advice, created_at, completed_at
FROM reservations
WHERE uuid = '550e8400-e29b-41d4-a716-446655440000';
```

---

## パフォーマンス考慮事項

1. **UUID検索**: UNIQUE INDEXにより O(log n) で高速検索可能
2. **キュー取得**: `status`と`created_at`の複合クエリは頻繁に実行されるため、必要に応じて複合インデックスの追加を検討
3. **定期クリーンアップ**: 古いレコードの削除は非ピーク時間帯（深夜など）にバッチ実行を推奨
4. **トランザクション**: ステータス更新時は適切にトランザクションを使用し、データ整合性を保証

---

## セキュリティ考慮事項

1. **UUID予測不可能性**: UUID v4はランダム生成のため、他ユーザーの予約を推測することは困難
2. **SQLインジェクション対策**: 全てのクエリでプレースホルダー（`?`）を使用し、パラメータバインディングを実施
3. **データ保持期間**: 個人を特定できる情報を含む可能性があるため、不要になったレコードは速やかに削除
4. **IP-Based Rate Limiting**: `client_ip`列によりレート制限を実装し、単一クライアントによるリソース独占を防止
   - 各IPは同時に最大2件までのpending予約（waiting/generating）を作成可能
   - 注意: `X-Forwarded-For`ヘッダーが上流プロキシで適切に検証されていない場合、IPスプーフィングが可能
   - 共有IP（NAT、公共WiFi）環境では複数ユーザーに影響する可能性あり
   - プライベート/localhostのIPアドレスも通常のIPとして扱われる（特別な処理なし）
