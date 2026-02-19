# -*- coding: utf-8 -*-
# Market Legends - Battle Logic Specification
## ver 1.1（v1.0からの修正版）

---

## CHANGELOG from v1.0

```
[FIX] credit回復手段を追加（ターン開始時に最大値の10%回復）
[FIX] speedパラメーターの用途を定義（先制判定に使用）
[FIX] RESOURCE_RECOVERY を比率ベースに統一（定数セクションとの矛盾を解消）
[FIX] 定数セクションから RESOURCE_RECOVERY のハードコード値を削除
[FIX] max_resource の存在を明記（RESOURCE_INITIAL と同値で初期化）
[FIX] skillsフィールドと available_strategies の関係を明確化
[FIX] コスト削減の利益率ボーナス条件を明確化
[FIX] パラメーター初期化セクションに「Phase1手動 / Phase2自動」の注記を追加
[ADD] ターン処理フローに先制判定ステップを追加
[ADD] credit回復の計算式を追加
```

---

## OVERVIEW

### Purpose
バトルの全計算式・判定ルールを定義する。
AIはこの仕様書の計算式に完全に従って実装すること。
仕様書にない挙動を独自に追加・変更してはならない。

### Basic Flow

```
1. バトル開始
   → 市場環境を取得
   → 両カードの初期パラメーターをセット

2. ターン開始
   → 市場環境のターン開始効果を適用
   → ステータス効果のターン数を減らす
   → 期限切れステータス効果を削除
   → リソース回復・信用回復

3. 先制判定
   → speed が高い方が先に行動する
   → 同値の場合はプレイヤーが先攻

4. 先攻アクション
   → 3択 または 経営戦略カードを選択
   → アクション処理
   → 勝敗判定（敵HP0なら即終了）

5. 後攻アクション
   → 先攻がプレイヤーなら敵AI、逆なら逆
   → アクション処理

6. 勝敗判定
   → 終了条件を確認
   → 終了なら結果処理
   → 継続ならターン+1して2へ戻る
```

---

## PARAMETER INITIALIZATION

### Financial to Game Params Conversion

以下の計算式は **Phase2以降**（J-Quants APIバッチ連携時）に適用される自動変換ロジックである。
**Phase1（プロトタイプ）ではサンプルデータとして手動設定した値を使用する**ため、
サンプルデータのparams値がこの計算式と一致しない場合がある。

```
HP      = clamp( floor(revenue / 1_000_000_000) , 100, 2000 )
          # 売上高（円）を10億円単位に換算、100〜2000の範囲にclamp

ATTACK  = clamp( floor(operating_margin * 1000) , 100, 1000 )
          # 営業利益率28% → 攻撃280

DEFENSE = clamp( floor(equity_ratio * 1000) , 100, 500 )
          # 自己資本比率85% → 防御850 → cap500で防御500

CREDIT  = clamp( floor(equity_ratio * 400) , 50, 600 )
          # 信用リソースの最大値

SPEED   = clamp( floor(revenue_growth * 100) , 50, 500 )
          # 売上成長率
```

### Initial Resource

```
RESOURCE_INITIAL = 100    // 全カード共通
MAX_RESOURCE     = 100    // リソース最大値（初期値と同じ）
```

### Deck Cost

```
DECK_COST = market_cap (億円)
DECK_COST_LIMIT = 2600   // デッキ合計コストの上限
```

---

## TURN START PROCESSING

### Order of Processing

```
1. 市場環境のターン開始効果を適用（後述）
2. プレイヤーのステータス効果を処理
3. 敵のステータス効果を処理
4. リソース回復
5. 信用回復
```

### Resource Recovery per Turn

```
RESOURCE_RECOVERY = floor(max_resource * 0.2)
# 毎ターン開始時に最大リソースの20%を回復
# 最大値を超えない
resource = min(resource + RESOURCE_RECOVERY, max_resource)

# 注意: RESOURCE_RECOVERYは固定値ではなく比率で計算する
# max_resource=100 の場合は結果的に20だが、将来max_resourceが
# 変動する仕様が追加された場合にも正しく動作するよう比率で実装すること
```

### Credit Recovery per Turn

```
CREDIT_RECOVERY = floor(max_credit * 0.10)
# 毎ターン開始時に最大信用の10%を回復
# 最大値を超えない
credit = min(credit + CREDIT_RECOVERY, max_credit)
```

### Status Effect Processing

```
各ステータス効果について以下の順序で処理する:
1. delay > 0 の効果は delay を 1 減らすだけ（remaining_turnsは減らさない）
2. delay == 0 の効果は remaining_turns を 1 減らす
3. remaining_turns が 0 になった効果を削除する

※ delay が 0 になったターンでは効果はまだ発動しない。
  次のターンの処理で remaining_turns のカウントが始まり、
  そのターンのアクション時から効果が適用される。
```

---

## INITIATIVE (SPEED) DETERMINATION

```python
def determine_initiative(player, enemy):
    """
    speedが高い方が先攻。同値ならプレイヤー先攻。
    ステータス効果（all_up / all_down）はspeedにも適用される。
    """
    player_speed = calc_effective_speed(player)
    enemy_speed  = calc_effective_speed(enemy)

    if player_speed >= enemy_speed:
        return "player_first"
    else:
        return "enemy_first"

def calc_effective_speed(combatant):
    base_speed = combatant.speed
    # all_up / all_down はspeedにも適用
    for effect in combatant.status:
        if effect.type in ["all_up", "all_down"]:
            base_speed = floor(base_speed * effect.value)
    return base_speed
```

---

## ACTION PROCESSING

### Action: Attack（攻勢）

```
# リソース不足の場合は事前にチェック
if resource < 40:
  → INVALID_ACTION エラー

COST     : resource -= 40

BASE_DMG = player.attack * attack_status_modifier
DEF_VAL  = enemy.defense * defense_status_modifier * market_env_defense_modifier
NET_DMG  = max(0, BASE_DMG - DEF_VAL)
NET_DMG  = floor(NET_DMG * market_env_attack_modifier)

# market_env_defense_modifier はデフォルト1.0
# bull_market のみ 0.9（防御力-10%）

enemy.hp = max(0, enemy.hp - NET_DMG)

LOG: "{name}が攻勢！{NET_DMG}ダメージ！"
```

### Action: Defend（守勢）

```
# クレジット不足の場合は事前にチェック
if credit < 30:
  → INVALID_ACTION エラー

COST     : credit -= 30

HEAL_AMT = floor(player.max_hp * 0.15)
player.hp = min(player.max_hp, player.hp + HEAL_AMT)

add StatusEffect: {
  type: "defense_up",
  value: 1.3,
  remaining_turns: 2
}

LOG: "{name}が守勢！HP+{HEAL_AMT} 防御バフ2ターン"
```

### Action: Invest（投資）

```
# リソース不足の場合は事前にチェック
if resource < 20:
  → INVALID_ACTION エラー

COST     : resource -= 20

add StatusEffect: {
  type: "attack_up",
  value: 1.5,
  remaining_turns: 2
}

LOG: "{name}が投資！次ターン攻撃力1.5倍"

# remaining_turns: 2 の理由:
# 投資はアクションとして消費するため、効果は実質的に次ターンで活用される。
# ターン開始時の処理で remaining_turns が 2→1 に減り、
# 次ターンのアクション時にバフが適用される。
# remaining_turns: 1 だとターン開始時に即削除されてしまい効果がない。
```

---

## STRATEGY CARD PROCESSING

### Available Strategies

経営戦略カードは**カードのskillsフィールドに含まれ、かつ発動条件を満たすもののみ使用可能**。
battle/start のレスポンスで `available_strategies` として返す際は、
該当カードの `skills` 配列に含まれるstrategy_idのうち、
現時点で発動条件を満たすもののみをリストすること。

例:
- カードの skills が `["cost_reduction", "new_business"]` の場合
  → `available_strategies: ["cost_reduction", "new_business"]`
- カードの skills が `["new_business", "ma"]` の場合
  → `available_strategies: ["new_business", "ma"]`

### Strategy: M&A

```
COST:
  player.credit を全消費（credit = 0 にする）
  credit が 0 の場合は INVALID_ACTION エラー
  → エラーメッセージ: "信用リソースがありません"

PRECONDITION:
  player.financial.market_cap > enemy.financial.market_cap
  → 条件を満たさない場合 INVALID_ACTION エラー
  → エラーメッセージ: "時価総額が相手を上回っていません"

PROCESS:
  stolen_credit  = enemy.credit
  player.credit  = 0              # 自分の信用を全消費
  enemy.credit   = 0              # 敵の信用も奪って0に

  # 奪った信用で即座に大技発動
  MEGA_DMG = floor(stolen_credit * 2.5)
  MEGA_DMG = floor(MEGA_DMG * market_env_attack_modifier)
  enemy.hp  = max(0, enemy.hp - MEGA_DMG)

LOG:
  "{name}がM&Aを発動！"
  "敵の信用{stolen_credit}を強制吸収！"
  "資本市場独占アタック！{MEGA_DMG}の大ダメージ！"
```

### Strategy: Cost Reduction（コスト削減）

```
COST: resource -= 20

# 基本効果
defense_buff_value = 1.5

# 利益率が高い企業はボーナス（防御バフ強化）
if player.financial.operating_margin >= 0.20:
  defense_buff_value = 2.0

add StatusEffect: {
  type: "defense_up",
  value: defense_buff_value,
  remaining_turns: 2
}
add StatusEffect: {
  type: "attack_down",
  value: 0.7,
  remaining_turns: 2
}

LOG: "{name}がコスト削減！防御力UP・攻撃力DOWN（2ターン）"
# 利益率ボーナス発動時
LOG: "{name}の高い利益率が活きた！防御力が大幅UP！"
```

### Strategy: New Business（新規事業参入）

```
COST: resource -= 30

SUCCESS_RATE = clamp(0.3 + player.financial.revenue_growth * 0.2, 0.1, 0.9)
IS_SUCCESS   = random() < SUCCESS_RATE

if IS_SUCCESS:
  DMG      = floor(player.attack * 2.0 * market_env_attack_modifier)
  enemy.hp = max(0, enemy.hp - DMG)
  LOG: "新規事業大成功！{DMG}の大ダメージ！"

else:
  player.resource -= 30  # 追加コスト（計60消費）
  # resource が 0 未満にならないようにクランプ
  player.resource = max(0, player.resource)
  LOG: "新規事業失敗...追加リソースを失った"
```

### Strategy: Falsify（粉飾決算）

```
COST: resource -= 10

# 今ターン: 全パラメーター1.5倍
add StatusEffect: {
  type: "all_up",
  value: 1.5,
  remaining_turns: 1
}

# 次ターン: 反動デバフ（delay=1で次ターン開始時に適用）
add StatusEffect: {
  type: "all_down",
  value: 0.5,
  remaining_turns: 1,
  delay: 1       # ターン開始処理で delay>0 のものは delay-- するだけ
}

LOG: "{name}が粉飾決算！全パラメーター1.5倍！次ターンに反動あり"
```

---

## STATUS EFFECT MODIFIERS

### How to Apply

```
EFFECTIVE_ATTACK  = base_attack  * product(value for all attack_up effects)
                                 * product(value for all attack_down effects)

EFFECTIVE_DEFENSE = base_defense * product(value for all defense_up effects)
                                 * product(value for all defense_down effects)

EFFECTIVE_SPEED   = base_speed   # 基本はステータス効果なし（all_up/all_downのみ影響）

# all_up / all_down は攻撃・防御・スピードすべてに適用
EFFECTIVE_ATTACK  *= product(value for all all_up effects)
EFFECTIVE_ATTACK  *= product(value for all all_down effects)
EFFECTIVE_DEFENSE *= product(value for all all_up effects)
EFFECTIVE_DEFENSE *= product(value for all all_down effects)
EFFECTIVE_SPEED   *= product(value for all all_up effects)
EFFECTIVE_SPEED   *= product(value for all all_down effects)

# 端数は floor() で切り捨て
```

---

## MARKET ENVIRONMENT EFFECTS

### interest_rate_up（金利上昇局面）

```
TURN START EFFECT:
  if card.financial.debt_ratio > 0.5:
    DRAIN = floor(card.max_hp * 0.05)
    card.hp = max(0, card.hp - DRAIN)
    LOG: "金利上昇の影響！{name}HP-{DRAIN}"

ATTACK MODIFIER: 1.0  # 攻撃補正なし
```

### interest_rate_down（金利低下局面）

```
ATTACK MODIFIER:
  if card.industry == "finance":
    modifier = 0.8   // 金融業の攻撃力-20%
  else:
    modifier = 1.0
```

### yen_weak（円安局面）

```
ATTACK MODIFIER:
  if card.industry == "manufacturing":
    modifier = 1.2   // 製造業の攻撃力+20%
  else:
    modifier = 1.0
```

### yen_strong（円高局面）

```
ATTACK MODIFIER:
  if card.industry == "manufacturing":
    modifier = 0.8   // 製造業の攻撃力-20%
  else:
    modifier = 1.0
```

### bull_market（好景気）

```
ATTACK MODIFIER:  1.2   // 全体の攻撃力+20%

DEFENSE MODIFIER: 0.9   // 全体の防御力-10%
# DEFENSE MODIFIER は Attack計算式の market_env_defense_modifier に適用される
# DEF_VAL = enemy.defense * defense_status_modifier * 0.9
```

### recession（不況）

```
ATTACK MODIFIER:
  base = 0.8
  if card.financial.operating_margin < 0.1:
    modifier = base * 0.9   // 利益率が低い企業はさらに弱体化
  else:
    modifier = base
```

### oil_price_up（原油高）

```
ATTACK MODIFIER:
  if card.industry == "energy":
    modifier = 1.3   // エネルギー業の攻撃力+30%
  elif card.industry == "transport":
    modifier = 0.8   // 輸送業の攻撃力-20%
  else:
    modifier = 1.0
```

### earnings_surprise（決算サプライズ）

```
TURN START EFFECT:
  # ランダムで1社のパラメーターが変動
  # 発動確率: 20%
  if random() < 0.2:
    target = random.choice(["player", "enemy"])
    direction = random.choice(["up", "down"])
    if direction == "up":
      add StatusEffect: { type: "all_up", value: 1.3, remaining_turns: 1 }
      LOG: "決算サプライズ！{name}のパラメーターが急上昇！"
    else:
      add StatusEffect: { type: "all_down", value: 0.7, remaining_turns: 1 }
      LOG: "決算ショック！{name}のパラメーターが急落！"
```

---

## ENEMY AI

### Decision Logic

```python
def enemy_ai(state):
    hp_rate    = state.enemy.hp / state.enemy.max_hp
    credit_rate = state.enemy.credit / max(state.enemy.max_credit, 1)

    # HP30%以下かつ信用30以上 → 守勢
    if hp_rate < 0.3 and state.enemy.credit >= 30:
        return "defend"

    # 信用80%以上かつM&A発動条件を満たす かつ M&Aがスキルにある → M&A
    if credit_rate >= 0.8 and "ma" in get_card(state.enemy.card_id).skills:
        player_cap = get_card(state.player.card_id).financial.market_cap
        enemy_cap  = get_card(state.enemy.card_id).financial.market_cap
        if enemy_cap > player_cap:
            return "strategy_ma"

    # HP50%以下 → 投資で逆転を狙う (30%の確率)
    if hp_rate < 0.5 and random() < 0.3:
        if state.enemy.resource >= 20:
            return "invest"

    # デフォルト → 攻勢（リソース不足なら守勢にフォールバック）
    if state.enemy.resource >= 40:
        return "attack"
    elif state.enemy.credit >= 30:
        return "defend"
    else:
        # リソースも信用も不足 → 何もできないのでパス（ターン終了）
        return "pass"
```

### Enemy AI Pass Action

```
# 敵AIがリソースも信用も不足して行動できない場合
# コスト0で何もせずターンを終了する
LOG: "{name}は行動できなかった..."
```

---

## WIN / LOSE CONDITION

```python
def check_battle_end(state):

    # 敵HPが0以下
    if state.enemy.hp <= 0:
        return {
            "ended": True,
            "winner": "player",
            "reason": "enemy_hp_zero"
        }

    # プレイヤーHPが0以下
    if state.player.hp <= 0:
        return {
            "ended": True,
            "winner": "enemy",
            "reason": "player_hp_zero"
        }

    # 最大ターン到達
    if state.turn > state.max_turns:
        if state.player.hp > state.enemy.hp:
            winner = "player"
        elif state.player.hp < state.enemy.hp:
            winner = "enemy"
        else:
            winner = "draw"
        return {
            "ended": True,
            "winner": winner,
            "reason": "timeout"
        }

    return { "ended": False }
```

---

## REWARD CALCULATION

```python
def calc_rewards(state, result):

    if result.winner != "player":
        return { "exp": 10, "coins": 5, "card_drop": None }

    # 基本報酬
    base_exp   = 100
    base_coins = 60

    # ターン数ボーナス（早く勝つほどボーナス）
    turn_bonus = max(0, (state.max_turns - state.turn) * 2)

    # 敵レアリティボーナス
    rarity_bonus = {
        "SSR": 50,
        "SR":  30,
        "R":   10,
        "N":    0
    }[get_card(state.enemy.card_id).rarity]

    total_exp   = base_exp + turn_bonus + rarity_bonus
    total_coins = base_coins + floor(rarity_bonus * 0.5)

    # カードドロップ（10%の確率）
    card_drop = None
    if random() < 0.1:
        card_drop = draw_random_card()

    return {
        "exp":       total_exp,
        "coins":     total_coins,
        "card_drop": card_drop
    }
```

---

## CONSTANTS

```python
# リソース
RESOURCE_INITIAL   = 100
MAX_RESOURCE       = 100    # リソース最大値
RESOURCE_RECOVERY_RATE = 0.2  # 毎ターン回復率（max_resource の 20%）

# 信用
CREDIT_RECOVERY_RATE = 0.10   # 毎ターン回復率（max_credit の 10%）

# アクションコスト
COST_ATTACK           = 40
COST_DEFEND_CREDIT    = 30
COST_INVEST           = 20
COST_COST_REDUCTION   = 20
COST_NEW_BUSINESS     = 30
COST_FALSIFY          = 10

# バトル
MAX_TURNS             = 20

# パラメーターclamp範囲（Phase2 自動計算時に使用）
HP_MIN, HP_MAX          = 100, 2000
ATTACK_MIN, ATTACK_MAX  = 100, 1000
DEFENSE_MIN, DEFENSE_MAX = 100, 500
CREDIT_MIN, CREDIT_MAX  = 50,  600
SPEED_MIN, SPEED_MAX    = 50,  500

# デッキ
DECK_SLOTS            = 5
DECK_COST_LIMIT       = 2600

# 報酬
CARD_DROP_RATE        = 0.10
```

---

## NOTES FOR AI IMPLEMENTATION

AIがバトルロジックを実装する際に必ず守るべきルール:

```
1. 計算式はこの仕様書に完全に従うこと
   → 独自の補正・調整を加えてはならない

2. すべてのダメージ・回復値は floor() で整数に切り捨てる
   → ceiling() や round() は使わない

3. HP・リソース・信用は必ず 0 以下にならないようにする
   → max(0, value) でクランプする

4. ランダム要素は必ずサーバーサイドで処理する
   → クライアントでのランダム計算は禁止

5. バトル状態はFirestoreに毎ターン保存する
   → サーバー再起動後も状態を復元できるようにする

6. 仕様書にない挙動が必要になった場合は実装を止めてユーザーに報告する
   → 勝手に仕様を追加・変更しない

7. ダメージ計算の順序を厳守すること
   → BASE_DMG - DEFENSE を先に計算し、その後に市場環境補正を乗算する
   → 順序を変えると結果が変わるため注意

8. creditの回復はターン開始時に自動で行われる
   → max_creditの10%を回復（上限超過しない）

9. available_strategies はカードの skills フィールドと発動条件でフィルターすること
   → skills に含まれない戦略、および条件未達の戦略は使用不可
```

---

*Market Legends Battle Logic Specification ver 1.1*
*Related documents: API_Spec.md / DataModel_Spec.md*
