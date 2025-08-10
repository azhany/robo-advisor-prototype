package scheduler

import (
	"log"
	"robo-advisor/internal/database"
	"robo-advisor/internal/pricefetcher"
	"robo-advisor/internal/rebalancer"

	"github.com/robfig/cron/v3"
)

var (
	db         *database.DB
	fetcher    *pricefetcher.PriceFetcher
	rebalanceEngine *rebalancer.Rebalancer
)

func Start() {
	// Initialize components (will be set by main)
	fetcher = pricefetcher.New()
	
	c := cron.New()

	// Update prices every 5 minutes during market hours
	c.AddFunc("*/5 9-16 * * 1-5", updatePrices)

	// Auto-rebalance daily at 4 PM EST on weekdays
	c.AddFunc("0 16 * * 1-5", autoRebalance)

	// Save portfolio snapshot daily at market close
	c.AddFunc("5 16 * * 1-5", saveSnapshot)

	c.Start()
	log.Println("Scheduler started")
}

func SetComponents(database *database.DB, priceFetcher *pricefetcher.PriceFetcher, rebalancer *rebalancer.Rebalancer) {
	db = database
	fetcher = priceFetcher
	rebalanceEngine = rebalancer
}

func updatePrices() {
	if db == nil || fetcher == nil {
		return
	}

	log.Println("Updating asset prices...")
	assets, err := db.GetAssets()
	if err != nil {
		log.Printf("Error getting assets: %v", err)
		return
	}

	for _, asset := range assets {
		priceData, err := fetcher.GetPrice(asset.Ticker)
		if err != nil {
			log.Printf("Error getting price for %s: %v", asset.Ticker, err)
			continue
		}

		if err := db.UpdateAssetPrice(asset.Ticker, priceData.Price); err != nil {
			log.Printf("Error updating price for %s: %v", asset.Ticker, err)
		}
	}
	log.Println("Price update completed")
}

func autoRebalance() {
	if rebalanceEngine == nil {
		return
	}

	log.Println("Starting automatic rebalancing...")
	
	// Get current cash balance (simplified - assume $10k available)
	actions, err := rebalanceEngine.CalculateRebalance(10000)
	if err != nil {
		log.Printf("Error calculating rebalance: %v", err)
		return
	}

	if len(actions) == 0 {
		log.Println("No rebalancing needed")
		return
	}

	if err := rebalanceEngine.ExecuteRebalance(actions); err != nil {
		log.Printf("Error executing rebalance: %v", err)
		return
	}

	log.Printf("Rebalancing completed with %d actions", len(actions))
}

func saveSnapshot() {
	if rebalanceEngine == nil || db == nil {
		return
	}

	log.Println("Saving portfolio snapshot...")
	
	summary, err := rebalanceEngine.GetPortfolioSummary()
	if err != nil {
		log.Printf("Error getting portfolio summary: %v", err)
		return
	}

	if err := db.SavePortfolioSnapshot(summary); err != nil {
		log.Printf("Error saving snapshot: %v", err)
		return
	}

	log.Printf("Portfolio snapshot saved: $%.2f total value", summary.TotalValue)
}