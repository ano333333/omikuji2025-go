# おみくじ予約システム API仕様書

## 概要

フロントエンドとバックエンド間の通信仕様を定義します。このシステムでは、ユーザーがおみくじを予約し、LLM生成の進捗状況を確認できます。

## システムフロー

```mermaid
sequenceDiagram
    participant F as フロントエンド
    participant B as バックエンド
    participant Q as キュー
    participant L as LLM生成処理

    F->>B: POST /api/reservation
    B->>B: UUID生成
    B->>Q: UUIDをキューにpush
    B->>F: {"uuid": "xxx-xxx-xxx"}

    loop 2秒ごとにポーリング
        F->>B: GET /reservation/:uuid
        alt 生成未開始（キュー待ち）
            B->>F: {"status": "waiting", "queue_position": 3}
        else 生成中
            B->>F: {"status": "generating"}
        else 生成完了
            B->>F: {"status": "completed", "result": {...}}
        else エラー
            B->>F: {"status": "error", "error": "..."}
        end
    end

    Note over L: バックグラウンドでキューから取り出して処理
    Q->>L: UUID取得
    L->>L: LLM生成処理
    L->>B: 結果を保存
```

## エンドポイント仕様

### 1. おみくじ予約作成

#### `POST /api/reservation`

おみくじのLLM生成を予約します。

**リクエスト**

- Method: `POST`
- Content-Type: `application/json`
- Body:

```json
{
  "user_input": "今年の恋愛運について教えてください"
}
```

**フィールド説明**

| フィールド | 型 | 必須 | 説明 |
|----------|-----|------|------|
| user_input | string | Yes | ユーザーの質問や要望(最大64文字) |

**レスポンス**

- Status Code: `201 Created`
- Content-Type: `application/json`

```json
{
  "uuid": "550e8400-e29b-41d4-a716-446655440000"
}
```

**フィールド説明**

| フィールド | 型 | 説明 |
|----------|-----|------|
| uuid | string | 予約を一意に識別するUUID（v4形式） |

**エラーレスポンス**

- `400 Bad Request`: リクエストボディが不正
  ```json
  {
    "error": "user_inputフィールドは必須です"
  }
  ```

- `400 Bad Request`: user_inputが空文字列
  ```json
  {
    "error": "user_inputは空にできません"
  }
  ```

- `400 Bad Request`: user_inputが64文字を超過
  ```json
  {
    "error": "user_inputは64文字以内にしてください"
  }
  ```

- `429 Too Many Requests`: 同一IPから2件以上の予約が処理中
  ```json
  {
    "error": "同時に予約できるのは2件までです。既存の予約が完了してから再度お試しください"
  }
  ```

- `500 Internal Server Error`: サーバー内部エラー
  ```json
  {
    "error": "予約の作成に失敗しました"
  }
  ```

---

### 2. 予約状態確認

#### `GET /reservation/:uuid`

予約の進捗状態を取得します。フロントエンドは2秒間隔でポーリングします。

**リクエスト**

- Method: `GET`
- Path Parameters:
  - `uuid`: 予約UUID（POST /api/reservationで取得したもの）

**レスポンス**

#### ケース1: キュー待機中

予約がキューに入っているが、まだLLM生成が開始されていない状態。

- Status Code: `200 OK`
- Content-Type: `application/json`

```json
{
  "status": "waiting",
  "queue_position": 3
}
```

**フィールド説明**

| フィールド | 型 | 説明 |
|----------|-----|------|
| status | string | 固定値 `"waiting"` |
| queue_position | integer | 待ち人数（自分の順番まであと何人か） |

---

#### ケース2: 生成中

LLM生成処理が実行中の状態。

- Status Code: `200 OK`
- Content-Type: `application/json`

```json
{
  "status": "generating"
}
```

**フィールド説明**

| フィールド | 型 | 説明 |
|----------|-----|------|
| status | string | 固定値 `"generating"` |

---

#### ケース3: 生成完了

LLM生成が完了し、結果が利用可能な状態。

- Status Code: `200 OK`
- Content-Type: `application/json`

```json
{
  "status": "completed",
  "result": {
    "fortune": "大吉",
    "message": "素晴らしい一年になるでしょう！2025年は新しい挑戦に最適な年です。積極的に行動することで、さらなる幸運を引き寄せます。",
    "face": 5,
    "created_at": "2025-12-31T12:34:56Z"
  }
}
```

**フィールド説明**

| フィールド | 型 | 説明 |
|----------|-----|------|
| status | string | 固定値 `"completed"` |
| result | object | おみくじの結果オブジェクト |
| result.fortune | string | 運勢（大吉、吉、中吉、小吉、末吉、凶など） |
| result.message | string | LLMが生成したメッセージ（アドバイスを含む） |
| result.face | integer | おみくじの顔の表情（0-5の整数値）<br>0: サムズアップし目をキラキラさせている<br>1: 目がぴえんになっており悲しそうな表情<br>2: 怒って猫のように威嚇している表情<br>3: 「？」が浮かぶ困惑した表情<br>4: 目が＄マークになっている表情<br>5: 照れて目線を逸らしている表情 |
| result.created_at | string | 生成完了日時（ISO 8601形式） |

---

#### ケース4: エラー

生成処理中にエラーが発生した状態。

- Status Code: `200 OK`
- Content-Type: `application/json`

```json
{
  "status": "error",
  "error": "LLM生成中にエラーが発生しました"
}
```

**フィールド説明**

| フィールド | 型 | 説明 |
|----------|-----|------|
| status | string | 固定値 `"error"` |
| error | string | エラーメッセージ |

---

**エラーレスポンス**

- `404 Not Found`: 指定されたUUIDが存在しない
  ```json
  {
    "error": "予約が見つかりません"
  }
  ```

- `500 Internal Server Error`: サーバー内部エラー
  ```json
  {
    "error": "サーバーエラーが発生しました"
  }
  ```

---

## ステータス遷移

```mermaid
stateDiagram-v2
    [*] --> waiting: POST /api/reservation
    waiting --> generating: キューから取り出し
    generating --> completed: 生成成功
    generating --> error: 生成失敗
    completed --> [*]
    error --> [*]
```

## フロントエンド実装ガイド

### ポーリング処理の実装例

```javascript
// 予約作成
async function createReservation(userInput) {
  const response = await fetch('/api/reservation', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      user_input: userInput
    })
  });
  const data = await response.json();
  return data.uuid;
}

// ポーリング処理
async function pollReservationStatus(uuid) {
  const intervalId = setInterval(async () => {
    const response = await fetch(`/reservation/${uuid}`);
    const data = await response.json();

    switch (data.status) {
      case 'waiting':
        console.log(`待ち人数: ${data.queue_position}人`);
        break;
      case 'generating':
        console.log('生成中...');
        break;
      case 'completed':
        console.log('完了！', data.result);
        clearInterval(intervalId);
        break;
      case 'error':
        console.error('エラー:', data.error);
        clearInterval(intervalId);
        break;
    }
  }, 2000); // 2秒間隔
}

// 使用例
const uuid = await createReservation("今年の仕事運について教えてください");
pollReservationStatus(uuid);
```

## 注意事項

1. **ポーリング間隔**: フロントエンドは必ず2秒間隔でポーリングしてください。これより短い間隔ではサーバーに負荷がかかります。

2. **タイムアウト**: 生成が長時間完了しない場合（例: 5分以上）、フロントエンド側でタイムアウト処理を実装することを推奨します。

3. **UUID形式**: UUIDはv4形式（ランダム生成）を使用します。

4. **結果の保持期間**: 生成完了後の結果は一定期間（例: 24時間）保持されますが、それ以降は削除される可能性があります。

5. **並行リクエスト**: 同一クライアントから複数の予約を同時に作成することは可能ですが、それぞれ独立したUUIDで管理されます。

6. **ユーザー入力の文字数制限**: `user_input`は最大64文字です。これを超える場合は400エラーが返されます。日本語の場合、1文字は1文字としてカウントされます（バイト数ではありません）。

7. **レート制限**: 各クライアントIPアドレスは、同時に最大2件までの予約（ステータスが`waiting`または`generating`）を作成できます。3件目の予約を試みた場合、HTTP 429エラーが返されます。既存の予約が`completed`、`canceled`、または`error`ステータスになれば、新しい予約を作成できます。

8. **自動クリーンアップ**: 待機中の予約が10秒以上ポーリングされていない場合、自動的に削除されます。これにより、ユーザーがポーリングを中断した場合でもキューが詰まることを防ぎます。定期的にポーリングを継続してください。

9. **予約の有効期限**: 予約作成後、10秒以内に最初のGETリクエストを送信してください。10秒以内にポーリングが開始されない予約は、次のGETリクエスト時に削除される可能性があります。

## CORS設定

フロントエンドが異なるオリジンから実行される場合、バックエンドで適切なCORS設定が必要です。

許可するヘッダー:
- `Content-Type`
- `Authorization` (将来的に認証を追加する場合)

許可するメソッド:
- `GET`
- `POST`
- `OPTIONS`
