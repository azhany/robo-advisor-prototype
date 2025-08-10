package tui

import (
	"fmt"
	"robo-advisor/internal/database"
	"robo-advisor/internal/models"
	"robo-advisor/internal/pricefetcher"
	"robo-advisor/internal/rebalancer"
	"strconv"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/navidys/tvxwidgets"
	"github.com/rivo/tview"
)

type App struct {
	app         *tview.Application
	db          *database.DB
	fetcher     *pricefetcher.PriceFetcher
	rebalancer  *rebalancer.Rebalancer
	pages       *tview.Pages
}

func Start(db *database.DB) {
	fetcher := pricefetcher.New()
	rebalancerEngine := rebalancer.New(db, fetcher)

	tuiApp := &App{
		app:        tview.NewApplication(),
		db:         db,
		fetcher:    fetcher,
		rebalancer: rebalancerEngine,
		pages:      tview.NewPages(),
	}

	tuiApp.createUI()
	tuiApp.app.SetRoot(tuiApp.pages, true).EnableMouse(true)

	if err := tuiApp.app.Run(); err != nil {
		panic(err)
	}
}

func (a *App) createUI() {
	// Main menu
	menu := tview.NewList()
	menu.SetBorder(true).SetTitle(" Robo-Advisor Menu ")

	menu.AddItem("Portfolio Overview", "View current portfolio status", '1', a.showPortfolioOverview)
	menu.AddItem("Manage Assets", "Add/edit target allocations", '2', a.showAssetManagement)
	menu.AddItem("Rebalance Portfolio", "Execute rebalancing", '3', a.executeRebalance)
	menu.AddItem("Trade History", "View trade history", '4', a.showTradeHistory)
	menu.AddItem("Performance Chart", "View portfolio performance", '5', a.showPerformanceChart)
	menu.AddItem("Quit", "Exit application", 'q', func() {
		a.app.Stop()
	})

	// Help text
	helpText := tview.NewTextView().
		SetText("Use arrow keys to navigate, Enter to select, Escape to go back").
		SetTextAlign(tview.AlignCenter).
		SetBorder(true).SetTitle(" Help ")

	// Main layout
	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(menu, 0, 3, true).
		AddItem(helpText, 3, 0, false)

	a.pages.AddPage("main", flex, true, true)
}

func (a *App) showPortfolioOverview() {
	textView := tview.NewTextView()
	textView.SetBorder(true).SetTitle(" Portfolio Overview ")

	// Get portfolio summary
	summary, err := a.rebalancer.GetPortfolioSummary()
	if err != nil {
		textView.SetText(fmt.Sprintf("Error getting portfolio summary: %v", err))
	} else {
		content := fmt.Sprintf(`Portfolio Summary
Total Value: $%.2f
Cash Balance: $%.2f
Total Gain/Loss: $%.2f (%.2f%%)
Last Updated: %s

Assets:
`, 
			summary.TotalValue,
			summary.CashBalance,
			summary.TotalGainLoss,
			(summary.TotalGainLoss/10000.0)*100,
			time.Now().Format("2006-01-02 15:04:05"))

		assets, err := a.db.GetAssets()
		if err == nil {
			for _, asset := range assets {
				currentValue := asset.Shares * asset.CurrentPrice
				content += fmt.Sprintf("%-6s: %8.2f shares @ $%8.2f = $%10.2f (Target: %.1f%%)\n",
					asset.Ticker, asset.Shares, asset.CurrentPrice, currentValue, asset.TargetPercent)
			}
		}

		textView.SetText(content)
	}

	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			a.pages.SwitchToPage("main")
		}
		return event
	})

	a.pages.AddPage("portfolio", textView, true, true)
	a.pages.SwitchToPage("portfolio")
}

func (a *App) showAssetManagement() {
	form := tview.NewForm()
	form.SetBorder(true).SetTitle(" Asset Management ")

	// Current assets display
	assetsText := tview.NewTextView()
	assetsText.SetBorder(true).SetTitle(" Current Assets ")
	a.updateAssetsDisplay(assetsText)

	var ticker, percent string

	form.AddInputField("Ticker Symbol", "", 10, nil, func(text string) {
		ticker = text
	})
	form.AddInputField("Target Percent", "", 10, nil, func(text string) {
		percent = text
	})

	form.AddButton("Add/Update Asset", func() {
		if ticker == "" || percent == "" {
			return
		}

		percentVal, err := strconv.ParseFloat(percent, 64)
		if err != nil || percentVal <= 0 || percentVal > 100 {
			return
		}

		asset := models.Asset{
			Ticker:        ticker,
			TargetPercent: percentVal,
			CurrentPrice:  0,
			Shares:        0,
		}

		if err := a.db.AddAsset(asset); err == nil {
			a.updateAssetsDisplay(assetsText)
			// Clear form
			form.GetFormItemByLabel("Ticker Symbol").(*tview.InputField).SetText("")
			form.GetFormItemByLabel("Target Percent").(*tview.InputField).SetText("")
		}
	})

	form.AddButton("Back", func() {
		a.pages.SwitchToPage("main")
	})

	flex := tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(assetsText, 0, 1, false).
		AddItem(form, 0, 1, true)

	a.pages.AddPage("assets", flex, true, true)
	a.pages.SwitchToPage("assets")
}

func (a *App) updateAssetsDisplay(textView *tview.TextView) {
	assets, err := a.db.GetAssets()
	if err != nil {
		textView.SetText("Error loading assets")
		return
	}

	content := "Current Asset Allocations:\n\n"
	totalPercent := 0.0

	for _, asset := range assets {
		content += fmt.Sprintf("%-6s: %.1f%%\n", asset.Ticker, asset.TargetPercent)
		totalPercent += asset.TargetPercent
	}

	content += fmt.Sprintf("\nTotal: %.1f%%", totalPercent)
	if totalPercent != 100.0 {
		content += " (Warning: Should equal 100%)"
	}

	textView.SetText(content)
}

func (a *App) executeRebalance() {
	modal := tview.NewModal()
	modal.SetText("Execute portfolio rebalancing?\nThis will calculate and execute trades to match target allocations.")
	modal.AddButtons([]string{"Yes", "No"})

	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		if buttonLabel == "Yes" {
			a.performRebalance()
		} else {
			a.pages.SwitchToPage("main")
		}
	})

	a.pages.AddPage("rebalance-confirm", modal, false, true)
	a.pages.SwitchToPage("rebalance-confirm")
}

func (a *App) performRebalance() {
	actions, err := a.rebalancer.CalculateRebalance(10000) // Assume $10k cash available
	if err != nil {
		a.showMessage("Error", fmt.Sprintf("Failed to calculate rebalance: %v", err))
		return
	}

	if len(actions) == 0 {
		a.showMessage("Rebalance", "No rebalancing needed. Portfolio is already balanced.")
		return
	}

	// Execute rebalancing
	if err := a.rebalancer.ExecuteRebalance(actions); err != nil {
		a.showMessage("Error", fmt.Sprintf("Failed to execute rebalance: %v", err))
		return
	}

	// Show results
	content := "Rebalancing completed!\n\nActions taken:\n"
	for _, action := range actions {
		content += fmt.Sprintf("%s %s: %.2f shares @ $%.2f = $%.2f\n",
			action.Action, action.Ticker, action.Shares, action.Price, action.Amount)
	}

	textView := tview.NewTextView()
	textView.SetBorder(true).SetTitle(" Rebalance Results ")
	textView.SetText(content)
	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			a.pages.SwitchToPage("main")
		}
		return event
	})

	a.pages.AddPage("rebalance-results", textView, true, true)
	a.pages.SwitchToPage("rebalance-results")
}

func (a *App) showTradeHistory() {
	textView := tview.NewTextView()
	textView.SetBorder(true).SetTitle(" Trade History ")

	trades, err := a.db.GetTrades()
	if err != nil {
		textView.SetText(fmt.Sprintf("Error loading trades: %v", err))
	} else {
		content := "Recent Trades:\n\n"
		content += fmt.Sprintf("%-6s %-4s %10s %10s %12s %-19s %-9s\n",
			"TICKER", "TYPE", "SHARES", "PRICE", "AMOUNT", "TIMESTAMP", "SOURCE")
		content += "--------------------------------------------------------------------------------\n"

		for i, trade := range trades {
			if i >= 20 { // Limit to 20 most recent trades
				break
			}
			content += fmt.Sprintf("%-6s %-4s %10.2f %10.2f %12.2f %-19s %-9s\n",
				trade.Ticker,
				trade.Action,
				trade.Shares,
				trade.Price,
				trade.Amount,
				trade.Timestamp.Format("2006-01-02 15:04:05"),
				trade.Type)
		}

		textView.SetText(content)
	}

	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			a.pages.SwitchToPage("main")
		}
		return event
	})

	a.pages.AddPage("trades", textView, true, true)
	a.pages.SwitchToPage("trades")
}

func (a *App) showPerformanceChart() {
	// Get portfolio snapshots
	snapshots, err := a.db.GetPortfolioSnapshots()
	if err != nil || len(snapshots) == 0 {
		// Create a current snapshot if none exist
		summary, err := a.rebalancer.GetPortfolioSummary()
		if err == nil {
			a.db.SavePortfolioSnapshot(summary)
			snapshots = []models.PortfolioSnapshot{summary}
		}
	}

	if len(snapshots) == 0 {
		a.showMessage("Performance", "No performance data available yet.")
		return
	}

	// Create a simple text-based chart
	chart := tvxwidgets.NewPlot()
	chart.SetBorder(true).SetTitle(" Portfolio Performance ")

	// Prepare data for chart - tvxwidgets expects [][]float64
	data := make([][]float64, 2)
	data[0] = make([]float64, len(snapshots)) // x values
	data[1] = make([]float64, len(snapshots)) // y values

	for i := len(snapshots) - 1; i >= 0; i-- {
		idx := len(snapshots) - 1 - i
		data[0][idx] = float64(idx)
		data[1][idx] = snapshots[i].TotalValue
	}

	chart.SetData(data)
	chart.SetLineColor([]tcell.Color{tcell.ColorGreen})
	chart.SetAxesColor(tcell.ColorWhite)

	chart.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			a.pages.SwitchToPage("main")
		}
		return event
	})

	a.pages.AddPage("chart", chart, true, true)
	a.pages.SwitchToPage("chart")
}

func (a *App) showMessage(title, message string) {
	modal := tview.NewModal()
	modal.SetText(message)
	modal.AddButtons([]string{"OK"})
	modal.SetTitle(title)
	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		a.pages.SwitchToPage("main")
	})

	a.pages.AddPage("message", modal, false, true)
	a.pages.SwitchToPage("message")
}