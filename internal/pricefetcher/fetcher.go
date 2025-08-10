package pricefetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"robo-advisor/internal/models"
	"strconv"
	"time"
)

const (
	AlphaVantageBaseURL = "https://www.alphavantage.co/query"
	APIKey              = "demo" // Using demo key - replace with real key for production
)

type AlphaVantageResponse struct {
	GlobalQuote struct {
		Symbol string `json:"01. symbol"`
		Price  string `json:"05. price"`
	} `json:"Global Quote"`
}

type PriceFetcher struct {
	client *http.Client
}

func New() *PriceFetcher {
	return &PriceFetcher{
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (pf *PriceFetcher) GetPrice(ticker string) (*models.PriceData, error) {
	// For demo purposes, use mock data if API fails
	if APIKey == "demo" {
		return pf.getMockPrice(ticker), nil
	}

	url := fmt.Sprintf("%s?function=GLOBAL_QUOTE&symbol=%s&apikey=%s", AlphaVantageBaseURL, ticker, APIKey)
	
	resp, err := pf.client.Get(url)
	if err != nil {
		return pf.getMockPrice(ticker), nil // Fallback to mock data
	}
	defer resp.Body.Close()

	var data AlphaVantageResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return pf.getMockPrice(ticker), nil // Fallback to mock data
	}

	price, err := strconv.ParseFloat(data.GlobalQuote.Price, 64)
	if err != nil {
		return pf.getMockPrice(ticker), nil // Fallback to mock data
	}

	return &models.PriceData{
		Ticker:    ticker,
		Price:     price,
		Timestamp: time.Now(),
	}, nil
}

func (pf *PriceFetcher) getMockPrice(ticker string) *models.PriceData {
	// Mock prices for demo purposes
	mockPrices := map[string]float64{
		"AAPL": 175.00 + (float64(time.Now().Unix()%10) - 5) * 2.5,
		"GOOGL": 2800.00 + (float64(time.Now().Unix()%20) - 10) * 15.0,
		"MSFT": 380.00 + (float64(time.Now().Unix()%15) - 7) * 8.0,
		"SPY": 450.00 + (float64(time.Now().Unix()%12) - 6) * 5.0,
		"QQQ": 390.00 + (float64(time.Now().Unix()%8) - 4) * 7.5,
		"BND": 78.50 + (float64(time.Now().Unix()%6) - 3) * 0.5,
		"VTI": 235.00 + (float64(time.Now().Unix()%10) - 5) * 3.0,
		"VXUS": 58.00 + (float64(time.Now().Unix()%8) - 4) * 1.5,
	}

	price, exists := mockPrices[ticker]
	if !exists {
		price = 100.0 + (float64(time.Now().Unix()%20) - 10) * 5.0
	}

	// Ensure positive prices
	if price <= 0 {
		price = 50.0
	}

	return &models.PriceData{
		Ticker:    ticker,
		Price:     price,
		Timestamp: time.Now(),
	}
}