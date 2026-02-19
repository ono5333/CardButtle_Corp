package handlers

import (
	"fmt"
	"slices"
	"sync"
	"time"

	"marketlegends/models"
)

var (
	cardsMu sync.RWMutex
	cards   = map[string]models.Card{
		"6954": {
			ID:       "6954",
			Name:     "Toseimitsu",
			Industry: "manufacturing",
			Rarity:   "SSR",
			Icon:     "🏭",
			Params:   models.Params{HP: 820, Attack: 310, Defense: 480, Credit: 290, Speed: 180},
			Financial: models.Financial{
				OperatingMargin: 0.28, EquityRatio: 0.85, RevenueGrowth: 0.06, DebtRatio: 0.15, Employees: 8200, MarketCap: 850,
			},
			Skills: []string{"cost_reduction", "new_business"},
		},
		"9984": {
			ID:       "9984",
			Name:     "Soten Tech",
			Industry: "it",
			Rarity:   "SSR",
			Icon:     "💻",
			Params:   models.Params{HP: 560, Attack: 620, Defense: 190, Credit: 140, Speed: 380},
			Financial: models.Financial{
				OperatingMargin: 0.18, EquityRatio: 0.28, RevenueGrowth: 3.4, DebtRatio: 0.72, Employees: 1200, MarketCap: 620,
			},
			Skills: []string{"new_business", "ma"},
		},
		"7203": {
			ID:       "7203",
			Name:     "Yamato Financial",
			Industry: "finance",
			Rarity:   "SR",
			Icon:     "🏦",
			Params:   models.Params{HP: 950, Attack: 280, Defense: 350, Credit: 580, Speed: 120},
			Financial: models.Financial{
				OperatingMargin: 0.09, EquityRatio: 0.32, RevenueGrowth: 0.02, DebtRatio: 0.62, Employees: 5000, MarketCap: 540,
			},
			Skills: []string{"ma", "cost_reduction"},
		},
	}

	battlesMu sync.RWMutex
	battles   = map[string]models.BattleSession{}
)

func availableStrategies(card models.Card, self models.Combatant, enemy models.Combatant) []string {
	out := make([]string, 0, len(card.Skills))
	for _, s := range card.Skills {
		switch s {
		case "ma":
			if self.Credit > 0 {
				if card.Financial.MarketCap > cards[enemy.CardID].Financial.MarketCap {
					out = append(out, s)
				}
			}
		default:
			out = append(out, s)
		}
	}
	return out
}

func hasSkill(card models.Card, strategy string) bool {
	return slices.Contains(card.Skills, strategy)
}

func newBattleID() string {
	return fmt.Sprintf("battle_%d", time.Now().UnixNano())
}
