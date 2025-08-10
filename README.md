# Robo-Advisor Wealth Management Prototype

A Go-based robo-advisor system with algorithmic portfolio construction, periodic rebalancing, and real-time price feeds.

## Features

- **Rule-based Portfolio Management**: Fixed-mix rebalancing (e.g., 60/40 stocks/bonds)
- **Real-time Price Feeds**: Integration with free market data APIs (Alpha Vantage)
- **Virtual Trading**: Complete trade simulation with P&L tracking
- **Terminal UI**: Interactive TUI using tview and tvxwidgets
- **REST API**: Full REST API for programmatic access
- **Automated Scheduling**: Automatic price updates and rebalancing
- **Performance Tracking**: Portfolio value charts and drift visualization

## Quick Start

### Prerequisites
- Go 1.21 or higher
- SQLite3
- Docker (optional)

### Running Locally

1. **Clone and setup:**
```bash
cd robo-advisor-wealth-management-prototype
go mod tidy
```

2. **Run Terminal UI (Interactive):**
```bash
go run cmd/main.go -mode=tui
```

3. **Run REST API Server:**
```bash
go run cmd/main.go -mode=api
```

### Docker Deployment

1. **API Server:**
```bash
docker-compose up -d robo-advisor
```

2. **Terminal UI:**
```bash
docker-compose --profile tui run --rm robo-advisor-tui
```

## Usage

### Terminal UI Mode
- Navigate with arrow keys, Enter to select, Escape to go back
- **Portfolio Overview**: View current positions and performance
- **Manage Assets**: Add/edit target allocations (ticker, target %)
- **Rebalance Portfolio**: Execute algorithmic rebalancing
- **Trade History**: View all virtual trades
- **Performance Chart**: Visual portfolio performance over time

### REST API Endpoints

Base URL: `http://localhost:8080/api/v1`

#### Portfolio Management
- `GET /portfolio` - Get current portfolio
- `GET /portfolio/summary` - Get portfolio summary with P&L

#### Asset Management
- `GET /assets` - List all assets with target allocations
- `POST /assets` - Add new asset allocation
- `PUT /assets/{ticker}` - Update asset allocation

#### Price Data
- `GET /prices/{ticker}` - Get current price for ticker
- `POST /prices/update` - Update all asset prices

#### Rebalancing
- `POST /rebalance/calculate?cash=10000` - Calculate rebalance actions
- `POST /rebalance/execute?cash=10000` - Execute rebalancing

#### Trading & Performance
- `GET /trades` - Get trade history
- `GET /performance/snapshots` - Get portfolio snapshots

### Example API Usage

```bash
# Add assets with target allocations
curl -X POST http://localhost:8080/api/v1/assets \
  -H "Content-Type: application/json" \
  -d '{"ticker":"VTI","target_percent":60}'

curl -X POST http://localhost:8080/api/v1/assets \
  -H "Content-Type: application/json" \
  -d '{"ticker":"BND","target_percent":40}'

# Execute rebalancing
curl -X POST "http://localhost:8080/api/v1/rebalance/execute?cash=10000"

# Check portfolio status
curl http://localhost:8080/api/v1/portfolio/summary
```

## Architecture

### Core Components

- **Database Layer** (`internal/database`): SQLite-based persistence
- **Price Fetcher** (`internal/pricefetcher`): Market data integration with fallback to mock data
- **Rebalancer** (`internal/rebalancer`): Core algorithm for portfolio rebalancing
- **Terminal UI** (`internal/tui`): Interactive terminal interface
- **REST API** (`internal/api`): HTTP endpoints for external integration
- **Scheduler** (`internal/scheduler`): Automated price updates and rebalancing

### Data Models

- **Asset**: Ticker, target allocation percentage, current price, shares held
- **Trade**: Virtual buy/sell transactions with full details
- **Portfolio Snapshot**: Point-in-time portfolio valuation and P&L

## Rebalancing Algorithm

The system uses a threshold-based rebalancing approach:

1. **Price Update**: Fetch current market prices for all assets
2. **Calculate Drift**: Compare current vs. target allocations
3. **Threshold Check**: Only rebalance if drift exceeds 1% of target or $100
4. **Execute Trades**: Generate buy/sell orders to restore target allocation
5. **Record Keeping**: Log all virtual trades and update positions

## Scheduling

- **Price Updates**: Every 5 minutes during market hours (9 AM - 4 PM, weekdays)
- **Auto-Rebalancing**: Daily at 4 PM EST on weekdays
- **Portfolio Snapshots**: Daily after market close for performance tracking

## Configuration

### Environment Variables
- `DB_PATH`: Database file path (default: `portfolio.db`)

### Market Data
- Uses Alpha Vantage API (demo key included)
- Fallbacks to realistic mock data for development
- Replace API key in `internal/pricefetcher/fetcher.go` for production

## Development

### Project Structure
```
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── api/                    # REST API handlers
│   ├── database/               # SQLite database layer
│   ├── models/                 # Data structures
│   ├── pricefetcher/          # Market data integration
│   ├── rebalancer/            # Portfolio rebalancing logic
│   ├── scheduler/             # Automated tasks
│   └── tui/                   # Terminal user interface
├── Dockerfile
├── docker-compose.yml
└── README.md
```

### Building
```bash
# Local build
go build -o robo-advisor cmd/main.go

# Docker build
docker build -t robo-advisor .
```

## License

MIT License - see LICENSE file for details.