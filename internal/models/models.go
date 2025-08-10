package models

import "time"

type Asset struct {
	ID           int     `json:"id" db:"id"`
	Ticker       string  `json:"ticker" db:"ticker"`
	TargetPercent float64 `json:"target_percent" db:"target_percent"`
	CurrentPrice float64 `json:"current_price" db:"current_price"`
	Shares       float64 `json:"shares" db:"shares"`
	LastUpdated  time.Time `json:"last_updated" db:"last_updated"`
}

type Trade struct {
	ID          int       `json:"id" db:"id"`
	Ticker      string    `json:"ticker" db:"ticker"`
	Action      string    `json:"action" db:"action"` // BUY or SELL
	Shares      float64   `json:"shares" db:"shares"`
	Price       float64   `json:"price" db:"price"`
	Amount      float64   `json:"amount" db:"amount"`
	Timestamp   time.Time `json:"timestamp" db:"timestamp"`
	Type        string    `json:"type" db:"type"` // REBALANCE, MANUAL
}

type PortfolioSnapshot struct {
	ID              int       `json:"id" db:"id"`
	TotalValue      float64   `json:"total_value" db:"total_value"`
	CashBalance     float64   `json:"cash_balance" db:"cash_balance"`
	TotalGainLoss   float64   `json:"total_gain_loss" db:"total_gain_loss"`
	Timestamp       time.Time `json:"timestamp" db:"timestamp"`
}

type PriceData struct {
	Ticker    string    `json:"ticker"`
	Price     float64   `json:"price"`
	Timestamp time.Time `json:"timestamp"`
}