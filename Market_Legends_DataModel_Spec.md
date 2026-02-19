# -*- coding: utf-8 -*-
# Market Legends - Data Model Specification
## Firestore Collection Design ver 1.1（v1.0からの修正版）

---

## CHANGELOG from v1.0

```
[FIX] battles コレクションの player/enemy に max_resource フィールドを追加
[FIX] battles コレクションの player/enemy に speed フィールドを追加
[FIX] StatusEffect の説明に delay フィールドの動作を明確化
[ADD] credit 回復に関する注記を追加
```

---

## OVERVIEW

### Database
Firebase Firestore (NoSQL / ドキュメント指向)

### Design Principles
- コレクション名はスネークケース・複数形
- ドキュメントIDは意味のある文字列（自動IDは使わない）
- サブコレクションはネストが深くなりすぎないよう最大2階層まで
- 頻繁に読み込まれるデータは非正規化してフラットに持つ
- タイムスタンプフィールドは `created_at` / `updated_at` を必ず持つ

---

## COLLECTIONS

---

### Collection: cards
企業カードのマスターデータ。Pythonバッチが毎日更新する。

#### Document ID
```
{証券コード}  例: "7203" (トヨタ自動車のモデル企業)
```

#### Schema

```
cards/{card_id}
  id              : string    // ドキュメントIDと同じ値
  name            : string    // 企業カード名（架空名）
  industry        : string    // 業種ID (→ DATA TYPES参照)
  rarity          : string    // SSR / SR / R / N
  icon            : string    // 絵文字アイコン
  description     : string    // カード説明文
  skills          : string[]  // 使用可能スキルIDのリスト
                               // ※バトル時の available_strategies はこのリストでフィルターされる

  params {                    // ゲームパラメーター（Phase1:手動 / Phase2:毎日更新）
    hp            : number
    attack        : number
    defense       : number
    credit        : number
    speed         : number
  }

  financial {                 // 財務データ（Phase1:手動 / Phase2:毎日更新）
    operating_margin : number  // 営業利益率 (0.0〜1.0)
    equity_ratio     : number  // 自己資本比率 (0.0〜1.0)
    revenue_growth   : number  // 売上成長率
    debt_ratio       : number  // 負債比率 (0.0〜1.0)
    employees        : number  // 従業員数
    market_cap       : number  // 時価総額（億円）
  }

  created_at      : timestamp
  updated_at      : timestamp
```

#### Note on params vs financial
Phase1（プロトタイプ）では params は手動で設定されたサンプル値であり、
financial の値から BattleLogic_Spec の計算式で算出した結果とは一致しない場合がある。
Phase2以降では J-Quants API のデータから自動計算される。

#### Sample Document

```json
{
  "id": "6954",
  "name": "東精密工業",
  "industry": "manufacturing",
  "rarity": "SSR",
  "icon": "🏭",
  "description": "精密機器製造業界の雄。高い利益率と盤石な財務基盤が特徴。",
  "skills": ["cost_reduction", "new_business"],
  "params": {
    "hp": 820,
    "attack": 310,
    "defense": 480,
    "credit": 290,
    "speed": 180
  },
  "financial": {
    "operating_margin": 0.28,
    "equity_ratio": 0.85,
    "revenue_growth": 0.06,
    "debt_ratio": 0.15,
    "employees": 8200,
    "market_cap": 850.0
  },
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-15T09:00:00Z"
}
```

#### Indexes
```
industry ASC, rarity ASC     // フィルター検索用
market_cap DESC              // ランキング用
updated_at DESC              // 最新データ確認用
```

---

### Collection: users
プレイヤーのアカウント情報。

#### Document ID
```
{Firebase Auth UID}  例: "uid_abc123xyz"
```

#### Schema

```
users/{uid}
  uid             : string    // Firebase Auth UIDと同じ値
  display_name    : string    // プレイヤー表示名
  rank            : number    // プレイヤーランク
  rank_label      : string    // ランク称号 例: "ANALYST"
  exp             : number    // 現在の経験値
  exp_next        : number    // 次のランクまでの経験値
  coins           : number    // ゲーム内通貨（無料）
  gems            : number    // プレミアム通貨（課金）

  stats {                     // 累計統計
    battles_total   : number  // 総バトル数
    battles_win     : number  // 総勝利数
    raid_damage     : number  // 累計レイドダメージ
  }

  deck {                      // 現在のデッキ編成
    slots           : string[] // カードIDのリスト（最大5枚）
    total_cost      : number   // 合計コスト
  }

  settings {
    sound_enabled   : boolean
    notification_enabled : boolean
  }

  created_at      : timestamp
  updated_at      : timestamp
```

#### Subcollection: users/{uid}/owned_cards
プレイヤーが所持しているカード。

```
users/{uid}/owned_cards/{card_id}
  card_id         : string    // cardsコレクションのID参照
  obtained_at     : timestamp // 入手日時
  obtain_method   : string    // "gacha" / "reward" / "event"
  count           : number    // 同じカードの枚数（重複所持）
```

#### Sample Document

```json
{
  "uid": "uid_abc123xyz",
  "display_name": "プレイヤー",
  "rank": 12,
  "rank_label": "ANALYST",
  "exp": 6500,
  "exp_next": 10000,
  "coins": 1240,
  "gems": 150,
  "stats": {
    "battles_total": 48,
    "battles_win": 31,
    "raid_damage": 320000
  },
  "deck": {
    "slots": ["6954", "9984", "7203"],
    "total_cost": 1880
  },
  "settings": {
    "sound_enabled": true,
    "notification_enabled": true
  },
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-15T09:00:00Z"
}
```

---

### Collection: battles
バトルセッションの状態管理。

#### Document ID
```
{自動生成 UUID}  例: "battle_abc123"
```

#### Schema

```
battles/{battle_id}
  battle_id       : string    // ドキュメントIDと同じ値
  uid             : string    // プレイヤーのUID（セキュリティチェック用）
  status          : string    // "in_progress" / "win" / "lose" / "draw"
  turn            : number    // 現在のターン数
  max_turns       : number    // 最大ターン数（default: 20）
  initiative      : string    // 先制判定結果 "player_first" / "enemy_first"

  market_env_id   : string    // 適用中の市場環境ID

  player {
    card_id       : string
    name          : string
    icon          : string
    hp            : number
    max_hp        : number
    attack        : number
    defense       : number
    credit        : number
    max_credit    : number
    resource      : number
    max_resource  : number    // リソース最大値（初期値: 100）
    speed         : number    // 先制判定に使用
    status        : StatusEffect[]
  }

  enemy {
    card_id       : string
    name          : string
    icon          : string
    hp            : number
    max_hp        : number
    attack        : number
    defense       : number
    credit        : number
    max_credit    : number
    resource      : number
    max_resource  : number    // リソース最大値（初期値: 100）
    speed         : number    // 先制判定に使用
    status        : StatusEffect[]
  }

  log             : string[]  // バトルログ（最新20件）

  result {                    // バトル終了時のみ
    winner        : string    // "player" / "enemy" / "draw"
    reason        : string    // "enemy_hp_zero" / "player_hp_zero" / "timeout"
    rewards {
      exp         : number
      coins       : number
      card_drop   : CardRef | null
    }
  }

  created_at      : timestamp
  updated_at      : timestamp
  expires_at      : timestamp // 24時間後に自動削除
```

#### StatusEffect Type

```json
{
  "type": "attack_up",
  "value": 1.5,
  "remaining_turns": 2,
  "delay": 0
}
```

フィールド定義:
- `type`            : エフェクト種別（attack_up / attack_down / defense_up / defense_down / all_up / all_down / hp_drain）
- `value`           : 補正値（乗算係数 例: 1.5 = 150%）
- `remaining_turns` : 残りターン数（0になったら削除）
- `delay`           : 適用開始までの遅延ターン数（0=即時適用、1=次ターンから適用）
                      ターン開始処理で delay > 0 のものは delay を 1 減らすだけで効果は発動しない。
                      delay が 0 になった次のターンから通常のステータス効果として機能する。

#### Note on Resource and Credit Recovery
ターン開始時にリソースとクレジットが自動回復する:
- resource: max_resource の 20% を回復（上限: max_resource）
- credit: max_credit の 10% を回復（上限: max_credit）
詳細は BattleLogic_Spec.md を参照。

---

### Collection: market_environments
市場環境カードのマスターデータと現在の適用状態。

#### Document ID
```
固定ID: "current"           // 現在の市場環境
{env_id}                    // 各環境カードの定義
```

#### Schema: current（現在の市場環境）

```
market_environments/current
  env_id          : string    // 適用中の環境ID
  label           : string    // 表示名
  layer           : number    // 1=自動 / 2=手動 / 3=ランダム
  expires_at      : timestamp // この環境の有効期限
  updated_at      : timestamp
```

#### Schema: {env_id}（環境カード定義）

```
market_environments/{env_id}
  id              : string
  label           : string    // 表示名
  description     : string    // 説明文
  layer           : number    // 1 / 2 / 3
  effects         : Effect[]  // 効果リスト
```

#### Effect Type

```json
{
  "target": "high_debt",
  "type": "hp_drain_per_turn",
  "value": 0.05,
  "condition": "debt_ratio > 0.5"
}
```

#### Sample Documents

```json
// market_environments/current
{
  "env_id": "interest_rate_up",
  "label": "金利上昇局面",
  "layer": 1,
  "expires_at": "2024-01-16T00:00:00Z",
  "updated_at": "2024-01-15T00:00:00Z"
}

// market_environments/interest_rate_up
{
  "id": "interest_rate_up",
  "label": "金利上昇局面",
  "description": "負債比率の高い企業は毎ターンHPが減少する",
  "layer": 1,
  "effects": [
    {
      "target": "high_debt",
      "type": "hp_drain_per_turn",
      "value": 0.05,
      "condition": "debt_ratio > 0.5"
    }
  ]
}
```

#### All Environment IDs

```
Layer 1 (auto):
  interest_rate_up    金利上昇局面
  interest_rate_down  金利低下局面
  yen_weak            円安局面
  yen_strong          円高局面
  bull_market         好景気
  recession           不況
  oil_price_up        原油高
  earnings_surprise   決算サプライズ

Layer 2 (manual):
  dx_boom             DXブーム
  carbon_neutral      脱炭素加速
  us_china_tension    米中対立激化
  ai_investment       AI投資ブーム
  chip_shortage       半導体不足
  disaster            自然災害
  protectionism       保護主義台頭

Layer 3 (random):
  scandal             スキャンダル発覚
  founder_return      創業者復帰
  tech_innovation     技術革新
  ipo_rush            IPOラッシュ
```

---

### Collection: raids
レイドイベントの状態管理。

#### Document ID
```
{raid_id}  例: "raid_auto_2024_w03"
```

#### Schema

```
raids/{raid_id}
  raid_id         : string
  status          : string    // "active" / "ended"
  boss {
    name          : string
    icon          : string
    industry      : string
    hp            : number
    max_hp        : number
  }
  starts_at       : timestamp
  ends_at         : timestamp
  created_at      : timestamp
  updated_at      : timestamp
```

#### Subcollection: raids/{raid_id}/participants
レイド参加者の貢献度記録。

```
raids/{raid_id}/participants/{uid}
  uid             : string
  display_name    : string
  total_damage    : number    // 累計ダメージ
  attacks_today   : number    // 本日の攻撃回数（max 3）
  last_attack_at  : timestamp
  rank            : number    // リアルタイムランキング順位
  updated_at      : timestamp
```

---

## SECURITY RULES

FirestoreのセキュリティルールはAIが以下の方針で実装すること。

**Phase1ではテストモードで開始する（Build_Guide参照）。**
**以下のルールはPhase2以降で適用する。**

```javascript
// firestore.rules の基本方針

rules_version = '2';
service cloud.firestore {
  match /databases/{database}/documents {

    // cards: 認証済みユーザーなら読み取りOK・書き込みは禁止（バッチのみ）
    match /cards/{cardId} {
      allow read: if request.auth != null;
      allow write: if false;  // サーバーサイドのみ書き込み可
    }

    // users: 自分のドキュメントのみ読み書き可
    match /users/{uid} {
      allow read, write: if request.auth != null && request.auth.uid == uid;

      match /owned_cards/{cardId} {
        allow read: if request.auth != null && request.auth.uid == uid;
        allow write: if false;  // サーバーサイドのみ
      }
    }

    // battles: 自分のバトルのみ読み取り可・書き込みは禁止
    match /battles/{battleId} {
      allow read: if request.auth != null &&
                     resource.data.uid == request.auth.uid;
      allow write: if false;  // サーバーサイドのみ
    }

    // market_environments: 認証済みユーザーなら読み取りOK
    match /market_environments/{envId} {
      allow read: if request.auth != null;
      allow write: if false;
    }

    // raids: 認証済みユーザーなら読み取りOK
    match /raids/{raidId} {
      allow read: if request.auth != null;
      allow write: if false;

      match /participants/{uid} {
        allow read: if request.auth != null;
        allow write: if false;
      }
    }
  }
}
```

---

## NOTES FOR AI IMPLEMENTATION

AIがFirestoreを操作する際に必ず守るべきルール:

```
1. クライアント（フロントエンド）からFirestoreに直接書き込まない
   → すべての書き込みはGoのAPIサーバー経由で行う

2. ドキュメントIDは仕様書通りのルールで生成する
   → 自動IDを使う場合はbattlesコレクションのみ

3. タイムスタンプはサーバータイムスタンプを使う
   → firestore.SERVER_TIMESTAMP（クライアント時刻は使わない）

4. バトルセッションへのアクセスは必ずuidチェックを行う（Phase2以降）
   → 他のプレイヤーのバトルを操作できないようにする

5. cardsコレクションはバッチ以外から書き込まない
   → GoのAPIサーバーからも書き込み禁止

6. expires_atを持つドキュメントは定期的にCloudFunctionsで削除する
   → battlesコレクションの古いセッションをクリーンアップ

7. battlesドキュメントには max_resource と speed を必ず含める
   → リソース回復計算と先制判定に必要
```

---

*Market Legends Data Model Specification ver 1.1*
*Related documents: API_Spec.md / BattleLogic_Spec.md*
