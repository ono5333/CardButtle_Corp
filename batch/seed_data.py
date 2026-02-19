import json
from pathlib import Path


def clamp(v, lo, hi):
    return max(lo, min(hi, v))


def calc_params(fins):
    revenue = float(fins.get("NetSales", 0))
    op_profit = float(fins.get("OperatingProfit", 0))
    equity = float(fins.get("Equity", 0))
    total_assets = max(float(fins.get("TotalAssets", 1)), 1)
    revenue_growth = float(fins.get("RevenueGrowth", 0))

    operating_margin = op_profit / max(revenue, 1)
    equity_ratio = equity / total_assets

    return {
        "hp": clamp(int(revenue / 1_000_000_000), 100, 2000),
        "attack": clamp(int(operating_margin * 1000), 100, 1000),
        "defense": clamp(int(equity_ratio * 1000), 100, 500),
        "credit": clamp(int(equity_ratio * 400), 50, 600),
        "speed": clamp(int(revenue_growth * 100), 50, 500),
    }


def main():
    out = Path(__file__).resolve().parents[1] / "data" / "cards_seed.json"
    if out.exists():
        print(f"seed exists: {out}")
        return
    out.write_text(json.dumps([], ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"created: {out}")


if __name__ == "__main__":
    main()
