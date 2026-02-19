# -*- coding: utf-8 -*-
# Market Legends - API Specification
## ver 1.1（v1.0からの修正版）

---

## CHANGELOG from v1.0

```
[FIX] available_strategies を「skills + 現在の発動条件」でフィルターするよう修正
[FIX] battle/action レスポンス例の enemy.max_hp の誤り（950→1800）を修正
[FIX] battle/start レスポンスに max_resource フィールドを追加
[FIX] battle/action レスポンスに credit_recovery 情報を追加
[ADD] Phase1認証不要の注記を追加
[ADD] speed パラメーターの説明を追加
[ADD] 先制判定の結果をレスポンスに追加
```

---

## OVERVIEW

### Base URL
```
Development : http://localhost:8080/api/v1
Production  : https://api.market-legends.com/api/v1
```

### Common Rules
- すべてのリクエスト・レスポンスは `Content-Type: application/json`
- 認証はFirebase Auth の IDトークンを `Authorization: Bearer {token}` で送る
- タイムスタンプはすべてISO 8601形式（例: `2024-01-15T09:00:00Z`）
- エラーレスポンスは共通フォーマットに従う（後述）

### Phase1 Authentication
Phase1（プロトタイプ）ではユーザー認証は実装しない。
`Authorization` ヘッダーは不要。Phase2以降で認証を追加する予定。
Phase1では全エンドポイントを認証なしでアクセス可能とする。

### Common Response Format

```json
// Success
{
  "success": true,
  "data": { ... }
}

// Error
{
  "success": false,
  "error": {
    "code": "CARD_NOT_FOUND",
    "message": "指定されたカードが見つかりません",
    "details": {}
  }
}
```

### Error Codes

| code | http status | description |
|---|---|---|
| UNAUTHORIZED | 401 | 認証トークンが無効・期限切れ（Phase2以降） |
| FORBIDDEN | 403 | 権限がない操作 |
| CARD_NOT_FOUND | 404 | 指定カードが存在しない |
| BATTLE_NOT_FOUND | 404 | 指定バトルセッションが存在しない |
| INVALID_ACTION | 400 | 無効なアクション（信用不足・リソース不足・スキル未所持など） |
| BATTLE_ALREADY_ENDED | 400 | すでに終了したバトルへの操作 |
| INTERNAL_ERROR | 500 | サーバー内部エラー |

---

## ENDPOINTS

---

### GET /cards
全カードリストを取得する。

#### Request
```
GET /api/v1/cards

Query Parameters:
  industry  : string  (optional) 業種フィルター例: "manufacturing"
  rarity    : string  (optional) レアリティフィルター例: "SSR"
  limit     : int     (optional) 取得件数 default:50 max:200
  offset    : int     (optional) オフセット default:0
```

#### Response 200
```json
{
  "success": true,
  "data": {
    "cards": [
      {
        "id": "6954",
        "name": "東精密工業",
        "industry": "manufacturing",
        "rarity": "SSR",
        "icon": "🏭",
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
        "skills": ["cost_reduction", "new_business"],
        "updated_at": "2024-01-15T09:00:00Z"
      }
    ],
    "total": 3900,
    "limit": 50,
    "offset": 0
  }
}
```

**Note:** Phase1のサンプルデータではparams値は手動設定のため、
financial値からの自動計算結果と一致しない場合がある。
Phase2以降はBattleLogic_Specの計算式で自動算出される。

---

### GET /cards/:id
指定IDのカード詳細を取得する。

#### Request
```
GET /api/v1/cards/6954
```

#### Response 200
```json
{
  "success": true,
  "data": {
    "card": {
      "id": "6954",
      "name": "東精密工業",
      "industry": "manufacturing",
      "rarity": "SSR",
      "icon": "🏭",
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
      "skills": ["cost_reduction", "new_business"],
      "description": "精密機器製造業界の雄。高い利益率と盤石な財務基盤が特徴。",
      "updated_at": "2024-01-15T09:00:00Z"
    }
  }
}
```

#### Response 404
```json
{
  "success": false,
  "error": {
    "code": "CARD_NOT_FOUND",
    "message": "指定されたカードが見つかりません",
    "details": { "id": "9999" }
  }
}
```

---

### GET /market-env
現在の市場環境を取得する。

#### Request
```
GET /api/v1/market-env
```

#### Response 200
```json
{
  "success": true,
  "data": {
    "current": {
      "id": "interest_rate_up",
      "label": "金利上昇局面",
      "layer": 1,
      "description": "負債比率の高い企業は毎ターンHPが減少する",
      "effects": [
        {
          "target": "high_debt",
          "type": "hp_drain_per_turn",
          "value": 0.05,
          "condition": "debt_ratio > 0.5"
        }
      ],
      "expires_at": "2024-01-16T00:00:00Z"
    },
    "history": [
      {
        "id": "yen_weak",
        "label": "円安局面",
        "active_from": "2024-01-14T00:00:00Z",
        "active_to": "2024-01-15T00:00:00Z"
      }
    ]
  }
}
```

---

### POST /battle/start
バトルセッションを開始する。

#### Request
```
POST /api/v1/battle/start
Content-Type: application/json
```

```json
{
  "player_card_id": "9984",
  "enemy_card_id": "7203"
}
```

#### Response 200

`available_strategies` はカードの `skills` フィールドに含まれ、かつ現時点で発動条件を満たすもののみ返す。

```json
{
  "success": true,
  "data": {
    "battle_id": "battle_abc123",
    "turn": 1,
    "initiative": "player_first",
    "market_env": {
      "id": "interest_rate_up",
      "label": "金利上昇局面"
    },
    "player": {
      "card_id": "9984",
      "name": "蒼天テクノロジー",
      "icon": "💻",
      "hp": 560,
      "max_hp": 560,
      "attack": 620,
      "defense": 190,
      "credit": 140,
      "max_credit": 140,
      "resource": 100,
      "max_resource": 100,
      "speed": 380,
      "status": []
    },
    "enemy": {
      "card_id": "7203",
      "name": "大和フィナンシャル",
      "icon": "🏦",
      "hp": 950,
      "max_hp": 950,
      "attack": 280,
      "defense": 350,
      "credit": 580,
      "max_credit": 580,
      "resource": 100,
      "max_resource": 100,
      "speed": 120,
      "status": []
    },
    "log": ["バトル開始！金利上昇局面で戦いが始まった！"],
    "available_actions": ["attack", "defend", "invest"],
    "available_strategies": ["new_business", "ma"]
  }
}
```

**Note:** `available_strategies` は蒼天テクノロジーの skills `["new_business", "ma"]` のうち、
この時点で発動可能なものを返す。

---

### POST /battle/action
バトル中のアクションを実行する。

#### Request
```
POST /api/v1/battle/action
Content-Type: application/json
```

```json
{
  "battle_id": "battle_abc123",
  "action": "attack"
}
```

```json
// 経営戦略カードを使う場合
{
  "battle_id": "battle_abc123",
  "action": "strategy",
  "strategy_id": "ma"
}
```

#### Action Types

| action | description | cost |
|---|---|---|
| attack | 攻勢：攻撃力でダメージ | resource 40 |
| defend | 守勢：HP回復＋防御バフ | credit 30 |
| invest | 投資：次ターン攻撃力1.5倍 | resource 20 |
| strategy | 経営戦略カード発動 | カードによる |

#### Strategy IDs

| strategy_id | name | cost | 備考 |
|---|---|---|---|
| ma | M&A | credit 全消費 | skills に "ma" を持つカードのみ |
| cost_reduction | コスト削減 | resource 20 | skills に "cost_reduction" を持つカードのみ |
| new_business | 新規事業参入 | resource 30 | skills に "new_business" を持つカードのみ |
| falsify | 粉飾決算 | resource 10 | skills に "falsify" を持つカードのみ |

#### Response 200
```json
{
  "success": true,
  "data": {
    "battle_id": "battle_abc123",
    "turn": 2,
    "initiative": "player_first",
    "market_env": {
      "id": "interest_rate_up",
      "label": "金利上昇局面"
    },
    "player": {
      "card_id": "9984",
      "name": "蒼天テクノロジー",
      "icon": "💻",
      "hp": 442,
      "max_hp": 560,
      "attack": 620,
      "defense": 190,
      "credit": 140,
      "max_credit": 140,
      "resource": 60,
      "max_resource": 100,
      "speed": 380,
      "status": []
    },
    "enemy": {
      "card_id": "7203",
      "name": "大和フィナンシャル",
      "icon": "🏦",
      "hp": 680,
      "max_hp": 950,
      "attack": 280,
      "defense": 350,
      "credit": 580,
      "max_credit": 580,
      "resource": 60,
      "max_resource": 100,
      "speed": 120,
      "status": []
    },
    "log": [
      "金利上昇の影響！蒼天テクノロジーHP-28",
      "蒼天テクノロジーが攻勢！270ダメージ！",
      "大和フィナンシャルが攻勢！90ダメージ！"
    ],
    "available_actions": ["attack", "defend", "invest"],
    "available_strategies": ["new_business", "ma"],
    "battle_result": null
  }
}
```

**Note:** ターン2開始時の市場環境効果で蒼天テクノロジー（debt_ratio:0.72 > 0.5）にHPドレインが発生。
攻撃ダメージ計算: max(0, 620-350)=270, floor(270*1.0)=270。
available_strategies はカードの skills と現在の発動条件でフィルターされる。

#### Response 200 (battle ended)
```json
{
  "success": true,
  "data": {
    "battle_id": "battle_abc123",
    "turn": 3,
    "battle_result": {
      "winner": "player",
      "reason": "enemy_hp_zero",
      "rewards": {
        "exp": 120,
        "coins": 80,
        "card_drop": {
          "id": "4578",
          "name": "北陸製薬",
          "rarity": "R"
        }
      }
    },
    "log": [
      "蒼天テクノロジーが攻勢！",
      "500ダメージ！",
      "大和フィナンシャルは倒れた！",
      "プレイヤーの勝利！"
    ]
  }
}
```

#### Response 400 (invalid action)
```json
{
  "success": false,
  "error": {
    "code": "INVALID_ACTION",
    "message": "信用リソースが不足しています",
    "details": {
      "required_credit": 30,
      "current_credit": 10
    }
  }
}
```

#### Response 400 (skill not available)
```json
{
  "success": false,
  "error": {
    "code": "INVALID_ACTION",
    "message": "このカードはその経営戦略を使用できません",
    "details": {
      "strategy_id": "falsify",
      "available_skills": ["new_business", "ma"]
    }
  }
}
```

---

### GET /battle/:id
バトルセッションの現在状態を取得する。

#### Request
```
GET /api/v1/battle/battle_abc123
```

#### Response 200
```json
{
  "success": true,
  "data": {
    "battle_id": "battle_abc123",
    "turn": 2,
    "status": "in_progress",
    "initiative": "player_first",
    "player": {
      "card_id": "9984",
      "name": "蒼天テクノロジー",
      "icon": "💻",
      "hp": 442,
      "max_hp": 560,
      "attack": 620,
      "defense": 190,
      "credit": 140,
      "max_credit": 140,
      "resource": 60,
      "max_resource": 100,
      "speed": 380,
      "status": []
    },
    "enemy": {
      "card_id": "7203",
      "name": "大和フィナンシャル",
      "icon": "🏦",
      "hp": 680,
      "max_hp": 950,
      "attack": 280,
      "defense": 350,
      "credit": 580,
      "max_credit": 580,
      "resource": 60,
      "max_resource": 100,
      "speed": 120,
      "status": []
    },
    "log": [
      "金利上昇の影響！蒼天テクノロジーHP-28",
      "蒼天テクノロジーが攻勢！270ダメージ！",
      "大和フィナンシャルが攻勢！90ダメージ！"
    ]
  }
}
```

---

## DATA TYPES

### Industry Types

| id | label |
|---|---|
| manufacturing | 製造業 |
| it | IT・テック |
| finance | 金融 |
| retail | 小売・サービス |
| energy | 素材・エネルギー |
| pharma | 医薬品 |
| food | 食品 |
| real_estate | 不動産 |
| transport | 輸送・物流 |
| other | その他 |

### Rarity Types

| id | label | market_cap_range |
|---|---|---|
| SSR | SSR | 上位50社 |
| SR | SR | 上位51〜500社 |
| R | R | 上位501〜2000社 |
| N | N | それ以外 |

### Status Effect Types

| id | description | duration |
|---|---|---|
| attack_up | 攻撃力上昇 | ターン数 |
| attack_down | 攻撃力低下 | ターン数 |
| defense_up | 防御力上昇 | ターン数 |
| defense_down | 防御力低下 | ターン数 |
| all_up | 全パラメーター上昇（攻撃・防御・スピード） | ターン数 |
| all_down | 全パラメーター低下（攻撃・防御・スピード） | ターン数 |
| hp_drain | 毎ターンHP減少 | ターン数 |

### Market Environment Layer Types

| layer | type | description |
|---|---|---|
| 1 | auto | API自動取得 |
| 2 | manual | 運営週次手動設定 |
| 3 | random | ランダムイベント |

---

## NOTES FOR AI IMPLEMENTATION

AIがこのAPIを実装する際に必ず守るべきルール:

```
1. すべてのエンドポイントはエラーレスポンスを共通フォーマットで返すこと
2. Phase1では認証チェックは不要。Phase2以降で全エンドポイントに認証を追加すること
3. バトルセッションは該当ユーザーのものか必ず確認してから操作すること（Phase2以降）
4. パラメーター計算はBattleLogic_Spec.mdの計算式に完全に従うこと
5. レスポンスのフィールド名はこの仕様書と完全に一致させること（スネークケース）
6. Firestoreへのアクセスはすべてサーバーサイドで行いクライアントに直接書かせない
7. available_strategies はカードの skills フィールドと現在の発動条件でフィルターすること
8. レスポンスに max_resource と speed を含めること
```

---

*Market Legends API Specification ver 1.1*
*Related documents: DataModel_Spec.md / BattleLogic_Spec.md*
