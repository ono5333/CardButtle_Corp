package models

type StatusEffect struct {
	Type           string  `json:"type"`
	Value          float64 `json:"value"`
RemainingTurns int     `json:"remaining_turns"`
	Delay          int     `json:"delay,omitempty"`
}

type Combatant struct {
	CardID      string         `json:"card_id"`
	Name        string         `json:"name"`
	Icon        string         `json:"icon"`
	HP          int            `json:"hp"`
	MaxHP       int            `json:"max_hp"`
	Attack      int            `json:"attack"`
	Defense     int            `json:"defense"`
	Credit      int            `json:"credit"`
	MaxCredit   int            `json:"max_credit"`
	Resource    int            `json:"resource"`
	MaxResource int            `json:"max_resource"`
	Speed       int            `json:"speed"`
	Status      []StatusEffect `json:"status"`
}

type BattleResult struct {
	Winner string `json:"winner"`
	Reason string `json:"reason"`
}

type BattleSession struct {
	BattleID    string      `json:"battle_id"`
	Turn        int         `json:"turn"`
	Status      string      `json:"status"`
	Initiative  string      `json:"initiative"`
	MarketEnvID string      `json:"market_env_id"`
	Player      Combatant   `json:"player"`
	Enemy       Combatant   `json:"enemy"`
	Log         []string    `json:"log"`
	Result      *BattleResult `json:"result,omitempty"`
}
