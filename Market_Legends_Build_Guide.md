# -*- coding: utf-8 -*-
# Market Legends - Prototype Build Guide
## ver 1.1（v1.0からの修正版）

---

## OVERVIEW

### Goal
バトルシステムが面白いかどうかを検証する最小構成のプロトタイプを作る。
ガチャ・ストーリー・レイドは後回し。まずバトルだけ動かす。

### Tech Stack

| layer | technology | reason |
|---|---|---|
| frontend | HTML / CSS / JavaScript | MOCKがそのまま使える |
| backend | Go | 軽量・高速・Vibe向き |
| database | Firebase Firestore | 無料枠大・リアルタイム同期 |
| data batch | Python | J-Quants公式SDKがPython提供 |
| container | Docker（Phase2から） | 環境統一・本番移行を楽にする |

### Scope of Prototype (Phase 1)

```
含むもの:
  - 企業カード 20社分（手動データ）
  - バトル画面（3択選択・経営戦略カード）
  - 勝敗判定ロジック
  - 市場環境カード（手動設定・3種類のみ）

含まないもの（後回し）:
  - ガチャ
  - ストーリー
  - レイド
  - J-Quants APIの自動取得
  - ユーザー認証
  - Docker
```

---

## PHASE 1: Local Setup (Docker なし)

### Step 1-1: Install Required Tools

```bash
# Go のインストール
# https://go.dev/dl/ から最新版をダウンロード
go version  # 確認

# Python のインストール
# https://www.python.org/downloads/ から 3.11以上をダウンロード
python --version  # 確認

# Node.js のインストール（Firebase CLIのため）
# https://nodejs.org/ から LTS版をダウンロード
node --version  # 確認

# Firebase CLI のインストール
npm install -g firebase-tools
firebase --version  # 確認
```

### Step 1-2: Firebase Project Setup

```bash
# Googleアカウントでログイン
firebase login

# プロジェクト作成
# → https://console.firebase.google.com にアクセス
# → 「プロジェクトを追加」をクリック
# → プロジェクト名: market-legends-dev

# Firestoreを有効化
# → Firebase console → Firestore Database → 作成
# → テストモードで開始（開発中はOK）

# Firebase設定ファイルの取得
# → プロジェクト設定 → マイアプリ → ウェブアプリを追加
# → firebaseConfig オブジェクトをコピーして保存
```

### Step 1-3: Directory Structure

```
market-legends/
├── frontend/
│   ├── index.html          # MOCKのHTMLをベースに
│   ├── battle.js           # バトルロジック
│   ├── firebase.js         # Firebase接続設定
│   └── styles.css          # スタイル（MOCKのCSSをそのまま）
│
├── backend/
│   ├── main.go             # GoのAPIサーバー エントリーポイント
│   ├── handlers/
│   │   ├── battle.go       # バトル関連API
│   │   └── cards.go        # カード関連API
│   ├── models/
│   │   ├── card.go         # 企業カードの構造体
│   │   └── battle.go       # バトル状態の構造体
│   └── go.mod
│
├── batch/
│   ├── fetch_data.py       # J-Quants APIからデータ取得（Phase2）
│   ├── seed_data.py        # 初期データをFirebaseに投入
│   └── requirements.txt
│
└── data/
    └── cards_seed.json     # 初期20社分の手動データ
```

### Step 1-4: Seed Data Format

`data/cards_seed.json` の形式:

```json
[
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
      "market_cap": 850
    },
    "skills": ["cost_reduction", "new_business"]
  },
  {
    "id": "9984",
    "name": "蒼天テクノロジー",
    "industry": "it",
    "rarity": "SSR",
    "icon": "💻",
    "params": {
      "hp": 560,
      "attack": 620,
      "defense": 190,
      "credit": 140,
      "speed": 380
    },
    "financial": {
      "operating_margin": 0.18,
      "equity_ratio": 0.28,
      "revenue_growth": 3.40,
      "debt_ratio": 0.72,
      "employees": 1200,
      "market_cap": 620
    },
    "skills": ["new_business", "ma"]
  }
]
```

### Step 1-5: Financial Params to Game Params Mapping

```python
# batch/seed_data.py での変換ロジック
# 注意: ここで受け取るのは DataModel の financial フィールドではなく、
#       J-Quants 等の生データ（決算値）です。

def calc_params(fins):
    revenue = float(fins.get("NetSales", 0))
    op_profit = float(fins.get("OperatingProfit", 0))
    equity = float(fins.get("Equity", 0))
    total_assets = max(float(fins.get("TotalAssets", 1)), 1)
    revenue_growth = float(fins.get("RevenueGrowth", 0))
    operating_margin = op_profit / max(revenue, 1)
    equity_ratio = equity / total_assets

    return {
        # 売上高（円）→ HP（10億円単位換算、100〜2000にclamp）
        "hp": max(100, min(2000, int(revenue / 1_000_000_000))),

        # 営業利益率 → 攻撃力（100〜1000にclamp）
        "attack": max(100, min(1000, int(operating_margin * 1000))),

        # 自己資本比率 → 防御力（100〜500にclamp）
        "defense": max(100, min(500, int(equity_ratio * 1000))),

        # 自己資本比率 → 信用（50〜600にclamp）
        "credit": max(50, min(600, int(equity_ratio * 400))),

        # 売上成長率 → スピード（50〜500にclamp）
        "speed": max(50, min(500, int(revenue_growth * 100))),
    }
```

---

## PHASE 1: Battle Logic

### Battle State Structure

```javascript
// frontend/battle.js

const battleState = {
  turn: 1,
  marketEnv: "interest_rate_up",   // 市場環境
  player: {
    cardId: "9984",
    name: "蒼天テクノロジー",
    hp: 560,
    maxHp: 560,
    attack: 620,
    defense: 190,
    credit: 140,
    maxCredit: 140,
    resource: 100,                  // 資金リソース
    maxResource: 100,               // リソース最大値
    speed: 380,                     // 先制判定用
    status: []                      // バフ・デバフリスト
  },
  enemy: {
    cardId: "7203",
    name: "大和フィナンシャル",
    hp: 950,
    maxHp: 950,
    attack: 280,
    defense: 350,
    credit: 580,
    maxCredit: 580,
    resource: 100,
    maxResource: 100,               // リソース最大値
    speed: 120,                     // 先制判定用
    status: []
  },
  log: []
};
```

### Action Processing Logic

```javascript
// 3択アクションの処理

function processAction(action) {
  switch(action) {

    case "attack":
      // 攻勢：resource -= 40 / (攻撃力×バフ - 防御力×バフ) × 市場環境補正
      if (battleState.player.resource < 40) {
        return { success: false, msg: "リソースが不足しています（必要: 40）" };
      }
      battleState.player.resource -= 40;
      const atkMod  = getStatusModifier(battleState.player, "attack");
      const defMod  = getStatusModifier(battleState.enemy, "defense");
      const envAtkMod = getEnvModifier("attack", battleState.marketEnv);
      const envDefMod = getEnvModifier("defense", battleState.marketEnv);
      const baseDmg = Math.floor(battleState.player.attack * atkMod);
      const defVal  = Math.floor(battleState.enemy.defense * defMod * envDefMod);
      const dmg     = Math.floor(Math.max(0, baseDmg - defVal) * envAtkMod);
      battleState.enemy.hp = Math.max(0, battleState.enemy.hp - dmg);
      addLog(`${battleState.player.name}が攻勢！${dmg}ダメージ！`);
      break;

    case "defend":
      // 守勢：credit -= 30 / HP回復 + 防御バフ
      if (battleState.player.credit < 30) {
        return { success: false, msg: "信用リソースが不足しています（必要: 30）" };
      }
      battleState.player.credit -= 30;
      const heal = Math.floor(battleState.player.maxHp * 0.15);
      battleState.player.hp = Math.min(
        battleState.player.maxHp,
        battleState.player.hp + heal
      );
      battleState.player.status.push({ type: "defense_up", value: 1.3, remaining_turns: 2 });
      addLog(`${battleState.player.name}が守勢！HP+${heal} 防御バフ2ターン`);
      break;

    case "invest":
      // 投資：resource -= 20 / 次ターン攻撃力1.5倍
      if (battleState.player.resource < 20) {
        return { success: false, msg: "リソースが不足しています（必要: 20）" };
      }
      battleState.player.resource -= 20;
      battleState.player.status.push({ type: "attack_up", value: 1.5, remaining_turns: 2 });
      addLog(`${battleState.player.name}が投資！次ターン攻撃力1.5倍`);
      break;
  }
}
```

### Strategy Card Logic

```javascript
// 経営戦略カード処理

const strategyCards = {

  ma: {
    name: "M&A",
    cost: { type: "credit", amount: "all" },   // 保有する信用を全消費
    execute: (state) => {
      // 自社時価総額 > 敵時価総額の場合のみ発動可能
      const canUse = getCard(state.player.cardId).financial.market_cap >
                     getCard(state.enemy.cardId).financial.market_cap;
      if (!canUse) return { success: false, msg: "時価総額が相手を上回っていません" };
      if (state.player.credit <= 0) return { success: false, msg: "信用リソースがありません" };

      const stolen = state.enemy.credit;
      state.enemy.credit  = 0;   // 敵の信用を奪取
      state.player.credit = 0;   // 自分の信用も全消費（BattleLogic仕様: credit全消費）

      // 奪った信用量 × 2.5 の大技発動（市場環境補正あり）
      const envMod  = getEnvModifier("attack", state.marketEnv);
      const megaDmg = Math.floor(Math.floor(stolen * 2.5) * envMod);
      state.enemy.hp = Math.max(0, state.enemy.hp - megaDmg);
      return { success: true, msg: `敵の信用${stolen}を奪取！資本市場独占アタック${megaDmg}ダメージ！` };
    }
  },

  cost_reduction: {
    name: "コスト削減",
    cost: { type: "resource", amount: 20 },
    execute: (state) => {
      // 利益率が高い企業はボーナス（防御バフ強化）
      const margin = getCard(state.player.cardId).financial.operating_margin;
      const defBuff = margin >= 0.20 ? 2.0 : 1.5;
      state.player.status.push({ type: "defense_up",  remaining_turns: 2, value: defBuff });
      state.player.status.push({ type: "attack_down", remaining_turns: 2, value: 0.7 });
      const msg = defBuff === 2.0
        ? "高い利益率が活きた！防御力2.0倍・攻撃力0.7倍（2ターン）"
        : "防御力1.5倍・攻撃力0.7倍（2ターン）";
      return { success: true, msg };
    }
  },

  new_business: {
    name: "新規事業参入",
    cost: { type: "resource", amount: 30 },
    execute: (state) => {
      // 成長率が高いほど成功率UP
      const growth      = getCard(state.player.cardId).financial.revenue_growth;
      const successRate = Math.min(0.9, 0.3 + growth * 0.2);
      const isSuccess   = Math.random() < successRate;

      if (isSuccess) {
        const envMod = getEnvModifier("attack", state.marketEnv);
        const dmg = Math.floor(Math.floor(state.player.attack * 2.0) * envMod);
        state.enemy.hp = Math.max(0, state.enemy.hp - dmg);
        return { success: true, msg: `大成功！${dmg}の大ダメージ！` };
      } else {
        state.player.resource -= 30;
        return { success: false, msg: "失敗...リソースを失った" };
      }
    }
  },

  falsify: {
    name: "粉飾決算",
    cost: { type: "resource", amount: 10 },
    execute: (state) => {
      // 今ターン全パラメーター1.5倍 → 次ターン0.5倍デバフ
      state.player.status.push({ type: "all_up",   remaining_turns: 1, value: 1.5 });
      state.player.status.push({ type: "all_down", remaining_turns: 1, value: 0.5, delay: 1 });
      return { success: true, msg: "全パラメーター1.5倍！次ターンに反動あり" };
    }
  }
};
```

### Market Environment Modifier

```javascript
// 市場環境による補正値

const marketEnvModifiers = {

  interest_rate_up: {
    label: "金利上昇局面",
    // 負債比率が高い企業は毎ターンHP減少
    onTurnStart: (state) => {
      const debtRatio = getCard(state.player.cardId).financial.debt_ratio;
      if (debtRatio > 0.5) {
        const dmg = Math.floor(state.player.maxHp * 0.05);
        state.player.hp -= dmg;
        addLog(`金利上昇の影響！HP-${dmg}`);
      }
    }
  },

  yen_weak: {
    label: "円安局面",
    // 製造業の攻撃力+20%
    attackModifier: (card) => card.industry === "manufacturing" ? 1.2 : 1.0
  },

  recession: {
    label: "不況",
    // 全体の攻撃力-20% / 利益率が低い企業はさらに-10%
    attackModifier: (card) => {
      const base = 0.8;
      return card.financial.operating_margin < 0.1 ? base * 0.9 : base;
    }
  }
};
```

### Enemy AI Logic

```javascript
// CPU（敵）の行動決定

function enemyAI(state) {
  const hpRate    = state.enemy.hp / state.enemy.maxHp;
  const creditRate = state.enemy.credit / Math.max(state.enemy.maxCredit, 1);
  const enemyCard = getCard(state.enemy.cardId);

  // HP30%以下かつ信用30以上 → 守勢
  if (hpRate < 0.3 && state.enemy.credit >= 30) {
    return "defend";
  }

  // 信用80%以上かつM&Aがスキルにある → M&A狙い（時価総額チェック付き）
  if (creditRate >= 0.8 && enemyCard.skills.includes("ma")) {
    const playerCap = getCard(state.player.cardId).financial.market_cap;
    const enemyCap  = enemyCard.financial.market_cap;
    if (enemyCap > playerCap) {
      return "strategy_ma";
    }
  }

  // HP50%以下 → 30%の確率で投資（リソース20以上必要）
  if (hpRate < 0.5 && Math.random() < 0.3 && state.enemy.resource >= 20) {
    return "invest";
  }

  // デフォルト → 攻勢（リソース不足なら守勢にフォールバック）
  if (state.enemy.resource >= 40) {
    return "attack";
  } else if (state.enemy.credit >= 30) {
    return "defend";
  } else {
    // リソースも信用も不足 → パス（ターン終了）
    return "pass";
  }
}
```

### Win / Lose Condition

```javascript
function checkBattleEnd(state) {
  if (state.enemy.hp <= 0) {
    return { ended: true, result: "win" };
  }
  if (state.player.hp <= 0) {
    return { ended: true, result: "lose" };
  }
  if (state.turn > 20) {
    // 20ターン経過で残HPが多い方が勝利・同値はdraw
    if (state.player.hp > state.enemy.hp) {
      return { ended: true, result: "win" };
    } else if (state.player.hp < state.enemy.hp) {
      return { ended: true, result: "lose" };
    } else {
      return { ended: true, result: "draw" };
    }
  }
  return { ended: false };
}
```

---

## PHASE 1: Go API Server

### main.go

```go
package main

import (
    "log"
    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default()

    // CORS設定（フロントエンドからのアクセスを許可）
    r.Use(corsMiddleware())

    // ルーティング（/api/v1 プレフィックス必須）
    v1 := r.Group("/api/v1")
    {
        v1.GET("/cards",          handlers.GetCards)
        v1.GET("/cards/:id",      handlers.GetCard)
        v1.POST("/battle/start",  handlers.StartBattle)
        v1.POST("/battle/action", handlers.BattleAction)
        v1.GET("/battle/:id",     handlers.GetBattle)
        v1.GET("/market-env",     handlers.GetMarketEnv)
    }

    log.Println("Server running on :8080")
    r.Run(":8080")
}
```

### Card Model (models/card.go)

```go
package models

type Card struct {
    ID       string    `json:"id"`
    Name     string    `json:"name"`
    Industry string    `json:"industry"`
    Rarity   string    `json:"rarity"`
    Icon     string    `json:"icon"`
    Params   Params    `json:"params"`
    Financial Financial `json:"financial"`
    Skills   []string  `json:"skills"`
}

type Params struct {
    HP      int `json:"hp"`
    Attack  int `json:"attack"`
    Defense int `json:"defense"`
    Credit  int `json:"credit"`
    Speed   int `json:"speed"`
}

type Financial struct {
    OperatingMargin float64 `json:"operating_margin"`
    EquityRatio     float64 `json:"equity_ratio"`
    RevenueGrowth   float64 `json:"revenue_growth"`
    DebtRatio       float64 `json:"debt_ratio"`
    Employees       int     `json:"employees"`
    MarketCap       float64 `json:"market_cap"`
}
```

---

## PHASE 2: Docker Introduction

Phase1でバトルが面白いと確認できたらDockerを導入する。

### Directory Structure with Docker

```
market-legends/
├── docker-compose.yml
├── frontend/
│   └── Dockerfile
├── backend/
│   └── Dockerfile
└── batch/
    └── Dockerfile
```

### docker-compose.yml

```yaml
version: '3.8'

services:

  frontend:
    build: ./frontend
    ports:
      - "3000:3000"
    volumes:
      - ./frontend:/app
    depends_on:
      - backend

  backend:
    build: ./backend
    ports:
      - "8080:8080"
    environment:
      - FIREBASE_PROJECT_ID=market-legends-dev
      - PORT=8080
    volumes:
      - ./backend:/app

  batch:
    build: ./batch
    environment:
      - JQUANTS_API_KEY=${JQUANTS_API_KEY}
      - FIREBASE_PROJECT_ID=market-legends-dev
    # 毎日1回実行（cron的な使い方）
    profiles: ["batch"]
```

### backend/Dockerfile

```dockerfile
FROM golang:1.22-alpine

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o server .

EXPOSE 8080
CMD ["./server"]
```

### batch/Dockerfile

```dockerfile
FROM python:3.11-slim

WORKDIR /app
COPY requirements.txt .
RUN pip install -r requirements.txt

COPY . .
CMD ["python", "fetch_data.py"]
```

### Docker Commands

```bash
# 全サービス起動
docker-compose up

# バックグラウンドで起動
docker-compose up -d

# バッチだけ実行
docker-compose run batch

# ログ確認
docker-compose logs -f backend

# 停止
docker-compose down
```

---

## PHASE 2: J-Quants API Integration

### Install SDK

```bash
pip install jquants-api-client
```

### batch/fetch_data.py

```python
import jquantsapi
import firebase_admin
from firebase_admin import credentials, firestore
import os

# Firebase初期化
cred = credentials.ApplicationDefault()
firebase_admin.initialize_app(cred)
db = firestore.client()

# J-Quants クライアント初期化
client = jquantsapi.Client(
    mail_address=os.environ["JQUANTS_MAIL"],
    password=os.environ["JQUANTS_PASSWORD"]
)

def fetch_and_update():
    # 全上場企業の財務データを取得
    companies = client.get_listed_info()

    for _, company in companies.iterrows():
        code = company["Code"]

        # 財務データ取得
        fins = client.get_fins_statements(code=code)
        if fins.empty:
            continue

        latest = fins.iloc[-1]

        # パラメーター計算
        params = calc_params(latest)

        # Firestoreに書き込み
        db.collection("cards").document(code).set({
            "name": company["CompanyName"],
            "industry": company["Sector17CodeName"],
            "params": params,
            "financial": {
                "operating_margin": float(latest.get("OperatingProfit", 0)) /
                                    max(float(latest.get("NetSales", 1)), 1),
                "equity_ratio": float(latest.get("Equity", 0)) /
                                max(float(latest.get("TotalAssets", 1)), 1),
            },
            "updated_at": firestore.SERVER_TIMESTAMP
        }, merge=True)

    print(f"Updated {len(companies)} companies")

def calc_params(fins):
    revenue = float(fins.get("NetSales", 0))
    op_profit = float(fins.get("OperatingProfit", 0))
    equity = float(fins.get("Equity", 0))
    total_assets = max(float(fins.get("TotalAssets", 1)), 1)
    revenue_growth = float(fins.get("RevenueGrowth", 0))

    op_margin    = op_profit / max(revenue, 1)
    equity_ratio = equity / total_assets

    return {
        "hp":      max(100, min(2000, int(revenue / 1e9))),
        "attack":  max(100, min(1000, int(op_margin * 1000))),
        "defense": max(100, min(500,  int(equity_ratio * 1000))),
        "credit":  max(50,  min(600,  int(equity_ratio * 400))),
        "speed":   max(50, min(500, int(revenue_growth * 100)))
    }

if __name__ == "__main__":
    fetch_and_update()
```

---

## MILESTONE CHECKLIST

### Phase 1 完了条件
- [ ] GoサーバーがローカルでHTTPレスポンスを返せる
- [ ] FirebaseにカードデータをPythonで投入できる
- [ ] フロントエンドからカードデータを取得して表示できる
- [ ] バトル画面で3択を選んで戦闘が進行する
- [ ] 勝敗が判定されてログに表示される
- [ ] 市場環境カードが3種類動作する
- [ ] 身近な人に見せてフィードバックを得る

### Phase 2 完了条件
- [ ] Dockerで全サービスが一発起動できる
- [ ] J-Quants APIから実際の財務データを取得できる
- [ ] 取得データが毎日Firebaseに自動反映される
- [ ] 20社→全上場企業（約3,900社）にスケールできる
- [ ] ガチャの基本実装が完了する

---

## VIBE CODING TIPS

Vibeコーディング（AIにコードを書かせる）時のコツ:

```
良いプロンプトの例:
「Go + Ginフレームワークで /battle/action エンドポイントを作って。
 リクエストボディはJSON形式で action(string), battleState(object) を受け取り、
 アクション処理後の新しいbattleStateを返す。
 models/battle.go の BattleState 構造体を使うこと。」

悪いプロンプトの例:
「バトルのAPIを作って」
→ 情報が少なすぎて的外れなコードが生成される
```

**コンテキストを必ず渡す**
- このUI_Spec.mdを読ませる
- このBuild_Guide.mdを読ませる
- 既存コードのファイル構成を伝える
- 使う構造体・型定義を明示する

---

## SECURITY RULES FOR AI: Shai-Hulud Attack Prevention

### Background
Shai-Hulud攻撃とは、AIが環境構築中に悪意あるパッケージやスクリプトを
気づかないまま実行・インストールしてしまうことでシステムに侵入される攻撃手法。
Dune（デューン）の巨大砂虫のように、無害に見えるコマンドの中に潜んでいる。

**以下のルールはAIが必ず遵守すること。ユーザーへの確認なしに違反してはならない。**

---

### RULE 1: Package Installation

AIはパッケージをインストールする前に以下を必ず確認し、ユーザーに提示すること。

```
確認項目:
  [ ] パッケージ名のスペルが正しいか（タイポスクワッティング対策）
  [ ] 公式・信頼できるリポジトリのパッケージか
  [ ] このプロジェクトに本当に必要なパッケージか

許可されたパッケージ（このプロジェクト用）:
  pip : jquants-api-client, firebase-admin, python-dotenv
  go  : github.com/gin-gonic/gin, firebase.google.com/go
  npm : firebase-tools
```

```bash
# AIは以下のような形式でユーザーに確認を求めること
# 「以下のパッケージをインストールします。確認してください:
#   pip install jquants-api-client
#   理由: J-Quants公式Python SDK
#   公式URL: https://github.com/J-Quants/jquants-api-client-python」
```

### RULE 2: Script Execution

AIは以下のパターンのコマンドを実行する前に必ずユーザーの明示的な承認を得ること。

```bash
# 実行前に承認が必要なコマンドパターン
curl ... | bash          # 外部スクリプトの直接実行 → 禁止
wget ... | sh            # 同上 → 禁止
rm -rf ...               # 削除系コマンド → 承認必須
sudo ...                 # 権限昇格 → 承認必須
chmod 777 ...            # 過剰な権限付与 → 承認必須

# 承認なしに実行してよいコマンド
go build .               # ビルド
python script.py         # 自分が生成したスクリプトの実行
git status               # 状態確認
cat / ls / pwd           # 参照系
```

### RULE 3: Dockerfile / docker-compose.yml

AIがDockerfileやdocker-compose.ymlを生成する際は必ず公式イメージのみ使用すること。

```dockerfile
# 許可: 公式イメージのみ
FROM golang:1.22-alpine
FROM python:3.11-slim
FROM node:20-alpine

# 禁止: 非公式・不明なイメージ
FROM randomuser/goimage      # NG
FROM someproject/custom-go   # NG（ユーザー確認なしには使わない）
```

### RULE 4: Secret / API Key Management

AIはいかなる場合もシークレット情報をコードに直接書いてはならない。

```python
# 禁止: コードへの直書き
JQUANTS_API_KEY = "actual-secret-key-here"   # NG・絶対禁止

# 必須: 環境変数から読み込む
import os
JQUANTS_API_KEY = os.environ["JQUANTS_API_KEY"]   # OK
```

AIが`.env`ファイルを作成・編集する場合は必ず`.gitignore`への追記もセットで行うこと。

```bash
# AIが.envを作成したら必ずセットで実行する
echo ".env"                          >> .gitignore
echo "firebase-adminsdk-*.json"      >> .gitignore
echo "credentials.json"              >> .gitignore
```

### RULE 5: Pre-Push Check

AIがgit pushを実行する前に必ず以下を確認すること。

```bash
# pushの前にAIが必ず実行するコマンド
git diff --staged   # 変更内容を確認

# 以下が含まれている場合はpushを中止してユーザーに報告する
#   - APIキー・パスワードの文字列
#   - .envファイル
#   - firebase-adminsdk-*.json
#   - credentials.json
#   - 秘密鍵・証明書ファイル
```

### RULE 6: User Reporting

AIは以下の状況が発生した場合、作業を中断してユーザーに報告すること。

```
報告が必要な状況:
  - 上記ルールに違反する可能性があるコマンドが必要になった場合
  - インストールしようとしているパッケージが上記許可リストにない場合
  - 外部URLへのリクエストが必要なスクリプトを実行する場合
  - ファイルの削除・上書きが発生する場合
  - エラーの原因が不明で、対処法が確信できない場合
```

### Summary: AI Must Follow These Rules

```
MUST:
  1. パッケージインストール前にユーザーへ確認・提示する
  2. curl|bash 系は実行禁止・ユーザーに報告する
  3. Dockerイメージは公式のみ使用する
  4. シークレットは環境変数から読み込む（直書き禁止）
  5. .envを作成したら必ず.gitignoreにも追記する
  6. git push前にgit diff --stagedでシークレットがないか確認する
  7. ルール違反の可能性がある場合は作業を中断してユーザーに報告する

MUST NOT:
  - APIキー・パスワードをコードに直書きする
  - 非公式Dockerイメージを使用する
  - ユーザー承認なしにrm -rf・sudo系コマンドを実行する
  - 許可リスト外のパッケージをユーザー確認なしにインストールする
```

---

*Market Legends Prototype Build Guide ver 1.1*
*Related documents: API_Spec.md / BattleLogic_Spec.md / DataModel_Spec.md*
