package database

import (
	"database/sql"
	"robo-advisor/internal/models"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn *sql.DB
}

func Init(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	db := &DB{conn: conn}
	if err := db.createTables(); err != nil {
		return nil, err
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS assets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ticker TEXT UNIQUE NOT NULL,
			target_percent REAL NOT NULL,
			current_price REAL DEFAULT 0,
			shares REAL DEFAULT 0,
			last_updated DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS trades (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ticker TEXT NOT NULL,
			action TEXT NOT NULL,
			shares REAL NOT NULL,
			price REAL NOT NULL,
			amount REAL NOT NULL,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
			type TEXT DEFAULT 'MANUAL'
		)`,
		`CREATE TABLE IF NOT EXISTS portfolio_snapshots (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			total_value REAL NOT NULL,
			cash_balance REAL DEFAULT 10000,
			total_gain_loss REAL DEFAULT 0,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, query := range queries {
		if _, err := db.conn.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func (db *DB) GetAssets() ([]models.Asset, error) {
	rows, err := db.conn.Query("SELECT id, ticker, target_percent, current_price, shares, last_updated FROM assets")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []models.Asset
	for rows.Next() {
		var asset models.Asset
		err := rows.Scan(&asset.ID, &asset.Ticker, &asset.TargetPercent, &asset.CurrentPrice, &asset.Shares, &asset.LastUpdated)
		if err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}

	return assets, nil
}

func (db *DB) AddAsset(asset models.Asset) error {
	query := "INSERT OR REPLACE INTO assets (ticker, target_percent, current_price, shares) VALUES (?, ?, ?, ?)"
	_, err := db.conn.Exec(query, asset.Ticker, asset.TargetPercent, asset.CurrentPrice, asset.Shares)
	return err
}

func (db *DB) UpdateAssetPrice(ticker string, price float64) error {
	query := "UPDATE assets SET current_price = ?, last_updated = ? WHERE ticker = ?"
	_, err := db.conn.Exec(query, price, time.Now(), ticker)
	return err
}

func (db *DB) UpdateAssetShares(ticker string, shares float64) error {
	query := "UPDATE assets SET shares = ? WHERE ticker = ?"
	_, err := db.conn.Exec(query, shares, ticker)
	return err
}

func (db *DB) RecordTrade(trade models.Trade) error {
	query := "INSERT INTO trades (ticker, action, shares, price, amount, type) VALUES (?, ?, ?, ?, ?, ?)"
	_, err := db.conn.Exec(query, trade.Ticker, trade.Action, trade.Shares, trade.Price, trade.Amount, trade.Type)
	return err
}

func (db *DB) GetTrades() ([]models.Trade, error) {
	rows, err := db.conn.Query("SELECT id, ticker, action, shares, price, amount, timestamp, type FROM trades ORDER BY timestamp DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trades []models.Trade
	for rows.Next() {
		var trade models.Trade
		err := rows.Scan(&trade.ID, &trade.Ticker, &trade.Action, &trade.Shares, &trade.Price, &trade.Amount, &trade.Timestamp, &trade.Type)
		if err != nil {
			return nil, err
		}
		trades = append(trades, trade)
	}

	return trades, nil
}

func (db *DB) SavePortfolioSnapshot(snapshot models.PortfolioSnapshot) error {
	query := "INSERT INTO portfolio_snapshots (total_value, cash_balance, total_gain_loss) VALUES (?, ?, ?)"
	_, err := db.conn.Exec(query, snapshot.TotalValue, snapshot.CashBalance, snapshot.TotalGainLoss)
	return err
}

func (db *DB) GetPortfolioSnapshots() ([]models.PortfolioSnapshot, error) {
	rows, err := db.conn.Query("SELECT id, total_value, cash_balance, total_gain_loss, timestamp FROM portfolio_snapshots ORDER BY timestamp DESC LIMIT 100")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var snapshots []models.PortfolioSnapshot
	for rows.Next() {
		var snapshot models.PortfolioSnapshot
		err := rows.Scan(&snapshot.ID, &snapshot.TotalValue, &snapshot.CashBalance, &snapshot.TotalGainLoss, &snapshot.Timestamp)
		if err != nil {
			return nil, err
		}
		snapshots = append(snapshots, snapshot)
	}

	return snapshots, nil
}