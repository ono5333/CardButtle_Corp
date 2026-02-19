package models

type Card struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Industry    string    `json:"industry"`
	Rarity      string    `json:"rarity"`
	Icon        string    `json:"icon"`
	Description string    `json:"description,omitempty"`
	Params      Params    `json:"params"`
	Financial   Financial `json:"financial"`
	Skills      []string  `json:"skills"`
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
