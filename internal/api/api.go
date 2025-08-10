package api

import (
	"net/http"
	"robo-advisor/internal/database"
	"robo-advisor/internal/models"
	"robo-advisor/internal/pricefetcher"
	"robo-advisor/internal/rebalancer"
	"robo-advisor/internal/scheduler"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Server struct {
	db         *database.DB
	fetcher    *pricefetcher.PriceFetcher
	rebalancer *rebalancer.Rebalancer
}

func StartServer(db *database.DB) {
	fetcher := pricefetcher.New()
	rebalancerEngine := rebalancer.New(db, fetcher)

	// Set scheduler components
	scheduler.SetComponents(db, fetcher, rebalancerEngine)

	server := &Server{
		db:         db,
		fetcher:    fetcher,
		rebalancer: rebalancerEngine,
	}

	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Routes
	api := e.Group("/api/v1")
	
	// Portfolio routes
	api.GET("/portfolio", server.getPortfolio)
	api.GET("/portfolio/summary", server.getPortfolioSummary)
	
	// Asset routes
	api.GET("/assets", server.getAssets)
	api.POST("/assets", server.addAsset)
	api.PUT("/assets/:ticker", server.updateAsset)
	api.DELETE("/assets/:ticker", server.deleteAsset)
	
	// Price routes
	api.GET("/prices/:ticker", server.getPrice)
	api.POST("/prices/update", server.updateAllPrices)
	
	// Rebalancing routes
	api.POST("/rebalance/calculate", server.calculateRebalance)
	api.POST("/rebalance/execute", server.executeRebalance)
	
	// Trade routes
	api.GET("/trades", server.getTrades)
	
	// Performance routes
	api.GET("/performance/snapshots", server.getPerformanceSnapshots)

	e.Logger.Fatal(e.Start(":8080"))
}

func (s *Server) getPortfolio(c echo.Context) error {
	assets, err := s.db.GetAssets()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, assets)
}

func (s *Server) getPortfolioSummary(c echo.Context) error {
	summary, err := s.rebalancer.GetPortfolioSummary()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, summary)
}

func (s *Server) getAssets(c echo.Context) error {
	assets, err := s.db.GetAssets()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, assets)
}

func (s *Server) addAsset(c echo.Context) error {
	var asset models.Asset
	if err := c.Bind(&asset); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if asset.Ticker == "" || asset.TargetPercent <= 0 || asset.TargetPercent > 100 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid asset data"})
	}

	if err := s.db.AddAsset(asset); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, asset)
}

func (s *Server) updateAsset(c echo.Context) error {
	ticker := c.Param("ticker")
	
	var asset models.Asset
	if err := c.Bind(&asset); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	asset.Ticker = ticker
	if err := s.db.AddAsset(asset); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, asset)
}

func (s *Server) deleteAsset(c echo.Context) error {
	// ticker := c.Param("ticker")
	// Implementation would require a delete method in database
	return c.JSON(http.StatusNotImplemented, map[string]string{"error": "Not implemented"})
}

func (s *Server) getPrice(c echo.Context) error {
	ticker := c.Param("ticker")
	
	priceData, err := s.fetcher.GetPrice(ticker)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, priceData)
}

func (s *Server) updateAllPrices(c echo.Context) error {
	assets, err := s.db.GetAssets()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	for _, asset := range assets {
		priceData, err := s.fetcher.GetPrice(asset.Ticker)
		if err != nil {
			continue
		}
		s.db.UpdateAssetPrice(asset.Ticker, priceData.Price)
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "Prices updated"})
}

func (s *Server) calculateRebalance(c echo.Context) error {
	cashStr := c.QueryParam("cash")
	cash := 10000.0 // default
	
	if cashStr != "" {
		if parsed, err := strconv.ParseFloat(cashStr, 64); err == nil {
			cash = parsed
		}
	}

	actions, err := s.rebalancer.CalculateRebalance(cash)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, actions)
}

func (s *Server) executeRebalance(c echo.Context) error {
	cashStr := c.QueryParam("cash")
	cash := 10000.0 // default
	
	if cashStr != "" {
		if parsed, err := strconv.ParseFloat(cashStr, 64); err == nil {
			cash = parsed
		}
	}

	actions, err := s.rebalancer.CalculateRebalance(cash)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	if err := s.rebalancer.ExecuteRebalance(actions); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":  "Rebalancing completed",
		"actions": actions,
	})
}

func (s *Server) getTrades(c echo.Context) error {
	trades, err := s.db.GetTrades()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, trades)
}

func (s *Server) getPerformanceSnapshots(c echo.Context) error {
	snapshots, err := s.db.GetPortfolioSnapshots()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, snapshots)
}