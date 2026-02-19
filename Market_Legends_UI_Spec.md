# -*- coding: utf-8 -*-
# Market Legends - UI Specification
## MOCKUP Complete Recreation Document ver 1.1（v1.0からの修正版）

---

## CHANGELOG from v1.0

```
[FIX] Sample Card Data の大和フィナンシャルのレアリティを R → SR に修正
[FIX] バトル画面の4 stats に speed を追加
[FIX] Sample Battle State のプレイヤー信用値を修正（M&A後は0）
[ADD] 先制判定の表示に関する記述を追加
[ADD] credit 回復の表示に関する記述を追加
```

---

## DESIGN SYSTEM

### Color Palette

```css
--gold: #FFD700          /* メインアクセント・レアリティSSR */
--gold-dark: #B8860B     /* ゴールドグラデーション下端 */
--navy: #0a0f2e          /* 背景ベース */
--navy-mid: #111836      /* カード・パネル背景 */
--navy-light: #1a2550    /* 軽い強調背景 */
--cyan: #00e5ff          /* プレイヤー側アクセント */
--cyan-dim: #00a8bb      /* シアン暗め */
--red: #ff3860           /* 敵・危険・レイド */
--green: #00e676         /* HP・バフ・良好状態 */
--text: #e8eaf6          /* メインテキスト */
--text-dim: #7986cb      /* サブテキスト・ラベル */
```

### Font Family

```
Title / Logo    : Bebas Neue (Google Fonts)
UI / Numbers    : Orbitron (Google Fonts)
Body / Buttons  : Noto Sans JP (Google Fonts)
```

Google Fonts読み込みタグ:
```html
<link href="https://fonts.googleapis.com/css2?family=Noto+Sans+JP:wght@400;700;900&family=Bebas+Neue&family=Orbitron:wght@400;700;900&display=swap" rel="stylesheet">
```

### Layout Principles

- 背景は常に `--navy` ベース
- カード・パネルは `--navy-mid` + `border: 1px solid rgba(255,255,255,0.07)`
- アクセントラインは上部2pxのグラデーションボーダー
- 角丸は `border-radius: 6px`（大きい要素は8〜12px）
- スクロールバーは細め（4px）・ゴールド系

```css
/* Scrollbar */
::-webkit-scrollbar { width: 4px; height: 4px; }
::-webkit-scrollbar-track { background: transparent; }
::-webkit-scrollbar-thumb { background: rgba(255,215,0,0.3); border-radius: 2px; }
```

### Animation

```css
/* Screen transition */
@keyframes fadeIn {
  from { opacity: 0; transform: translateY(10px); }
  to   { opacity: 1; transform: translateY(0); }
}
.screen.active > * { animation: fadeIn 0.3s ease; }

/* Attention pulse */
@keyframes pulse {
  0%, 100% { opacity: 1; }
  50%       { opacity: 0.6; }
}
/* 適用箇所: イベントバナーの参加ボタン / レイドタイマー */
```

### Gradient Text (Cross-browser)

```css
background: linear-gradient(...);
-webkit-background-clip: text;
-webkit-text-fill-color: transparent;
```

---

## SCREEN FLOW

```
[1] TITLE
    └─ START GAME → [2] HOME
                        ├─ Story   → [4] BATTLE
                        ├─ Raid    → [6] RAID → [4] BATTLE
                        ├─ Gacha   → [5] GACHA
                        └─ Deck    → [3] DECK BUILD
```

---

## SCREEN 1: TITLE

### Purpose
ゲームへの没入感を高めるエントリーポイント。

### Background Effect

```css
/* 2つのradial-gradientと極薄グリッド線の重ね合わせ */
background:
  radial-gradient(ellipse at 30% 50%, rgba(0,229,255,0.08) 0%, transparent 60%),
  radial-gradient(ellipse at 70% 30%, rgba(255,215,0,0.06) 0%, transparent 50%),
  repeating-linear-gradient(0deg, transparent, transparent 60px,
    rgba(255,215,0,0.02) 60px, rgba(255,215,0,0.02) 61px),
  repeating-linear-gradient(90deg, transparent, transparent 60px,
    rgba(0,229,255,0.02) 60px, rgba(0,229,255,0.02) 61px);
```

### Layout Structure

```
[Full screen center flex]
  "CORPORATE BATTLE GAME"   Orbitron 11px / cyan / letter-spacing:8px
  "MARKET LEGENDS"          Bebas Neue 88px / gold gradient / drop-shadow
  "企業で戦え、市場を制せ"   Noto Sans JP 13px / text-dim / letter-spacing:3px
  [START GAME button]       220px / gold gradient bg / navy text
  [データ引き継ぎ button]   220px / transparent / thin border
  "ver 0.1.0 prototype"     bottom-right fixed / opacity 0.2
```

### Title Logo CSS

```css
font-family: 'Bebas Neue', sans-serif;
font-size: 88px;
letter-spacing: 6px;
line-height: 1;
background: linear-gradient(180deg, #fff 0%, var(--gold) 50%, var(--gold-dark) 100%);
-webkit-background-clip: text;
-webkit-text-fill-color: transparent;
filter: drop-shadow(0 0 30px rgba(255,215,0,0.4));
```

### START Button CSS

```css
width: 220px;
padding: 16px;
background: linear-gradient(135deg, var(--gold) 0%, var(--gold-dark) 100%);
color: var(--navy);
font-family: 'Orbitron', sans-serif;
font-size: 13px;
letter-spacing: 2px;
font-weight: 700;
box-shadow: 0 0 20px rgba(255,215,0,0.4);
border-radius: 2px;
/* hover */ transform: translateY(-2px); box-shadow強化;
```

### Navigation
- START GAME → HOME画面

---

## SCREEN 2: HOME

### Purpose
各ゲームモードへのハブ。プレイヤー状態とイベント情報を一覧表示。

### Layout Structure

```
[Header]
  left  : "MARKET LEGENDS" Bebas Neue 28px / gold gradient
  right : resources (💎 1,240 / ⚡ 48/50)

[Player Card]  margin:12px / navy-mid bg / gold border 0.1
  left  : avatar 52px circle / gold border 2px
  right : player name / rank / exp bar

[Event Banner]  margin:12px / red gradient bg / red border 0.4
  left  : label "⚡ RAID EVENT" / title / remaining time
  right : "参加する" badge (pulse animation / red bg)

[Menu Grid 2x2]  gap:10px / padding:12px
  Story / Raid / Gacha / Deck
```

### Player Card CSS

```css
background: var(--navy-mid);
border: 1px solid rgba(255,215,0,0.1);
border-radius: 6px;
padding: 16px;
display: flex; align-items: center; gap: 16px;

/* avatar */
width: 52px; height: 52px;
border-radius: 50%;
background: linear-gradient(135deg, var(--cyan-dim), var(--navy-light));
border: 2px solid var(--gold);

/* exp bar */
height: 4px;
background: linear-gradient(90deg, var(--cyan), var(--gold));
width: 65%;
```

### Event Banner CSS

```css
background: linear-gradient(135deg, rgba(255,56,96,0.2), rgba(255,56,96,0.05));
border: 1px solid rgba(255,56,96,0.4);
border-radius: 6px;
padding: 14px 16px;
```

### Menu Card CSS

```css
/* 共通 */
background: var(--navy-mid);
border: 1px solid rgba(255,255,255,0.07);
border-radius: 8px;
padding: 18px;
/* hover */ border-color: gold; transform: translateY(-2px);

/* 上部アクセントライン (::before height:2px) */
Story : linear-gradient(90deg, cyan, transparent)
Raid  : linear-gradient(90deg, red, transparent)
Gacha : linear-gradient(90deg, gold, transparent)
Deck  : linear-gradient(90deg, green, transparent)

/* NEW badge */
position: absolute; top:10px; right:10px;
background: var(--red); color: white;
font-size: 9px; font-weight: 700;
padding: 2px 6px; border-radius: 10px;
```

### Navigation
- Story → BATTLE画面
- Raid → RAID画面
- Gacha → GACHA画面
- Deck → DECK BUILD画面

---

## SCREEN 3: DECK BUILD

### Purpose
手持ちカードからデッキを組む。コスト制限あり。

### Layout Structure

```
[Page Header]
  [← 戻る button] [DECK BUILD title / Orbitron / gold]

[Deck Slots - horizontal scroll]
  slot x5 (3 filled / 2 empty)

[Cost Meter]
  label / progress bar / current/max value

[Filter Chips - horizontal scroll]
  すべて / 製造業 / IT / 金融 / 小売 / SSR

[Card Grid - 3 columns]
  各カード: icon / name / type+rarity / HP・ATK・DEF・SPD stats
```

### Deck Slot CSS

```css
/* 共通 */
width: 80px; height: 110px;
border-radius: 6px;
flex-shrink: 0;

/* empty */
border: 2px dashed rgba(255,255,255,0.15);
color: var(--text-dim); font-size: 11px;

/* filled */
border: 2px solid rgba(255,215,0,0.4);
background: var(--navy-light);

/* rarity label (top-left) */
SSR: color #ff9800
SR : color var(--cyan)
R  : color var(--green)

/* cost label (bottom-right) */
font-family: Orbitron; font-size: 9px; color: gold;
```

### Cost Meter CSS

```css
/* bar */
height: 6px;
background: linear-gradient(90deg, var(--green), var(--gold));
width: 72%; /* 1880/2600 */
border-radius: 3px;
```

### Filter Chip CSS

```css
/* active */
background: var(--gold); color: var(--navy);
border-color: var(--gold); font-weight: 700;

/* default */
background: transparent; color: var(--text-dim);
border: 1px solid rgba(255,255,255,0.15);
border-radius: 20px; padding: 5px 12px;
```

### Card Item CSS

```css
background: var(--navy-mid);
border: 1px solid rgba(255,255,255,0.07);
border-radius: 8px; padding: 12px 8px;
text-align: center;

/* selected */
border-color: var(--gold);
background: rgba(255,215,0,0.08);

/* stat value */
font-family: Orbitron; color: var(--cyan); font-size: 12px;
```

### Sample Card Data

| name | industry | rarity | HP | ATK | DEF | SPD | icon |
|---|---|---|---|---|---|---|---|
| 東精密工業 | 製造業 | SSR | 820 | 310 | 480 | 180 | 🏭 |
| 蒼天テクノ | IT | SSR | 560 | 620 | 190 | 380 | 💻 |
| 大和フィナンシャル | 金融 | SR | 950 | 280 | 350 | 120 | 🏦 |
| 北海エネルギー | エネルギー | SR | 740 | 390 | 310 | 200 | 🛢️ |
| 東都リテール | 小売 | R | 680 | 220 | 280 | 150 | 🏪 |
| 北陸製薬 | 医薬品 | R | 590 | 340 | 420 | 90 | 💊 |

**Note:** Phase1のサンプルデータは手動設定値。financial値からの自動計算値とは一致しない場合がある。

---

## SCREEN 4: BATTLE

### Purpose
ターン制バトルのメイン操作画面。3択選択＋経営戦略カード。

### Layout Structure

```
[Battle Header]
  [← 退却] [TURN 3 / Orbitron / gold] [market env badge]
  [先攻表示: "⚡ FIRST" badge on the faster combatant]

[Enemy Combatant card]
  icon / name / type / HP bar (red) / 5 stats (ATK/DEF/CRD/RES/SPD)

[Player Combatant card]
  icon / name / type / HP bar (green→cyan) / 5 stats (ATK/DEF/CRD/RES/SPD)

[Battle Log]
  left gold border / dark bg / latest action text

[Action Panel]
  3-choice buttons (攻勢・守勢・投資)
  strategy cards (horizontal scroll) ※カードのskillsに応じて表示
```

### Market Environment Badge CSS

```css
background: rgba(255,56,96,0.15);
border: 1px solid rgba(255,56,96,0.3);
color: var(--red); font-weight: 700;
padding: 5px 10px; border-radius: 4px; font-size: 11px;
```

### Initiative Badge CSS

```css
/* 先攻側のCombatant cardに表示 */
background: rgba(255,215,0,0.2);
border: 1px solid rgba(255,215,0,0.4);
color: var(--gold); font-weight: 700;
padding: 2px 8px; border-radius: 3px; font-size: 9px;
font-family: 'Orbitron', sans-serif;
```

### Combatant Card CSS

```css
/* enemy */
border: 1px solid rgba(255,56,96,0.3);

/* player */
border: 1px solid rgba(0,229,255,0.3);

/* HP bar enemy  */ width:28% / linear-gradient(90deg, red, #ff6b6b)
/* HP bar player */ width:85% / linear-gradient(90deg, green, cyan)

/* stat: 信用0    */ color: var(--red)
/* stat: 信用あり */ color: var(--gold)
/* stat: 状態     */ color: var(--cyan)
```

### Action Button CSS

| button | bg | border | icon |
|---|---|---|---|
| 攻勢 (attack) | rgba(255,56,96,0.1) | rgba(255,56,96,0.5) | ⚔️ |
| 守勢 (defend) | rgba(0,229,255,0.1) | rgba(0,229,255,0.5) | 🛡️ |
| 投資 (invest) | rgba(255,215,0,0.1) | rgba(255,215,0,0.5) | 📈 |

```css
padding: 14px 8px; border-radius: 6px; text-align: center;
/* hover */ transform: translateY(-2px);

/* disabled (リソース/信用不足時) */
opacity: 0.4; pointer-events: none;
```

### Strategy Card CSS

```css
width: 90px; flex-shrink: 0;
background: var(--navy-light);
border: 1px solid rgba(255,255,255,0.1);
border-radius: 6px; padding: 8px; text-align: center;
/* hover */ border-color: var(--gold);

/* カードのskillsに含まれる戦略のみ表示する */
/* 例: skills=["new_business","ma"] → M&Aと新規事業のみ表示 */
🤝 M&A / ✂️ コスト削減 / 🏗️ 新規事業 / 📊 粉飾決算

/* disabled (コスト不足・条件未達時) */
opacity: 0.4; pointer-events: none;
```

### Battle Log CSS

```css
border-left: 3px solid var(--gold);
background: rgba(0,0,0,0.4);
border-radius: 6px; padding: 10px 14px;
font-size: 12px; line-height: 1.6;
min-height: 60px;

/* text colors */
.highlight : color gold / font-weight 700   /* 企業名・数値 */
.dmg       : color var(--red)               /* ダメージ */
.buff      : color var(--green)             /* バフ */
.recovery  : color var(--cyan)              /* 回復・信用回復 */
```

### Sample Battle State (TURN 3)

```
enemy  : 大和フィナンシャル HP 410/950        / 信用 580 / SPD 120
player : 蒼天テクノロジー   HP 414/560        / 信用 140 / SPD 380 [⚡ FIRST]
log    : 蒼天テクノロジーが攻勢！270ダメージ！
         → ターン開始: 金利上昇の影響！HP-28 / 信用+14回復(max_credit 140の10%)
```

---

## SCREEN 5: GACHA

### Purpose
企業カードを排出するガチャ操作画面。

### Layout Structure

```
[Page Header]
  [← 戻る] [GACHA / Orbitron / gold]

[Pickup Banner]
  "PICKUP SSR" label / featured icon 72px / card name / description

[Rate Display]
  SSR 3% / SR 17% / R以下 80%

[Pity Counter]
  次のSSR確定まで XX 回

[Gacha Buttons]
  single (💎 150) / 10-pull (💎 1,350)
```

### Pickup Banner CSS

```css
background: linear-gradient(135deg, rgba(255,215,0,0.15), rgba(0,229,255,0.1));
border: 1px solid rgba(255,215,0,0.3);
border-radius: 12px; padding: 24px;

/* inner stripe pattern */
background also: repeating-linear-gradient(
  45deg, transparent, transparent 10px,
  rgba(255,215,0,0.03) 10px, rgba(255,215,0,0.03) 20px
);
```

### Rate Color

```
SSR : #ff9800 (orange)
SR  : var(--cyan)
R   : var(--green)
```

### Gacha Button CSS

```css
/* single */
background: var(--navy-light);
border: 1px solid rgba(255,255,255,0.15);
color: var(--text);

/* 10-pull */
background: linear-gradient(135deg, var(--gold), var(--gold-dark));
color: var(--navy);
box-shadow: 0 0 20px rgba(255,215,0,0.3);

/* both */
font-family: Orbitron; font-size: 13px; letter-spacing: 1px;
padding: 16px; border-radius: 6px; font-weight: 700;
display: flex; justify-content: space-between; align-items: center;
/* hover */ transform: translateY(-2px);
```

---

## SCREEN 6: RAID

### Purpose
非同期協力レイドの状況確認と参加操作。

### Layout Structure

```
[Page Header]
  [← 戻る] [RAID BATTLE / Orbitron / red]

[Boss Banner]
  "⚔️ INDUSTRY GIANT" label / boss icon 64px / name / type / HP bar

[Timer]
  left: label / right: countdown Orbitron large (red / pulse)

[Ranking TOP5]
  rank / avatar / name / damage
  自分の行はcyanハイライト

[Remaining Attacks]
  本日 2/3 回

[Attack Button]
  red gradient / glow / hover lift
```

### Boss Banner CSS

```css
background: linear-gradient(135deg, rgba(255,56,96,0.2), rgba(139,0,0,0.3));
border: 1px solid rgba(255,56,96,0.4);
border-radius: 10px; padding: 20px; text-align: center;

/* HP bar */
height: 12px; width: 42%;
background: linear-gradient(90deg, var(--red), #ff6b6b);
border-radius: 6px;
```

### Ranking Row CSS

```css
/* 共通 */
display: flex; align-items: center; gap: 10px;
padding: 10px 14px;
border-bottom: 1px solid rgba(255,255,255,0.03);

/* 自分の行 */
background: rgba(255,215,0,0.08);

/* rank number colors */
1st : var(--gold)
2nd : #aaa
3rd : #cd7f32
4th+: var(--text-dim)

/* damage value */
font-family: Orbitron; color: var(--red); font-weight: 700;
```

### Attack Button CSS

```css
width: calc(100% - 24px);
margin: 0 12px 16px;
padding: 18px;
background: linear-gradient(135deg, var(--red), #c62828);
color: white;
font-family: Orbitron; font-size: 15px;
letter-spacing: 2px; font-weight: 700;
border: none; border-radius: 8px;
box-shadow: 0 0 20px rgba(255,56,96,0.4);
/* hover */ transform: translateY(-2px); shadow強化;
```

### Navigation
- バトルに参加する → BATTLE画面

---

## DEV NAV BAR (mockup only)

実際のゲームには存在しない開発用ナビゲーションバー。

```css
background: rgba(10,15,46,0.95);
border-bottom: 1px solid rgba(255,215,0,0.2);
padding: 12px 16px;

/* button active */
background: var(--gold); color: var(--navy);
border-color: var(--gold); font-weight: 700;

/* button default */
background: transparent; color: var(--text-dim);
border: 1px solid rgba(255,215,0,0.3);
border-radius: 3px; font-size: 11px;
```

---

## FUTURE SCREENS

| screen | priority | description |
|---|---|---|
| Card Detail | high | 企業カードの財務詳細・解説表示 |
| Battle Result | high | 勝敗・獲得報酬・経験値表示 |
| Gacha Result | high | 排出カードのアニメーション演出 |
| Story Map | medium | 章・ステージ選択画面 |
| Encyclopedia | medium | 収集済み企業カード一覧 |
| Profile | low | プレイヤー情報・称号・実績 |
| Settings | low | 音量・通知・データ管理 |

---

*Market Legends UI Specification ver 1.1*
*This document corresponds to market_legends_mockup.html*
