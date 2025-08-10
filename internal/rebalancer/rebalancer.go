package rebalancer

import (
	"math"
	"robo-advisor/internal/database"
	"robo-advisor/internal/models"
	"robo-advisor/internal/pricefetcher"
	"time"
)

type Rebalancer struct {
	db     *database.DB
	fetcher *pricefetcher.PriceFetcher
}

type RebalanceAction struct {
	Ticker     string
	Action     string  // BUY or SELL
	Shares     float64
	TargetShares float64
	CurrentShares float64
	Price      float64
	Amount     float64
}

func New(db *database.DB, fetcher *pricefetcher.PriceFetcher) *Rebalancer {
	return &Rebalancer{
		db:      db,
		fetcher: fetcher,
	}
}

func (r *Rebalancer) CalculateRebalance(totalCash float64) ([]RebalanceAction, error) {
	assets, err := r.db.GetAssets()
	if err != nil {
		return nil, err
	}

	if len(assets) == 0 {
		return []RebalanceAction{}, nil
	}

	// Update current prices
	for i := range assets {
		priceData, err := r.fetcher.GetPrice(assets[i].Ticker)
		if err != nil {
			continue
		}
		assets[i].CurrentPrice = priceData.Price
		r.db.UpdateAssetPrice(assets[i].Ticker, priceData.Price)
	}

	// Calculate current portfolio value
	currentValue := totalCash
	for _, asset := range assets {
		currentValue += asset.Shares * asset.CurrentPrice
	}

	var actions []RebalanceAction

	for _, asset := range assets {
		if asset.CurrentPrice <= 0 {
			continue
		}

		targetValue := currentValue * asset.TargetPercent / 100.0
		targetShares := targetValue / asset.CurrentPrice
		currentShares := asset.Shares

		shareDiff := targetShares - currentShares
		
		// Only rebalance if difference is significant (>1% of target or >$100)
		if math.Abs(shareDiff*asset.CurrentPrice) < math.Max(targetValue*0.01, 100) {
			continue
		}

		action := RebalanceAction{
			Ticker:        asset.Ticker,
			TargetShares:  targetShares,
			CurrentShares: currentShares,
			Price:         asset.CurrentPrice,
		}

		if shareDiff > 0 {
			action.Action = "BUY"
			action.Shares = shareDiff
			action.Amount = shareDiff * asset.CurrentPrice
		} else {
			action.Action = "SELL"
			action.Shares = math.Abs(shareDiff)
			action.Amount = math.Abs(shareDiff) * asset.CurrentPrice
		}

		actions = append(actions, action)
	}

	return actions, nil
}

func (r *Rebalancer) ExecuteRebalance(actions []RebalanceAction) error {
	for _, action := range actions {
		// Record the trade
		trade := models.Trade{
			Ticker:    action.Ticker,
			Action:    action.Action,
			Shares:    action.Shares,
			Price:     action.Price,
			Amount:    action.Amount,
			Timestamp: time.Now(),
			Type:      "REBALANCE",
		}

		if err := r.db.RecordTrade(trade); err != nil {
			return err
		}

		// Update asset shares
		newShares := action.TargetShares
		if err := r.db.UpdateAssetShares(action.Ticker, newShares); err != nil {
			return err
		}
	}

	return nil
}

func (r *Rebalancer) GetPortfolioSummary() (models.PortfolioSnapshot, error) {
	assets, err := r.db.GetAssets()
	if err != nil {
		return models.PortfolioSnapshot{}, err
	}

	var totalValue float64
	cashBalance := 10000.0 // Default starting cash

	// Calculate total invested amount from trades
	trades, _ := r.db.GetTrades()
	for _, trade := range trades {
		if trade.Action == "BUY" {
			cashBalance -= trade.Amount
		} else {
			cashBalance += trade.Amount
		}
	}

	// Calculate current portfolio value
	for _, asset := range assets {
		totalValue += asset.Shares * asset.CurrentPrice
	}

	totalValue += cashBalance

	// Simple P&L calculation (assuming started with 10000)
	totalGainLoss := totalValue - 10000.0

	return models.PortfolioSnapshot{
		TotalValue:    totalValue,
		CashBalance:   cashBalance,
		TotalGainLoss: totalGainLoss,
		Timestamp:     time.Now(),
	}, nil
}